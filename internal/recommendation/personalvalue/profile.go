// Package personalvalue is a local pilot policy. The caller owns publication,
// consent and durable storage. It never accepts a fitted legacy profile.
package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"time"
)

type Event struct {
	Reason, Note                                    string
	ID, Item, Kind, Dimension, Value, Origin, Scope string
	Source                                          domain.Source
	At                                              time.Time
}
type Profile struct {
	Undone      map[string]bool
	Corrections []Correction
	Start       time.Time
	Events      []Event
}

func Fresh(now time.Time) Profile { return Profile{Start: now.UTC()} }
func (p Profile) accepts(e Event, now time.Time) bool {
	return !p.Start.IsZero() && e.At.After(p.Start) && !e.At.After(now) && e.ID != "" && e.Item != "" && e.Origin == "personal-value"
}

// Match instructions outside learning. A locked neutral disables inference.
func instructions(rules domain.ReaderRules, source domain.Source, tags []string, now time.Time) (delta float64, locked bool) {
	active := rules.ForRanking(source, now)
	seen := map[string]bool{}
	count := 0
	for _, tag := range tags {
		k := domain.TopicKey(tag)
		r, ok := active[k]
		if !ok || seen[k] || locked && !r.Locked {
			continue
		}
		seen[k] = true
		if r.Locked && !locked {
			delta = 0
			count = 0
			locked = true
		}
		count++
		switch r.Direction {
		case "more":
			delta += .12
		case "less":
			delta -= .12
		}
	}
	return delta / float64(max(1, count)), locked
}
