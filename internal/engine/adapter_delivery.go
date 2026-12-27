package engine

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/abangkis/AkuSidecar/internal/acquisition"
	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
)

func offerDelivery(payload map[string]any, session domain.Session, source domain.Source) {
	start, err := time.Parse(time.RFC3339Nano, session.CreatedAt)
	if err != nil {
		return
	}
	// Preserve the original absolute deadline, including after a system resume.
	payload["adapterGrant"] = capturebudget.Offer(domain.NewID("grant"), string(source), start)
	payload["adapterDelivery"] = capturebudget.Delivery{Seq: 1}
	// Strip the legacy builder's cap before the adapter negotiates a stream.
	delete(payload, "maxAcquisitionRounds")
}

// Bind the receipt to the durable command. Only the LinkedIn pilot can
// decline an offer. A stream must not fall back to a fresh planner grant.
func acceptDelivery(payload map[string]any, obs domain.Observation) error {
	delete(obs.Coverage, "adapterGrant")
	delete(obs.Coverage, "progressiveDelivery")
	raw, present := obs.Coverage["adapterFrame"]
	var transport capturebudget.Delivery
	decoded := capturebudget.Decode(payload["adapterDelivery"], &transport)
	if !present && ((payload["adapterDelivery"] == nil && payload["adapterGrant"] == nil) ||
		(obs.Source == domain.SourceLinkedIn && decoded && transport.Seq == 1)) {
		return nil
	}
	var grant capturebudget.Grant
	var frame capturebudget.Frame
	if !decoded || !domain.SupportsAdapterDelivery(obs.Source) || (!transport.Stream && transport.Seq > 2) ||
		!capturebudget.Decode(payload["adapterGrant"], &grant) || !capturebudget.Decode(raw, &frame) {
		return errors.New("invalid adapter delivery binding")
	}
	if obs.Source != domain.SourceLinkedIn && !frame.Stream {
		return errors.New("expected a streaming adapter frame")
	}
	if err := grant.ValidateFrame(string(obs.Source), transport, frame); err != nil {
		return err
	}
	obs.Coverage["adapterFrame"] = frame
	obs.Coverage["adapterGrant"] = grant
	return nil
}

// Validate the durable chain before following its latest frontier. Only the
// first frame may opt in. A terminal frame cannot have a successor.
func deliveryHead(source domain.Source, observations []domain.Observation) (capturebudget.Grant, capturebudget.Frame, error) {
	var g capturebudget.Grant
	var f capturebudget.Frame
	for i, o := range observations {
		var next capturebudget.Grant
		var frame capturebudget.Frame
		d := capturebudget.Delivery{Seq: i + 1}
		if i > 0 {
			d.UsedMS = *f.Browser
			d.Stream = f.Stream
			d.Final = !f.Stream
		}
		if o.Source != source || !capturebudget.Decode(o.Coverage["adapterGrant"], &next) ||
			!capturebudget.Decode(o.Coverage["adapterFrame"], &frame) ||
			next.ValidateFrame(string(source), d, frame) != nil ||
			(i > 0 && (f.Stop != "progress" || g.ID != next.ID || next.Deadline != g.Deadline || next.Browser > g.Browser || next.Keys > g.Keys)) {
			return g, f, errors.New("invalid stored adapter delivery")
		}
		g, f = next, frame
	}
	return g, f, nil
}

// A new identity in this stream can still be unchanged across batches.
// Require a complete continuity classification and a negative probe on the
// second frame. A missing probe or an ad-only prefix is not negative evidence.
func unchangedXPrefix(latest domain.Observation, used int, continuity map[string]domain.ContentContinuityDecision) bool {
	if latest.Source != domain.SourceX || used == 0 || len(continuity) != used {
		return false
	}
	frontier, _ := latest.Coverage["frontier"].(map[string]any)
	ahead, known := frontier["unseenAhead"].(bool)
	if !known || ahead {
		return false
	}
	for _, d := range continuity {
		if d.Status != "resurfaced_unchanged" || d.Action != "fail_fast" || d.EvaluationPending {
			return false
		}
	}
	return true
}

func (e *Engine) continueDelivery(ctx context.Context, run domain.Run, observations []domain.Observation, merged domain.Observation, settings domain.Settings, promoted map[string]string, continuity map[string]domain.ContentContinuityDecision) (bool, error) {
	grant, frame, err := deliveryHead(run.Source, observations)
	if err != nil {
		return false, err
	}
	// Compatibility deliveries keep the original two-command receipt.
	if len(observations) > 1 && !frame.Stream {
		return false, nil
	}
	discovered := mergeObservations(observations)
	used := acquisition.CandidateCount(discovered)
	cursor := acquisition.ContinuationFrom(observations[len(observations)-1])
	eligible := acquisition.CandidateCount(merged)
	receipt := map[string]any{"mode": "adapter_v2", "initialEligibleKeys": eligible, "followUpNewCandidates": 0}
	if len(observations) > 1 {
		previous, ok := merged.Coverage["acquisitionPlanning"].(map[string]any)
		if !ok {
			return false, errors.New("missing adapter planning receipt")
		}
		receipt = cloneCoverageMap(previous)
	}
	reason := frame.Stop
	if reason == "progress" {
		switch {
		case !frame.Stream && !e.config.Capture.LegacyFollowUpAllowed():
			reason = "legacy_round_limit"
		case frame.Stream && used == 0:
			reason = "no_gain"
		case frame.Stream && len(observations) > 1 && used <= acquisition.CandidateCount(mergeObservations(observations[:len(observations)-1])):
			reason = "no_gain"
		case cursor == nil || used >= grant.Keys || *frame.Browser >= grant.Browser || time.Now().UnixMilli() >= grant.Deadline:
			reason = "continuation_unavailable"
		case frame.Stream && frame.Seq == 2 && eligible == 0 && unchangedXPrefix(observations[1], used, continuity):
			reason = "x_unchanged_no_unseen_ahead"
			delete(receipt, "spacingWaitMs")
			delete(receipt, "minimumCaptureMs")
		}
	}
	proceed := reason == "progress"
	receipt["decision"], receipt["reason"], receipt["followUpQueued"] = "finish", reason, proceed
	if proceed {
		receipt["decision"] = "request_follow_up"
	}
	merged.Coverage["acquisitionPlanning"] = receipt
	if !proceed {
		return false, e.store.SetRunCoverageField(ctx, run.ID, "acquisitionPlanning", receipt)
	}
	payload, err := e.ownedCapturePayload(run, run.SessionID, settings, frame.Seq+1, cursor, "adapter_progress")
	if err != nil {
		return false, err
	}
	payload["adapterGrant"] = grant
	// Reobserving a prior native post to establish overlap costs no new slot.
	prior := []string{}
	seen := map[string]bool{}
	for _, snapshot := range discovered.Snapshots {
		for _, block := range snapshot.Blocks {
			key := block.PlatformID
			if key == "" {
				key = block.Permalink
			}
			if key != "" && !seen[key] && len(prior) < grant.Keys {
				seen[key] = true
				prior = append(prior, key)
			}
		}
	}
	transport := map[string]any{"seq": frame.Seq + 1, "usedMs": *frame.Browser, "usedKeys": used, "final": !frame.Stream, "priorIdentities": prior}
	if frame.Stream {
		transport["stream"] = true
		delete(payload, "maxAcquisitionRounds")
	}
	payload["adapterDelivery"] = transport
	return e.queueProgressive(ctx, run, merged, settings, payload, receipt, frame.Seq == 1 && eligible > 0, promoted)
}

func (e *Engine) queuePlannedFollowUp(ctx context.Context, session domain.Session, run domain.Run, merged domain.Observation, settings domain.Settings, payload, receipt map[string]any) (bool, error) {
	route, err := store.CaptureCollector(payload)
	if err != nil {
		return false, err
	}
	progressive := run.Source == domain.SourceX && session.Delivery == domain.UpdateDeliveryPrepared && route == "bridge" && session.Coverage["captureBudgetStart"] != nil
	if !progressive {
		if _, err = e.store.QueueFollowUp(ctx, run.ID, payload); err != nil {
			return false, err
		}
	} else {
		eligible := acquisition.CandidateCount(merged)
		receipt["initialEligibleKeys"] = eligible
		return e.queueProgressive(ctx, run, merged, settings, payload, receipt, eligible > 0, nil)
	}
	receipt["followUpQueued"] = true
	merged.Coverage["acquisitionPlanning"] = receipt
	if err = e.store.SetRunCoverageField(ctx, run.ID, "acquisitionPlanning", receipt); err != nil {
		if receipt["mode"] == "model" {
			return false, fmt.Errorf("save model acquisition planning receipt: %w", err)
		}
		return false, fmt.Errorf("save local X acquisition planning receipt: %w", err)
	}
	return true, nil
}

func (e *Engine) queueProgressive(ctx context.Context, run domain.Run, merged domain.Observation, settings domain.Settings, payload, receipt map[string]any, evaluatePrefix bool, promoted map[string]string) (bool, error) {
	window, err := e.store.FollowUpWindow(ctx, run.ID, run.Source, e.capturePacingPolicy(), payload)
	if err != nil {
		return false, err
	}
	receipt["spacingWaitMs"] = window.WaitMS
	receipt["minimumCaptureMs"] = window.MinimumMS
	delete(receipt, "peerEstimateMs")
	if window.PeerEstimateMS > 0 {
		receipt["peerEstimateMs"] = window.PeerEstimateMS
	}
	receipt["followUpQueued"] = window.Stop == ""
	if window.Stop != "" {
		receipt["decision"] = "finish"
		receipt["reason"] = window.Stop
	}
	merged.Coverage["acquisitionPlanning"] = receipt
	if err = e.store.SetRunCoverageField(ctx, run.ID, "acquisitionPlanning", receipt); err != nil || window.Stop != "" {
		return false, err
	}
	// Only later New X frames carry the previous prefix identity map.
	var result domain.ReasoningResult
	extend := promoted != nil && acquisition.CandidateCount(merged) > 0
	if extend {
		var found bool
		result, found, err = e.store.ProgressiveEvaluation(ctx, run.ID)
		if err != nil {
			return false, err
		}
		if !found {
			return false, errors.New("missing X evaluation checkpoint")
		}
	}
	if _, err = e.store.QueueAdapterFollowUp(ctx, run.ID, payload, evaluatePrefix || extend); err != nil {
		return false, err
	}
	if !evaluatePrefix && !extend {
		return true, nil
	}
	// The browser can claim immediately. Keep the existing run worker until
	// the prefix is durable. A concurrent terminal callback queues one rerun.
	if extend {
		result, err = e.extendDelivery(ctx, run, merged, settings, promoted, result, false)
	} else {
		result, err = e.analyzeCandidates(ctx, run, deliveryDelta(merged, nil), settings)
	}
	if err == nil {
		err = e.store.SaveProgressiveEvaluation(ctx, run.ID, result)
	}
	if err != nil {
		e.pauseAutoUpdateForUsageLimit(context.Background(), run.SessionID, err)
		operational.Problem(e.logger, "acquisition", "progressive_evaluation", "failed", err, run.ID)
		// Leave the pending marker. Fail closed once the browser command retires.
	}
	return true, nil
}
