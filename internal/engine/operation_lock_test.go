package engine

import (
	"context"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/config"
)

// Existing fixtures can hold the gate directly. Production callers must name their operation.
func (m *operationLock) Lock()         { m.lockFor("fixture") }
func (m *operationLock) TryLock() bool { return m.tryLockFor("fixture") }

func TestSettingsLockConcurrentWaiters(t *testing.T) {
	var lock operationLock
	if !lock.tryLockFor("initial") || lock.tryLockFor("failed") {
		t.Fatal("unexpected TryLock result")
	}
	done := make(chan SettingsSaveTiming, 2)
	for range 2 {
		go func() {
			var timing SettingsSaveTiming
			lock.lockSettings(&timing)
			time.Sleep(time.Millisecond)
			lock.Unlock()
			done <- timing
		}()
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		lock.meta.Lock()
		queued := len(lock.waiting)
		lock.meta.Unlock()
		if queued == 2 {
			time.Sleep(time.Millisecond)
			break
		}
		if time.Now().After(deadline) {
			lock.Unlock()
			t.Fatal("missing waiters")
		}
		time.Sleep(time.Millisecond)
	}
	lock.Unlock()
	counts := map[int]int{}
	for range 2 {
		select {
		case result := <-done:
			if result.LockWait == nil || result.LockWait.Holder == "failed" {
				t.Fatal(result.LockWait)
			}
			counts[result.LockWait.Holds]++
		case <-time.After(3 * time.Second):
			t.Fatal("waiter did not exit")
		}
	}
	if counts[1] != 1 || counts[2] != 1 {
		t.Fatal(counts)
	}
}

type pausedReadiness struct {
	readinessTestProvider
	entered, resume chan struct{}
}

func (p *pausedReadiness) Preflight(ctx context.Context) error {
	close(p.entered)
	select {
	case <-p.resume:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestSettingsLockWaitForProviderReadiness(t *testing.T) {
	e, _ := readinessEngine(t, map[string]config.ProviderConfig{"codex-app-server": readinessProvider("", "codex-luna")}, "codex-app-server")
	provider := &pausedReadiness{entered: make(chan struct{}), resume: make(chan struct{})}
	e.provider = provider
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	settings, err := e.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ready := make(chan error, 1)
	go func() { _, err := e.ReasoningProviderReadiness(ctx); ready <- err }()
	select {
	case <-provider.entered:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	var timing SettingsSaveTiming
	done := make(chan error, 1)
	settings.PreparedBatchMaxAgeHours = 48
	go func() { _, err := e.SaveSettingsTimed(ctx, settings, &timing); done <- err }()
	for {
		e.operation.meta.Lock()
		queued := len(e.operation.waiting) > 0
		e.operation.meta.Unlock()
		if queued {
			break
		}
		if ctx.Err() != nil {
			t.Fatal(ctx.Err())
		}
		time.Sleep(time.Millisecond)
	}
	time.Sleep(10 * time.Millisecond)
	close(provider.resume)
	if err := <-ready; err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	w := timing.LockWait
	if w == nil || w.Holder != "ReasoningProviderReadiness" || w.Holds != 1 || w.OverlapMS < 1 || w.HoldMS < w.OverlapMS || timing.WaitMS < w.OverlapMS {
		t.Fatalf("wait %d ms: %+v", timing.WaitMS, w)
	}
	if _, err = e.SaveSettingsTimed(ctx, settings, &timing); err != nil || timing.LockWait != nil {
		t.Fatalf("uncontended: %+v, %v", timing, err)
	}
}

func TestSettingsLockDominantOverlap(t *testing.T) {
	now := time.Now()
	w := settingsWait{start: now}
	w.observe("first", now.Add(-time.Second), now.Add(5*time.Millisecond))
	w.observe("second", now.Add(6*time.Millisecond), now.Add(26*time.Millisecond))
	w.observe("third", now.Add(27*time.Millisecond), now.Add(30*time.Millisecond))
	if w.detail != (SettingsLockWait{Holder: "second", HoldMS: 20, OverlapMS: 20, Holds: 3}) {
		t.Fatal(w.detail)
	}
}
