package engine

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	pv "github.com/abangkis/AkuSidecar/internal/recommendation/personalvalue"
)

// Take a read-only snapshot at selection time, after provider work. Neither
// New nor the empty-profile shadow invokes this reader. Missing is a cold
// start, but corrupt/locked data must not silently discard reader feedback.
func (e *Engine) personalValueProfile(ctx context.Context) (pv.Profile, error) {
	unavailable := errors.New("Personal Value profile unavailable")
	if !e.store.PersonalValueAvailable() {
		return pv.Profile{}, unavailable
	}
	path, err := filepath.Abs(e.store.Path() + ".value-preview.db")
	if err != nil {
		return pv.Profile{}, unavailable
	}
	if err := ctx.Err(); err != nil {
		return pv.Profile{}, err
	}
	if _, err = os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return pv.Fresh(time.Now()), nil
	} else if err != nil {
		return pv.Profile{}, unavailable
	}
	uriPath := filepath.ToSlash(path)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	dsn := (&url.URL{Scheme: "file", Path: uriPath, RawQuery: "mode=ro"}).String()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return pv.Profile{}, unavailable
	}
	defer db.Close()
	var raw []byte
	var profile pv.Profile
	if err := db.QueryRowContext(ctx, "SELECT profile FROM value_trial WHERE id=1").Scan(&raw); err != nil || json.Unmarshal(raw, &profile) != nil || profile.Start.IsZero() {
		return pv.Profile{}, unavailable
	}
	for i := range profile.Events {
		profile.Events[i].Note = ""
	}
	return profile, nil
}

type personalValuePolicy struct {
	source  domain.Source
	at      time.Time
	profile pv.Profile
	rules   domain.ReaderRules
}

// Compose on the original assessments, never on New's shortlist. The host
// validates identities, exclusions and capacity before the single publication.
func (p personalValuePolicy) AssessBatch(b recommendation.Batch) []recommendation.Proposal {
	pool := make([]pv.Candidate, len(b.Candidates))
	for i, c := range b.Candidates {
		pool[i] = pv.Candidate{CandidateAssessment: c, Source: p.source,
			MaterialChange: b.Options.ProtectedEvidence[c.EvidenceKey],
			Unavailable:    b.Options.ExcludedEvidence[c.EvidenceKey]}
	}
	page := (pv.Policy{Profile: p.profile, Rules: p.rules}).Compose(pool, nil, nil, b.Options.Limit, b.Options.Limit, p.at)
	// Keep composition order for selected items, then original order for
	// all remaining receipts. Do not reconstruct picks from raw scores.
	out := make([]recommendation.Proposal, len(pool))
	positions := make(map[string]int, len(page.Picks))
	for i, pick := range page.Picks {
		positions[pick.Item] = i
	}
	next := len(page.Picks)
	for i, d := range page.Decisions {
		pos, selected := positions[d.Item]
		if !selected {
			pos = next
			next++
		}
		reason := domain.SelectionBaseline
		switch {
		case pool[i].Unavailable:
			reason = domain.SelectionPreviouslyDelivered
		case pool[i].EvidenceStrength < .35:
			reason = domain.SelectionInsufficientEvidence
		case !d.Eligible:
			reason = domain.SelectionBelowAdmission
		case !selected:
			reason = domain.SelectionBudgetExhausted
		case d.Protected:
			reason = domain.SelectionProtected
		case d.Score > d.Base:
			reason = domain.SelectionPreferencePromotion
		}
		out[pos] = recommendation.Proposal{EvidenceKey: d.Item, BaseScore: d.Base, PreferenceScore: d.Score - d.Base, FinalScore: d.Score,
			Decision: domain.SelectionDecision{PolicyVersion: domain.RecommendationPersonalValue, Reason: reason, Selected: selected}}
	}
	return out
}
