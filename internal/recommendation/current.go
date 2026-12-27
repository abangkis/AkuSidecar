// Package recommendation contains policy decisions only. The host owns
// capture, inference, permissions, persistence and delivery.
package recommendation

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

// Policy operates on a single source before session composition.
type Policy interface {
	BuildProfile([]preference.Signal) preference.Profile
	AssessBatch(Batch) []Proposal
}

type Batch struct {
	Candidates []domain.CandidateAssessment
	Profile    preference.Profile
	Options    selection.Options
}

// Proposal cannot supply replacement evidence, content or execution commands.
type Proposal struct {
	EvidenceKey                            string
	BaseScore, PreferenceScore, FinalScore float64
	Decision                               domain.SelectionDecision
}

// Deprecated: only for pre-retirement sessions and offline reference comparisons.
type Current struct{}

func (Current) BuildProfile(signals []preference.Signal) preference.Profile {
	return preference.Fit(signals)
}

func (Current) AssessBatch(batch Batch) []Proposal {
	scored := selection.SelectWithOptions(batch.Candidates, batch.Profile, batch.Options)
	return Proposals(scored)
}

// Proposals strips the candidate content from a selector result.
func Proposals(scored []domain.ScoredAssessment) []Proposal {
	proposals := make([]Proposal, len(scored))
	for i, s := range scored {
		proposals[i] = Proposal{EvidenceKey: s.Assessment.EvidenceKey, BaseScore: s.BaseScore,
			PreferenceScore: s.PreferenceScore, FinalScore: s.FinalScore, Decision: *s.Decision}
	}
	return proposals
}
