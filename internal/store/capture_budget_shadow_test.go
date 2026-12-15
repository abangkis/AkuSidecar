package store

import (
	"context"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
)

func TestCaptureBudgetShadowWriteFailureKeepsTerminalBatch(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	settings, err := s.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	session, err := s.CreateUpdateSession(ctx, "fixture", settings, domain.UpdatePolicy{
		Trigger: domain.UpdateTriggerScheduler, Delivery: domain.UpdateDeliveryPrepared, BudgetAuthority: domain.BudgetAuthorityAutomatic,
		CaptureBudgetStart: &domain.CaptureBudgetStart{DailyLeft: 90000, AutomaticLeft: 60000},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.CancelSession(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER reject_shadow BEFORE UPDATE OF coverage_json ON sessions
 WHEN json_type(NEW.coverage_json,'$.captureBudgetShadow') IS NOT NULL
 BEGIN SELECT RAISE(ABORT,'fixture'); END`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.RecordCaptureBudgetShadow(ctx, session.ID); err == nil {
		t.Fatal("expected telemetry error")
	}
	var status, state string
	if err = s.db.QueryRowContext(ctx, "SELECT s.status,b.state FROM sessions s JOIN auto_update_batches b ON s.id=b.session_id WHERE s.id=?", session.ID).Scan(&status, &state); err != nil || status != "cancelled" || state != "expired" {
		t.Fatal(status, state, err)
	}
}

func TestCaptureBudgetShadowLocalAndMissingUsage(t *testing.T) {
	for _, provider := range []string{"local-index", "remote"} {
		t.Run(provider, func(t *testing.T) {
			s := openTestStore(t)
			ctx := context.Background()
			settings, err := s.GetSettings(ctx)
			if err != nil {
				t.Fatal(err)
			}
			session, err := s.CreateUpdateSession(ctx, "fixture", settings, domain.UpdatePolicy{
				Trigger: domain.UpdateTriggerScheduler, Delivery: domain.UpdateDeliveryPrepared, BudgetAuthority: domain.BudgetAuthorityAutomatic,
				CaptureBudgetStart: &domain.CaptureBudgetStart{DailyLeft: 90000, AutomaticLeft: 60000},
			})
			if err != nil {
				t.Fatal(err)
			}
			if err = s.CancelSession(ctx, session.ID); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, `INSERT INTO event_resolution_invocations
    (session_id,status,provider,model,effort,candidate_count,shortlist_count,unique_items,duplicate_reports,duration_ms,created_at)
    VALUES(?,'completed',?,'fixture','none',0,0,0,0,0,?)`, session.ID, provider, session.CreatedAt); err != nil {
				t.Fatal(err)
			}
			if err = s.RecordCaptureBudgetShadow(ctx, session.ID); err != nil {
				t.Fatal(err)
			}
			after, err := s.GetSessionSummary(ctx, session.ID)
			if err != nil {
				t.Fatal(err)
			}
			receipt := after.Coverage["captureBudgetShadow"].(map[string]any)
			want := "fits"
			if provider == "remote" {
				want = "unknown"
			}
			if receipt["intelligence"] != want || receipt["tokenLimit"] != float64(60000) {
				t.Fatal(receipt)
			}
		})
	}
}
