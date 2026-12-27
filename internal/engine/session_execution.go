package engine

import (
	"context"
	"errors"
	"fmt"

	"github.com/abangkis/AkuSidecar/internal/acquisition"
	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Never substitute an ordinary collector if Daily was disabled after enqueue.
func (e *Engine) dailyRouteUnavailable(session domain.Session, source domain.Source) bool {
	driver, _ := hybridDriverForRun(session, source)
	return e.xDailyUnavailable(source) || (driver == domain.CaptureDriverNativePilot && !e.dailySourceReady(source))
}

func (e *Engine) startNext(ctx context.Context, sessionID string) (*domain.Run, error) {
	if !e.fixtureAdmissionAllowed() {
		return nil, nil
	}
	e.schedule.Lock()
	defer e.schedule.Unlock()
	return e.startNextLocked(ctx, sessionID)
}

func (e *Engine) startNextLocked(ctx context.Context, sessionID string) (*domain.Run, error) {
	if !e.fixtureAdmissionAllowed() {
		return nil, nil
	}
	defer e.releaseTerminalCaptureSessions(context.Background())
	session, err := e.store.GetSessionSummary(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session.Status != "queued" && session.Status != "running" {
		return nil, nil
	}
	run, err := e.store.AdvanceSession(ctx, sessionID)
	if err != nil {
		return run, err
	}
	// Manual entry starts its own run. Normal finalization still runs after it ends.
	if run != nil && session.Coverage["collectionPolicy"] == domain.SessionCollectionPolicyNativePilotV1 {
		return nil, nil
	}
	// A durable pre-restart Daily run must not strand other sources or fall
	// through to the ordinary collector while the daily adapter is unavailable.
	skippedDaily := false
	for run != nil && e.dailyRouteUnavailable(session, run.Source) {
		skippedDaily = true
		failure := domain.Failure{Code: "x_concurrent_not_ready", Stage: "capture", Message: "X concurrent capture is not ready: batch-adapter-required", Retryable: true}
		if run.Source == domain.SourceInstagram {
			failure.Code = "instagram_concurrent_not_ready"
			failure.Message = "Instagram concurrent capture is not ready: native-adapter-unqualified"
		}
		if err := e.store.FailRun(ctx, run.ID, failure); err != nil {
			return nil, err
		}
		run, err = e.store.AdvanceSession(ctx, sessionID)
		if err != nil {
			return nil, err
		}
	}
	if skippedDaily {
		session, err = e.store.GetSessionSummary(ctx, sessionID)
		if err != nil {
			return nil, err
		}
	}
	if run == nil {
		for _, candidate := range session.Runs {
			switch candidate.Status {
			case "completed", "failed", "cancelled":
			default:
				return nil, nil
			}
		}
		return nil, e.finalizeSessionLocked(ctx, session)
	}
	if e.dailySourceReady(run.Source) {
		driver, ok := hybridDriverForRun(session, run.Source)
		if !ok || (driver != domain.CaptureDriverNativePilot && driver != "headless") {
			return nil, errors.New("Daily capture conflicts with the frozen source plan")
		}
		target, targetErr := domain.SessionCaptureTarget(session)
		if targetErr != nil {
			return nil, targetErr
		}
		if target != nil {
			return nil, errors.New("targeted capture requires the ordinary collection route")
		}
		// The daily collector owns a separate browser, but Store still serializes
		// this session's capture commands. Drain predecessors before registering
		// a worker or starting native derivation; do not borrow the ordinary owner.
		// This conservative MVP boundary also waits for predecessor reasoning.
		drained, err := e.hybridPredecessorsDrained(ctx, session, *run)
		if err != nil {
			return nil, err
		}
		if !drained {
			return nil, nil
		}
		settings, err := e.store.GetSettings(ctx)
		if err != nil {
			return nil, err
		}
		payload := capturePayload(*run, session.ID, settings, 1, nil, "")
		payload["captureRuntime"] = map[string]any{"driver": driver}
		payload["captureCollector"] = collectorStamp(driver)
		if behavior := e.config.Capture.Behavior.Effective(); behavior.Enabled {
			payload["scrollFraction"] = behavior.ScrollFraction
			payload["scrollSettleMs"] = behavior.ScrollSettleMS
		}
		if err = e.dailyController(run.Source).queue(*run, payload); err != nil {
			if failErr := e.store.RejectUnavailableSourceCapture(ctx, run.Source, run.ID); failErr != nil {
				return nil, failErr
			}
			return e.startNextLocked(ctx, sessionID)
		}
		started, err := e.store.GetRun(ctx, run.ID)
		return &started, err
	}
	if hybridCollectionSession(session) {
		admitted, admissionErr := e.admitHybridRun(ctx, session, *run)
		if admissionErr != nil {
			return nil, admissionErr
		}
		if !admitted {
			return nil, nil
		}
	}
	settings, err := e.store.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	payload, err := e.ownedCapturePayload(*run, sessionID, settings, 1, nil, "")
	if err != nil {
		return nil, err
	}
	command, err := e.store.StartRun(ctx, run.ID, payload)
	if err != nil {
		return nil, err
	}
	if command.Status == "failed" {
		// An expired initial offer was retired atomically without entering
		// the browser queue. Advance or finalize while still serialized.
		return e.startNextLocked(ctx, sessionID)
	}
	e.notifyPreparedBridge(session, *run, payload)
	started, err := e.store.GetRun(ctx, run.ID)
	return &started, err
}

// BridgeWake only hints that a pending check may be useful. No command or
// authority is transferred. The normal poll still handles missed hints.
func (e *Engine) BridgeWake() <-chan struct{} { return e.bridgeWake }

func (e *Engine) notifyPreparedBridge(session domain.Session, run domain.Run, payload map[string]any) {
	stamp, _ := payload["captureCollector"].(map[string]any)
	if session.Delivery != domain.UpdateDeliveryPrepared || len(session.Runs) == 0 ||
		session.Runs[0].ID != run.ID || stamp["backend"] != collection.BackendBridge {
		return
	}
	select {
	case e.bridgeWake <- struct{}{}:
	default:
	}
}

// afterAcceptedObservation schedules work after persistence has been confirmed.
func (e *Engine) afterAcceptedObservation(ctx context.Context, run domain.Run) (domain.Run, error) {
	runID := run.ID
	session, err := e.store.GetSessionSummary(ctx, run.SessionID)
	if err != nil {
		return domain.Run{}, err
	}
	if sessionSourceWaitMode(session) == "progressive_wait" {
		if _, err := e.startNext(ctx, run.SessionID); err != nil {
			return domain.Run{}, err
		}
	}
	allowPlanning := true
	if firstRunStatus, statusErr := e.store.CalibrationFirstRunStatus(ctx); statusErr != nil {
		return domain.Run{}, statusErr
	} else if firstRunStatus == "pending" {
		allowPlanning = false
	}
	e.launchProcessAfterObservation(runID, allowPlanning)
	return e.store.GetRun(ctx, runID)
}

func sessionSourceWaitMode(session domain.Session) string {
	if value, ok := session.Coverage["sourceWaitMode"].(string); ok && value != "" {
		return value
	}
	return "full_wait"
}

// ResumePendingReasoning continues only from already accepted observations.
// Planning is not repeated because a restart must not request another browser
// acquisition for evidence that is already durable in SQLite.
func (e *Engine) ResumePendingReasoning(ctx context.Context) (int, error) {
	ids, err := e.store.ResumableReasoningRunIDs(ctx)
	if err != nil {
		return 0, err
	}
	progressiveSessions := map[string]bool{}
	for _, id := range ids {
		run, runErr := e.store.GetRun(ctx, id)
		if runErr != nil {
			return 0, runErr
		}
		if !progressiveSessions[run.SessionID] {
			session, sessionErr := e.store.GetSessionSummary(ctx, run.SessionID)
			if sessionErr != nil {
				return 0, sessionErr
			}
			if sessionSourceWaitMode(session) == "progressive_wait" {
				if _, scheduleErr := e.startNext(ctx, run.SessionID); scheduleErr != nil {
					return 0, scheduleErr
				}
			}
			progressiveSessions[run.SessionID] = true
		}
		e.launchProcess(id, false)
	}
	return len(ids), nil
}

func (e *Engine) process(ctx context.Context, runID string, allowPlanning bool) error {
	run, err := e.store.GetRun(ctx, runID)
	if err != nil {
		return err
	}
	observations, err := e.store.Observations(ctx, runID)
	if err != nil {
		return err
	}
	if len(observations) == 0 {
		return errors.New("no accepted observation")
	}
	merged := mergeObservations(observations)
	var promoted map[string]string
	if len(observations) > 1 && (run.Source == domain.SourceX || observations[0].Coverage["adapterFrame"] != nil) {
		promoted = deliveryPromotions(observations[:len(observations)-1], merged)
	}
	merged = organicDelivery(observations, merged)
	mergeDurableRunCoverage(merged.Coverage, run.Coverage)
	if len(observations) > 1 {
		if receipt, ok := merged.Coverage["acquisitionPlanning"].(map[string]any); ok {
			receipt = cloneCoverageMap(receipt)
			receipt["followUpNewCandidates"] = followUpNewCandidateCount(observations)
			merged.Coverage["acquisitionPlanning"] = receipt
			if err := e.store.SetRunCoverageField(ctx, runID, "acquisitionPlanning", receipt); err != nil {
				return fmt.Errorf("save acquisition planning yield: %w", err)
			}
		}
	}
	settings, err := e.store.GetSettings(ctx)
	if err != nil {
		return err
	}
	continuity, err := e.store.ClassifyContentContinuity(ctx, run, merged, settings)
	if err != nil {
		return fmt.Errorf("classify resurfaced content: %w", err)
	}
	pendingEvaluation := []string{}
	for key, decision := range continuity {
		if decision.EvaluationPending {
			pendingEvaluation = append(pendingEvaluation, key)
		}
	}
	merged.Coverage["continuityEvaluationPending"] = pendingEvaluation
	if err := e.store.SetRunCoverageField(ctx, runID, "continuityEvaluationPending", pendingEvaluation); err != nil {
		return fmt.Errorf("save pending continuity evaluation: %w", err)
	}
	merged = filterResurfacedObservation(merged, continuity)
	// Instagram media-only candidates are admitted by the capture contract but
	// are never sent to the text-only reasoning provider. Persist them in the
	// Sidecar-owned bounded vision lane first; mixed observations continue with
	// their text-bearing candidates below.
	visionObservation, visionInputs := splitVisionLaneCandidates(merged)
	if len(visionInputs) > 0 {
		descriptor, _ := domain.SourceByID(run.Source)
		if _, err := e.store.EnqueueVisionEvaluations(ctx, run, visionInputs, descriptor.VisionQueueLimit); err != nil {
			return fmt.Errorf("enqueue media-only vision candidates: %w", err)
		}
		visionSummary, err := e.store.VisionEvaluationSummary(ctx, run.ID, run.Source)
		if err != nil {
			return fmt.Errorf("read media-only vision queue: %w", err)
		}
		merged.Coverage["visionEvaluation"] = visionEvaluationCoverage(visionSummary)
		if err := e.store.SetRunCoverageField(ctx, runID, "visionEvaluation", merged.Coverage["visionEvaluation"]); err != nil {
			return fmt.Errorf("save media-only vision queue receipt: %w", err)
		}
		merged = visionObservation
	}
	// Continuity controls AI eligibility. A negotiated adapter can still
	// have a useful frontier when this entire delivery was already seen.
	empty := acquisition.CandidateCount(merged) == 0
	// An ad-only X prefix may still carry an actionable local frontier.
	// Do not consult a planner model for an empty organic observation.
	var continueX bool
	if empty && run.Source == domain.SourceX && !hasAdapterDelivery(run, observations) && len(observations) == 1 && merged.Coverage["confirmedAdCount"] != nil {
		_, continueX = acquisition.XFollowUpReason(run.Source, observations[0])
	}
	if !empty || hasAdapterDelivery(run, observations) || continueX {
		followUpQueued, err := e.executeAcquisitionPlanning(ctx, runID, run, observations, merged, settings, allowPlanning, promoted, continuity)
		if err != nil || followUpQueued {
			return err
		}
	}
	if empty {
		if err = e.completeRunWithoutCandidates(ctx, runID, run, merged, continuity, len(visionInputs)); err != nil {
			return err
		}
		_, err = e.startNext(ctx, run.SessionID)
		return err
	}
	if err = e.evaluateCandidatesAndCompleteRun(ctx, runID, run, merged, settings, continuity, promoted); err != nil {
		return err
	}
	_, err = e.startNext(ctx, run.SessionID)
	return err
}
