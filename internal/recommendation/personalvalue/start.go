package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/selection"
	"slices"
	"time"
)

// Candidate wraps a pre-preference assessment, never baseline decisions.
type Candidate struct {
	domain.CandidateAssessment
	Source          domain.Source
	Ad, Unavailable bool
	MaterialChange  bool
	Expires         time.Time
}

func (c Candidate) base() float64 {
	return .4*c.Materiality + .2*c.Novelty + .15*c.Actionability + .1*c.Urgency + .15*c.EvidenceStrength
}
func (c Candidate) protected() bool {
	return selection.IsProtected(c.CandidateAssessment, c.MaterialChange)
}

// Keep the admission exception even when a reader has declined this post.
// Only the ranking advantage attributable solely to novelty can be waived.
func (c Candidate) noveltyOnly() bool {
	without := c.CandidateAssessment
	without.Novelty = 0
	return c.protected() && !selection.IsProtected(without, c.MaterialChange)
}

func (c Candidate) valid(at time.Time) bool {
	return c.EvidenceKey != "" && !c.Ad && !c.Unavailable && (c.Expires.IsZero() || at.Before(c.Expires)) && c.EvidenceStrength >= .35 && (c.base() >= .4 || c.protected())
}

type Goal struct {
	Text, Topic string
	Until       time.Time
}

func (g Goal) matches(c Candidate, now time.Time) bool {
	return g.Topic != "" && now.Before(g.Until) && slices.ContainsFunc(c.TopicTags, func(s string) bool { return domain.TopicKey(s) == domain.TopicKey(g.Topic) })
}

// Initial offers a first page without behavioral input. The host supplies
// only approved goals and a pool filtered for explicit exclusions.
func Initial(pool []Candidate, limit int, goal Goal, rules domain.ReaderRules, at time.Time) []Candidate {
	var out []Candidate
	counts := map[domain.Source]int{}
	seen := map[string]bool{}
	for len(out) < limit {
		best, score := -1, -1e9
		for i, c := range pool {
			if seen[c.EvidenceKey] || !c.valid(at) {
				continue
			}
			d, lock := instructions(rules, c.Source, c.TopicTags, at)
			v := c.base() + d - .25*float64(counts[c.Source])
			if !lock && goal.matches(c, at) {
				v += .1
			}
			if prefer(best < 0, c.protected(), best >= 0 && pool[best].protected(), v, score) {
				best, score = i, v
			}
		}
		if best < 0 {
			break
		}
		c := pool[best]
		out = append(out, c)
		counts[c.Source]++
		seen[c.EvidenceKey] = true
	}
	return out
}
