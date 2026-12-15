package store

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func seedBatchItems(t testing.TB, s *Store, session domain.Session, n int) {
	t.Helper()
	run := session.Runs[0]
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("batch-item-%d", i)
		if _, err := s.db.Exec(`INSERT INTO timeline_items(id,session_id,run_id,source,evidence_key,rank,item_json,assessment_json,created_at) VALUES(?,?,?,?,?,?,'{}','{}',?)`, id, session.ID, run.ID, run.Source, id, i, domain.Now()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBatchSummaryRetainsPolicyAndProgress(t *testing.T) {
	s, session := newBatchFixture(t)
	ctx := context.Background()
	seedBatchItems(t, s, session, 2)
	full, err := s.GetSession(ctx, session.ID)
	if err != nil || len(full.Items) != 2 {
		t.Fatalf("full session items=%d err=%v", len(full.Items), err)
	}
	full.Items = nil
	summary, err := s.GetSessionSummary(ctx, session.ID)
	if err != nil || !reflect.DeepEqual(full, summary) {
		t.Fatalf("summary differs: %v", err)
	}
	active, err := s.ActiveSessionSummary(ctx)
	if err != nil || active == nil || !reflect.DeepEqual(full, *active) {
		t.Fatalf("active summary differs: %v", err)
	}
	if _, err := s.db.Exec(`UPDATE runs SET status='completed' WHERE session_id=?`, session.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.FinalizeSession(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	batches, err := s.PreparedBatches(ctx)
	if err != nil || len(batches) != 1 || batches[0].ItemCount != 2 {
		t.Fatal(batches, err)
	}
	if count, err := s.PreparedBatchCount(ctx); err != nil || count != len(batches) {
		t.Fatal(count, err)
	}
	if estimate, err := s.EstimatedSessionTokens(ctx); err != nil || estimate != 0 {
		t.Fatal(estimate, err)
	}
}

func BenchmarkBatchSessionRead(b *testing.B) {
	settings := domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true)
	s, err := Open(b.TempDir()+"/batch.db", settings)
	if err != nil {
		b.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if _, err := s.CompleteOnboarding(ctx, settings.ActiveSources); err != nil {
		b.Fatal(err)
	}
	session, err := createPreparedUpdateSession(s, ctx, "batch read", settings)
	if err != nil {
		b.Fatal(err)
	}
	seedBatchItems(b, s, session, 3)
	for _, tc := range []struct {
		name string
		read func(context.Context, string) (domain.Session, error)
	}{{"Full", s.GetSession}, {"Summary", s.GetSessionSummary}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := tc.read(ctx, session.ID); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
