//go:build !legacy_headless || without_legacy_headless

package main

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/collection/workerassets"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestWithoutLegacyHeadlessKeepsBrowserAvailable(t *testing.T) {
	owner, err := captureruntime.New(&diagnosticOperatorProcess{done: make(chan error), driver: "browser"})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Terminate()
	launcher := newLegacyHeadlessLauncher(workerassets.Paths{}, "", "", "", nil)
	coordinator := collection.NewCoordinator(owner, nil, launcher.validate)
	sources := []domain.Source{domain.SourceX}
	if err := coordinator.ValidateSelection("browser", sources); err != nil {
		t.Fatal(err)
	}
	if err := coordinator.ValidateSelection(collection.BackendHeadless, sources); !errors.Is(err, errLegacyHeadlessDisabled) {
		t.Fatalf("unexpected Headless selection result: %v", err)
	}
	status := coordinator.Status()
	if status.HeadlessAvailable || status.Effective != "browser" || status.State != captureruntime.Ready {
		t.Fatalf("unexpected runtime status: %+v", status)
	}
	if process, err := launcher.launch(context.Background()); process != nil || !errors.Is(err, errLegacyHeadlessDisabled) {
		t.Fatalf("unexpected launch result: %v, %v", process, err)
	}
}

func TestWithoutLegacyHeadlessSkipsWindowIdentity(t *testing.T) {
	launcher := newLegacyHeadlessLauncher(workerassets.Paths{}, "", "", "", nil)
	// Quiet handoff must not touch the window or its capture protocol.
	sample := launcher.identitySampler(nil, "")
	launcher.resetIdentity()
	sample(context.Background())
}

func TestSavedHeadlessRequestPreservesBrowserOwner(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		owner, err := captureruntime.New(&diagnosticOperatorProcess{done: make(chan error), driver: "browser"})
		if err != nil {
			t.Fatal(err)
		}
		defer owner.Terminate()
		launcher := newLegacyHeadlessLauncher(workerassets.Paths{}, "", "", "", nil)
		coordinator := collection.NewCoordinator(owner, nil, launcher.validate)
		before := coordinator.Status()
		// Startup restores the saved mode directly, without ValidateSelection.
		coordinator.Request(collection.BackendHeadless)
		ctx, cancel := context.WithCancel(context.Background())
		done := coordinator.StartWithDone(ctx)
		synctest.Wait()
		cancel()
		<-done
		after := coordinator.Status()
		if after.Failure != errLegacyHeadlessDisabled.Error() || after.Requested != collection.BackendHeadless ||
			after.Effective != "browser" || after.Generation != before.Generation || after.State != captureruntime.Ready {
			t.Fatalf("unexpected status after restoring Headless: %+v", after)
		}
	})
}
