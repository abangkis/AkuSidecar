package engine

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/abangkis/AkuSidecar/internal/adaptiveupdate"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
)

type autoUpdateCadence struct {
	Tier     string
	Duration time.Duration
}

var errAutoUpdateDisabled = errors.New("Auto Update is disabled")

func (e *Engine) maybeStartAutoUpdate(ctx context.Context) error {
	_, err := e.startAutoUpdate(ctx, false)
	return err
}

// StartPreparedUpdateNow prepares a finite batch on explicit user request.
// It keeps all safety and budget gates, but intentionally bypasses the
// scheduler's cadence gate.
func (e *Engine) StartPreparedUpdateNow(ctx context.Context) (domain.Session, error) {
	return e.startAutoUpdate(ctx, true)
}

// RetryPreparedUpdateAfterReaderClose bypasses only cadence. Adaptive buffer,
// generation allowance, cooldown and readiness rules remain authoritative.
func (e *Engine) RetryPreparedUpdateAfterReaderClose(ctx context.Context) (domain.Session, error) {
	return e.startAutoUpdateMode(ctx, true, true, false)
}

func (e *Engine) startAutoUpdate(ctx context.Context, force bool) (session domain.Session, resultErr error) {
	return e.startAutoUpdateMode(ctx, force, false, false)
}

// StartComparison prepares exactly one dev batch. No preference or scheduler setting changes.
func (e *Engine) StartComparison(ctx context.Context) (domain.Session, error) {
	if !e.config.Dev {
		return domain.Session{}, errors.New("comparison requires development mode")
	}
	return e.startAutoUpdateMode(ctx, true, false, true)
}

func (e *Engine) startAutoUpdateMode(ctx context.Context, force, preserveAdaptive, compare bool) (session domain.Session, resultErr error) {
	defer func() { e.store.ObserveDatabaseError(resultErr) }()
	if err := e.store.ExpirePreparedBatches(ctx); err != nil {
		return domain.Session{}, err
	}
	settings, err := e.store.GetSettings(ctx)
	if err != nil || !settings.AutoUpdateEnabled {
		if err == nil {
			err = errAutoUpdateDisabled
		}
		return domain.Session{}, err
	}
	if pause, pauseErr := e.store.AutoUpdateUsageLimitPause(ctx); pauseErr != nil {
		return domain.Session{}, pauseErr
	} else if pause != nil {
		return domain.Session{}, errors.New("Auto Update is paused because Codex usage is exhausted; confirm restored usage in Settings")
	}
	var schedule store.AutoUpdateScheduleState
	var tickReceipt *domain.AutoUpdateTickReceipt
	if force && preserveAdaptive && settings.AutoUpdateMode == "adaptive" {
		schedule, err = e.store.AutoUpdateScheduleState(ctx)
		if err != nil {
			return domain.Session{}, err
		}
		batches, batchErr := e.store.PreparedBatches(ctx)
		if batchErr != nil {
			return domain.Session{}, batchErr
		}
		plan, planErr := e.adaptiveDecision(ctx, "retry", settings, schedule, batches, e.store.Now())
		if planErr != nil {
			return domain.Session{}, planErr
		}
		if !adaptiveRetryCanBypassCadence(plan) {
			return domain.Session{}, errors.New(plan.Reason)
		}
	}
	defer func() {
		if tickReceipt == nil {
			return
		}
		completed := *tickReceipt
		completed.DecidedAt = e.store.Now().UTC().Format(time.RFC3339Nano)
		if resultErr != nil {
			completed.Outcome = "skipped"
			completed.Reason = resultErr.Error()
		} else {
			completed.Outcome = "started"
			completed.SessionID = session.ID
		}
		if err := e.store.CompleteAutoUpdateSchedulerTick(context.Background(), completed); err != nil {
			operational.Problem(e.logger, "auto_update", "scheduler_receipt", "failed", err, "")
		}
	}()
	if !force {
		schedule, err = e.store.AutoUpdateScheduleState(ctx)
		if err != nil {
			return domain.Session{}, err
		}
		now := e.store.Now()
		cadence := scheduledAutoUpdateCadence(settings)
		adaptivePlanned := false
		if settings.AutoUpdateMode == "adaptive" {
			batches, batchesErr := e.store.PreparedBatches(ctx)
			if batchesErr != nil {
				return domain.Session{}, batchesErr
			}
			plan, planErr := e.adaptiveDecision(ctx, "scheduler", settings, schedule, batches, now)
			if planErr != nil {
				return domain.Session{}, planErr
			}
			if !plan.Eligible {
				return domain.Session{}, nil
			}
			adaptivePlanned = true
			cadence = autoUpdateCadence{Tier: "standby", Duration: adaptiveupdate.StandbyCadence}
			if plan.RecentDemand {
				cadence = autoUpdateCadence{Tier: "demand", Duration: adaptiveupdate.RefillCadence}
			}
		}
		if !adaptivePlanned {
			if _, due := adaptiveupdate.NextTick(schedule, cadence.Duration, now); !due {
				return domain.Session{}, nil
			}
		}
		// Every scheduled tick is consumed before the shared safety, capacity,
		// and quota stoppers below. A skipped tick waits for its next cadence.
		receipt := domain.AutoUpdateTickReceipt{
			ID: domain.NewID("tick"), TickAt: now.Format(time.RFC3339Nano),
			Mode: settings.AutoUpdateMode, CadenceTier: cadence.Tier,
			CadenceMinutes: int(cadence.Duration / time.Minute),
			NextTickAt:     now.Add(cadence.Duration).Format(time.RFC3339Nano), Outcome: "checking",
		}
		if err := e.store.RecordAutoUpdateSchedulerTick(ctx, receipt); err != nil {
			return domain.Session{}, err
		}
		tickReceipt = &receipt
	}
	onboarding, err := e.store.Onboarding(ctx)
	if err != nil || onboarding.Status != "completed" {
		if err == nil {
			err = errors.New("complete onboarding before starting Auto Update")
		}
		return domain.Session{}, err
	}
	if !e.injectedCaptureActive() && e.BridgeStatus().Compatible == false {
		return domain.Session{}, fmt.Errorf("AkuBridge is not ready")
	}
	if active, activeErr := e.store.HasActiveSession(ctx); activeErr != nil || active {
		if activeErr != nil {
			return domain.Session{}, activeErr
		}
		return domain.Session{}, errors.New("another check is already running")
	}
	if calibration, calibrationErr := e.store.ActiveCalibration(ctx); calibrationErr != nil || calibration != nil {
		if calibrationErr != nil {
			return domain.Session{}, calibrationErr
		}
		return domain.Session{}, errors.New("complete the active calibration before starting Auto Update")
	}
	if firstRun, firstRunErr := e.store.CalibrationFirstRunStatus(ctx); firstRunErr != nil || firstRun == "pending" {
		if firstRunErr != nil {
			return domain.Session{}, firstRunErr
		}
		return domain.Session{}, errors.New("complete first-run calibration before starting Auto Update")
	}
	count, err := e.store.PreparedBatchCount(ctx)
	if err != nil || count >= settings.PreparedBatchLimit {
		if err == nil {
			err = errors.New("prepared batch limit reached")
		}
		return domain.Session{}, err
	}
	usage, err := e.store.AutoUpdateBudgetUsage(ctx)
	if err != nil {
		return domain.Session{}, err
	}
	estimatedTokens := e.estimatedAutoUpdateTokens(ctx)
	limits := tokenLimits(settings)
	if !limits.allows(usage, estimatedTokens) {
		return domain.Session{}, errors.New("automatic token allowance reached")
	}
	if err := e.store.RecordAutoUpdateAttempt(ctx, ""); err != nil {
		return domain.Session{}, err
	}
	trigger := domain.UpdateTriggerScheduler
	if force {
		trigger = domain.UpdateTriggerUser
	}
	startCtx := context.Background()
	if preserveAdaptive {
		startCtx = ctx
	}
	session, err = e.startSessionWithComparison(startCtx, "What materially changed since my last prepared batch?", domain.UpdatePolicy{
		Trigger: trigger, Delivery: domain.UpdateDeliveryPrepared, BudgetAuthority: domain.BudgetAuthorityAutomatic,
		CaptureBudgetStart: &domain.CaptureBudgetStart{DailyLeft: limits.daily - usage.QuotaTotal, AutomaticLeft: limits.automatic - usage.QuotaAutomatic},
	}, compare)
	if err != nil {
		_ = e.store.RecordAutoUpdateAttempt(context.Background(), err.Error())
		return domain.Session{}, fmt.Errorf("start: %w", err)
	}
	return session, nil
}

func adaptiveRetryCanBypassCadence(plan adaptiveupdate.Plan) bool {
	return plan.Eligible || plan.WaitingForCadence
}

func scheduledAutoUpdateCadence(settings domain.Settings) autoUpdateCadence {
	return autoUpdateCadence{Tier: "continuous", Duration: time.Duration(settings.AutoUpdateRefillMinutes) * time.Minute}
}
