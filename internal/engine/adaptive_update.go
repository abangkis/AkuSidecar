package engine

import (
	"context"
	"time"

	"github.com/abangkis/AkuSidecar/internal/adaptiveupdate"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
	"github.com/abangkis/ai4u-diagnostics-go/pkg/diagnostics"
)

func (e *Engine) adaptiveUpdatePlan(ctx context.Context, settings domain.Settings, schedule store.AutoUpdateScheduleState, batches []domain.PreparedBatch, now time.Time) (adaptiveupdate.Plan, error) {
	signals, err := e.store.AutoUpdateAdaptiveSignals(ctx, adaptiveupdate.GenerationWindow, adaptiveupdate.PressureWindow, adaptiveupdate.PressureHalfLife, adaptiveupdate.DefaultPreparationLead)
	if err != nil {
		return adaptiveupdate.Plan{}, err
	}
	return adaptiveupdate.BuildPlan(settings, schedule, batches, now, signals), nil
}

// Record decisions at scheduler and retry entry points. UI status polling is read-only.
func (e *Engine) adaptiveDecision(ctx context.Context, phase diagnostics.Phase, settings domain.Settings, schedule store.AutoUpdateScheduleState, batches []domain.PreparedBatch, now time.Time) (adaptiveupdate.Plan, error) {
	plan, err := e.adaptiveUpdatePlan(ctx, settings, schedule, batches, now)
	if err != nil {
		operational.Problem(e.logger, "adaptive_update", phase, "failed", err, "")
		return plan, err
	}
	outcome := "deferred"
	if plan.Eligible {
		outcome = "eligible"
	} else if phase == "retry" && adaptiveRetryCanBypassCadence(plan) {
		outcome = "cadence_bypassed"
	}
	operational.Report(e.logger, "adaptive_update", phase, outcome, operational.Fields{
		"reason": plan.Reason, "target_batches": plan.Target, "prepared_items": plan.PreparedItems, "priority_refill": plan.PriorityRefill,
	})
	return plan, nil
}

func applyAdaptiveStatus(status *domain.AutoUpdateStatus, plan adaptiveupdate.Plan) {
	status.RecentUserActivity = plan.RecentDemand
	status.ActivityWindowMinutes = int(adaptiveupdate.PresenceWindow / time.Minute)
	status.CadenceTier = "standby"
	status.CadenceMinutes = int(adaptiveupdate.StandbyCadence / time.Minute)
	if plan.RecentDemand {
		status.CadenceTier = "demand"
		status.CadenceMinutes = int(adaptiveupdate.RefillCadence / time.Minute)
	}
	status.AdaptiveTargetBatches = plan.Target
	status.AdaptiveBaseTargetBatches = plan.BaseTarget
	status.ConsumptionPaceMinutes = roundedDurationMinutes(plan.ConsumptionPace)
	status.ConsumptionSamples = plan.ConsumptionSamples
	status.PreparationLeadMinutes = roundedDurationMinutes(plan.PreparationLead)
	status.AdaptiveReadyItems = plan.PreparedItems
	status.AdaptiveReadyItemTarget = plan.RequiredReadyItems
	if !plan.ReadingGraceUntil.IsZero() {
		status.AdaptiveReadingGraceUntil = plan.ReadingGraceUntil.Format(time.RFC3339Nano)
	}
	status.GenerationWindowMinutes = int(adaptiveupdate.GenerationWindow / time.Minute)
	status.GenerationAllowanceUsed = plan.AllowanceUsed
	status.GenerationAllowanceLimit = plan.AllowanceLimit
	status.LastPreparedYieldItems = plan.LastYieldItems
	status.EmptyYieldStreak = plan.EmptyYieldStreak
	if !plan.SupplyBackoffUntil.IsZero() {
		status.SupplyBackoffUntil = plan.SupplyBackoffUntil.Format(time.RFC3339Nano)
	}
	status.LastAdaptiveOutcome = plan.LastOutcome.Kind
	if !plan.LastOutcome.CompletedAt.IsZero() {
		status.LastAdaptiveOutcomeAt = plan.LastOutcome.CompletedAt.Format(time.RFC3339Nano)
	}
	status.LastAdaptiveOutcomeItems = plan.LastOutcome.ItemCount
	status.LastAdaptiveOutcomeTrigger = plan.LastOutcome.Trigger
	status.LastAdaptiveOutcomeCompletedSources = plan.LastOutcome.CompletedRuns
	status.LastAdaptiveOutcomeFailedSources = plan.LastOutcome.FailedRuns
	status.LastAdaptiveOutcomeCancelledSources = plan.LastOutcome.CancelledRuns
	status.TechnicalFailureStreak = plan.TechnicalStreak
	if !plan.TechnicalBackoffUntil.IsZero() {
		status.TechnicalBackoffUntil = plan.TechnicalBackoffUntil.Format(time.RFC3339Nano)
	}
	status.ReplenishmentPressure = plan.Pressure
	status.ReplenishmentPressureTier = plan.PressureTier
	status.PressureWindowMinutes = int(adaptiveupdate.PressureWindow / time.Minute)
	status.PressureHalfLifeMinutes = int(adaptiveupdate.PressureHalfLife / time.Minute)
	status.PressureFromReveals = plan.PressureFromReveals
	status.PressureFromUpdates = plan.PressureFromUpdates
	status.PressureFromYield = plan.PressureFromYield
	status.PressureAdditionalDelayMinutes = roundedDurationMinutes(plan.PressureDelay)
	if !plan.PressureNotBefore.IsZero() {
		status.PressureRefillNotBefore = plan.PressureNotBefore.Format(time.RFC3339Nano)
	}
	if !plan.NextCheckAt.IsZero() {
		status.NextCheckAt = plan.NextCheckAt.Format(time.RFC3339Nano)
	}
	status.Reason = plan.Reason
}

func roundedDurationMinutes(value time.Duration) int {
	if value <= 0 {
		return 0
	}
	return int((value + 30*time.Second) / time.Minute)
}
