package engine

import (
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

// Exercise the two selectors independently, without installing a comparison
// worker or observing the reader's live selections.
func TestPersonalValueUrgencyAndMaterialChange(t *testing.T) {
	b := recommendation.Batch{
		Candidates: []domain.CandidateAssessment{
			{EvidenceKey: "urgent", Urgency: .95, EvidenceStrength: .5},
			{EvidenceKey: "change", EvidenceStrength: .35},
		},
		Options: selection.Options{Limit: 2, Mode: "guarded_live", ProtectedEvidence: map[string]bool{"change": true}},
	}
	for _, p := range []assessmentPolicy{repeatedPolicy{}, personalValuePolicy{source: domain.SourceX, at: time.Now()}} {
		scores, err := assessBatch(t.Context(), p, b)
		if err != nil || len(scores) != 2 {
			t.Fatal(err)
		}
		for _, v := range scores {
			if !v.Selected || v.Decision.Reason != domain.SelectionProtected {
				t.Fatal("lost protected evidence", v.Assessment.EvidenceKey)
			}
		}
	}
}
