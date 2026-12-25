package engine

import (
	"context"
	"errors"
	"time"

	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
)

// autoUpdateLifecycle owns the start-once handle and an immutable wake channel.
// Engine.mu protects start/cancel state. Notifications use the channel directly
// so producers retain their existing lock scopes and nonblocking behavior.
type autoUpdateLifecycle struct {
	cancel context.CancelFunc
	wake   chan struct{}
}

func newAutoUpdateLifecycle() autoUpdateLifecycle {
	return autoUpdateLifecycle{wake: make(chan struct{}, 1)}
}

// hasStarted remains true after cancellation: this is an admission fact, not a
// running-status projection, and is also consumed by the maintenance guard.
func (s *autoUpdateLifecycle) hasStarted() bool { return s.cancel != nil }

func (s *autoUpdateLifecycle) startOnce() (context.Context, bool) {
	if s.hasStarted() {
		return nil, false
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	return ctx, true
}

func (s *autoUpdateLifecycle) stop() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *autoUpdateLifecycle) notify() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (e *Engine) StartAutoUpdateScheduler() {
	e.mu.Lock()
	ctx, started := e.scheduler.startOnce()
	if !started {
		e.mu.Unlock()
		return
	}
	e.mu.Unlock()
	go e.autoUpdateLoop(ctx)
}

func (e *Engine) autoUpdateLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	e.autoUpdateLoopOnTicks(ctx, ticker.C)
}

// The private tick-channel seam permits accountless loop tests without changing
// the production ticker, cancellation select or introducing a drain contract.
func (e *Engine) autoUpdateLoopOnTicks(ctx context.Context, ticks <-chan time.Time) {
	e.runScheduledUpdates(ctx, ticks, newResumeGate(systemSleepTotal, systemInternetReady))
}

func (e *Engine) runScheduledUpdates(ctx context.Context, ticks <-chan time.Time, gate *resumeGate) {
	var recheck <-chan time.Time
	var deferredAt time.Time
	var timer *time.Timer
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for {
		recoverCommands := true
		select {
		case <-ctx.Done():
			return
		case <-ticks:
		case <-e.scheduler.wake:
		case <-recheck:
			recoverCommands = false
		}
		// Recovery must also run when the Bridge is silent or Auto Update is disabled.
		if recoverCommands {
			if err := e.recoverExpiredBridgeCommands(ctx, time.Now()); err != nil {
				operational.Problem(e.logger, "auto_update", "recover_expired_command", "failed", err, "")
			}
		}
		now := time.Now()
		delay, reason := gate.check(now)
		if delay > 0 {
			if timer == nil {
				timer = time.NewTimer(delay)
			} else {
				timer.Reset(delay)
			}
			if recheck == nil {
				deferredAt = now
				operational.Report(e.logger, "auto_update", "schedule", "deferred", operational.Fields{"gate": "system_resume"})
			}
			recheck = timer.C
			continue
		}
		if recheck != nil {
			timer.Stop()
			recheck = nil
			operational.Report(e.logger, "auto_update", "schedule", "resumed", operational.Fields{
				"gate": "system_resume", "reason": reason, "waitMs": now.Sub(deferredAt).Milliseconds(),
			})
		}
		if ctx.Err() != nil {
			return
		}
		if err := e.maybeStartAutoUpdate(ctx); errors.Is(err, errAutoUpdateDisabled) {
			operational.Report(e.logger, "auto_update", "schedule", "deferred", operational.Fields{"gate": "disabled"})
		} else if err != nil {
			operational.Problem(e.logger, "auto_update", "schedule", "deferred", err, "")
		}
	}
}
