package engine

import (
	"context"
	"time"

	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
)

// StartCaptureDispatch services manual work, recovery and internal capture.
// Bridge continues to poll its own commands. Cancellation stops new admissions.
func (e *Engine) StartCaptureDispatch(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				e.stepCaptureDispatch(ctx)
			}
		}
	}()
	return done
}

func (e *Engine) stepCaptureDispatch(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	// Manual X uses its own owner, even when ordinary capture has no worker.
	e.stepXManual(ctx)
	if ctx.Err() != nil || e.collectionRuntime == nil || e.captureOwner == nil {
		return
	}
	e.releaseTerminalCaptureSessions(ctx)
	if e.collectionRuntime.Status().NativeReaderOnly {
		return
	}
	e.processHybridBrowserMediaRecaptures(ctx)
	if active, err := e.store.ActiveSessionSummary(ctx); err == nil && active != nil && hybridCollectionSession(*active) {
		if _, err := e.startNext(ctx, active.ID); err != nil {
			operational.Problem(e.logger, "capture_recovery", "retry_admission", "deferred", err, active.ID)
		}
	}
	// Recovery can change ownership. Select the route after recovery and pin
	// that exact generation before claiming a durable command.
	route, ok := e.collectionRuntime.WorkerRoute()
	if ok && ctx.Err() == nil {
		e.dispatchWorker(ctx, route)
	}
}

func (e *Engine) dispatchWorker(ctx context.Context, route collection.WorkerRoute) {
	if ctx.Err() != nil || !e.beginFixtureCaptureStep() {
		return
	}
	defer e.endFixtureCaptureStep()
	id, err := e.ordinaryPendingRun(ctx, route.Collector)
	if err != nil {
		return
	}
	var recaptures []string
	if id == "" {
		recaptures = e.queuedInternalMediaRecaptures(ctx, route.Collector)
		if len(recaptures) == 0 {
			return
		}
	}
	lease, err := e.acquireCaptureLease()
	if err != nil || lease == nil {
		return
	}
	defer lease.Release()
	if ctx.Err() != nil || lease.Driver() != route.Driver || lease.Generation() != route.Generation {
		return
	}
	if id == "" {
		e.captureInternalMediaRecapture(ctx, recaptures, route.Driver, route.Collector, route.WorkerID)
		return
	}
	command, err := e.claimCommandForCollector(ctx, id, route.WorkerID, route.Driver, route.Collector)
	if err != nil || command == nil {
		return
	}
	run, err := e.store.GetRun(ctx, id)
	if err != nil || ctx.Err() != nil {
		return
	}
	observation, err := e.captureForCollector(ctx, run.Source, command.Payload, route.Collector)
	if ctx.Err() != nil {
		return
	}
	if err == nil {
		_, err = e.AcceptObservation(ctx, command.ID, id, observation)
	}
	if err != nil && ctx.Err() == nil {
		_, _ = e.FailCommand(ctx, command.ID, id, e.classifyCaptureFailure(err, route.Collector, run.Source, id))
	}
}
