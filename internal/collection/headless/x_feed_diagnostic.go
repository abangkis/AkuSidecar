package headless

import (
	"encoding/json"

	"github.com/abangkis/AkuSidecar/internal/collection/workerprotocol"
)

type xFeedEvidence struct {
	DocumentReady        *bool `json:"documentReady"`
	Loading              *bool `json:"loading"`
	StructuralCandidates *int  `json:"structuralCandidates"`
	Rejected             *int  `json:"rejected"`
	ExplicitEmpty        bool  `json:"explicitEmpty"`
}

// xFeedResult projects only bounded facts from a zero-result X Home capture.
func xFeedResult(e *workerprotocol.CaptureError) map[string]any {
	if e.Code != "empty_unverified" || len(e.XFeedEvidence) == 0 {
		return nil
	}
	result := map[string]any{"outcome": "unverified"}
	var evidence xFeedEvidence
	if json.Unmarshal(e.XFeedEvidence, &evidence) != nil {
		return result
	}
	if evidence.DocumentReady != nil {
		result["documentReady"] = *evidence.DocumentReady
	}
	if evidence.Loading != nil {
		result["loading"] = *evidence.Loading
	}
	structural, rejected := evidence.StructuralCandidates, evidence.Rejected
	structuralKnown := structural != nil && *structural >= 0 && *structural <= 1_000_000
	rejectedKnown := rejected != nil && *rejected >= 0 && *rejected <= 1_000_000
	if structuralKnown {
		result["structuralCandidates"] = *structural
	}
	if rejectedKnown {
		result["rejected"] = *rejected
	}
	if evidence.DocumentReady == nil {
		return result
	}
	switch {
	case !*evidence.DocumentReady || evidence.Loading != nil && *evidence.Loading:
		result["outcome"] = "document_not_ready"
	case structuralKnown && rejectedKnown && *rejected > 0 && *rejected <= *structural:
		result["outcome"] = "candidates_rejected"
	case structuralKnown && rejectedKnown && *structural == 0 && *rejected == 0 &&
		evidence.Loading != nil && !*evidence.Loading && evidence.ExplicitEmpty:
		result["outcome"] = "verified_empty"
		result["explicitEmpty"] = true
	}
	return result
}
