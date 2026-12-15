package store

import (
	"context"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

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
