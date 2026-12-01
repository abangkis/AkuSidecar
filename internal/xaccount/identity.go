// Package xaccount identifies the active X account and compares evidence from two browser contexts.
package xaccount

import (
	"context"
	"regexp"

	"github.com/abangkis/AkuSidecar/internal/appshell"
)

// Probe inspects one attached Home target. The same implementation may run
// concurrently on the reader and collector. It must honor ctx.
type Probe func(ctx context.Context, pipe appshell.CaptureProtocol, sessionID string) Observation

// Observation exposes only a diagnostic state. The stable ID stays in memory.
type Observation struct {
	State string
	id    string
}

var accountID = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)

// Identified records a stable ID obtained from the target's authenticated account.
func Identified(id string) Observation {
	if !accountID.MatchString(id) {
		return Observation{State: "home_identity_unavailable"}
	}
	return Observation{State: "identified", id: id}
}

func (o Observation) IsIdentified() bool {
	return o.State == "identified" && o.id != ""
}

func Compare(reader, collector Observation) string {
	if !reader.IsIdentified() || !collector.IsIdentified() {
		return "unverified"
	}
	if reader.id != collector.id {
		return "account_mismatch"
	}
	return "verified"
}
