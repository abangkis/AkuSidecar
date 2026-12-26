package personalvalue

import (
	"slices"
	"time"
)

// Trace records one decision. Never replace it with a later interpretation.
type Trace struct {
	Item, Reason string
	At           time.Time
	Factors      map[Aspect]Finding
}

func (p Profile) Explain(t Trace, a Access, now time.Time) Trace {
	out := Trace{t.Item, t.Reason, t.At, map[Aspect]Finding{}}
	valid := make(map[string]Event)
	for _, e := range p.Authorized(a, now) {
		valid[e.ID] = e
	}
	for k, f := range t.Factors {
		ids := slices.Concat(f.Support, f.Oppose)
		if len(ids) == 0 || !now.Before(f.Expires) {
			continue
		}
		if slices.ContainsFunc(ids, func(id string) bool {
			e, ok := valid[id]
			return !ok || e.At.After(t.At) || e.Dimension != k.Dimension
		}) {
			continue
		}
		out.Factors[k] = f
	}
	return out
}
func (f Finding) NeedsReview(activeGoal, skipped bool) bool {
	return activeGoal && !skipped && len(f.Oppose) >= 2 && f.Score < -0.5
}
