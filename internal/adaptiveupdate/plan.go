package adaptiveupdate

import (
	"fmt"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

const PresenceWindow = 30 * time.Minute
const RefillCadence = 5 * time.Minute
const StandbyCadence = 15 * time.Minute
const GenerationWindow = 30 * time.Minute
const DefaultPreparationLead = 8 * time.Minute
const PressureWindow = 60 * time.Minute
const PressureHalfLife = 30 * time.Minute

type Plan struct {
	BaseTarget            int
	Target                int
	RecentDemand          bool
	StandbyFloor          bool
	PriorityRefill        bool
	ConsumptionPace       time.Duration
	ConsumptionSamples    int
	PreparationLead       time.Duration
	PreparedItems         int
	RequiredReadyItems    int
	ReadingGraceUntil     time.Time
	AllowanceUsed         int
	AllowanceLimit        int
	NextAllowanceAt       time.Time
	LastYieldItems        int
	EmptyYieldStreak      int
	SupplyBackoffUntil    time.Time
	LastOutcome           Outcome
	TechnicalStreak       int
	TechnicalBackoffUntil time.Time
	Pressure              int
	PressureTier          string
	PressureFromReveals   int
	PressureFromUpdates   int
	PressureFromYield     int
	PressureDelay         time.Duration
	PressureNotBefore     time.Time
	NextCheckAt           time.Time
	Eligible              bool
	WaitingForCadence     bool
	Reason                string
}

func BuildPlan(settings domain.Settings, schedule ScheduleState, batches []domain.PreparedBatch, now time.Time, signals Signals) Plan {
	recentDemand := recentTimelineDemand(schedule, now)
	baseTarget := adaptivePreparedTarget(settings.PreparedBatchLimit, signals.ConsumptionPace, signals.ConsumptionSamples, signals.PreparationLead)
	target, pressureTier, pressureDelay := adaptivePressurePolicy(baseTarget, signals.ReplenishmentPressure)
	if !recentDemand {
		target = 1
	}
	readiness := evaluateAdaptiveReadiness(settings, batches, target, signals.LastRevealAt, now)
	plan := Plan{
		BaseTarget:            baseTarget,
		Target:                target,
		RecentDemand:          recentDemand,
		StandbyFloor:          !recentDemand,
		ConsumptionPace:       signals.ConsumptionPace,
		ConsumptionSamples:    signals.ConsumptionSamples,
		PreparationLead:       signals.PreparationLead,
		PreparedItems:         readiness.PreparedItems,
		RequiredReadyItems:    readiness.RequiredItems,
		ReadingGraceUntil:     readiness.ReadingGraceUntil,
		AllowanceUsed:         len(signals.GenerationAttempts),
		AllowanceLimit:        settings.PreparedBatchLimit,
		LastYieldItems:        signals.LastYieldItems,
		EmptyYieldStreak:      signals.EmptyYieldStreak,
		SupplyBackoffUntil:    signals.SupplyBackoffUntil,
		LastOutcome:           signals.LastOutcome,
		TechnicalStreak:       signals.TechnicalStreak,
		TechnicalBackoffUntil: signals.TechnicalBackoffUntil,
		Pressure:              signals.ReplenishmentPressure,
		PressureTier:          pressureTier,
		PressureFromReveals:   signals.PressureFromReveals,
		PressureFromUpdates:   signals.PressureFromUpdates,
		PressureFromYield:     signals.PressureFromYield,
		PressureDelay:         pressureDelay,
	}
	if pressureDelay > 0 && !signals.LastOutcome.CompletedAt.IsZero() {
		plan.PressureNotBefore = signals.LastOutcome.CompletedAt.Add(pressureDelay)
	}
	if len(signals.GenerationAttempts) >= plan.AllowanceLimit && len(signals.GenerationAttempts) > 0 {
		plan.NextAllowanceAt = signals.GenerationAttempts[0].Add(GenerationWindow)
	}
	if plan.RecentDemand && !signals.LastRevealAt.IsZero() {
		revealAge := now.Sub(signals.LastRevealAt)
		if revealAge >= 0 && revealAge <= PresenceWindow {
			lastTick, tickErr := time.Parse(time.RFC3339Nano, schedule.LastSchedulerTickAt)
			plan.PriorityRefill = tickErr != nil || signals.LastRevealAt.After(lastTick)
		}
	}

	switch {
	case readiness.BufferReady:
		if readiness.CapacityBounded && (readiness.PreparedBatches < readiness.RequiredBatches || readiness.PreparedItems < readiness.RequiredItems) {
			plan.Reason = fmt.Sprintf("Adaptive buffer reached bounded capacity (%d batches, %d items)", readiness.PreparedBatches, readiness.PreparedItems)
		} else {
			plan.Reason = fmt.Sprintf("Adaptive buffer ready (%d batches, %d items; target %d batches, %d items)", readiness.PreparedBatches, readiness.PreparedItems, readiness.RequiredBatches, readiness.RequiredItems)
		}
		return plan
	case !plan.SupplyBackoffUntil.IsZero() && now.Before(plan.SupplyBackoffUntil):
		plan.NextCheckAt = plan.SupplyBackoffUntil
		plan.Reason = "Fresh-content supply is cooling down after an empty update"
		return plan
	case !plan.TechnicalBackoffUntil.IsZero() && now.Before(plan.TechnicalBackoffUntil):
		plan.NextCheckAt = plan.TechnicalBackoffUntil
		plan.Reason = "Previous update failed technically; waiting before retry"
		return plan
	case plan.AllowanceUsed >= plan.AllowanceLimit:
		plan.NextCheckAt = plan.NextAllowanceAt
		plan.Reason = "Bounded generation allowance reached"
		return plan
	case !plan.ReadingGraceUntil.IsZero() && now.Before(plan.ReadingGraceUntil):
		plan.NextCheckAt = plan.ReadingGraceUntil
		plan.Reason = "Reading grace is spacing refill after batch reveal"
		return plan
	case plan.PriorityRefill:
		plan.NextCheckAt = now
		plan.Eligible = true
		plan.Reason = "Post-reveal priority refill is ready"
		return plan
	case plan.StandbyFloor:
		next, due := NextTick(schedule, StandbyCadence, now)
		plan.NextCheckAt = next
		if !due {
			plan.WaitingForCadence = true
			plan.Reason = "Waiting for the next standby refill opportunity"
			return plan
		}
		plan.NextCheckAt = now
		plan.Eligible = true
		plan.Reason = "Adaptive standby refill is ready"
		return plan
	case !plan.PressureNotBefore.IsZero() && now.Before(plan.PressureNotBefore):
		plan.NextCheckAt = plan.PressureNotBefore
		plan.Reason = "Replenishment pressure is spacing the next refill"
		return plan
	}

	next, due := NextTick(schedule, RefillCadence, now)
	plan.NextCheckAt = next
	if !due {
		plan.WaitingForCadence = true
		plan.Reason = "Waiting for the next adaptive refill opportunity"
		return plan
	}
	plan.NextCheckAt = now
	plan.Eligible = true
	plan.Reason = "Adaptive refill is ready"
	return plan
}

func recentTimelineDemand(schedule ScheduleState, now time.Time) bool {
	access, err := time.Parse(time.RFC3339Nano, schedule.LastUIAccessAt)
	if err != nil {
		return false
	}
	age := now.Sub(access)
	return age >= 0 && age <= PresenceWindow
}

func adaptivePressurePolicy(baseTarget, pressure int) (int, string, time.Duration) {
	if baseTarget < 1 {
		baseTarget = 1
	}
	switch {
	case pressure < 25:
		return baseTarget, "low", 0
	case pressure < 45:
		return baseTarget, "moderate", 5 * time.Minute
	case pressure < 65:
		return 1, "high", 10 * time.Minute
	default:
		return 1, "elevated", 15 * time.Minute
	}
}

func adaptivePreparedTarget(limit int, consumptionPace time.Duration, samples int, preparationLead time.Duration) int {
	if limit < 1 {
		return 1
	}
	if samples < 1 || consumptionPace <= 0 || preparationLead <= 0 {
		return 1
	}
	target := int((preparationLead + consumptionPace - 1) / consumptionPace)
	if target < 1 {
		target = 1
	}
	if target > limit {
		target = limit
	}
	return target
}

func NextTick(schedule ScheduleState, cadence time.Duration, now time.Time) (time.Time, bool) {
	lastTick, err := time.Parse(time.RFC3339Nano, schedule.LastSchedulerTickAt)
	if err != nil {
		return now, true
	}
	next := lastTick.Add(cadence)
	return next, !now.Before(next)
}
