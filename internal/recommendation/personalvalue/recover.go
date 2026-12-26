package personalvalue

import (
	"cmp"
	"slices"
	"time"
)

type Miss struct {
	Candidate Candidate
	Reason    string
}

// Missed receives only retained records. Expiry is mandatory even if the
// upstream source ordinarily retains candidates indefinitely.
func (p Policy) Missed(retained []Miss, dismissed, published map[string]bool, limit int, now time.Time) []Decision {
	seen := map[string]bool{}
	var pool []Candidate
	for _, m := range retained {
		c := m.Candidate
		k := c.EvidenceKey
		if m.Reason != "capacity" || seen[k] || published[k] || dismissed[k] || c.Expires.IsZero() {
			continue
		}
		pool = append(pool, c)
		seen[k] = true
	}
	var out []Decision
	for _, d := range p.Evaluate(pool, now) {
		if d.Eligible {
			d.Reason = "Previously passed quality but lost a place at capacity"
			out = append(out, d)
		}
	}
	slices.SortStableFunc(out, func(a, b Decision) int { return cmp.Compare(b.Score, a.Score) })
	return out[:min(len(out), max(0, limit))]
}

// Reconsider returns eligibility only. Publication still competes for a slot.
func (p Policy) Reconsider(id string, retained []Miss, dismissed, published map[string]bool, now time.Time) bool {
	return slices.ContainsFunc(p.Missed(retained, dismissed, published, len(retained), now), func(d Decision) bool { return d.Item == id })
}
