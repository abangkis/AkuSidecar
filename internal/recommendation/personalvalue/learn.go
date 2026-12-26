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
	days := map[string]int{"interest": 90, "intent": 14, "utility": 30, "quality": 120, "discovery": 7}
	return time.Duration(days[strings.SplitN(dim, ":", 2)[0]]) * 24 * time.Hour
}
func (p Profile) Learn(a Access, now time.Time) map[Aspect]Finding {
	type identity struct {
		Aspect
		Item     string
		Platform domain.Source
	}
	best := map[identity]Event{}
	var order []identity
	for _, e := range p.Authorized(a, now) {
		dim := domain.TopicKey(e.Dimension)
		if lifetime(dim) == 0 || !strings.Contains(dim, ":") || weight(e) == 0 {
			continue
		}
		k := identity{Aspect{dim, e.Source}, e.Item, e.Source}
		// Transfer subject interests only. Keep quality, format and intent scoped.
		if strings.HasPrefix(dim, "interest:") {
			k.Aspect.Source = "all"
		}
		prev, ok := best[k]
		if !ok {
			order = append(order, k)
		} else if math.Abs(weight(prev)) > math.Abs(weight(e)) || math.Abs(weight(prev)) == math.Abs(weight(e)) && prev.At.After(e.At) {
			continue
		}
		best[k] = e
	}
	out := map[Aspect]Finding{}
	for _, k := range order {
		e := best[k]
		life := lifetime(k.Dimension)
		if weight(e) < 0 {
			life = min(life, 30*24*time.Hour)
		}
		expiry := e.At.Add(4 * life)
		if !now.Before(expiry) {
			continue
		}
		f := out[k.Aspect]
		w := weight(e) * math.Exp2(-float64(now.Sub(e.At))/float64(life))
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
		case v < .15:
			f.State = "dormant"
		case v < 1.2:
			f.State = "curiosity"
		case v < 3:
			f.State = "emerging"
		default:
			f.State = "established"
		}
		out[k.Aspect] = f
	}
	for _, c := range p.Corrections {
		if (c.Action == "correct" || c.Action == "lock") && !now.Before(c.At) && (c.Until.IsZero() || now.Before(c.Until)) {
			out[c.Aspect] = Finding{Score: c.Score, State: c.Action, Updated: c.At, Expires: c.Until}
		}
	}
	return out
}
