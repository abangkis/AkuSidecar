package capturebudget

import "time"

// Frozen before rollout from 52 prepared New batches on 2026-12-22.
// Estimate spacing from the PREVIOUS completion, not from the next enqueue.
// The observed 4301 ms browser median is below X's 5000 ms minimum.
const (
	xSpacingMS    int64 = 9857
	xCaptureMS    int64 = 5000
	xEvaluationMS int64 = 11305
)

// ResolverShadow is retrospective. No event text, evidence keys or IDs leave
// the projection. Each policy stops once, even if the real stream continued.
type ResolverShadow struct {
	Version      int                `json:"version"`
	FollowUps    int                `json:"followUps"`
	SpacingMS    int64              `json:"spacingMs"`
	CaptureMS    int64              `json:"captureMs"`
	EvaluationMS int64              `json:"evaluationMs"`
	Decisions    []ResolverDecision `json:"decisions"`
}

type ResolverDecision struct {
	Policy      string        `json:"policy"`
	ReserveMS   int64         `json:"reserveMs"`
	Stage       string        `json:"stage"` // continue, queue or claim
	Sequence    int           `json:"sequence,omitempty"`
	ElapsedMS   int64         `json:"elapsedMs,omitempty"`
	WaitMS      int64         `json:"waitMs,omitempty"`
	RemainingMS int64         `json:"remainingMs"` // signed headroom after forecast, before reserve
	Risk        *ResolverRisk `json:"risk,omitempty"`
}

type ResolverRisk struct {
	Evaluated int `json:"evaluated"`
	Selected  int `json:"selected"`
	Unmatched int `json:"unmatched"`
}

// ProjectResolver uses only timestamps available at each decision point.
// Assessments are read afterwards to score the suffix that would be lost.
// A nil assessment map means the outcome was not measurable (e.g. failed X).
func ProjectResolver(b Batch, assessments map[string]bool) *ResolverShadow {
	var commands []Command
	for _, c := range b.Commands {
		if c.Source == "x" {
			commands = append(commands, c)
		}
	}
	if len(commands) == 0 || b.Start.IsZero() {
		return nil
	}
	out := &ResolverShadow{Version: 1, FollowUps: len(commands) - 1, SpacingMS: xSpacingMS, CaptureMS: xCaptureMS, EvaluationMS: xEvaluationMS}
	if len(commands) == 1 {
		return out
	}
	for i, c := range commands[1:] {
		prev := commands[i]
		if prev.End.IsZero() || c.Queued.Before(prev.End) || c.Queued.Before(b.Start) || (!c.Claimed.IsZero() && c.Claimed.Before(c.Queued)) {
			return nil
		}
	}
	add := func(policy string, reserve, eval int64) {
		decision := forecastResolver(b.Start, commands, reserve, eval)
		decision.Policy = policy
		decision.ReserveMS = reserve
		if decision.Sequence > 0 && assessments != nil {
			decision.Risk = resolverRisk(commands, decision.Sequence, assessments)
		}
		out.Decisions = append(out.Decisions, decision)
	}
	add("p2", 0, xEvaluationMS)
	for _, reserve := range []int64{13000, 14000, 15000} {
		add("p1", reserve, 0)
		add("combined", reserve, xEvaluationMS)
	}
	return out
}

func forecastResolver(start time.Time, commands []Command, reserve, evaluation int64) ResolverDecision {
	var d ResolverDecision
	for i, c := range commands[1:] {
		elapsed := c.Queued.Sub(start).Milliseconds()
		wait := max(int64(0), xSpacingMS-c.Queued.Sub(commands[i].End).Milliseconds())
		remaining := AIWindowMS - elapsed - wait - xCaptureMS - evaluation
		if remaining < reserve {
			return ResolverDecision{Stage: "queue", Sequence: i + 2, ElapsedMS: elapsed, WaitMS: wait, RemainingMS: remaining}
		}
		if !c.Claimed.IsZero() {
			elapsed = c.Claimed.Sub(start).Milliseconds()
			remaining = AIWindowMS - elapsed - xCaptureMS - evaluation
			if remaining < reserve {
				return ResolverDecision{Stage: "claim", Sequence: i + 2, ElapsedMS: elapsed, RemainingMS: remaining}
			}
		}
		d = ResolverDecision{Stage: "continue", RemainingMS: remaining}
	}
	return d
}

func resolverRisk(commands []Command, stop int, assessments map[string]bool) *ResolverRisk {
	first := map[string]int{}
	for i, c := range commands {
		for _, key := range c.Keys {
			if key != "" && first[key] == 0 {
				first[key] = i + 1
			}
		}
	}
	risk := &ResolverRisk{}
	for key, selected := range assessments {
		switch {
		case first[key] == 0:
			risk.Unmatched++
		case first[key] >= stop:
			risk.Evaluated++
			if selected {
				risk.Selected++
			}
		}
	}
	return risk
}
