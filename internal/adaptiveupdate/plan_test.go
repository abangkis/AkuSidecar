package adaptiveupdate

import (
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func adaptiveTestBatches(itemCounts ...int) []domain.PreparedBatch {
	batches := make([]domain.PreparedBatch, 0, len(itemCounts))
	for _, itemCount := range itemCounts {
		batches = append(batches, domain.PreparedBatch{ItemCount: itemCount})
	}
	return batches
}

func TestAdaptiveReadinessRequiresContentRunway(t *testing.T) {
	settings := domain.DefaultSettings("standard", "quiet", "guarded_live", true)
	settings.PreparedBatchLimit = 3

	thin := evaluateAdaptiveReadiness(settings, adaptiveTestBatches(1), 1, time.Time{}, time.Now())
	if thin.BufferReady || thin.PreparedItems != 1 || thin.RequiredItems != 3 {
		t.Fatalf("thin readiness=%+v", thin)
	}

	healthy := evaluateAdaptiveReadiness(settings, adaptiveTestBatches(3), 1, time.Time{}, time.Now())
	if !healthy.BufferReady || healthy.PreparedItems != 3 {
		t.Fatalf("healthy readiness=%+v", healthy)
	}

	bounded := evaluateAdaptiveReadiness(settings, adaptiveTestBatches(1, 1, 1), 1, time.Time{}, time.Now())
	if !bounded.BufferReady || !bounded.CapacityBounded {
		t.Fatalf("bounded readiness=%+v", bounded)
	}
}

func TestAdaptivePlanDoesNotDelayRefillAfterReveal(t *testing.T) {
	now := time.Date(2026, time.August, 11, 9, 9, 42, 0, time.UTC)
	settings := domain.DefaultSettings("standard", "quiet", "guarded_live", true)
	settings.AutoUpdateMode = "adaptive"
	settings.PreparedBatchLimit = 3
	schedule := ScheduleState{
		LastUIAccessAt:      now.Format(time.RFC3339Nano),
		LastSchedulerTickAt: now.Add(-20 * time.Minute).Format(time.RFC3339Nano),
	}
	signals := Signals{
		PreparationLead: 8 * time.Minute,
		LastRevealAt:    now,
	}

	immediate := BuildPlan(settings, schedule, nil, now, signals)
	if !immediate.Eligible || !immediate.ReadingGraceUntil.IsZero() || !immediate.PriorityRefill {
		t.Fatalf("immediate refill plan=%+v", immediate)
	}
}

func TestAdaptivePlanSupplementsThinPreparedBatch(t *testing.T) {
	now := time.Date(2026, time.August, 11, 9, 0, 0, 0, time.UTC)
	settings := domain.DefaultSettings("standard", "quiet", "guarded_live", true)
	settings.AutoUpdateMode = "adaptive"
	settings.PreparedBatchLimit = 3
	schedule := ScheduleState{
		LastUIAccessAt:      now.Format(time.RFC3339Nano),
		LastSchedulerTickAt: now.Add(-6 * time.Minute).Format(time.RFC3339Nano),
	}
	signals := Signals{PreparationLead: 8 * time.Minute}

	plan := BuildPlan(settings, schedule, adaptiveTestBatches(1), now, signals)
	if !plan.Eligible || plan.PreparedItems != 1 || plan.RequiredReadyItems != 3 {
		t.Fatalf("thin-buffer plan=%+v", plan)
	}
}

func TestAdaptiveIdleMaintainsOneHealthyStandbyBatch(t *testing.T) {
	now := time.Date(2026, time.August, 12, 8, 0, 0, 0, time.UTC)
	settings := domain.DefaultSettings("standard", "quiet", "guarded_live", true)
	settings.AutoUpdateMode = "adaptive"
	settings.PreparedBatchLimit = 3
	signals := Signals{
		ConsumptionPace:       2 * time.Minute,
		ConsumptionSamples:    3,
		PreparationLead:       8 * time.Minute,
		ReplenishmentPressure: 80,
		LastOutcome: Outcome{
			CompletedAt: now.Add(-time.Minute),
			Kind:        "productive",
		},
	}

	empty := BuildPlan(settings, ScheduleState{}, nil, now, signals)
	if !empty.Eligible || !empty.StandbyFloor || empty.RecentDemand || empty.BaseTarget != 3 || empty.Target != 1 || empty.RequiredReadyItems != 3 {
		t.Fatalf("empty standby plan=%+v", empty)
	}

	healthy := BuildPlan(settings, ScheduleState{}, adaptiveTestBatches(3), now, signals)
	if healthy.Eligible || !healthy.StandbyFloor || !strings.Contains(healthy.Reason, "buffer ready") {
		t.Fatalf("healthy standby plan=%+v", healthy)
	}

	lastTick := now.Add(-10 * time.Minute)
	waiting := BuildPlan(settings, ScheduleState{
		LastSchedulerTickAt: lastTick.Format(time.RFC3339Nano),
	}, nil, now, signals)
	if waiting.Eligible || !waiting.WaitingForCadence || !waiting.NextCheckAt.Equal(lastTick.Add(StandbyCadence)) || !strings.Contains(waiting.Reason, "standby refill opportunity") {
		t.Fatalf("waiting standby plan=%+v", waiting)
	}
}

func TestAdaptiveRevealGetsOneImmediatePriorityRefill(t *testing.T) {
	now := time.Date(2026, time.August, 12, 9, 0, 0, 0, time.UTC)
	settings := domain.DefaultSettings("standard", "quiet", "guarded_live", true)
	settings.AutoUpdateMode = "adaptive"
	settings.PreparedBatchLimit = 3
	signals := Signals{
		PreparationLead:       8 * time.Minute,
		LastRevealAt:          now,
		ReplenishmentPressure: 80,
		LastOutcome: Outcome{
			CompletedAt: now.Add(-time.Minute),
			Kind:        "productive",
		},
	}
	schedule := ScheduleState{
		LastUIAccessAt:      now.Format(time.RFC3339Nano),
		LastSchedulerTickAt: now.Add(-time.Minute).Format(time.RFC3339Nano),
	}

	immediate := BuildPlan(settings, schedule, nil, now, signals)
	if !immediate.Eligible || !immediate.PriorityRefill || immediate.Reason != "Post-reveal priority refill is ready" {
		t.Fatalf("priority plan=%+v", immediate)
	}

	schedule.LastSchedulerTickAt = now.Format(time.RFC3339Nano)
	consumed := BuildPlan(settings, schedule, nil, now, signals)
	if consumed.Eligible || consumed.PriorityRefill || consumed.Reason != "Replenishment pressure is spacing the next refill" {
		t.Fatalf("consumed priority plan=%+v", consumed)
	}
}

func TestAdaptivePreparedTargetUsesConsumptionPaceWithinUserCeiling(t *testing.T) {
	tests := []struct {
		name    string
		limit   int
		pace    time.Duration
		samples int
		lead    time.Duration
		want    int
	}{
		{name: "unknown pace starts conservatively", limit: 3, lead: 8 * time.Minute, want: 1},
		{name: "relaxed consumption", limit: 3, pace: 15 * time.Minute, samples: 2, lead: 8 * time.Minute, want: 1},
		{name: "steady consumption", limit: 3, pace: 5 * time.Minute, samples: 2, lead: 8 * time.Minute, want: 2},
		{name: "fast consumption", limit: 3, pace: 2 * time.Minute, samples: 2, lead: 8 * time.Minute, want: 3},
		{name: "user ceiling wins", limit: 2, pace: 2 * time.Minute, samples: 2, lead: 8 * time.Minute, want: 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := adaptivePreparedTarget(test.limit, test.pace, test.samples, test.lead); got != test.want {
				t.Fatalf("target=%d want=%d", got, test.want)
			}
		})
	}
}

func TestAdaptivePressurePolicySoftensTargetAndSpacesRefill(t *testing.T) {
	tests := []struct {
		pressure int
		target   int
		tier     string
		delay    time.Duration
	}{
		{pressure: 0, target: 3, tier: "low", delay: 0},
		{pressure: 25, target: 3, tier: "moderate", delay: 5 * time.Minute},
		{pressure: 45, target: 1, tier: "high", delay: 10 * time.Minute},
		{pressure: 65, target: 1, tier: "elevated", delay: 15 * time.Minute},
	}
	for _, test := range tests {
		target, tier, delay := adaptivePressurePolicy(3, test.pressure)
		if target != test.target || tier != test.tier || delay != test.delay {
			t.Fatalf("pressure=%d target=%d tier=%s delay=%v", test.pressure, target, tier, delay)
		}
	}
}

func TestAdaptivePlanSeparatesDemandTargetAllowanceAndSupply(t *testing.T) {
	now := time.Date(2026, time.August, 10, 12, 0, 0, 0, time.UTC)
	settings := domain.DefaultSettings("standard", "quiet", "guarded_live", true)
	settings.AutoUpdateMode = "adaptive"
	settings.PreparedBatchLimit = 3
	schedule := ScheduleState{
		LastUIAccessAt:      now.Format(time.RFC3339Nano),
		LastSchedulerTickAt: now.Add(-6 * time.Minute).Format(time.RFC3339Nano),
	}
	signals := Signals{
		ConsumptionPace:    5 * time.Minute,
		ConsumptionSamples: 2,
		PreparationLead:    8 * time.Minute,
	}

	ready := BuildPlan(settings, schedule, adaptiveTestBatches(3), now, signals)
	if !ready.Eligible || ready.Target != 2 || ready.AllowanceLimit != 3 {
		t.Fatalf("ready plan=%+v", ready)
	}
	buffered := BuildPlan(settings, schedule, adaptiveTestBatches(3, 3), now, signals)
	if buffered.Eligible || !strings.Contains(buffered.Reason, "buffer ready") {
		t.Fatalf("buffered plan=%+v", buffered)
	}

	signals.GenerationAttempts = []time.Time{now.Add(-20 * time.Minute), now.Add(-10 * time.Minute), now.Add(-5 * time.Minute)}
	bounded := BuildPlan(settings, schedule, nil, now, signals)
	if bounded.Eligible || bounded.AllowanceUsed != 3 || !bounded.NextCheckAt.Equal(now.Add(10*time.Minute)) || bounded.Reason != "Bounded generation allowance reached" {
		t.Fatalf("bounded plan=%+v", bounded)
	}

	signals.SupplyBackoffUntil = now.Add(15 * time.Minute)
	cooled := BuildPlan(settings, schedule, nil, now, signals)
	if cooled.Eligible || !cooled.NextCheckAt.Equal(signals.SupplyBackoffUntil) || cooled.Reason != "Fresh-content supply is cooling down after an empty update" {
		t.Fatalf("cooled plan=%+v", cooled)
	}

	signals.SupplyBackoffUntil = time.Time{}
	signals.TechnicalBackoffUntil = now.Add(5 * time.Minute)
	technical := BuildPlan(settings, schedule, nil, now, signals)
	if technical.Eligible || !technical.NextCheckAt.Equal(signals.TechnicalBackoffUntil) || technical.Reason != "Previous update failed technically; waiting before retry" {
		t.Fatalf("technical plan=%+v", technical)
	}

	signals.TechnicalBackoffUntil = time.Time{}
	signals.GenerationAttempts = nil
	standby := BuildPlan(settings, ScheduleState{}, nil, now, signals)
	if !standby.Eligible || standby.RecentDemand || !standby.StandbyFloor || standby.Target != 1 || !standby.NextCheckAt.Equal(now) {
		t.Fatalf("standby plan=%+v", standby)
	}

	signals.ReplenishmentPressure = 50
	signals.LastOutcome = Outcome{CompletedAt: now.Add(-2 * time.Minute), Kind: "productive", ItemCount: 2}
	pressureBuffered := BuildPlan(settings, schedule, adaptiveTestBatches(3), now, signals)
	if pressureBuffered.Eligible || pressureBuffered.BaseTarget != 2 || pressureBuffered.Target != 1 || !strings.Contains(pressureBuffered.Reason, "buffer ready") {
		t.Fatalf("pressure-buffered plan=%+v", pressureBuffered)
	}
	pressureSpaced := BuildPlan(settings, schedule, nil, now, signals)
	if pressureSpaced.Eligible || pressureSpaced.PressureTier != "high" || !pressureSpaced.NextCheckAt.Equal(now.Add(8*time.Minute)) || pressureSpaced.Reason != "Replenishment pressure is spacing the next refill" {
		t.Fatalf("pressure-spaced plan=%+v", pressureSpaced)
	}
}
