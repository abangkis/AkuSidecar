//go:build !legacy_headless || without_legacy_headless

package main

import (
	"context"
	"errors"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/collection/workerassets"
	"github.com/abangkis/AkuSidecar/internal/collection/workerdiagnostics"
	"github.com/abangkis/AkuSidecar/internal/engine"
)

const legacyHeadlessEnabled = false

var errLegacyHeadlessDisabled = errors.New("legacy Headless collection is unavailable in this build")

func configureLegacyHeadlessFailures(*engine.Engine) {}

// Keep the coordinator's validation gate even when legacy worker assets exist.
type legacyHeadlessLauncher struct{}

func newLegacyHeadlessLauncher(workerassets.Paths, string, string, string, *workerdiagnostics.Diagnostics) *legacyHeadlessLauncher {
	return &legacyHeadlessLauncher{}
}

func (*legacyHeadlessLauncher) validate() error {
	return errLegacyHeadlessDisabled
}

func (*legacyHeadlessLauncher) launch(context.Context) (captureruntime.Process, error) {
	return nil, errLegacyHeadlessDisabled
}

func (*legacyHeadlessLauncher) resetIdentity() {}

func (*legacyHeadlessLauncher) identitySampler(*appshell.Window, string) func(context.Context) {
	return func(context.Context) {}
}
