package store

import (
	"context"
	"errors"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestMemoryDiscoveryAfterFinalClaim(t *testing.T) {
	for _, action := range []string{"done", "release"} {
		t.Run(action, func(t *testing.T) {
			ctx := context.Background()
			s := openTestStore(t)
			check := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			f := createRoutineMemoryTimelineFixture(t, s, ctx, "completed", "x:routine-memory:7031")
			item, _, err := s.ReadLaterTimeline(ctx, f.Item.ID)
			check(err)
			topic, err := s.CreateLivingTopic(ctx, "Discovery test")
			check(err)
			decision := domain.LivingTopicRoutingDecision{TopicID: topic.ID, Match: true, Confidence: .95, Mode: "deterministic", Reason: "fixture"}
			check(s.SaveLivingTopicCandidateDecision(ctx, topic, item, decision))
			assertVisible := func(want int) {
				t.Helper()
				hits, err := s.searchMemoryContextCandidates(ctx, contentContextEngine.ExtractSearch("bounded source"), 10)
				check(err)
				pool, err := s.LivingTopicActivationItems(ctx, topic.ID, 10)
				check(err)
				routes, err := s.EligibleRoutingTopics(ctx, f.Item, []domain.LivingTopic{topic})
				check(err)
				if len(hits) != want || len(pool) != want || len(routes) != want {
					t.Fatalf("want %d, got context=%d activation=%d routes=%d", want, len(hits), len(pool), len(routes))
				}
			}
			assertVisible(1)
			before, err := s.LivingTopicDetail(ctx, topic.ID)
			check(err)
			if before.Topic.SuggestedCount != 1 || len(before.Candidates) != 1 {
				t.Fatal("expected one pending suggestion before resolving the claim")
			}
			if action == "done" {
				_, err = s.DoneSavedMemory(ctx, item.ID)
			} else {
				_, err = s.KeepMemoryInLibrary(ctx, item.ID)
				check(err)
				_, err = s.ReleaseMemoryFullCopy(ctx, item.ID)
			}
			check(err)
			assertVisible(0)
			decision.Reason = "late result"
			check(s.SaveLivingTopicCandidateDecision(ctx, topic, item, decision))
			var reason string
			check(s.db.QueryRowContext(ctx, `SELECT reason FROM living_topic_candidate_evaluations WHERE topic_id=? AND memory_item_id=?`, topic.ID, item.ID).Scan(&reason))
			if reason != "fixture" {
				t.Fatal("late result overwrote an earlier evaluation")
			}
			detail, err := s.LivingTopicDetail(ctx, topic.ID)
			check(err)
			if detail.Topic.SuggestedCount != 0 || len(detail.Candidates) != 0 {
				t.Fatal("stale suggestion survived")
			}
			if _, err = s.ReviewLivingTopicCandidate(ctx, topic.ID, item.ID, "accept"); !errors.Is(err, ErrLivingTopicCandidateNotFound) {
				t.Fatalf("stale review: %v", err)
			}
			if added, err := s.AddAutomaticLivingTopicMember(ctx, topic.ID, f.Item, decision); err != nil || added {
				t.Fatalf("late routing: added=%v err=%v", added, err)
			}
			again, _, err := s.ReadLaterTimeline(ctx, f.Item.ID)
			check(err)
			if again.ID != item.ID || !again.Saved || again.PermanentKeep {
				t.Fatal("explicit re-save lost identity or granted Keep")
			}
			assertVisible(1)
		})
	}
}

func TestMemoryDiscoveryIndependentTopicOwnership(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	f := createRoutineMemoryTimelineFixture(t, s, ctx, "completed", "x:routine-memory:7032")
	item, _, err := s.ReadLaterTimeline(ctx, f.Item.ID)
	check(err)
	owner, err := s.CreateLivingTopic(ctx, "Owned")
	check(err)
	other, err := s.CreateLivingTopic(ctx, "Other")
	check(err)
	_, err = s.AddLivingTopicMember(ctx, owner.ID, item.ID)
	check(err)
	_, err = s.KeepMemoryInLibrary(ctx, item.ID)
	check(err)
	_, _, err = s.ReadLaterTimeline(ctx, f.Item.ID)
	check(err)
	probe := func(n int) {
		t.Helper()
		pool, err := s.LivingTopicActivationItems(ctx, other.ID, 10)
		check(err)
		if len(pool) != n {
			t.Fatalf("activation got %d want %d", len(pool), n)
		}
	}
	_, err = s.DoneSavedMemory(ctx, item.ID)
	check(err)
	probe(1)
	_, err = s.ReleaseMemoryFullCopy(ctx, item.ID)
	check(err)
	detail, err := s.LivingTopicDetail(ctx, owner.ID)
	check(err)
	if len(detail.Members) != 1 || detail.Members[0].ID != item.ID || detail.Members[0].Saved || detail.Members[0].PermanentKeep || detail.Members[0].FullContent != nil {
		t.Fatal("topic evidence must survive without retaining text or creating claims")
	}
	probe(1)
	_, err = s.RemoveLivingTopicMember(ctx, owner.ID, item.ID)
	check(err)
	probe(0)
	examples, err := s.LivingTopicFeedbackExamples(ctx, 3)
	check(err)
	if len(examples) != 0 {
		t.Fatal("unowned example returned")
	}
}
