package engine

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestResumeGate(t *testing.T) {
	var total time.Duration
	valid, online := true, true
	calls := 0
	gate := newResumeGate(func() (time.Duration, bool) { return total, valid }, func() bool { calls++; return online })
	start := time.Now()
	check := func(second int, delay time.Duration, want string) {
		t.Helper()
		got, reason := gate.check(start.Add(time.Duration(second) * time.Second))
		if got != delay || reason != want {
			t.Fatalf("second %d: got %v %q, want %v %q", second, got, reason, delay, want)
		}
	}
	check(0, 0, "")
	total += 30 * time.Millisecond
	check(300, 0, "") // A long scheduler gap alone is not sleep.
	total += time.Hour
	check(301, resumeGrace, "settling")
	check(305, time.Second, "settling")
	if calls != 0 {
		t.Fatal("queried a stale pre-resume hint")
	}
	check(306, time.Second, "checking")
	online = false
	check(307, time.Second, "checking")
	online = true
	check(308, time.Second, "checking")
	check(309, time.Second, "checking")
	check(310, 0, "ready")
	check(311, 0, "")
	total += time.Minute
	check(312, resumeGrace, "settling")
	valid = false
	online = false
	check(317, time.Second, "checking")
	check(331, time.Second, "checking")
	check(332, 0, "limit")
	check(333, 0, "")
}

func TestResumeGateUnavailableAndRepeatedSleep(t *testing.T) {
	var total time.Duration
	valid := false
	g := newResumeGate(func() (time.Duration, bool) { return total, valid }, func() bool { return true })
	now := time.Now()
	if d, _ := g.check(now); d != 0 {
		t.Fatal("missing sleep counter delayed scheduler")
	}
	valid = true
	total = time.Hour
	if d, _ := g.check(now); d != 0 {
		t.Fatal("first valid sample treated as resume")
	}
	for i := 1; i <= 2; i++ {
		total += time.Minute
		if d, _ := g.check(now.Add(time.Duration(i) * time.Minute)); d != resumeGrace {
			t.Fatal("resume did not restart grace")
		}
	}
}

func TestSchedulerResumeRecoversCommandsAndRechecksWithoutNewTick(t *testing.T) {
	e, state := testEngineWithClock(t, &mutableEngineClock{now: time.Now().Add(-10 * time.Minute)})
	ctx, cancel := context.WithCancel(context.Background())
	e.RecordHeartbeat(ExpectedHeartbeat())
	session, err := e.StartVisibleUpdate(ctx, "expired during sleep")
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	gate := newResumeGate(func() (time.Duration, bool) { return 0, true }, func() bool { return true })
	// Start in the stability window so the next probe needs only one second.
	gate.since = time.Now().Add(-resumeGrace)
	gate.onlineSince = time.Now().Add(-time.Second)
	events := make(chan string, 4)
	e.logger = schedulerLogFunc(func(format string, args ...any) {
		line := fmt.Sprintf(format, args...)
		if row, ok := findActivity(line, "auto_update", "schedule", "deferred"); ok && row.Detail["gate"] == "system_resume" {
			current, err := state.GetSession(ctx, session.ID)
			if err == nil && len(current.Runs) > 0 && current.Runs[0].Error != nil && current.Runs[0].Error.Code == "capture_dispatch_timeout" {
				events <- "recovered"
			}
		}
		if row, ok := findActivity(line, "auto_update", "schedule", "resumed"); ok && row.Detail["reason"] == "ready" {
			events <- "ready"
		}
	})
	done := make(chan struct{})
	go func() { defer close(done); e.runScheduledUpdates(ctx, nil, gate) }()
	defer func() { cancel(); <-done }()
	for _, want := range []string{"recovered", "ready"} {
		select {
		case got := <-events:
			if got != want {
				t.Fatalf("got %s, want %s", got, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("missing %s", want)
		}
	}
}

func TestSchedulerResumeManualBypassAndShutdown(t *testing.T) {
	e, state := testEngineWithClock(t, &mutableEngineClock{now: time.Now()})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.AutoUpdateMode = "fixed"
	settings.AutoUpdateEnabled = true
	if err = state.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	total := time.Duration(0)
	gate := newResumeGate(func() (time.Duration, bool) { return total, true }, func() bool { return false })
	total = time.Hour
	deferred := make(chan struct{}, 1)
	e.logger = schedulerLogFunc(func(format string, args ...any) {
		if row, ok := findActivity(fmt.Sprintf(format, args...), "auto_update", "schedule", "deferred"); ok && row.Detail["gate"] == "system_resume" {
			deferred <- struct{}{}
		}
	})
	done := make(chan struct{})
	go func() { defer close(done); e.runScheduledUpdates(ctx, nil, gate) }()
	e.scheduler.notify()
	select {
	case <-deferred:
	case <-time.After(2 * time.Second):
		t.Fatal("no resume deferral")
	}
	if _, err := e.StartPreparedUpdateNow(ctx); err == nil || !strings.Contains(err.Error(), "AkuBridge is not ready") {
		t.Fatalf("manual request missed normal bridge guard: %v", err)
	}
	if receipts, err := state.AutoUpdateSchedulerReceipts(ctx, 10); err != nil || len(receipts) != 0 {
		t.Fatalf("consumed scheduled tick: %v %v", receipts, err)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("resume timer blocked shutdown")
	}
}
