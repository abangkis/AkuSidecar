package adaptiveupdate

import "time"

type ScheduleState struct {
	LastUIAccessAt      string
	LastAttemptAt       string
	LastSuccessAt       string
	LastQueueVacancyAt  string
	LastSchedulerTickAt string
}

type Outcome struct {
	CompletedAt   time.Time
	Kind          string
	Trigger       string
	Delivery      string
	ItemCount     int
	TotalRuns     int
	CompletedRuns int
	FailedRuns    int
	CancelledRuns int
}

type Signals struct {
	ConsumptionPace       time.Duration
	ConsumptionSamples    int
	PreparationLead       time.Duration
	LastRevealAt          time.Time
	GenerationAttempts    []time.Time
	LastYieldItems        int
	EmptyYieldStreak      int
	SupplyBackoffUntil    time.Time
	LastOutcome           Outcome
	TechnicalStreak       int
	TechnicalBackoffUntil time.Time
	ReplenishmentPressure int
	PressureFromReveals   int
	PressureFromUpdates   int
	PressureFromYield     int
}
