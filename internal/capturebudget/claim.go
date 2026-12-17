package capturebudget

import (
	"errors"
	"time"
)

// ClaimRequest contains policy inputs, never DOM or navigation state.
// A compatibility caller can cap a single command without a v2 grant.
type ClaimRequest struct {
	Source    string
	MinimumMS int64
	TimeoutMS int64
	Grant     *Grant
	Delivery  Delivery
}

// Claim computes incremental authority at dispatch. The caller serializes
// claims and persists the result atomically with its command. Replaying the
// durable command ledger settles actual use once, including failed work.
func (b Batch) Claim(req ClaimRequest, now time.Time) (Decision, error) {
	d, err := Admission(b, req.Source, now)
	if err != nil || d.Reason != "fits" {
		return d, err
	}
	deny := func(reason string) (Decision, error) { return Decision{Source: req.Source, Reason: reason}, nil }
	if req.MinimumMS < 0 {
		return Decision{}, errors.New("invalid minimum capture duration")
	}
	if req.Grant == nil {
		if req.TimeoutMS <= 0 || req.TimeoutMS < req.MinimumMS || d.GrantMS < req.MinimumMS {
			return deny("insufficient_capture_window")
		}
		d.GrantMS = min(d.GrantMS, req.TimeoutMS)
		return d, nil
	}
	g, delivery := req.Grant, req.Delivery
	if !g.validFor(req.Source) || delivery.Seq < 1 || delivery.UsedMS < 0 || delivery.UsedKeys < 0 || req.TimeoutMS != 0 {
		return Decision{}, errors.New("invalid queued adapter envelope")
	}
	if g.Deadline <= now.UnixMilli() {
		return deny("deadline")
	}
	// A low adapter counter cannot refill the original grant. A higher one
	// tightens this grant only, never the shared ledger for other sources.
	var measured int64
	for _, c := range b.Commands {
		if c.Source == req.Source && !c.Claimed.IsZero() {
			measured += c.End.Sub(c.Claimed).Milliseconds()
		}
	}
	d.GrantMS = min(d.GrantMS, g.Browser-max(measured, delivery.UsedMS), g.Deadline-now.UnixMilli())
	d.GrantKeys = min(d.GrantKeys, g.Keys-delivery.UsedKeys)
	switch {
	case d.GrantMS <= 0:
		return deny("browser_limit")
	case d.GrantMS < req.MinimumMS:
		return deny("insufficient_capture_window")
	case d.GrantKeys <= 0:
		return deny("key_limit")
	}
	return d, nil
}
