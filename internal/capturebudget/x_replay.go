package capturebudget

import (
	"slices"
	"time"
)

// XInterval is the elapsed time of one X candidate evaluation.
type XInterval struct{ Start, End time.Time }

type XReplay struct {
	FollowUps, Positive, Negative, Unknown, Unclaimed int
	Decisions                                         []XDecision
}

type XDecision struct {
	Policy, Stage string
	ReserveMS     int64
	Sequence      int
	Risk          *ResolverRisk
	// Recorded suffix exposure, not a prediction of elapsed time saved.
	WaitMS, CaptureMS, WaitOverlapMS, CaptureOverlapMS int64
}

// ReplayX is offline only. Signals align with X commands, including failed
// attempts. A nil signal is unknown, including older positive-only logs.
func ReplayX(b Batch, signals []*bool, assessments map[string]bool, ai []XInterval) *XReplay {
	var xs []Command
	for _, c := range b.Commands {
		if c.Source == "x" {
			xs = append(xs, c)
		}
	}
	if len(xs) != len(signals) || len(xs) == 0 || assessments == nil || b.Start.IsZero() {
		return nil
	}
	for i, c := range xs {
		if c.Queued.Before(b.Start) || c.End.Before(c.Queued) || (i > 0 && c.Queued.Before(xs[i-1].End)) ||
			(!c.Claimed.IsZero() && (c.Claimed.Before(c.Queued) || c.Claimed.After(c.End))) {
			return nil
		}
	}
	ai = slices.Clone(ai)
	for _, a := range ai {
		if a.Start.IsZero() || a.End.Before(a.Start) {
			return nil
		}
	}
	slices.SortFunc(ai, func(a, b XInterval) int { return a.Start.Compare(b.Start) })
	out := &XReplay{FollowUps: len(xs) - 1}
	// Compare on exactly the same recorded opportunities. Once a policy
	// stops, later opportunities are unreachable for that policy.
	add := func(policy string, reserve int64) {
		decision := XDecision{Policy: policy, ReserveMS: reserve, Stage: "continue"}
		for i := 1; i < len(xs); i++ {
			negative := signals[i-1] != nil && !*signals[i-1]
			if policy != "combined" && !negative {
				continue
			}
			stage := "queue"
			if policy != "negative" {
				stage = forecastResolver(b.Start, xs[i-1:i+1], reserve, xEvaluationMS).Stage
				if stage == "continue" {
					continue
				}
			}
			decision.Stage, decision.Sequence = stage, i+1
			decision.Risk = resolverRisk(xs, i+1, assessments)
			for j := i; j < len(xs); j++ {
				c := xs[j]
				claim := c.Claimed
				if claim.IsZero() {
					claim = c.End
				}
				if j != i || stage != "claim" {
					decision.WaitMS += claim.Sub(c.Queued).Milliseconds()
					decision.WaitOverlapMS += overlapMS(ai, c.Queued, claim)
				}
				decision.CaptureMS += c.End.Sub(claim).Milliseconds()
				decision.CaptureOverlapMS += overlapMS(ai, claim, c.End)
			}
			break
		}
		out.Decisions = append(out.Decisions, decision)
	}
	for i, c := range xs[1:] {
		if c.Claimed.IsZero() {
			out.Unclaimed++
		}
		switch {
		case signals[i] == nil:
			out.Unknown++
		case *signals[i]:
			out.Positive++
		default:
			out.Negative++
		}
	}
	add("negative", 0)
	for _, reserve := range []int64{13000, 14000, 15000} {
		add("combined", reserve)
		add("combined_negative", reserve)
	}
	return out
}

// Count concurrent intervals once. The caller supplies sorted evaluations.
func overlapMS(ai []XInterval, start, end time.Time) int64 {
	var total time.Duration
	for _, a := range ai {
		if !a.Start.Before(end) {
			break
		}
		if a.Start.After(start) {
			start = a.Start
		}
		until := a.End
		if until.After(end) {
			until = end
		}
		if until.After(start) {
			total += until.Sub(start)
			start = until
		}
	}
	return total.Milliseconds()
}
