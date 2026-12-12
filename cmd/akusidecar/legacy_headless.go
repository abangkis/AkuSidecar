//go:build legacy_headless && !without_legacy_headless

package main

import (
	"context"
	"encoding/json"
	"path/filepath"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/collection/headless"
	"github.com/abangkis/AkuSidecar/internal/collection/workerassets"
	"github.com/abangkis/AkuSidecar/internal/collection/workerdiagnostics"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/engine"
)

const legacyHeadlessEnabled = true

func configureLegacyHeadlessFailures(runtime *engine.Engine) {
	runtime.SetHeadlessFailureEnricher(headless.EnrichCaptureFailure)
}

type legacyHeadlessLauncher struct {
	options          headless.Options
	windowedIdentity json.RawMessage
}

func newLegacyHeadlessLauncher(paths workerassets.Paths, chrome, profile, profileDirectory string, diagnostics *workerdiagnostics.Diagnostics) *legacyHeadlessLauncher {
	options := headless.Options{
		Node:                    paths.Node,
		Worker:                  filepath.Join(filepath.Dir(paths.Node), "headless", "worker", "worker.mjs"),
		Pin:                     paths.Pin,
		BridgePath:              paths.BridgePath,
		Chrome:                  chrome,
		Profile:                 profile,
		ProfileDirectory:        profileDirectory,
		WindowedIdentitySources: []domain.Source{domain.SourceX},
		Diagnostics:             diagnostics,
	}
	return &legacyHeadlessLauncher{options: options}
}

func (l *legacyHeadlessLauncher) validate() error {
	return headless.Validate(l.options)
}

func (l *legacyHeadlessLauncher) launch(ctx context.Context) (captureruntime.Process, error) {
	options := l.options
	options.WindowedIdentity = l.windowedIdentity
	process, err := headless.Launch(ctx, options)
	if process == nil {
		return nil, err
	}
	// An init error can still leave a real process for the manager to retire.
	return process, err
}

func (l *legacyHeadlessLauncher) resetIdentity() {
	l.windowedIdentity = nil
}

// The manager serializes retirement and replacement. Sample each headed owner
// at most once, even if closing its host requires another handoff attempt.
func (l *legacyHeadlessLauncher) identitySampler(window *appshell.Window, hostURL string) func(context.Context) {
	sampled := false
	return func(ctx context.Context) {
		if sampled {
			return
		}
		sampled = true
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		l.windowedIdentity, _ = appshell.ReadWindowedIdentity(ctx, window.CaptureProtocol(), hostURL)
	}
}
