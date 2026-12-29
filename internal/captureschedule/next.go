package captureschedule

import (
	"slices"
	"time"

	"github.com/abangkis/AkuSidecar/internal/batchbehavior"
	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Offer describes an initial opportunity or an actual adapter request.
// Permission and pacing come from the host. A prediction never creates work.
type Offer struct {
	Request   capturebudget.ClaimRequest
	Permitted bool
	Pacing    batchbehavior.Decision
}

// Snapshot is replaced after each observation or change in eligibility.
// AIAvailableAt is an estimate only when all provider slots are busy. A zero
// value means ready. It must never contain a future observed completion.
type Snapshot struct {
	Now             time.Time
	Budget          capturebudget.Batch
	Offers          []Offer
	AIAvailableAt   time.Time
	ExpectedSpacing time.Duration
}

type Assessment struct {
	Source                                     domain.Source
	Seq                                        int
	State, History                             string
	CaptureMS, P90MS, AIWorkMS, FollowUpWorkMS int64
}

type Decision struct {
	Source      domain.Source
	Reason      string
	RecheckAt   time.Time
	Assessments []Assessment
}

// Next returns one recommendation, never an executable order. The real
// dispatcher must independently recheck all gates and claim atomically.
func Next(s Snapshot, profiles map[domain.Source]Profile) Decision {
	var d Decision
	if s.Now.IsZero() || s.Budget.Start.IsZero() || s.Now.Before(s.Budget.Start) || s.ExpectedSpacing < 0 {
		return Decision{Reason: "invalid_snapshot"}
	}
	if !s.Now.Before(s.Budget.Start.Add(time.Duration(capturebudget.DeadlineMS) * time.Millisecond)) {
		return Decision{Reason: "deadline"}
	}
	claims := map[string]int{}
	for _, c := range s.Budget.Commands {
		if c.Claimed.IsZero() {
			continue
		}
		if c.End.IsZero() {
			return Decision{Reason: "capture_active"}
		}
		if c.End.After(s.Now) {
			return Decision{Reason: "invalid_snapshot"}
		}
		claims[c.Source]++
	}
	offered := map[string]Offer{}
	for _, o := range s.Offers {
		key := o.Request.Source
		if _, seen := offered[key]; seen || !slices.Contains(s.Budget.Sources, key) || !domain.SupportsAdapterDelivery(domain.Source(key)) {
			return Decision{Reason: "invalid_offers"}
		}
		offered[key] = o
	}
	// Stable iteration is important for ties, cold starts, and replay.
	var ready []Assessment
	pendingFirst := false
	for _, key := range s.Budget.Sources {
		o, found := offered[key]
		if !found {
			continue
		}
		a := assess(s, o, claims[key], profiles[domain.Source(key)])
		d.Assessments = append(d.Assessments, a)
		switch a.State {
		case "capture_spacing", "temporary_backoff":
			if d.RecheckAt.IsZero() || o.Pacing.NotBefore.Before(d.RecheckAt) {
				d.RecheckAt = o.Pacing.NotBefore
			}
			pendingFirst = pendingFirst || a.Seq == 1
		case "eligible":
			ready = append(ready, a)
		}
	}
	if len(ready) == 0 {
		d.Reason = "no_eligible_work"
		if !d.RecheckAt.IsZero() {
			d.Reason = "wait_for_pacing"
		}
		return d
	}
	// Preserve each source's first opportunity. Among continuations, avoid
	// indefinitely favoring a single adapter that keeps offering more work.
	minSeq := ready[0].Seq
	for _, a := range ready {
		minSeq = min(minSeq, a.Seq)
	}
	ready = slices.DeleteFunc(ready, func(a Assessment) bool { return a.Seq != minSeq })
	// A short-looking capture with a warm profile must not displace a
	// first opportunity whose duration we cannot estimate yet.
	if len(ready) > 1 && slices.ContainsFunc(ready, func(a Assessment) bool { return a.History != "ready" }) {
		d.Reason = "history_fallback"
		if pendingFirst && minSeq > 1 {
			d.Reason = "protect_first_opportunity"
		} else {
			d.Source = ready[0].Source
		}
		return d
	}
	if !d.RecheckAt.IsZero() {
		gap := d.RecheckAt.Sub(s.Now).Milliseconds()
		var fits []Assessment
		for _, a := range ready {
			if a.History == "ready" && a.P90MS > 0 && a.P90MS <= gap {
				fits = append(fits, a)
			}
		}
		if len(fits) == 0 && pendingFirst && minSeq > 1 {
			d.Reason = "protect_first_opportunity"
			return d
		}
		if len(fits) > 0 && (len(fits) < len(ready) || len(fits) == 1) {
			ready = fits
			d.Reason = "fits_gap"
		}
	}
	d.Source = ready[0].Source
	if len(ready) == 1 {
		if d.Reason == "" {
			d.Reason = "next_opportunity"
		}
		return d
	}
	// With at most three v2 adapters, compare all remaining orders without
	// persisting a plan or guessing which continuations will be requested.
	busyMS := max(int64(0), s.AIAvailableAt.Sub(s.Now).Milliseconds())
	best := int64(1<<63 - 1)
	for _, a := range ready {
		cost := finish(ready, a.Source, busyMS)
		if cost < best {
			d.Source, best = a.Source, cost
		}
	}
	if d.Reason == "" {
		d.Reason = "configured_order"
		if d.Source != ready[0].Source {
			d.Reason = "overlap"
		}
	}
	return d
}

func assess(s Snapshot, o Offer, claims int, p Profile) Assessment {
	r := o.Request
	a := Assessment{Source: domain.Source(r.Source), Seq: r.Delivery.Seq}
	if !o.Permitted {
		a.State = "not_permitted"
		return a
	}
	if r.Grant == nil || r.Delivery.Final || a.Seq != claims+1 {
		a.State = "invalid_offer"
		return a
	}
	at := s.Now
	if !o.Pacing.Allowed || o.Pacing.NotBefore.After(s.Now) {
		if !o.Pacing.NotBefore.After(s.Now) || (o.Pacing.Reason != "capture_spacing" && o.Pacing.Reason != "temporary_backoff") {
			a.State = "not_ready"
			return a
		}
		at = o.Pacing.NotBefore
	}
	// A timed hint is only useful if a claim could still fit then.
	grant, err := s.Budget.Claim(r, at)
	if err != nil {
		a.State = "invalid_budget"
		return a
	}
	if grant.Reason != "fits" {
		a.State = grant.Reason
		return a
	}
	if at.After(s.Now) {
		a.State = o.Pacing.Reason
		return a
	}
	a.State = "eligible"
	a.History = p.Status(s.Now)
	descriptor, _ := domain.SourceByID(a.Source)
	if p.Source != a.Source || p.Version != descriptor.AdapterVersion || p.AsOf.After(s.Budget.Start) {
		a.History = "incompatible"
	}
	if a.History != "ready" {
		return a
	}
	timing := p.First
	if a.Seq > 1 {
		timing = p.FollowUp
	}
	if timing.Count == 0 || p.LastFailure.After(p.LastSuccess) || p.Ready == 0 {
		a.History = "uncertain"
		return a
	}
	a.CaptureMS = min(timing.MedianMS, grant.GrantMS)
	a.P90MS = timing.P90MS
	if a.Seq == 1 {
		// Run-level estimates apply once. Don't charge the same
		// progressive evaluation again on each additional frame.
		n := int64(p.Completed + p.Failed)
		a.AIWorkMS = p.Evaluation.MedianMS * int64(min(p.WithCandidates, p.Evaluation.Count)) / n
		nextMS := s.ExpectedSpacing.Milliseconds() + p.FollowUp.MedianMS
		if grant.GrantMS >= a.CaptureMS+p.FollowUp.MedianMS && r.Grant.Deadline-s.Now.UnixMilli() >= a.CaptureMS+nextMS {
			a.FollowUpWorkMS = nextMS * int64(p.WithFollowUp) / n
		}
	}
	return a
}

// Estimate the critical path for a fixed first source. Captures serialize.
// Candidate evaluation and a possible follow-up wait can overlap. Neither
// authorizes issuing a follow-up. All estimates are relative to this decision.
func finish(ready []Assessment, first domain.Source, busyMS int64) int64 {
	var chosen Assessment
	var others []Assessment
	for _, a := range ready {
		if a.Source == first {
			chosen = a
		} else {
			others = append(others, a)
		}
	}
	cost := func() int64 {
		var browser, end int64
		for _, a := range append([]Assessment{chosen}, others...) {
			browser += a.CaptureMS
			end = max(end, browser+a.FollowUpWorkMS)
			if a.AIWorkMS > 0 {
				end = max(end, max(busyMS, browser)+a.AIWorkMS)
			}
		}
		return end
	}
	best := cost()
	if len(others) == 2 {
		others[0], others[1] = others[1], others[0]
		best = min(best, cost())
	}
	return best
}
