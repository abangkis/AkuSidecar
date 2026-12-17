package capturebudget

import (
	"time"
)

// Admission runs inside the serialized browser claim. Pending commands have
// no charge. A peer without a claim retains its first opportunity.
func Admission(b Batch, source string, now time.Time) (Decision, error) {
	deny := func(reason string) (Decision, error) { return Decision{Source: source, Reason: reason}, nil }
	var settled []Command
	for _, c := range b.Commands {
		if c.Claimed.IsZero() {
			continue
		}
		if c.End.IsZero() {
			return deny("capture_active")
		}
		settled = append(settled, c)
	}
	b.End = now
	b.Commands = append(settled, Command{Source: source, Claimed: now, Queued: now, End: now})
	receipt, err := projectProfiles(b, protectedFloorMS)
	if err != nil {
		return Decision{}, err
	}
	if receipt.Intelligence != "fits" {
		return deny(receipt.Intelligence)
	}
	// Protect the remaining shared reserve. Exact exhaustion admits no new work.
	if b.Reasoning >= receipt.TokenLimit-max(receipt.Protected, b.Shared) {
		return deny("source_limit")
	}
	// The synthetic command models the next claim, not a completed return.
	d := receipt.Profiles[0].Decisions[len(settled)]
	d.ReturnedMS, d.ReturnedKeys = 0, 0
	return d, nil
}
