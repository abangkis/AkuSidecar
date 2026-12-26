package personalvalue

import (
	"math"
	"slices"
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// These directed links are hypotheses for local comparison only. Match whole
// normalized tags. Do not learn new links from candidate co-occurrence.
var topicNeighbors = map[string][]string{
	"startup funding":    {"pre-seed funding", "seed funding", "angel investing", "startup financing"},
	"angel investing":    {"angel funding", "angel investment", "angel investors"},
	"ai coding agents":   {"coding agents", "agentic coding"},
	"speech recognition": {"automatic speech recognition", "asr benchmark"},
	"ml infrastructure":  {"model serving", "inference infrastructure"},
}

type TopicLink struct {
	From, To string
	Source   domain.Source
	Gain     float64
}

type TopicComparison struct {
	Exact, Extended Page
	Links           map[string]TopicLink
}

// CompareTopics makes a second, hypothetical ranking from the same decisions.
// No additional adjustment reaches Compose, the cold shadow or the Timeline.
func (p Policy) CompareTopics(pool []Candidate, limit int, at time.Time) TopicComparison {
	exact := p.Evaluate(pool, at)
	extended := slices.Clone(exact)
	links := map[string]TopicLink{}
	events := p.Profile.effective(p.Access, at)
	direct := directJudgments(events)
	for i, c := range pool {
		d := &extended[i]
		if !d.Eligible || d.Protected || d.Reason == "locked" || len(d.Factors) > 0 ||
			direct[Aspect{"item:" + c.EvidenceKey, c.Source}].ID != "" {
			continue
		}
		if link := p.neighbor(c, events, at); link.Gain > 0 {
			d.Score += link.Gain
			links[d.Item] = link
		}
	}
	return TopicComparison{
		Exact:    compose(pool, exact, nil, nil, limit, limit),
		Extended: compose(pool, extended, nil, nil, limit, limit),
		Links:    links,
	}
}

// Never stack credits. Each proposal must be attributable to one authorized,
// explicit topic choice on the candidate's own platform.
func (p Policy) neighbor(c Candidate, events []Event, at time.Time) TopicLink {
	rules := p.Rules.ForRanking(c.Source, at)
	tags := make(map[string]bool, len(c.TopicTags))
	for _, tag := range c.TopicTags {
		key := domain.TopicKey(tag)
		if _, explicit := rules[key]; explicit {
			return TopicLink{}
		}
		tags[key] = true
	}
	var best TopicLink
	for _, e := range events {
		if e.Kind != "feedback" || e.Source != c.Source || (e.Value != "valuable" && e.Value != "discovery") {
			continue
		}
		dim, from, ok := strings.Cut(aspectOf(e).Dimension, ":")
		if !ok || (dim != "utility" && dim != "discovery") || tags[from] {
			continue
		}
		weight := e.decayed(at)
		if weight < dormantThreshold {
			continue
		}
		if _, explicit := rules[from]; explicit {
			continue
		}
		for _, to := range topicNeighbors[from] {
			if !tags[to] || !p.linkAllowed(e, c, from, to, at) {
				continue
			}
			gain := maxLearnedAdjustment * .5 * math.Tanh(weight)
			if gain > best.Gain || gain == best.Gain && (from < best.From || from == best.From && to < best.To) {
				best = TopicLink{From: from, To: to, Source: c.Source, Gain: gain}
			}
		}
	}
	return best
}

func (p Policy) linkAllowed(e Event, c Candidate, from, to string, at time.Time) bool {
	// A link cannot route around a pause, correction or exclusion at either end.
	for _, topic := range []string{from, to} {
		for _, prefix := range []string{"interest:", "utility:", "discovery:"} {
			check := e
			check.Item = c.EvidenceKey
			check.Dimension = prefix + topic
			if p.Blocks[Aspect{check.Dimension, c.Source}] || p.Blocks[Aspect{check.Dimension, "all"}] || !p.Profile.visible(check, at) {
				return false
			}
		}
	}
	return true
}
