package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"math"
	"slices"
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
	Base, Score       float64
	Eligible, Goal    bool
	Protected         bool
	NoveltyOverridden bool
}

const maxLearnedAdjustment = .15

// Only a current, explicit judgment on this exact source and item can
// waive priority. Learned topic scores cannot stand in for that judgment.
func directJudgments(events []Event) map[Aspect]Event {
	var out map[Aspect]Event
	for _, e := range events {
		if e.Kind != "feedback" {
			continue
		}
		k := Aspect{"item:" + e.Item, e.Source}
		if prev, ok := out[k]; ok && prev.At.After(e.At) {
			continue
		}
		if out == nil {
			out = make(map[Aspect]Event)
		}
		out[k] = e
	}
	return out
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
	events := policy.Profile.effective(policy.Access, now)
	profile := policy.Profile.learn(events, now)
	direct := directJudgments(events)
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
		rule, lock := instructions(policy.Rules, c.Source, c.TopicTags, now)
		judgment := direct[Aspect{"item:" + c.EvidenceKey, c.Source}]
		if d.Protected && !lock && judgment.Value == "not-useful" && judgment.decayed(now) <= -dormantThreshold && c.noveltyOnly() &&
			!slices.ContainsFunc(keys, func(k Aspect) bool { return profile[k].State == "lock" }) {
			d.NoveltyOverridden = true
			d.Protected = false
		}
		if d.Protected {
			d.Reason = "protected"
			d.Score = d.Base
			continue
		}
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
		// A reason refines one judgment. If the assessment lacks its facet,
		// apply only this item's event, never the aggregate from other posts.
		// With a matching facet the ordinary factor already includes it.
		if judgment.Dimension == promotionalDimension && judgment.Value == "not-useful" {
			k := aspectOf(judgment)
			if !slices.Contains(keys, k) {
				f := policy.Profile.learn([]Event{judgment}, now)[k]
				if f.State != "dormant" {
					d.Factors[k] = f
					sum += math.Tanh(f.Score)
				}
			}
		}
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
			d.Score += maxLearnedAdjustment * sum / float64(len(d.Factors))
		}
	}
	return out
}
