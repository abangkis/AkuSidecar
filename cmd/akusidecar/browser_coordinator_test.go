package main

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestBrowserCoordinatorRejectsHeadlessSelection(t *testing.T) {
	owner, err := captureruntime.New(&diagnosticOperatorProcess{done: make(chan error), driver: "browser"})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Terminate()
	coordinator := collection.NewBrowserCoordinator(owner, nil)
	sources := []domain.Source{domain.SourceX}
	if err := coordinator.ValidateSelection("browser", sources); err != nil {
		t.Fatal(err)
	}
	if err := coordinator.ValidateSelection(collection.BackendHeadless, sources); !errors.Is(err, collection.ErrHeadlessUnavailable) {
		t.Fatalf("unexpected Headless selection result: %v", err)
	}
	status := coordinator.Status()
	if status.HeadlessAvailable || status.Effective != "browser" || status.State != captureruntime.Ready {
		t.Fatalf("unexpected runtime status: %+v", status)
	}
}

func TestDirectHeadlessRequestPreservesBrowserOwner(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		owner, err := captureruntime.New(&diagnosticOperatorProcess{done: make(chan error), driver: "browser"})
		if err != nil {
			t.Fatal(err)
		}
		defer owner.Terminate()
		coordinator := collection.NewBrowserCoordinator(owner, nil)
		before := coordinator.Status()
		// A direct request bypasses startup recovery and ValidateSelection.
		coordinator.Request(collection.BackendHeadless)
		ctx, cancel := context.WithCancel(context.Background())
		done := coordinator.StartWithDone(ctx)
		synctest.Wait()
		cancel()
		<-done
		after := coordinator.Status()
		if after.Failure != collection.ErrHeadlessUnavailable.Error() || after.Requested != before.Requested || after.Pending ||
			after.Effective != "browser" || after.Generation != before.Generation || after.State != captureruntime.Ready {
			t.Fatalf("rejected request changed Browser ownership: %+v", after)
		}
	})
}
