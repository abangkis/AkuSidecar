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

// Only the existing LinkedIn transport is enabled. Its two-command limit
// is not a constraint on the shared contract.
const pilotLastDelivery = 2

func offerDelivery(payload map[string]any, session domain.Session) {
	start, err := time.Parse(time.RFC3339Nano, session.CreatedAt)
	if err != nil {
		return
	}
	// Even an expired offer must pass the claim fence.
	payload["adapterGrant"] = capturebudget.Offer(domain.NewID("grant"), string(domain.SourceLinkedIn), start)
	payload["adapterDelivery"] = capturebudget.Delivery{Seq: 1}
}

// Bind the receipt to the durable command. A legacy peer may decline only
// before a stream starts. Evidence and navigation stay in the observation.
func acceptDelivery(payload map[string]any, obs domain.Observation) error {
	delete(obs.Coverage, "adapterGrant")
	delete(obs.Coverage, "progressiveDelivery")
	raw, present := obs.Coverage["adapterFrame"]
	var transport capturebudget.Delivery
	decoded := capturebudget.Decode(payload["adapterDelivery"], &transport)
	if !present && (payload["adapterDelivery"] == nil || (decoded && transport.Seq == 1)) {
		return nil
	}
	var grant capturebudget.Grant
	var frame capturebudget.Frame
	if !decoded || obs.Source != domain.SourceLinkedIn || transport.Seq > pilotLastDelivery ||
		!capturebudget.Decode(payload["adapterGrant"], &grant) || !capturebudget.Decode(raw, &frame) {
		return errors.New("invalid adapter delivery binding")
	}
	if err := grant.ValidateFrame(string(obs.Source), transport, frame); err != nil {
		return err
	}
	obs.Coverage["adapterFrame"] = frame
	obs.Coverage["adapterGrant"] = grant
	return nil
}

func (e *Engine) continueDelivery(ctx context.Context, run domain.Run, first, merged domain.Observation, settings domain.Settings) (bool, error) {
	var grant capturebudget.Grant
	var frame capturebudget.Frame
	if !capturebudget.Decode(first.Coverage["adapterGrant"], &grant) || !capturebudget.Decode(first.Coverage["adapterFrame"], &frame) ||
		grant.ValidateFrame(string(run.Source), capturebudget.Delivery{Seq: 1}, frame) != nil {
		return false, errors.New("invalid stored adapter delivery")
	}
	used := acquisition.CandidateCount(mergeObservations([]domain.Observation{first}))
	cursor := acquisition.ContinuationFrom(first)
	proceed := frame.Stop == "progress" && cursor != nil && used < grant.Keys && *frame.Browser < grant.Browser && time.Now().UnixMilli() < grant.Deadline
	eligible := acquisition.CandidateCount(merged)
	receipt := map[string]any{"mode": "adapter_v2", "initialEligibleKeys": eligible, "decision": "finish", "reason": frame.Stop, "followUpQueued": proceed, "followUpNewCandidates": 0}
	if proceed {
		receipt["decision"] = "request_follow_up"
	} else if frame.Stop == "progress" {
		receipt["reason"] = "continuation_unavailable"
	}
	merged.Coverage["acquisitionPlanning"] = receipt
	if !proceed {
		return false, e.store.SetRunCoverageField(ctx, run.ID, "acquisitionPlanning", receipt)
	}
	payload, err := e.ownedCapturePayload(run, run.SessionID, settings, 2, cursor, "adapter_progress")
	if err != nil {
		return false, err
	}
	payload["adapterGrant"] = grant
	// Reobserving a prior native post to establish overlap costs no new slot.
	prior := []string{}
	seen := map[string]bool{}
	for _, snapshot := range first.Snapshots {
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
	payload["adapterDelivery"] = map[string]any{"seq": pilotLastDelivery, "usedMs": *frame.Browser, "usedKeys": used, "final": true, "priorIdentities": prior}
	return e.queueProgressive(ctx, run, merged, settings, payload, receipt, eligible)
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
		return e.queueProgressive(ctx, run, merged, settings, payload, receipt, eligible)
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

func (e *Engine) queueProgressive(ctx context.Context, run domain.Run, merged domain.Observation, settings domain.Settings, payload, receipt map[string]any, eligible int) (bool, error) {
	window, err := e.store.FollowUpWindow(ctx, run.ID, run.Source, e.capturePacingPolicy(), payload)
	if err != nil {
		return false, err
	}
	receipt["spacingWaitMs"] = window.WaitMS
	receipt["minimumCaptureMs"] = window.MinimumMS
	receipt["followUpQueued"] = window.Stop == ""
	if window.Stop != "" {
		receipt["decision"] = "finish"
		receipt["reason"] = window.Stop
	}
	merged.Coverage["acquisitionPlanning"] = receipt
	if err = e.store.SetRunCoverageField(ctx, run.ID, "acquisitionPlanning", receipt); err != nil || window.Stop != "" {
		return false, err
	}
	if _, err = e.store.QueueAdapterFollowUp(ctx, run.ID, payload, eligible > 0); err != nil {
		return false, err
	}
	if eligible == 0 {
		return true, nil
	}
	// The browser can claim immediately. Keep the existing run worker until
	// the prefix is durable. A concurrent terminal callback queues one rerun.
	result, err := e.analyzeCandidates(ctx, run, merged, settings)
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
