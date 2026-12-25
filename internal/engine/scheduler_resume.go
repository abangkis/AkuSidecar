package engine

import "time"

// Only the scheduler loop owns this state. A notification from the app is
// not a system resume. Observe the increase in cumulative system sleep.
type resumeGate struct {
	sleepTotal         func() (time.Duration, bool)
	internet           func() bool
	previous           time.Duration
	initialized        bool
	since, onlineSince time.Time
}

const (
	resumeGrace  = 5 * time.Second
	resumeStable = 2 * time.Second
	resumeLimit  = 20 * time.Second
)

func newResumeGate(total func() (time.Duration, bool), internet func() bool) *resumeGate {
	g := &resumeGate{sleepTotal: total, internet: internet}
	g.previous, g.initialized = total()
	return g
}

// Return a delay until the next check, without consuming a scheduled tick.
// A stale pre-sleep connectivity hint must not release the first batch.
// At the limit, fall back to normal admission even if Windows cannot tell.
func (g *resumeGate) check(now time.Time) (time.Duration, string) {
	if total, ok := g.sleepTotal(); ok {
		if g.initialized && total-g.previous >= time.Second {
			g.since, g.onlineSince = now, time.Time{}
		}
		g.previous, g.initialized = total, true
	}
	if g.since.IsZero() {
		return 0, ""
	}
	elapsed := now.Sub(g.since)
	if elapsed >= resumeLimit {
		g.since = time.Time{}
		return 0, "limit"
	}
	if elapsed < resumeGrace {
		return resumeGrace - elapsed, "settling"
	}
	if !g.internet() {
		g.onlineSince = time.Time{}
	} else if g.onlineSince.IsZero() {
		g.onlineSince = now
	} else if now.Sub(g.onlineSince) >= resumeStable {
		g.since = time.Time{}
		return 0, "ready"
	}
	return min(time.Second, resumeLimit-elapsed), "checking"
}
