package engine

import (
	"context"
	"errors"
	"time"

	"github.com/abangkis/AkuSidecar/internal/adaptiveupdate"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func (e *Engine) RecordUIAccess(ctx context.Context) {
	if err := e.store.RecordAutoUpdateUIAccess(ctx); err != nil {
		operational.Problem(e.logger, "auto_update", "record_ui_access", "failed", err, "")
	}
	e.scheduler.notify()
}

func (e *Engine) AutoUpdateStatus(ctx context.Context) (domain.AutoUpdateStatus, error) {
	sourcePause, err := e.store.SourceCapturePause(ctx)
	if err != nil {
		return domain.AutoUpdateStatus{}, err
	}
	settings, err := e.store.GetSettings(ctx)
	if err != nil {
		return domain.AutoUpdateStatus{}, err
	}
	batches, err := e.store.PreparedBatches(ctx)
	if err != nil {
		return domain.AutoUpdateStatus{}, err
	}
	usage, err := e.store.AutoUpdateBudgetUsage(ctx)
	if err != nil {
		return domain.AutoUpdateStatus{}, err
	}
	limits := tokenLimits(settings)
	dailyBudget, automaticLimit := limits.daily, limits.automatic
	behavior, err := e.captureBehaviorStatus(ctx, settings.ActiveSources)
	if err != nil {
		return domain.AutoUpdateStatus{}, err
	}
	manualReserve := dailyBudget - automaticLimit
	status := domain.AutoUpdateStatus{
		CaptureBehavior:    behavior,
		SourceCapturePause: sourcePause,
		Enabled:            settings.AutoUpdateEnabled, Mode: settings.AutoUpdateMode, State: "idle",
		BudgetResetAt: localBudgetResetAt(e.store.Now()), LastManualBudgetResetAt: usage.LastManualResetAt,
		DailyTokenBudget: dailyBudget, DailyTokensUsed: usage.ActualTotal,
		QuotaTokensUsed: usage.QuotaTotal, DailyTokensRemaining: maxNonNegative(dailyBudget - usage.QuotaTotal),
		AutomaticTokensUsed: usage.QuotaAutomatic, AutomaticTokensRemaining: maxNonNegative(automaticLimit - usage.QuotaAutomatic),
		ManualReserveTokens: manualReserve, AutomaticTokenLimit: automaticLimit,
		PreparedBatchLimit:     settings.PreparedBatchLimit,
		AvailablePreparedSlots: max(0, settings.PreparedBatchLimit-len(batches)),
		RefillIntervalMinutes:  settings.AutoUpdateRefillMinutes,
		PreparedBatches:        batches,
	}
	runtimeStatus := e.CollectionRuntime()
	status.NativeReaderBlocked = settings.AutoUpdateEnabled && runtimeStatus.NativeReaderOnly
	if status.NativeReaderBlocked {
		status.NativeReaderBlockedSince = runtimeStatus.NativeReaderBlockedSince
	}
	estimatedTokens := e.estimatedAutoUpdateTokens(ctx)
	status.EstimatedNextRunTokens = estimatedTokens
	schedule, err := e.store.AutoUpdateScheduleState(ctx)
	if err != nil {
		return domain.AutoUpdateStatus{}, err
	}
	now := e.store.Now()
	status.LastUserActivityAt = schedule.LastUIAccessAt
	status.LastSchedulerTickAt = schedule.LastSchedulerTickAt
	usageLimitPause, err := e.store.AutoUpdateUsageLimitPause(ctx)
	if err != nil {
		return domain.AutoUpdateStatus{}, err
	}
	if usageLimitPause != nil {
		status.UsageLimitPausedAt = usageLimitPause.PausedAt
		status.UsageLimitMessage = usageLimitPause.Message
	}
	if settings.AutoUpdateMode == "adaptive" {
		plan, planErr := e.adaptiveUpdatePlan(ctx, settings, schedule, batches, now)
		if planErr != nil {
			return domain.AutoUpdateStatus{}, planErr
		}
		applyAdaptiveStatus(&status, plan)
	} else {
		cadence := scheduledAutoUpdateCadence(settings)
		status.CadenceTier = cadence.Tier
		status.CadenceMinutes = int(cadence.Duration / time.Minute)
		status.AdaptiveTargetBatches = settings.PreparedBatchLimit
		status.ActivityWindowMinutes = int(adaptiveupdate.PresenceWindow / time.Minute)
		status.GenerationAllowanceLimit = settings.PreparedBatchLimit
		status.GenerationWindowMinutes = int(adaptiveupdate.GenerationWindow / time.Minute)
		if settings.AutoUpdateEnabled {
			next, due := adaptiveupdate.NextTick(schedule, cadence.Duration, now)
			status.NextCheckAt = next.Format(time.RFC3339Nano)
			if !due {
				status.Reason = "Waiting for the next continuous cadence tick"
			}
		}
	}
	receipts, err := e.store.AutoUpdateSchedulerReceipts(ctx, 10)
	if err != nil {
		return domain.AutoUpdateStatus{}, err
	}
	status.SchedulerReceipts = receipts
	if active, activeErr := e.store.ActiveSessionSummary(ctx); activeErr != nil {
		return domain.AutoUpdateStatus{}, activeErr
	} else if active != nil {
		if active.Delivery == domain.UpdateDeliveryPrepared {
			status.State, status.Reason = "running", "Preparing a bounded batch"
		} else {
			status.State, status.Reason = "paused", "A visible update is running"
		}
		return status, nil
	}
	if !settings.AutoUpdateEnabled {
		status.State, status.Reason = "disabled", "Auto Update is off"
		return status, nil
	}
	if usageLimitPause != nil {
		status.State = "usage_limit_paused"
		status.Reason = "Codex usage limit reached; confirm restored usage to resume automatic checks"
		status.NextCheckAt = ""
		return status, nil
	}
	if bridge := e.BridgeStatus(); bridge.Compatible && len(e.grantedActiveSources(settings)) == 0 {
		status.State, status.Reason = "paused", "No active source has AkuBridge permission"
		return status, nil
	}
	if settings.AutoUpdateMode != "adaptive" && len(batches) >= settings.PreparedBatchLimit {
		status.State, status.Reason = "paused", "Prepared batch limit reached"
		return status, nil
	}
	if !limits.allows(usage, estimatedTokens) {
		status.State, status.Reason = "budget_paused", "Automatic token allowance reached"
		return status, nil
	}
	return status, nil
}

func maxNonNegative(value int64) int64 {
	if value < 0 {
		return 0
	}
	return value
}

func localBudgetResetAt(now time.Time) string {
	return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location()).Format(time.RFC3339Nano)
}

func (e *Engine) RevealPreparedBatch(ctx context.Context, sessionID, presentation string) (domain.PreparedBatch, error) {
	e.operation.lockFor("RevealPreparedBatch")
	defer e.operation.Unlock()
	batch, err := e.store.RevealPreparedBatch(ctx, sessionID, presentation)
	e.store.ObserveDatabaseError(err)
	if err == nil {
		if settings, settingsErr := e.store.GetSettings(ctx); settingsErr != nil {
			operational.Problem(e.logger, "auto_update", "read_adaptive_mode", "failed", settingsErr, "")
		} else if settings.AutoUpdateMode == "adaptive" {
			if activityErr := e.store.RecordAutoUpdateUIAccess(ctx); activityErr != nil {
				operational.Problem(e.logger, "auto_update", "record_demand", "failed", activityErr, "")
			}
		}
		e.scheduler.notify()
	}
	return batch, err
}

func (e *Engine) ResetAutoUpdateDailyQuota(ctx context.Context) (domain.AutoUpdateStatus, error) {
	e.operation.lockFor("ResetAutoUpdateDailyQuota")
	defer e.operation.Unlock()
	if _, err := e.store.ResetAutoUpdateDailyQuota(ctx); err != nil {
		return domain.AutoUpdateStatus{}, err
	}
	e.scheduler.notify()
	return e.AutoUpdateStatus(ctx)
}

func (e *Engine) ConfirmAutoUpdateUsageRestored(ctx context.Context) (domain.AutoUpdateStatus, error) {
	e.operation.lockFor("ConfirmAutoUpdateUsageRestored")
	defer e.operation.Unlock()
	if active, err := e.store.HasActiveSession(ctx); err != nil {
		return domain.AutoUpdateStatus{}, err
	} else if active {
		return domain.AutoUpdateStatus{}, errors.New("finish the active check before confirming restored Codex usage")
	}
	if err := e.store.ConfirmAutoUpdateUsageRestored(ctx); err != nil {
		return domain.AutoUpdateStatus{}, err
	}
	e.scheduler.notify()
	return e.AutoUpdateStatus(ctx)
}
