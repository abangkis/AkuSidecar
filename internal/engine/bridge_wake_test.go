package engine

import (
	"context"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestPreparedBridgeWakeAfterCommit(t *testing.T) {
	e, _ := testEngine(t)
	ctx := context.Background()
	session, err := e.startSession(ctx, "wake fixture", domain.UpdatePolicy{Trigger: domain.UpdateTriggerScheduler, Delivery: domain.UpdateDeliveryPrepared, BudgetAuthority: domain.BudgetAuthorityAutomatic})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-e.BridgeWake():
	default:
		t.Fatal("missing wake")
	}
	id, err := e.PendingBridgeRunID(ctx)
	if err != nil || id != session.Runs[0].ID {
		t.Fatalf("wake must leave a claimable first run: %q %v", id, err)
	}
	// A fallback poll and a hint can arrive together. Only one may claim.
	type result struct {
		command *domain.BridgeCommand
		err     error
	}
	results := make(chan result, 2)
	start := make(chan struct{})
	for _, sender := range []string{"fallback", "hint"} {
		go func(sender string) {
			<-start
			command, err := e.ClaimCommand(ctx, id, sender)
			results <- result{command, err}
		}(sender)
	}
	close(start)
	claims := 0
	for i := 0; i < 2; i++ {
		r := <-results
		if r.err != nil {
			t.Error(r.err)
		}
		if r.command != nil {
			claims++
		}
	}
	if claims != 1 {
		t.Fatalf("claims=%d", claims)
	}
}

func TestPreparedBridgeWakeCoalescesAndFilters(t *testing.T) {
	e := &Engine{bridgeWake: make(chan struct{}, 1)}
	s := domain.Session{Runs: []domain.Run{{ID: "first"}, {ID: "next"}}}
	payload := map[string]any{"captureCollector": collectorStamp(collection.BackendBridge)}
	e.notifyPreparedBridge(s, s.Runs[0], payload)
	s.Delivery = domain.UpdateDeliveryPrepared
	e.notifyPreparedBridge(s, s.Runs[1], payload)
	e.notifyPreparedBridge(s, s.Runs[0], map[string]any{"captureCollector": collectorStamp("headless")})
	if len(e.BridgeWake()) != 0 {
		t.Fatal("unexpected dispatch hint")
	}
	for i := 0; i < 3; i++ {
		e.notifyPreparedBridge(s, s.Runs[0], payload)
	}
	if len(e.BridgeWake()) != 1 {
		t.Fatal("hints must coalesce")
	}
}
