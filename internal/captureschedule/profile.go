// Package captureschedule produces local, advisory capture decisions. It never
// queues work, grants a lease, or communicates with an adapter or provider.
package captureschedule

import (
	"slices"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Initial replay parameters, not production cutoffs. A new adapter builds
// its own history. A long outage or sparse history keeps the configured order.
const (
	Window     = 30
	MinSamples = 5
	MaxAge     = 7 * 24 * time.Hour
	FreshFor   = 24 * time.Hour
)

// Observation represents a terminal source run, not a post or an AI call.
type Observation struct {
	Completed                      time.Time
	Version                        string
	Failed, ReadinessFailed, Ready bool
	FirstMS                        int64
	FollowUpMS                     []int64
	Candidates                     int
	Keys                           int
	EvaluationMS                   int64
}

type Timing struct {
	Count           int
	MedianMS, P90MS int64
}

func timing(values []int64) Timing {
	n := len(values)
	if n == 0 {
		return Timing{}
	}
	slices.Sort(values)
	return Timing{Count: n, MedianMS: (values[(n-1)/2] + values[n/2]) / 2, P90MS: values[(9*n-1)/10]}
}

// Counters retain their denominators. Completed includes empty captures;
// failures only affect reliability. WithCandidates counts runs with assessed
// candidates, including ones that did not reach the Timeline. Evaluation is
// cumulative provider time per evaluated run, excluding queue and resolver.
type Profile struct {
	Source                                    domain.Source
	Version                                   string
	AsOf, LastSuccess, LastFailure            time.Time
	Completed, Failed, ReadinessFailed, Ready int
	WithCandidates, WithFollowUp              int
	First, FollowUp, Evaluation               Timing
	PeakBrowserMS                             int64
	PeakFirstMS, PeakFollowUpMS               int64
	PeakKeys                                  int
	// Newest usable Instagram runs first. Failures are not dry captures.
	InstagramProductive [8]bool
}

func (p Profile) Status(at time.Time) string {
	switch {
	case at.IsZero() || p.AsOf.IsZero() || p.AsOf.After(at):
		return "invalid_cutoff"
	case p.Completed+p.Failed == 0:
		return "empty"
	case !p.LastSuccess.IsZero() && at.Sub(p.LastSuccess) > FreshFor:
		return "stale"
	case p.Completed < MinSamples:
		return "insufficient"
	default:
		return "ready"
	}
}

// Summarize admits only observations known strictly before the decision.
// A readiness failure can precede adapter identification. Count it against
// source health but never use it as a timing or an empty capture.
func Summarize(source domain.Source, version string, before time.Time, samples []Observation) Profile {
	p := Profile{Source: source, Version: version, AsOf: before}
	ordered := slices.Clone(samples)
	slices.SortStableFunc(ordered, func(a, b Observation) int { return b.Completed.Compare(a.Completed) })
	var first, next, ai []int64
	for _, o := range ordered {
		if p.Completed+p.Failed >= Window {
			break
		}
		if o.Completed.IsZero() || !o.Completed.Before(before) || before.Sub(o.Completed) > MaxAge {
			continue
		}
		// Stop at a version transition, including on rollback. An anonymous
		// readiness failure from the previous deployment must not leak across.
		if o.Version != "" && o.Version != version {
			break
		}
		if o.Version == "" && !o.Failed {
			continue
		}
		if o.Failed {
			p.Failed++
			if o.ReadinessFailed {
				p.ReadinessFailed++
			}
			if p.LastFailure.IsZero() {
				p.LastFailure = o.Completed
			}
			continue
		}
		if version == "" || o.FirstMS <= 0 || o.EvaluationMS < 0 || o.Candidates < 0 {
			continue
		}
		if p.LastSuccess.IsZero() {
			p.LastSuccess = o.Completed
		}
		p.Completed++
		if o.Ready {
			if source == domain.SourceInstagram && p.Ready < len(p.InstagramProductive) {
				p.InstagramProductive[p.Ready] = o.Candidates > 0
			}
			p.Ready++
		}
		if o.Candidates > 0 {
			p.WithCandidates++
		}
		if o.EvaluationMS > 0 {
			ai = append(ai, o.EvaluationMS)
		}
		first = append(first, o.FirstMS)
		n := len(next)
		total := o.FirstMS
		p.PeakFirstMS = max(p.PeakFirstMS, o.FirstMS)
		for _, d := range o.FollowUpMS {
			if d > 0 {
				next = append(next, d)
				total += d
				p.PeakFollowUpMS = max(p.PeakFollowUpMS, d)
			}
		}
		p.PeakBrowserMS = max(p.PeakBrowserMS, total)
		p.PeakKeys = max(p.PeakKeys, o.Keys)
		if len(next) > n {
			p.WithFollowUp++
		}
	}
	p.First, p.FollowUp, p.Evaluation = timing(first), timing(next), timing(ai)
	return p
}
