package engine

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/abangkis/AkuSidecar/internal/acquisition"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/reasoning"
)

func hasAdapterDelivery(run domain.Run, observations []domain.Observation) bool {
	return domain.SupportsAdapterDelivery(run.Source) &&
		len(observations) > 0 && observations[0].Coverage["adapterFrame"] != nil
}

// A queued follow-up postpones selection. Initial evaluation may overlap it.
func (e *Engine) executeAcquisitionPlanning(ctx context.Context, runID string, run domain.Run, observations []domain.Observation, merged domain.Observation, settings domain.Settings, allowPlanning bool, promoted map[string]string, continuity map[string]domain.ContentContinuityDecision) (bool, error) {
	session, err := e.store.GetSession(ctx, run.SessionID)
	if err != nil {
		return false, err
	}
	target, err := domain.SessionCaptureTarget(session)
	if err != nil {
		return false, err
	}
	if target != nil {
		return false, nil
	}
	dailyRoundOne, err := e.store.IsDailySourceCapture(ctx, runID)
	if err != nil {
		return false, err
	}
	if !allowPlanning || dailyRoundOne {
		return false, nil
	}
	if hasAdapterDelivery(run, observations) {
		version, _ := session.Coverage["recommendationVersion"].(string)
		if run.Source != domain.SourceX || session.Delivery != domain.UpdateDeliveryPrepared || !domain.ModernRecommendation(version) {
			promoted = nil
			continuity = nil
		}
		return e.continueDelivery(ctx, run, observations, merged, settings, promoted, continuity)
	}
	if len(observations) == 1 && e.config.Capture.LegacyFollowUpAllowed() {
		decision := acquisition.DecideFirstRound(run.Source, observations[0], merged)
		operational.Report(e.logger, "acquisition", "first_round", string(decision.Action), operational.Fields{
			"run": operational.OpaqueID(runID), "source": run.Source, "mode": decision.Mode, "has_continuation": decision.Continuation != nil,
		})
		switch decision.Action {
		case acquisition.Finish:
			receipt := map[string]any{
				"mode":                  decision.Mode,
				"decision":              string(decision.Action),
				"reason":                decision.Reason,
				"followUpQueued":        false,
				"followUpNewCandidates": 0,
			}
			merged.Coverage["acquisitionPlanning"] = receipt
			if err := e.store.SetRunCoverageField(ctx, runID, "acquisitionPlanning", receipt); err != nil {
				return false, fmt.Errorf("save local acquisition planning receipt: %w", err)
			}
		case acquisition.RequestFollowUp:
			payload, payloadErr := e.ownedCapturePayload(run, run.SessionID, settings, 2, decision.Continuation, decision.Reason)
			if payloadErr != nil {
				return false, payloadErr
			}
			receipt := map[string]any{"mode": decision.Mode, "decision": string(decision.Action), "reason": decision.Reason, "followUpNewCandidates": 0}
			return e.queuePlannedFollowUp(ctx, session, run, merged, settings, payload, receipt)
		case acquisition.ConsultModel:
			if err := e.store.SetRunPipelineStage(ctx, runID, "acquisition_planning"); err != nil {
				return false, err
			}
			aiCtx, cancel := e.batchAIContext(ctx, session)
			defer cancel()
			if cause := context.Cause(aiCtx); cause != nil {
				return false, cause
			}
			plan, telemetry, planErr := e.planWithProfile(aiCtx, run, merged, nil, settings.ReasoningAcquisitionProfile)
			expired := context.Cause(aiCtx) == errBatchAITime
			_ = e.store.SaveTelemetry(context.Background(), telemetry)
			if expired && !reasoning.IsUsageLimitError(planErr) {
				return false, errBatchAITime
			}
			e.startPlanningShadow(ctx, run, merged, telemetry.Provider, plan, planErr)
			var failureCode string
			if planErr != nil {
				failure, typed := reasoning.ProviderFailureFrom(planErr)
				if ctx.Err() != nil || errors.Is(planErr, context.Canceled) || errors.Is(planErr, context.DeadlineExceeded) || !typed {
					return false, planErr
				}
				var reason string
				switch {
				case failure.Code == "incomplete_response" && failure.Category == "response_missing":
					reason = "The optional acquisition planner returned an incomplete response; evaluate the accepted capture without an extra acquisition round."
				case failure.ProviderStatus == http.StatusServiceUnavailable:
					reason = "The optional acquisition planner received HTTP 503; evaluate the accepted capture without an extra acquisition round."
				default:
					return false, planErr
				}
				failureCode = failure.Code
				plan = reasoning.AcquisitionPlan{Decision: "finish", Reason: reason}
			}
			receipt := map[string]any{
				"mode":                  decision.Mode,
				"decision":              plan.Decision,
				"reason":                plan.Reason,
				"followUpQueued":        false,
				"followUpNewCandidates": 0,
			}
			if planErr != nil {
				receipt["mode"] = "fallback"
				receipt["plannerStatus"] = "failed"
				receipt["failureCode"] = failureCode
				receipt["fallbackPolicy"] = "evaluate_captured_skip_follow_up"
			}
			if plan.Decision == "request_follow_up" {
				payload, payloadErr := e.ownedCapturePayload(run, run.SessionID, settings, 2, decision.Continuation, plan.Reason)
				if payloadErr != nil {
					return false, payloadErr
				}
				return e.queuePlannedFollowUp(ctx, session, run, merged, settings, payload, receipt)
			}
			merged.Coverage["acquisitionPlanning"] = receipt
			if err := e.store.SetRunCoverageField(ctx, runID, "acquisitionPlanning", receipt); err != nil {
				return false, fmt.Errorf("save model acquisition planning receipt: %w", err)
			}
		}
	}
	return false, nil
}
