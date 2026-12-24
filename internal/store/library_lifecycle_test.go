package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestLibraryRemovalAcrossProjections(t *testing.T) {
	for _, action := range []string{"remove", "forget"} {
		t.Run(action, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "fixture.db")
			open := func() *Store {
				s, err := Open(path, domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true))
				if err != nil {
					t.Fatal(err)
				}
				return s
			}
			s := open()
			defer func() { s.Close() }()
			check := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			timeline := insertContentContextTimelineFixture(t, s, false)
			input := libraryInput("context-other", domain.SourceX, "Quantum systems research notes", "Local context for systems", "2026-08-02T00:00:00Z")
			m, err := s.CreateMemoryRecallStub(ctx, input)
			check(err)
			_, err = s.KeepMemoryFullCopy(ctx, m.ID, domain.MemoryFullCopyInput{Content: "local quantum systems fixture"})
			check(err)
			other, err := s.CreateMemoryRecallStub(ctx, libraryInput("independent", domain.SourceX, "Independent specimen", "Unrelated control", "2026-08-02T00:00:00Z"))
			check(err)
			topic, err := s.CreateLivingTopic(ctx, "Quantum systems")
			check(err)
			for _, id := range []string{m.ID, other.ID} {
				_, err = s.AddLivingTopicMember(ctx, topic.ID, id)
				check(err)
			}
			_, err = s.SaveLivingTopicSnapshot(ctx, domain.LivingTopicSnapshot{TopicID: topic.ID, Status: "ready", Overview: "Quantum systems research notes", Claims: []domain.LivingTopicClaim{{Text: "Research result", Assessment: "supported", EvidenceIDs: []string{m.ID}}}, EvidenceIDs: []string{m.ID, other.ID}, InputDigest: "dual"})
			check(err)
			_, err = s.db.Exec("UPDATE living_topics SET understanding_status='current',understanding_input_digest='dual' WHERE id=?", topic.ID)
			check(err)
			before, err := s.LivingTopicDetail(ctx, topic.ID)
			check(err)
			related, err := s.ContentContext(ctx, timeline, 5)
			check(err)
			if len(before.Snapshots) != 1 || !before.Snapshots[0].IsCurrent || len(related.Matches) == 0 {
				t.Fatal("missing positive control")
			}
			drop := func() error {
				if action == "remove" {
					return s.RemoveMemory(ctx, m.ID)
				}
				_, err := s.ForgetMemory(ctx, m.ID)
				return err
			}
			// Interrupt the transaction after it begins removing evidence.
			_, err = s.db.Exec("CREATE TRIGGER stop_removal BEFORE DELETE ON living_topic_memberships BEGIN SELECT RAISE(ABORT,'fixture'); END")
			check(err)
			if drop() == nil {
				t.Fatal("expected rollback")
			}
			_, err = s.db.Exec("DROP TRIGGER stop_removal")
			check(err)
			kept, err := s.MemoryLibraryItem(ctx, m.ID)
			check(err)
			if kept.FullContent == nil {
				t.Fatal("partial release after rollback")
			}
			check(drop())
			check(s.Close())
			s = open()
			detail, err := s.LivingTopicDetail(ctx, topic.ID)
			check(err)
			if len(detail.Members) != 1 || detail.Members[0].ID != other.ID || len(detail.Snapshots) != 1 || detail.Topic.LatestSnapshot != nil || detail.Snapshots[0].IsCurrent || detail.Snapshots[0].EvidenceAvailability != "partial" {
				t.Errorf("removed evidence still current or history lost")
			}
			for _, table := range []string{"memory_search_fts", "memory_content_versions", "memory_retention_claims", "living_topic_memberships", "living_topic_candidate_evaluations"} {
				var n int
				check(s.db.QueryRow("SELECT count(*) FROM "+table+" WHERE memory_item_id=?", m.ID).Scan(&n))
				if n != 0 {
					t.Errorf("%s retained %d", table, n)
				}
			}
			list, err := s.ListMemoryLibrary(ctx, domain.MemoryLibraryQuery{Query: "quantum"})
			check(err)
			if len(list.Items) != 0 {
				t.Fatal("still in Library")
			}
			related, err = s.ContentContext(ctx, timeline, 5)
			check(err)
			for _, match := range related.Matches {
				if match.Item.ID == m.ID {
					t.Fatal("still in related context")
				}
			}
			again, err := s.CreateMemoryRecallStub(ctx, input)
			if action == "forget" {
				if !errors.Is(err, ErrMemoryTombstoned) {
					t.Fatalf("recapture after Forget: %v", err)
				}
			} else {
				check(err)
				if again.ID == m.ID || again.PermanentKeep || again.Saved {
					t.Fatal("recapture restored previous ownership")
				}
			}
		})
	}
}
