package acquisition

import (
	"strings"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

type Decision struct {
	Action       Action
	Mode         string
	Reason       string
	Continuation map[string]any
}

type Action string

const (
	Finish          Action = "finish"
	RequestFollowUp Action = "request_follow_up"
	ConsultModel    Action = "model"
)

// DecideFirstRound uses the original frontier for source policy and the merged
// observation for eligible candidates and the payload of a potential follow-up.
func DecideFirstRound(source domain.Source, first, merged domain.Observation) Decision {
	if reason, ok := StructuredFallbackReason(source, first); ok {
		return Decision{Action: Finish, Mode: "structured_fallback", Reason: reason}
	}
	if reason, ok := CompletionReason(source, first, CandidateCount(merged)); ok {
		return Decision{Action: Finish, Mode: "local_frontier", Reason: reason}
	}
	continuation := ContinuationFrom(merged)
	if continuation == nil {
		return Decision{Action: Finish, Mode: "local_frontier", Reason: "No navigable continuation is available; evaluate the accepted capture without an extra acquisition round."}
	}
	if reason, ok := XFollowUpReason(source, first); ok {
		return Decision{Action: RequestFollowUp, Mode: "local_frontier", Reason: reason, Continuation: continuation}
	}
	return Decision{Action: ConsultModel, Mode: "model", Continuation: continuation}
}

func StructuredFallbackReason(source domain.Source, observation domain.Observation) (string, bool) {
	if source != domain.SourceInstagram || CandidateCount(observation) == 0 {
		return "", false
	}
	if strings.TrimSpace(stringCoverageValue(observation.Coverage["captureMethod"])) != "instagram_structured_feed_json" ||
		strings.TrimSpace(stringCoverageValue(observation.Coverage["scrollStopReason"])) != "structured_fallback" ||
		integerCoverageValue(observation.Coverage["performedScrolls"]) != 0 {
		return "", false
	}
	frontier, ok := observation.Coverage["frontier"].(map[string]any)
	if !ok || booleanCoverageValue(frontier["hasMoreCandidateSignal"]) || len(ContinuationAnchors(observation.Coverage)) > 0 {
		return "", false
	}
	return "The structured Instagram fallback produced bounded candidates but no navigable continuation frontier; repeating the same fallback would not extend coverage.", true
}

func CompletionReason(source domain.Source, observation domain.Observation, eligibleCandidateCount int) (string, bool) {
	descriptor, ok := domain.SourceByID(source)
	if !ok || descriptor.FollowUpPlanningPolicy != "local_frontier" {
		return "", false
	}
	if integerCoverageValue(observation.Coverage["performedScrolls"]) < 1 {
		return "", false
	}
	if descriptor.FrontierRequiresComplete {
		captureQuality, ok := observation.Coverage["captureQuality"].(map[string]any)
		if !ok || strings.TrimSpace(stringCoverageValue(captureQuality["verdict"])) != "complete" {
			return "", false
		}
		if strings.TrimSpace(stringCoverageValue(observation.Coverage["scrollStopReason"])) == "deadline" {
			return "", false
		}
	}
	frontier, ok := observation.Coverage["frontier"].(map[string]any)
	if !ok {
		return "", false
	}
	if descriptor.InitialRoundCandidateTarget > 0 &&
		eligibleCandidateCount >= descriptor.InitialRoundCandidateTarget &&
		integerCoverageValue(frontier["newCandidateCount"]) >= descriptor.InitialRoundCandidateTarget {
		return "The complete first capture round already produced the configured bounded candidate target; older-feed coverage is deferred to the next finite check.", true
	}
	if booleanCoverageValue(frontier["hasMoreCandidateSignal"]) {
		return "", false
	}
	if integerCoverageValue(frontier["newCandidateCount"]) == 0 {
		return "The complete bounded source frontier produced no new candidate after scrolling.", true
	}
	return "", false
}

// XFollowUpReason handles only the complete, budget-exhausted X frontier
// shape whose outcome is mechanically encoded by Bridge telemetry. Any missing,
// degraded, contradictory, or otherwise ambiguous signal remains model-planned.
func XFollowUpReason(source domain.Source, observation domain.Observation) (string, bool) {
	descriptor, ok := domain.SourceByID(source)
	if !ok || descriptor.FollowUpPlanningPolicy != "guarded_request_frontier" || integerCoverageValue(observation.Coverage["performedScrolls"]) < 1 ||
		strings.TrimSpace(stringCoverageValue(observation.Coverage["scrollStopReason"])) != "budget_exhausted" {
		return "", false
	}
	quality, ok := observation.Coverage["captureQuality"].(map[string]any)
	if !ok || strings.TrimSpace(stringCoverageValue(quality["verdict"])) != "complete" {
		return "", false
	}
	frontier, ok := observation.Coverage["frontier"].(map[string]any)
	if !ok || !booleanCoverageValue(frontier["hasMoreCandidateSignal"]) || integerCoverageValue(frontier["newCandidateCount"]) < 1 ||
		len(ContinuationAnchors(observation.Coverage)) == 0 || ContinuationFrom(observation) == nil {
		return "", false
	}
	return "The complete X capture exhausted its bounded scroll budget while reporting a navigable older-feed frontier; queue one adjacent follow-up round.", true
}

func CandidateCount(observation domain.Observation) int {
	seen := map[string]bool{}
	for _, snapshot := range observation.Snapshots {
		for _, block := range snapshot.Blocks {
			if key := strings.TrimSpace(block.EvidenceKey); key != "" {
				seen[key] = true
			}
		}
	}
	return len(seen)
}

func integerCoverageValue(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	default:
		return 0
	}
}

func booleanCoverageValue(value any) bool {
	typed, _ := value.(bool)
	return typed
}

func stringCoverageValue(value any) string {
	typed, _ := value.(string)
	return typed
}
