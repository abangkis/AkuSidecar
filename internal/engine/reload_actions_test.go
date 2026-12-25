package engine

import (
	"errors"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestReloadActionRefusalIsScopedAndTerminal(t *testing.T) {
	r := NewReloadActions(time.Minute)
	first, _ := r.Request("one", nil, "test", "")
	r.reject(first.ID, "reload_busy")
	if a, _ := r.Next(0, nil); a == nil || a.ID != first.ID {
		t.Fatal("undelivered action was rejected")
	}
	r.reject("other", "reload_busy")
	r.reject(first.ID, "unknown")
	if a, _ := r.Get(first.ID); a.Status != "delivered" {
		t.Fatal("invalid rejection changed the action")
	}
	r.reject(first.ID, "reload_startup_timeout")
	if a, _ := r.Get(first.ID); a.Status != "failed" || a.ErrorCategory != "reload_startup_timeout" || a.CompletedAt == nil {
		t.Fatal("refusal did not settle the action")
	}
	second, err := r.Request("two", nil, "retry", "")
	if err != nil {
		t.Fatal(err)
	}
	r.Next(0, nil)
	if _, err := r.Accept(second.ID); err != nil {
		t.Fatal(err)
	}
	r.reject(second.ID, "cleanup_pending")
	if a, _ := r.Get(second.ID); a.Status != "accepted" {
		t.Fatal("late rejection overrode accepted action")
	}
}

func TestReloadActionCompletesOnlyOnExpectedBuild(t *testing.T) {
	actions := NewReloadActions(time.Second)
	actor := map[string]any{"kind": "supervisor", "instance": "test"}
	requested, err := actions.Request("request-1", actor, "apply AkuBridge v2", "old-build")
	if err != nil {
		t.Fatal(err)
	}
	if requested.Status != "pending" || requested.ExpectedBuildID != ExpectedBridgeBuildID {
		t.Fatalf("requested=%+v", requested)
	}

	delivered, err := actions.Next(0, make(chan struct{}))
	if err != nil || delivered == nil || delivered.ID != requested.ID || delivered.Status != "delivered" {
		t.Fatalf("delivered=%+v err=%v", delivered, err)
	}
	accepted, err := actions.Accept(requested.ID)
	if err != nil || accepted.Status != "accepted" {
		t.Fatalf("accepted=%+v err=%v", accepted, err)
	}

	mismatch := actions.Observe(domain.BridgeHeartbeat{BuildID: "unexpected-build"})
	if mismatch == nil || mismatch.Status != "accepted" || mismatch.ObservedBuildID != "unexpected-build" {
		t.Fatalf("mismatch=%+v", mismatch)
	}
	stalePolicy := actions.Observe(domain.BridgeHeartbeat{BuildID: ExpectedBridgeBuildID})
	if stalePolicy == nil || stalePolicy.Status != "accepted" || stalePolicy.CompletedAt != nil {
		t.Fatalf("build label without executing policy must not complete reload: %+v", stalePolicy)
	}
	completed := actions.Observe(ExpectedHeartbeat())
	if completed == nil || completed.Status != "completed" || completed.CompletedAt == nil {
		t.Fatalf("completed=%+v", completed)
	}
}

func TestReloadActionReplayRequiresSameActorAndReason(t *testing.T) {
	actions := NewReloadActions(time.Second)
	actor := map[string]any{"kind": "supervisor"}
	first, err := actions.Request("request-1", actor, "reload", "old-build")
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := actions.Request("request-1", actor, "reload", "ignored-build")
	if err != nil || replayed.ID != first.ID {
		t.Fatalf("replayed=%+v err=%v", replayed, err)
	}
	if _, err := actions.Request("request-1", map[string]any{"kind": "other"}, "reload", "old-build"); !errors.Is(err, ErrActionConflict) {
		t.Fatalf("actor conflict err=%v", err)
	}
	if _, err := actions.Request("request-1", actor, "different", "old-build"); !errors.Is(err, ErrActionConflict) {
		t.Fatalf("reason conflict err=%v", err)
	}
	if _, err := actions.Request("request-2", actor, "reload", "old-build"); !errors.Is(err, ErrActionConflict) {
		t.Fatalf("single-flight err=%v", err)
	}
}
