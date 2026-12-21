package main

import (
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/recommendation/experimental"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

type Totals struct {
	Candidates, Recorded, RecordedMismatch, NoPreference, Current, New int
	Vetoes, BaselineVetoes, SingleTagVetoes, VetoesRemoved, Restored   int
	Added, Removed, Promotions, LostPromotions, LostProtected          int
}
type Report struct {
	From, Until                               time.Time
	Version, Schema                           string
	Sessions, Runs, Models                    int
	EmptyCurrent, EmptyNew, RecoveredSessions int
	Total                                     Totals
	BySource, BySupport                       map[string]*Totals
	SingleTagRestoredByNegativeItems          map[string]int
	Changes                                   map[string]int
}

func group(groups map[string]*Totals, name string) *Totals {
	if groups[name] == nil {
		groups[name] = &Totals{}
	}
	return groups[name]
}

func index(proposals []recommendation.Proposal) map[string]domain.SelectionDecision {
	result := map[string]domain.SelectionDecision{}
	for _, p := range proposals {
		result[p.EvidenceKey] = p.Decision
	}
	return result
}

// One invocation, one snapshot. Cache only the last fitted pair. A later
// event replaces the earlier signal for that source and evidence identity.
type replayCache struct {
	position int
	current  preference.Profile
	newModel experimental.Model
}

func (c *replayCache) advance(events []event, at time.Time) bool {
	n := max(0, c.position)
	for n < len(events) && events[n].at.Before(at) {
		n++
	}
	if n == c.position {
		return false
	}
	latest := map[identity]int{}
	for i, e := range events[:n] {
		latest[e.item] = i
	}
	signals := make([]preference.Signal, 0, len(latest))
	for i, e := range events[:n] {
		if latest[e.item] == i {
			signals = append(signals, e.signal)
		}
	}
	c.position = n
	c.current = recommendation.Current{}.BuildProfile(signals)
	c.newModel = experimental.Fit(signals)
	return true
}

func compare(runs []historical, events []event, repeated bool) Report {
	report := Report{Version: experimental.Version, Schema: experimental.Schema, BySource: map[string]*Totals{}, BySupport: map[string]*Totals{}}
	cache := replayCache{position: -1}
	if repeated {
		report.Version = experimental.RepeatedVersion
	}
	report.SingleTagRestoredByNegativeItems = map[string]int{}
	report.Changes = map[string]int{}
	type admitted struct{ current, next bool }
	sessions := map[string]admitted{}
	for _, run := range runs {
		if cache.advance(events, run.at) {
			if repeated {
				cache.newModel = cache.newModel.WithRepeatedVeto()
			}
			report.Models++
		}
		session := sessions[run.session]
		report.Runs++
		opts := selection.Options{Mode: "guarded_live", Limit: run.limit, ProtectedEvidence: run.protected}
		batch := recommendation.Batch{Candidates: run.values, Options: opts}
		baseline := index(recommendation.Current{}.AssessBatch(batch))
		batch.Profile = cache.current
		current := index(recommendation.Current{}.AssessBatch(batch))
		next := index(cache.newModel.Assess(run.values, opts))
		for _, a := range run.values {
			key := a.EvidenceKey
			session.current = session.current || current[key].Selected
			session.next = session.next || next[key].Selected
			confidence := cache.newModel.Confidence(a)
			band := "multiple-known"
			switch {
			case confidence.KnownTags == 0:
				band = "unknown"
			case confidence.KnownTags == 1:
				band = "single-known"
			}
			if confidence.AllowsVeto() {
				band = "corroborated-negative"
			}
			if current[key].Selected != next[key].Selected {
				report.Changes[string(current[key].Reason)+" -> "+string(next[key].Reason)]++
				if next[key].Selected && confidence.KnownTags == 1 {
					support := "3+"
					switch confidence.NegativeItems {
					case 0:
						support = "0"
					case 1:
						support = "1"
					case 2:
						support = "2"
					}
					report.SingleTagRestoredByNegativeItems[support]++
				}
			}
			for _, totals := range []*Totals{&report.Total, group(report.BySource, run.source), group(report.BySupport, band)} {
				totals.record(run.selected[key], baseline[key], current[key], next[key], confidence)
			}
		}
		sessions[run.session] = session
	}
	for _, s := range sessions {
		if !s.current {
			report.EmptyCurrent++
			if s.next {
				report.RecoveredSessions++
			}
		}
		if !s.next {
			report.EmptyNew++
		}
	}
	report.Sessions = len(sessions)
	return report
}

func (t *Totals) record(recorded bool, base, cur, next domain.SelectionDecision, c experimental.Confidence) {
	t.Candidates++
	if recorded {
		t.Recorded++
	}
	if recorded != cur.Selected {
		t.RecordedMismatch++
	}
	if base.Selected {
		t.NoPreference++
	}
	if cur.Selected {
		t.Current++
	}
	if next.Selected {
		t.New++
	}
	if cur.Selected && !next.Selected {
		t.Removed++
	}
	if !cur.Selected && next.Selected {
		t.Added++
	}
	if cur.Reason == domain.SelectionPreferencePromotion && cur.Selected {
		t.Promotions++
		if !next.Selected {
			t.LostPromotions++
		}
	}
	if cur.Reason == domain.SelectionProtected && cur.Selected && !next.Selected {
		t.LostProtected++
	}
	if cur.Reason == domain.SelectionPreferenceSuppressed {
		t.Vetoes++
		if base.Selected {
			t.BaselineVetoes++
			if c.KnownTags == 1 {
				t.SingleTagVetoes++
			}
		}
		if next.Reason != domain.SelectionPreferenceSuppressed {
			t.VetoesRemoved++
		}
		if next.Selected {
			t.Restored++
		}
	}
}
