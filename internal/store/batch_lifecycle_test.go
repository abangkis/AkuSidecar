package store

import (
	"context"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
)

func newBatchFixture(t *testing.T) (*Store, domain.Session) {
	t.Helper()
	s := openTestStore(t)
	ctx := context.Background()
	settings, err := s.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CompleteOnboarding(ctx, settings.ActiveSources); err != nil {
		t.Fatal(err)
	}
	session, err := createPreparedUpdateSession(s, ctx, "batch lifecycle", settings)
	if err != nil {
		t.Fatal(err)
	}
	return s, session
}

func TestBatchCancelAndLateFinalize(t *testing.T) {
	s, session := newBatchFixture(t)
	ctx := context.Background()
	if err := s.CancelSession(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.FinalizeSession(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetSession(ctx, session.ID)
	if err != nil || got.Status != "cancelled" || got.DeliveryState != "expired" {
		t.Fatalf("%s %s %v", got.Status, got.DeliveryState, err)
	}
}

func TestBatchFinalizeRollback(t *testing.T) {
	s, session := newBatchFixture(t)
	ctx := context.Background()
	if _, err := s.db.Exec(`UPDATE runs SET status='failed' WHERE session_id=?`, session.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`CREATE TRIGGER fail_batch BEFORE UPDATE ON auto_update_batches BEGIN SELECT RAISE(ABORT,'batch failed'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.FinalizeSession(ctx, session.ID); err == nil {
		t.Fatal("expected rollback")
	}
	got, err := s.GetSession(ctx, session.ID)
	if err != nil || got.Status != session.Status || got.DeliveryState != "preparing" {
		t.Fatalf("%s %s %v", got.Status, got.DeliveryState, err)
	}
	if _, err := s.db.Exec("DROP TRIGGER fail_batch"); err != nil {
		t.Fatal(err)
	}
	if err := s.FinalizeSession(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	got, err = s.GetSession(ctx, session.ID)
	if err != nil || got.Status != "failed" || got.DeliveryState != "expired" {
		t.Fatalf("%s %s %v", got.Status, got.DeliveryState, err)
	}
}

func TestBatchExpiryIsExplicit(t *testing.T) {
	s, session := newBatchFixture(t)
	ctx := context.Background()
	if _, err := s.db.Exec(`UPDATE auto_update_batches SET state='prepared',expires_at='2000-01-01T00:00:00Z' WHERE session_id=?`, session.ID); err != nil {
		t.Fatal(err)
	}
	if batches, err := s.PreparedBatches(ctx); err != nil || len(batches) != 0 {
		t.Fatal(batches, err)
	}
	if count, err := s.PreparedBatchCount(ctx); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	check := func(state string, vacancies int) {
		t.Helper()
		var got string
		var n int
		if err := s.db.QueryRow(`SELECT state,(SELECT COUNT(*) FROM meta WHERE key='auto_update_queue_vacancy_at') FROM auto_update_batches WHERE session_id=?`, session.ID).Scan(&got, &n); err != nil || got != state || n != vacancies {
			t.Fatal(got, n, err)
		}
	}
	check("prepared", 0)
	if err := s.ExpirePreparedBatches(ctx); err != nil {
		t.Fatal(err)
	}
	check("expired", 1)
}
