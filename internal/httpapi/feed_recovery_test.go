package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestFeedRecoveryRecordedForCurrentOwnerOnly(t *testing.T) {
	s, token := splitTestServer(t)
	var out bytes.Buffer
	s.logger = log.New(&out, "", 0)
	ctx := context.Background()
	settings, err := s.store.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.ActiveSources = []domain.Source{domain.SourceX}
	session, err := s.store.CreateUpdateSession(ctx, "Offline feed recovery", settings, domain.UpdatePolicy{Trigger: domain.UpdateTriggerUser, Delivery: domain.UpdateDeliveryVisible, BudgetAuthority: domain.BudgetAuthorityUser})
	if err != nil {
		t.Fatal(err)
	}
	run := session.Runs[0]
	event := domain.CaptureSurfaceEvent{ID: "decision", SessionID: session.ID, RunID: run.ID, Source: run.Source, Event: "reconciled", Outcome: "hidden_feed_window_declined", Detail: map[string]any{"reason": "tab_inactive", "previousWindowState": "normal"}}
	body, err := json.Marshal(map[string]any{"events": []domain.CaptureSurfaceEvent{event}})
	if err != nil {
		t.Fatal(err)
	}
	post := func(owner string) int {
		return ownerGuardRequest(s, token, owner, http.MethodPost, "/api/bridge/capture-surfaces/events", string(body)).Code
	}
	if post("old-capture-owner") != http.StatusConflict || strings.Contains(out.String(), "feed_recovery") {
		t.Fatal("stale owner emitted a diagnostic")
	}
	if post(s.splitCapture.key) != http.StatusAccepted || !strings.Contains(out.String(), `"reason":"tab_inactive"`) {
		t.Fatal("missing recovery diagnostic")
	}
	events, err := s.store.CaptureSurfaceEvents(ctx, run.ID)
	if err != nil || len(events) != 1 || events[0].Detail["reason"] != "tab_inactive" {
		t.Fatalf("recorded %d events, err=%v", len(events), err)
	}
}
