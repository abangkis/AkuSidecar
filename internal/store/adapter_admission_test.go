package store

import (
	"context"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestExpiredInitialOfferOnlyRetiresBoundFirstBridgeCommands(t *testing.T) {
	start := time.Date(2026, time.December, 27, 9, 46, 16, 831203900, time.UTC)
	run := domain.Run{Source: domain.SourceLinkedIn, Status: "queued", CreatedAt: start.Format(time.RFC3339Nano)}
	grant := capturebudget.Offer("test", string(run.Source), start)
	at := time.UnixMilli(grant.Deadline)
	delivery := capturebudget.Delivery{Seq: 1}
	check := func(want bool, r domain.Run, g any, d capturebudget.Delivery, collector string, now time.Time) {
		t.Helper()
		payload := map[string]any{
			"adapterGrant": g, "adapterDelivery": d,
			"captureCollector": map[string]any{"version": 1, "backend": collector},
		}
		if got := expiredInitialOffer(r, payload, now); got != want {
			t.Fatalf("retired=%t, want=%t, source=%s, seq=%d, collector=%s", got, want, r.Source, d.Seq, collector)
		}
	}
	check(true, run, grant, delivery, "bridge", at)
	check(false, run, grant, delivery, "bridge", at.Add(-time.Millisecond))
	check(false, run, grant, delivery, "headless", at)
	check(false, run, grant, delivery, "browser_quiet_hidden", at)
	check(false, run, grant, capturebudget.Delivery{Seq: 2}, "bridge", at)
	check(false, run, grant, capturebudget.Delivery{Seq: 1, UsedKeys: 1}, "bridge", at)
	check(false, run, nil, delivery, "bridge", at)
	check(false, run, capturebudget.Offer("test", "x", start), delivery, "bridge", at)
	check(false, run, capturebudget.Offer("test", "linkedin", start.Add(-time.Second)), delivery, "bridge", at)
	check(false, run, capturebudget.Offer("", "linkedin", start), delivery, "bridge", at)
	run.Status = "cancelled"
	check(false, run, grant, delivery, "bridge", at)
}

func TestAdapterGrantAtClaim(t *testing.T) {
	for _, expired := range []bool{false, true} {
		s := openTestStore(t)
		ctx := context.Background()
		settings, err := s.GetSettings(ctx)
		if err != nil {
			t.Fatal(err)
		}
		settings.ActiveSources = []domain.Source{domain.SourceLinkedIn, domain.SourceX, domain.SourceInstagram}
		session, err := s.CreateUpdateSession(ctx, "fixture", settings, domain.UpdatePolicy{Trigger: domain.UpdateTriggerScheduler, Delivery: domain.UpdateDeliveryPrepared, BudgetAuthority: domain.BudgetAuthorityAutomatic, CaptureBudgetStart: &domain.CaptureBudgetStart{DailyLeft: 100000, AutomaticLeft: 100000}})
		if err != nil {
			t.Fatal(err)
		}
		var runID string
		for _, r := range session.Runs {
			if r.Source == domain.SourceLinkedIn {
				runID = r.ID
			}
		}
		if runID == "" || len(session.Runs) != 3 {
			t.Fatal("missing fixture peers")
		}
		deadline := s.Now().Add(95 * time.Second).UnixMilli()
		if expired {
			deadline = s.Now().UnixMilli() - 1
		}
		payload := map[string]any{
			"adapterGrant":    map[string]any{"source": "linkedin", "version": 2, "grantId": "g", "maxKeys": 12, "browserMs": 45000, "deadlineMs": deadline},
			"adapterDelivery": map[string]any{"seq": 1, "usedMs": 0, "usedKeys": 0, "final": false},
		}
		queued, err := s.StartRun(ctx, runID, payload)
		if err != nil {
			t.Fatal(err)
		}
		cmd, err := s.ClaimCommand(ctx, runID, "fixture")
		if err != nil {
			t.Fatal(err)
		}
		if expired {
			run, err := s.GetRun(ctx, runID)
			if err != nil || cmd != nil || run.Status != "failed" || run.Coverage["adapterAdmissionStop"] != "deadline" {
				t.Fatal("expired grant dispatched", err, run.Status, run.Coverage)
			}
			continue
		}
		if cmd == nil {
			t.Fatal("claim denied")
		}
		stored, err := s.CaptureCommandPayload(ctx, queued.ID, runID)
		if err != nil {
			t.Fatal(err)
		}
		grant := stored["adapterGrant"].(map[string]any)
		transport := stored["adapterDelivery"].(map[string]any)
		if grant["browserMs"] != float64(21000) || grant["maxKeys"] != float64(8) || transport["remainingKeys"] != float64(8) || transport["expiresAtMs"].(float64) >= float64(deadline) {
			t.Fatal("peer floor not applied", grant, transport)
		}
	}
}
