package experimental

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

// Average matching tags so repetition cannot amplify an instruction.
// A lock takes precedence over unlocked hints and learned preferences.
func localRanks(candidates []domain.CandidateAssessment, rules map[string]domain.ReaderRule, opts selection.Options) map[string]selection.LocalRank {
	if len(rules) == 0 {
		return nil
	}
	ranks := map[string]selection.LocalRank{}
	for _, a := range candidates {
		if opts.ExcludedEvidence[a.EvidenceKey] {
			continue
		}
		rank := selection.LocalRank{}
		n := 0
		seen := map[string]bool{}
		for _, tag := range a.TopicTags {
			key := domain.TopicKey(tag)
			r, ok := rules[key]
			if !ok || seen[key] || rank.Locked && !r.Locked {
				continue
			}
			seen[key] = true
			if r.Locked && !rank.Locked {
				rank = selection.LocalRank{Locked: true, Neutral: true}
				n = 0
			}
			n++
			switch r.Direction {
			case "more":
				rank.Neutral = false
				rank.Adjustment += 0.12
			case "less":
				rank.Neutral = false
				rank.Adjustment -= 0.12
			}
			if r.Familiar && a.Novelty < 0.5 {
				rank.Adjustment -= 0.08
			}
		}
		if n == 0 {
			continue
		}
		rank.Adjustment /= float64(n)
		if rank.Locked || rank.Adjustment != 0 {
			ranks[a.EvidenceKey] = rank
		}
	}
	return ranks
}
