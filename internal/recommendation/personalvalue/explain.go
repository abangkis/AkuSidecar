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
		if f.State == "lock" || f.State == "correct" {
			// An explicit instruction needs no inferred evidence. Never fill in
			// a historical trace with a later or withdrawn correction.
			for _, c := range p.Corrections {
				if c.Aspect == k && c.Action == f.State && c.Score == f.Score && c.At.Equal(f.Updated) && c.Until.Equal(f.Expires) && !c.At.After(t.At) && !c.At.After(now) && (c.Until.IsZero() || (now.Before(c.Until) && t.At.Before(c.Until))) {
					out.Factors[k] = Finding{State: c.Action, Score: c.Score, Updated: c.At, Expires: c.Until}
				}
			}
			continue
		}
		ids := slices.Concat(f.Support, f.Oppose)
		if len(ids) == 0 || !now.Before(f.Expires) {
			continue
		}
		if slices.ContainsFunc(ids, func(id string) bool {
			e, ok := valid[id]
			return !ok || e.At.After(t.At) || aspectOf(e) != k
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
