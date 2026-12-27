package engine

import (
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
)

// Only sessions pinned before Current was retired may finish with this policy.
func (e *Engine) legacySessionPolicy() recommendation.Policy {
	if e.policy != nil {
		return e.policy
	}
	return recommendation.Current{}
}

// Keep canonical evidence and admission limits out of the policy's reach.
// The run context authorizes local selection. A capture grant or AI deadline
// governs external work only, so a completed prefix can still be published.
func assessBatch(ctx context.Context, policy assessmentPolicy, batch recommendation.Batch) ([]domain.ScoredAssessment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	snapshot := batch
	snapshot.Profile.Weights = maps.Clone(batch.Profile.Weights)
	snapshot.Options.ExcludedEvidence = maps.Clone(batch.Options.ExcludedEvidence)
	snapshot.Options.ProtectedEvidence = maps.Clone(batch.Options.ProtectedEvidence)
	snapshot.Candidates = slices.Clone(batch.Candidates)
	byKey := make(map[string]domain.CandidateAssessment, len(batch.Candidates))
	for i, c := range batch.Candidates {
		if _, exists := byKey[c.EvidenceKey]; exists || c.EvidenceKey == "" {
			return nil, errors.New("invalid batch identity")
		}
		byKey[c.EvidenceKey] = c
		snapshot.Candidates[i].TopicTags = slices.Clone(c.TopicTags)
		snapshot.Candidates[i].TopicFacets = slices.Clone(c.TopicFacets)
	}
	proposals := policy.AssessBatch(snapshot)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(proposals) != len(byKey) {
		return nil, errors.New("expected one decision per candidate")
	}
	scored := make([]domain.ScoredAssessment, 0, len(proposals))
	remaining := batch.Options.Limit
	for _, p := range proposals {
		c, ok := byKey[p.EvidenceKey]
		if !ok {
			return nil, errors.New("unknown or duplicate recommendation identity")
		}
		delete(byKey, p.EvidenceKey)
		if p.Decision.Selected {
			if remaining <= 0 || batch.Options.ExcludedEvidence[p.EvidenceKey] {
				return nil, errors.New("recommendation outside admission limits")
			}
			remaining--
		}
		scored = append(scored, domain.ScoredAssessment{
			Assessment: c, BaseScore: p.BaseScore, PreferenceScore: p.PreferenceScore,
			FinalScore: p.FinalScore, Selected: p.Decision.Selected, Decision: &p.Decision,
		})
	}
	return scored, nil
}
