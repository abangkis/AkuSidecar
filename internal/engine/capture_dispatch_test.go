package engine

import (
	"context"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/collection/workerprotocol"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/reasoning"
)

type dispatchQuietBackend struct{ calls int }

func (b *dispatchQuietBackend) Capture(context.Context, domain.Source, map[string]any) (domain.Observation, error) {
	b.calls++
	return domain.Observation{}, &workerprotocol.CaptureError{Code: "target_unavailable", Message: "fixture unavailable"}
}

func TestBrowserDispatchRejectsStaleGenerationAndPreservesQuietClaim(t *testing.T) {
	ctx := context.Background()
	e, state := singleSourceEngine(t, reasoning.Deterministic{})
	owner := attachTestCapture(t, e)
	c := collection.NewBrowserCoordinator(owner, nil)
	backend := &dispatchQuietBackend{}
	c.SetBrowserCollector(owner.Snapshot().Generation, backend)
	e.AttachCollectionCoordinator(c)
	c.Request(collection.BackendHeadless)
	if s := c.Status(); s.Pending || s.Requested != "browser" || s.HeadlessAvailable {
		t.Fatalf("legacy request stalled Browser: %+v", s)
	}
	session, err := e.StartVisibleUpdate(ctx, "Quiet after rejected request")
	if err != nil {
		t.Fatal(err)
	}
	id := session.Runs[0].ID
	route, ok := c.WorkerRoute()
	if !ok || route.Collector != collection.BackendQuiet {
		t.Fatalf("route=%+v", route)
	}
	leases := owner.Snapshot().ActiveLeases
	stale := route
	stale.Generation++
	e.dispatchWorker(ctx, stale)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	e.stepCaptureDispatch(cancelled)
	run, err := state.GetRun(ctx, id)
	if err != nil || run.BridgeCommandStatus != "queued" || backend.calls != 0 || owner.Snapshot().ActiveLeases != leases {
		t.Fatalf("stale or cancelled dispatch changed the queue: status=%s calls=%d err=%v", run.BridgeCommandStatus, backend.calls, err)
	}
	e.stepCaptureDispatch(ctx)
	run, err = state.GetRun(ctx, id)
	if err != nil || run.Status != "failed" || backend.calls != 1 {
		t.Fatalf("Quiet dispatch: status=%s calls=%d err=%v", run.Status, backend.calls, err)
	}
	e.stepCaptureDispatch(ctx)
	if backend.calls != 1 {
		t.Fatal("terminal command was dispatched twice")
	}
	waitCaptureLeases(t, owner, 0)
}

func TestInternalDispatchLeavesBridgeAndReaderOnBrowser(t *testing.T) {
	ctx := context.Background()
	e, state := singleSourceEngine(t, reasoning.Deterministic{})
	owner := attachTestCapture(t, e)
	c := collection.NewBrowserCoordinator(owner, nil)
	e.AttachCollectionCoordinator(c)
	session, err := e.StartVisibleUpdate(ctx, "Bridge dispatch")
	if err != nil {
		t.Fatal(err)
	}
	defer e.CancelSession(ctx, session.ID)
	id := session.Runs[0].ID
	e.stepCaptureDispatch(ctx)
	run, err := state.GetRun(ctx, id)
	if err != nil || run.BridgeCommandStatus != "queued" {
		t.Fatalf("Bridge command changed: %s %v", run.BridgeCommandStatus, err)
	}
	if command, err := e.ClaimCommand(ctx, id, "bridge"); err != nil || command == nil {
		t.Fatalf("Bridge claim: %+v %v", command, err)
	}
	c.Request(collection.BackendHeadless)
	readerCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	lease, release, err := e.BorrowNativeReader(readerCtx)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	defer lease.Release()
	if lease.Driver() != "browser" || lease.Generation() != owner.Snapshot().Generation {
		t.Fatal("reader lost its Browser owner")
	}
}

type dispatchManualProbe struct {
	xManualRoute
	entered chan struct{}
}

func (p *dispatchManualProbe) step(ctx context.Context) {
	close(p.entered)
	<-ctx.Done()
}

func TestManualDispatchDrainsWithoutOrdinaryCoordinator(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e := &Engine{}
	probe := &dispatchManualProbe{entered: make(chan struct{})}
	e.xManual.route = probe
	done := e.StartCaptureDispatch(ctx)
	select {
	case <-probe.entered:
	case <-time.After(3 * time.Second):
		t.Fatal("manual route was not serviced")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("manual dispatch did not stop")
	}
}

type blockingDispatchBackend struct {
	entered chan struct{}
}

func (b blockingDispatchBackend) Capture(ctx context.Context, _ domain.Source, _ map[string]any) (domain.Observation, error) {
	close(b.entered)
	<-ctx.Done()
	return domain.Observation{}, ctx.Err()
}

func TestQuietDispatchShutdownDrainsLeaseWithoutFailingInterruptedRun(t *testing.T) {
	e, state := singleSourceEngine(t, reasoning.Deterministic{})
	owner := attachTestCapture(t, e)
	c := collection.NewBrowserCoordinator(owner, nil)
	backend := blockingDispatchBackend{entered: make(chan struct{})}
	c.SetBrowserCollector(owner.Snapshot().Generation, backend)
	e.AttachCollectionCoordinator(c)
	session, err := e.StartVisibleUpdate(context.Background(), "Quiet shutdown")
	if err != nil {
		t.Fatal(err)
	}
	defer e.CancelSession(context.Background(), session.ID)
	before := owner.Snapshot()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := e.StartCaptureDispatch(ctx)
	select {
	case <-backend.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("Quiet dispatch never reached the worker")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Quiet dispatch did not drain")
	}
	after := owner.Snapshot()
	if after.ActiveLeases != before.ActiveLeases || after.Generation != before.Generation {
		t.Fatalf("dispatch changed ownership after stop: before=%+v after=%+v", before, after)
	}
	run, err := state.GetRun(context.Background(), session.Runs[0].ID)
	if err != nil || run.Status != "waiting_for_bridge" || run.BridgeCommandStatus != "claimed" {
		t.Fatalf("interrupted run not preserved: run=%q command=%q err=%v", run.Status, run.BridgeCommandStatus, err)
	}
}
