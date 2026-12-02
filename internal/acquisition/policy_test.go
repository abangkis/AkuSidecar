package acquisition

import (
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestFirstRoundUsesMergedContinuationAndOriginalFrontier(t *testing.T) {
	first := domain.Observation{
		Source:    domain.SourceX,
		Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{PlatformID: "first"}}}},
		Coverage: map[string]any{
			"performedScrolls": 1, "scrollStopReason": "budget_exhausted",
			"captureQuality": map[string]any{"verdict": "complete"},
			"frontier":       map[string]any{"hasMoreCandidateSignal": true, "newCandidateCount": 1, "anchorKeys": []string{"first"}},
		},
	}
	merged := domain.Observation{Source: domain.SourceX}
	if got := DecideFirstRound(domain.SourceX, first, merged); got.Action != Finish || got.Continuation != nil {
		t.Fatalf("missing merged continuation: %+v", got)
	}
	merged.Snapshots = []domain.Snapshot{{ScrollY: 75, Blocks: []domain.Block{{PlatformID: "merged"}}}}
	got := DecideFirstRound(domain.SourceX, first, merged)
	anchors, _ := got.Continuation["anchorKeys"].([]string)
	if got.Action != RequestFollowUp || len(anchors) != 1 || anchors[0] != "merged" || got.Continuation["startScrollY"] != 75 {
		t.Fatalf("follow-up with merged checkpoint: %+v", got)
	}
	delete(first.Coverage, "captureQuality")
	if got := DecideFirstRound(domain.SourceX, first, merged); got.Action != ConsultModel || got.Continuation == nil {
		t.Fatalf("ambiguous original frontier: %+v", got)
	}
}
