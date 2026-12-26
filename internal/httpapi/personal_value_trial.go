package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	pv "github.com/abangkis/AkuSidecar/internal/recommendation/personalvalue"
)

// Only a manual dev preview reads this profile. It never feeds the live
// Timeline or the passive, empty-profile comparison.
type valueTrial struct {
	titles map[string]string
	db     *sql.DB
	pool   []pv.Candidate
	rules  domain.ReaderRules
	limit  int
	now    func() time.Time
}

func (s *Server) AttachValueTrial(db *sql.DB, pool []pv.Candidate, rules domain.ReaderRules, limit int) error {
	if !s.config.Dev || s.valueTrial != nil || db == nil || limit < 1 || len(pool) == 0 {
		return errors.New("invalid trial configuration")
	}
	seen := map[string]bool{}
	for _, c := range pool {
		if c.Source == "" || c.EvidenceKey == "" || seen[c.EvidenceKey] || c.Ad || c.Unavailable {
			return errors.New("invalid trial candidate")
		}
		seen[c.EvidenceKey] = true
	}
	if err := initTrial(db); err != nil {
		return err
	}
	s.valueTrial = &valueTrial{db: db, pool: pool, rules: rules, limit: limit, now: time.Now}
	return nil
}

func initTrial(db *sql.DB) error {
	if _, err := db.Exec("CREATE TABLE IF NOT EXISTS value_trial (id INTEGER PRIMARY KEY CHECK(id=1), profile BLOB NOT NULL)"); err != nil {
		return err
	}
	raw, err := json.Marshal(pv.Fresh(time.Now()))
	if err != nil {
		return err
	}
	if _, err = db.Exec("INSERT OR IGNORE INTO value_trial VALUES(1,?)", raw); err != nil {
		return err
	}
	return nil
}

// Historical selection reasons also include novelty. Recover the actual
// change flag from the same evidence used during candidate evaluation.
func trialMaterialChange(row domain.TimelineItem) bool {
	switch row.Item.KnowledgeDelta {
	case "material_update", "contradiction":
		return true
	case "new_event", "context":
		return false
	default:
		return row.SelectionReason == domain.SelectionProtected
	}
}

func (s *Server) personalValueTrial(w http.ResponseWriter, r *http.Request) error {
	s.trialMu.Lock()
	defer s.trialMu.Unlock()
	if s.valueTrial != nil {
		return s.valueTrial.preview(w, r)
	}
	if !filepath.IsAbs(s.config.Database.Path) || (r.Method != http.MethodGet && r.Method != http.MethodPost) {
		return notFound("trial")
	}
	rows, err := s.store.ListTimeline(r.Context(), 12, 0)
	if err != nil {
		return err
	}
	rules, err := s.store.ReaderRules(r.Context())
	if err != nil {
		return err
	}
	v := valueTrial{rules: rules, now: time.Now, titles: map[string]string{}, limit: 3}
	for _, row := range rows {
		key := row.EvidenceKey
		if _, ok := v.titles[key]; ok || key == "" || row.Source == "" || row.Assessment.EvidenceKey != key {
			continue
		}
		title := strings.TrimSpace(row.Item.WhatChanged)
		if title == "" {
			continue
		}
		v.titles[key] = title
		v.pool = append(v.pool, pv.Candidate{Source: row.Source, CandidateAssessment: row.Assessment, MaterialChange: trialMaterialChange(row)})
	}
	// An initial read has no disk side effect. Only explicit feedback creates
	// the separate database, next to this dev instance's own database.
	path := s.config.Database.Path + ".value-preview.db"
	if r.Method == http.MethodGet {
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			path = ":memory:"
		} else if err != nil {
			return err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if r.Method == http.MethodPost || path == ":memory:" {
		if err = initTrial(db); err != nil {
			return err
		}
	}
	v.db = db
	return v.preview(w, r)
}

type trialResult struct {
	Title                           string
	Source                          domain.Source
	Topics                          []string
	Before                          float64
	WasSelected                     bool
	NoveltyOverridden               bool
	DirectFeedback, RelatedFeedback bool
	LastID, Value                   string
	Item, Reason                    string
	Base, Score                     float64
	Eligible, Selected              bool
	Factors                         []string
}

func (v *valueTrial) preview(w http.ResponseWriter, r *http.Request) error {
	var f pv.Feedback
	switch r.Method {
	case http.MethodGet:
	case http.MethodPost:
		if err := readJSON(r, &f); err != nil {
			return err
		}
	default:
		return notFound("trial")
	}
	tx, err := v.db.BeginTx(r.Context(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var raw []byte
	if err = tx.QueryRowContext(r.Context(), "SELECT profile FROM value_trial WHERE id=1").Scan(&raw); err != nil {
		return err
	}
	var p pv.Profile
	if err = json.Unmarshal(raw, &p); err != nil {
		return err
	}
	at := v.now().UTC()
	if r.Method == http.MethodPost {
		for _, e := range p.Events {
			if e.Item == f.Item && e.Kind == "feedback" && f.Action == "record" && e.ID != f.ID {
				return conflict("Undo the previous response before changing it.")
			}
		}
		i := slices.IndexFunc(v.pool, func(c pv.Candidate) bool { return c.EvidenceKey == f.Item })
		if i < 0 || p.ApplyFeedback(f, v.pool[i], pv.Access{}, at) != nil {
			return badRequest("Invalid trial feedback")
		}
		raw, err = json.Marshal(p)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(r.Context(), "UPDATE value_trial SET profile=? WHERE id=1", raw); err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	page := pv.Policy{Profile: p, Rules: v.rules}.Compose(v.pool, nil, nil, v.limit, v.limit, at)
	before := pv.Policy{Profile: pv.Fresh(at), Rules: v.rules}.Compose(v.pool, nil, nil, v.limit, v.limit, at)
	selected := map[string]bool{}
	for _, pick := range page.Picks {
		selected[pick.Item] = true
	}
	results := make([]trialResult, 0, len(page.Decisions))
	for i, d := range page.Decisions {
		x := trialResult{Item: d.Item, Reason: d.Reason, Base: d.Base, Score: d.Score, Eligible: d.Eligible, Selected: selected[d.Item]}
		x.Before = before.Decisions[i].Score
		x.NoveltyOverridden = d.NoveltyOverridden
		x.WasSelected = slices.ContainsFunc(before.Picks, func(p pv.Slot) bool { return p.Item == d.Item })
		x.Title, x.Source, x.Topics = v.titles[d.Item], v.pool[i].Source, v.pool[i].TopicTags
		for _, e := range p.Events {
			if e.Kind == "feedback" && e.Item == d.Item && e.Source == x.Source {
				x.LastID, x.Value = e.ID, e.Value
			}
		}
		for k, f := range p.Explain(d.Trace, pv.Access{}, at).Factors {
			for _, id := range slices.Concat(f.Support, f.Oppose) {
				if id == x.LastID {
					x.DirectFeedback = true
				} else {
					x.RelatedFeedback = true
				}
			}
			label := k.Dimension
			if f.State == "lock" || f.State == "correct" {
				label = f.State + ": " + label
			}
			x.Factors = append(x.Factors, label)
		}
		slices.Sort(x.Factors)
		results = append(results, x)
	}
	return writeJSON(w, http.StatusOK, results)
}
