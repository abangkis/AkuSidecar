package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	pv "github.com/abangkis/AkuSidecar/internal/recommendation/personalvalue"
)

// An isolated rehearsal. Startup, live Timeline and passive comparison do not
// attach it. The caller owns the separate trial DB and the frozen candidate set.
type valueTrial struct {
	mu    sync.Mutex
	db    *sql.DB
	pool  []pv.Candidate
	rules domain.ReaderRules
	limit int
	now   func() time.Time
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
	s.valueTrial = &valueTrial{db: db, pool: pool, rules: rules, limit: limit, now: time.Now}
	return nil
}

type trialResult struct {
	Item, Reason       string
	Base, Score        float64
	Eligible, Selected bool
	Factors            []string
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
	v.mu.Lock()
	defer v.mu.Unlock()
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
	selected := map[string]bool{}
	for _, pick := range page.Picks {
		selected[pick.Item] = true
	}
	results := make([]trialResult, 0, len(page.Decisions))
	for _, d := range page.Decisions {
		x := trialResult{Item: d.Item, Reason: d.Reason, Base: d.Base, Score: d.Score, Eligible: d.Eligible, Selected: selected[d.Item]}
		for k, f := range p.Explain(d.Trace, pv.Access{}, at).Factors {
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
