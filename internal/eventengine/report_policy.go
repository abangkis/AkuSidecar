package eventengine

import (
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// The version belongs to the original session, including later Inbox restores.
type reportPolicy struct {
	guarded          bool
	expectComparison bool
}

func claimKey(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// Only a proposed automatic collapse needs this additional check. Retain
// explicit corrections and deterministic native replays in the host.
func unsafeDuplicate(c domain.SemanticCandidate, proposed, target domain.SemanticEvent, accepted map[string]bool) bool {
	if disjointWindows(proposed, target) {
		return true
	}
	switch c.Item.KnowledgeDelta {
	case "material_update", "contradiction", "new_consequence":
		// The source assessment can rediscover an already recorded development.
		// Do not use approximate text similarity to dismiss a conflicting claim.
		key := claimKey(c.WhatChanged)
		if key == "" {
			return true
		}
		if key == claimKey(target.CanonicalClaim) || accepted[key] {
			return false
		}
		for _, delta := range target.KnownDeltas {
			if key == claimKey(delta.Claim) {
				return false
			}
		}
		return true
	}
	return false
}

// Publication dates alone cannot establish that two occurrences differ.
func disjointWindows(a, b domain.SemanticEvent) bool {
	window := func(e domain.SemanticEvent) (time.Time, time.Time, bool) {
		if e.EventStart == nil || e.EventEnd == nil {
			return time.Time{}, time.Time{}, false
		}
		start, err1 := time.Parse(time.RFC3339, *e.EventStart)
		end, err2 := time.Parse(time.RFC3339, *e.EventEnd)
		return start, end, err1 == nil && err2 == nil && !end.Before(start)
	}
	startA, endA, okA := window(a)
	startB, endB, okB := window(b)
	return okA && okB && (endA.Before(startB) || endB.Before(startA))
}
