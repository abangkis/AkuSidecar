package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"math"
	"strings"
	"time"
)

type Aspect struct {
	Dimension string
	Source    domain.Source
}
type Finding struct {
	Score            float64
	State            string
	Support, Oppose  []string
	Updated, Expires time.Time
}

func weight(e Event) float64 {
	switch e.Kind {
	case "feedback":
		switch e.Value {
		case "valuable", "discovery":
			return 1
		case "not-useful":
			return -1
		}
	case "library":
		return .6
	case "topic":
		return .7
	case "investigate", "open", "read-later":
		return .3
	case "expand", "dwell", "read":
		return .05
	}
	return 0
}

// Pilot half-lives are tunable hypotheses, not owner instructions.
func lifetime(dim string) time.Duration {
	days := map[string]int{"item": 7, "interest": 90, "intent": 14, "utility": 30, "quality": 120, "discovery": 7}
	return time.Duration(days[strings.SplitN(dim, ":", 2)[0]]) * 24 * time.Hour
}
func (e Event) halfLife() time.Duration {
	life := lifetime(aspectOf(e).Dimension)
	if weight(e) < 0 {
		return min(life, 30*24*time.Hour)
	}
	return life
}
func (e Event) expired(now time.Time) bool {
	life := e.halfLife()
	return life > 0 && !now.Before(e.At.Add(4*life))
}

// Resolve duplicate judgments before expiry. An expired replacement must
// never bring back an older, superseded judgment with a longer lifetime.
func (p Profile) effective(a Access, now time.Time) []Event {
	type identity struct {
		Aspect
		Item     string
		Platform domain.Source
	}
	best := map[identity]Event{}
	var order []identity
	for _, e := range p.accessible(a, now, true) {
		dim := aspectOf(e).Dimension
		if lifetime(dim) == 0 || !strings.Contains(dim, ":") || weight(e) == 0 {
			continue
		}
		k := identity{aspectOf(e), e.Item, e.Source}
		prev, ok := best[k]
		if !ok {
			order = append(order, k)
		} else if math.Abs(weight(prev)) > math.Abs(weight(e)) || math.Abs(weight(prev)) == math.Abs(weight(e)) && prev.At.After(e.At) {
			continue
		}
		best[k] = e
	}
	events := make([]Event, 0, len(order))
	for _, k := range order {
		if e := best[k]; !e.expired(now) {
			events = append(events, e)
		}
	}
	return events
}

func (p Profile) Learn(a Access, now time.Time) map[Aspect]Finding {
	return p.learn(p.effective(a, now), now)
}

func (e Event) decayed(now time.Time) float64 {
	return weight(e) * math.Exp2(-float64(now.Sub(e.At))/float64(e.halfLife()))
}

const dormantThreshold = .15

func (p Profile) learn(events []Event, now time.Time) map[Aspect]Finding {
	out := map[Aspect]Finding{}
	for _, e := range events {
		k := aspectOf(e)
		life := e.halfLife()
		expiry := e.At.Add(4 * life)
		f := out[k]
		w := e.decayed(now)
		if w < 0 {
			f.Oppose = append(f.Oppose, e.ID)
		} else {
			f.Support = append(f.Support, e.ID)
		}
		if e.At.After(f.Updated) {
			f.Updated = e.At
		}
		if expiry.After(f.Expires) {
			f.Expires = expiry
		}
		f.Score += w
		switch v := math.Abs(f.Score); {
		case v < dormantThreshold:
			f.State = "dormant"
		case v < 1.2:
			f.State = "curiosity"
		case v < 3:
			f.State = "emerging"
		default:
			f.State = "established"
		}
		out[k] = f
	}
	for _, c := range p.Corrections {
		if (c.Action == "correct" || c.Action == "lock") && !now.Before(c.At) && (c.Until.IsZero() || now.Before(c.Until)) {
			out[c.Aspect] = Finding{Score: c.Score, State: c.Action, Updated: c.At, Expires: c.Until}
		}
	}
	return out
}
