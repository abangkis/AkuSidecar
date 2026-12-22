// Package experimental implements New for replay, comparison and owner-selected batches.
// It has no storage, service or capture dependencies.
package experimental

import (
	"strings"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

const Version = "new-sparse-v1"
const RepeatedVersion = "new-repeated-v1"
const Schema = "new-support-v1"

type Model struct {
	version string
	profile preference.Profile
	// Each position identifies one distinct, effective feedback item.
	negative map[string][]int
}

func tags(values []string) map[string]bool {
	out := make(map[string]bool)
	for _, v := range values {
		k := strings.ToLower(strings.Join(strings.Fields(v), " "))
		if k != "" {
			out["tag:"+k] = true
		}
	}
	return out
}

// Fit rebuilds strength from canonical signals. Never import Current's cache.
func Fit(signals []preference.Signal) Model {
	m := Model{version: Version, profile: preference.Fit(signals), negative: make(map[string][]int)}
	for i, s := range signals {
		if s.Direction != "less" || (s.Reason != nil && *s.Reason != "not_interested") {
			continue
		}
		for tag := range tags(s.Tags) {
			m.negative[tag] = append(m.negative[tag], i)
		}
	}
	return m
}

type Confidence struct {
	KnownTags, NegativeTags, NegativeItems int
}

func (m Model) Confidence(a domain.CandidateAssessment) Confidence {
	var c Confidence
	seen := map[int]bool{}
	for tag := range tags(a.TopicTags) {
		strength, ok := m.profile.Weights[tag]
		if !ok {
			continue
		}
		c.KnownTags++
		if strength >= 0 {
			continue
		}
		c.NegativeTags++
		for _, id := range m.negative[tag] {
			seen[id] = true
		}
	}
	c.NegativeItems = len(seen)
	return c
}

// This is a hypothesis for replay, not a calibrated probability.
// One matching tag or one multi-tag click may affect rank, never veto alone.
func (c Confidence) AllowsVeto() bool { return c.NegativeTags >= 2 && c.NegativeItems >= 2 }

// WithRepeatedVeto keeps the original alignment threshold and permits one
// negative tag to veto only after at least three distinct negative items.
func (m Model) WithRepeatedVeto() Model {
	m.version = RepeatedVersion
	return m
}

func (m Model) Assess(candidates []domain.CandidateAssessment, options selection.Options) []recommendation.Proposal {
	return m.AssessLocal(candidates, options, nil)
}

func (m Model) AssessLocal(candidates []domain.CandidateAssessment, options selection.Options, rules map[string]domain.ReaderRule) []recommendation.Proposal {
	scored := selection.SelectWithLocalRanks(candidates, m.profile, options, func(a domain.CandidateAssessment) bool {
		c := m.Confidence(a)
		return c.AllowsVeto() || (m.version == RepeatedVersion && c.NegativeItems >= 3)
	}, localRanks(candidates, rules, options))
	out := recommendation.Proposals(scored)
	for i := range out {
		out[i].Decision.PolicyVersion = m.version
	}
	return out
}
