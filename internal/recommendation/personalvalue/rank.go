package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"math"
	"time"
)

type Policy struct {
	Profile Profile
	Access  Access
	Rules   domain.ReaderRules
	Blocks  map[Aspect]bool
	Goals   []Goal
}
type Decision struct {
	Trace
	Base, Score    float64
	Eligible, Goal bool
	Protected      bool
}

func aspects(c Candidate) []Aspect {
	keys := []Aspect{{"item:" + c.EvidenceKey, c.Source}}
	for _, tag := range c.TopicTags {
		topic := domain.TopicKey(tag)
		keys = append(keys, Aspect{"interest:" + topic, "all"}, Aspect{"interest:" + topic, c.Source})
		for _, d := range []string{"intent:", "utility:", "discovery:"} {
			keys = append(keys, Aspect{d + topic, c.Source})
		}
	}
	for _, facet := range c.TopicFacets {
		keys = append(keys, Aspect{"quality:" + domain.TopicKey(facet), c.Source})
	}
	return keys
}

// Quality is decided before ranking. Never compare the adjusted score to
// admission thresholds. A low rank can still lose a place at capacity.
func (policy Policy) Evaluate(pool []Candidate, now time.Time) []Decision {
	profile := policy.Profile.Learn(policy.Access, now)
	out := make([]Decision, len(pool))
	for i, c := range pool {
		d := &out[i]
		d.Trace = Trace{c.EvidenceKey, "quality", now, map[Aspect]Finding{}}
		keys := aspects(c)
		for _, k := range keys {
			if policy.Blocks[k] || policy.Blocks[Aspect{k.Dimension, "all"}] {
				d.Reason = "blocked"
				break
			}
		}
		if d.Reason == "blocked" || !c.valid(now) {
			continue
		}
		d.Base = c.base()
		d.Eligible = true
		d.Protected = c.protected()
		d.Reason = "quality passed"
		if d.Protected {
			d.Reason = "protected"
			d.Score = d.Base
			continue
		}
		rule, lock := instructions(policy.Rules, c.Source, c.TopicTags, now)
		d.Score = d.Base + rule
		if lock {
			d.Reason = "locked"
			continue
		}
		for _, g := range policy.Goals {
			if g.matches(c, now) {
				d.Goal = true
				d.Score += .1
				d.Reason = "active goal"
				break
			}
		}
		sum := 0.
		for _, k := range keys {
			if _, used := d.Factors[k]; used {
				continue
			}
			if f, ok := profile[k]; ok && f.State != "dormant" {
				sum += math.Tanh(f.Score)
				d.Factors[k] = f
			}
		}
		if len(d.Factors) > 0 {
			d.Score += .15 * sum / float64(len(d.Factors))
		}
	}
	return out
}
