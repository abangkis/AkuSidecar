package store

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestTopicInvestigation(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	entry := createRoutineMemoryTimelineFixture(t, s, ctx, "completed", "x:routine-memory:5544").Item
	_, err := s.db.ExecContext(ctx, `INSERT INTO candidate_assessments(run_id,evidence_key,source,assessment_json,item_json,base_score,preference_score,final_score,selected,created_at)
 SELECT run_id,'x:8899',source,'{}',json_set(item_json,'$.whatChanged','Other funding grant','$.sourceUrl','https://x.com/example/status/8899','$.evidenceKey','x:8899'),0,0,0,0,created_at FROM timeline_items WHERE id=?`, entry.ID)
	if err != nil {
		t.Fatal(err)
	}
	find := func(q, kind string) domain.TopicEvidenceRef {
		t.Helper()
		hits, err := s.SearchTopicEvidence(ctx, q)
		if err != nil || len(hits) != 1 || hits[0].Ref.Kind != kind {
			t.Fatalf("query %s: %+v %v", q, hits, err)
		}
		return hits[0].Ref
	}
	a := find("source bounded", "timeline")
	b := find("GRANT funding", "candidate")
	count := func(table string, want int) {
		t.Helper()
		var n int
		if err := s.db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil || n != want {
			t.Fatalf("%s got %d want %d: %v", table, n, want, err)
		}
	}
	count("memory_items", 0)
	if _, err := s.CreateMemoryRecallStub(ctx, libraryInput("topic-first", domain.SourceX, "Seed investor", "A first source", "2026-08-20T00:00:00Z")); err != nil {
		t.Fatal(err)
	}
	c := find("seed", "memory")
	if _, err := s.db.Exec("UPDATE memory_items SET lifecycle_state='tombstone' WHERE id=?", c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InvestigateTopic(ctx, domain.TopicInvestigation{Name: "Rollback", Evidence: []domain.TopicEvidenceRef{a, c}}); err == nil {
		t.Fatal("unavailable evidence accepted")
	}
	count("living_topics", 0)
	count("memory_items", 1)
	id, err := s.InvestigateTopic(ctx, domain.TopicInvestigation{Name: "Funding", Evidence: []domain.TopicEvidenceRef{a, a, b}})
	if err != nil {
		t.Fatal(err)
	}
	count("living_topic_memberships", 2)
	if _, err := s.InvestigateTopic(ctx, domain.TopicInvestigation{TopicID: id, Evidence: []domain.TopicEvidenceRef{a}}); err != nil {
		t.Fatal(err)
	}
	count("living_topic_memberships", 2)
	count("memory_retention_claims", 0)
	for _, saved := range []bool{true, false} {
		list, err := s.ListMemoryLibrary(ctx, domain.MemoryLibraryQuery{SavedOnly: saved})
		if err != nil || len(list.Items) != 0 {
			t.Fatalf("library saved=%v: %d, %v", saved, len(list.Items), err)
		}
	}
	find("source bounded", "timeline")
	var mid string
	if err := s.db.QueryRow("SELECT id FROM memory_items WHERE canonical_evidence_key=?", entry.EvidenceKey).Scan(&mid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForgetMemory(ctx, mid); err != nil {
		t.Fatal(err)
	}
	if hits, err := s.SearchTopicEvidence(ctx, "source bounded"); err != nil || len(hits) > 0 {
		t.Fatalf("forgotten: %v %v", hits, err)
	}
	if _, err := s.InvestigateTopic(ctx, domain.TopicInvestigation{TopicID: id, Evidence: []domain.TopicEvidenceRef{a}}); err == nil {
		t.Fatal("replayed forgotten ref")
	}
}

func TestTopicInvestigationCapacity(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	var refs []domain.TopicEvidenceRef
	for i := 0; i < LivingTopicMaxMembers+1; i++ {
		m, err := s.CreateMemoryRecallStub(ctx, libraryInput(fmt.Sprintf("item-%d", i), domain.SourceX, fmt.Sprintf("Grant %d", i), "Funding", "2026-08-20T00:00:00Z"))
		if err != nil {
			t.Fatal(err)
		}
		refs = append(refs, domain.TopicEvidenceRef{Kind: "memory", ID: m.ID})
	}
	id, err := s.InvestigateTopic(ctx, domain.TopicInvestigation{Name: "Grant", Evidence: refs[:29]})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.InvestigateTopic(ctx, domain.TopicInvestigation{TopicID: id, Evidence: refs[29:]}); !errors.Is(err, ErrLivingTopicMemberMax) {
		t.Fatalf("expected cap, got %v", err)
	}
	if n := storeFeatureCount(t, s, "SELECT COUNT(*) FROM living_topic_memberships"); n != 29 {
		t.Fatal(n)
	}
	if _, err := s.InvestigateTopic(ctx, domain.TopicInvestigation{TopicID: id, Evidence: refs[28:30]}); err != nil {
		t.Fatal(err)
	}
	if n := storeFeatureCount(t, s, "SELECT COUNT(*) FROM living_topic_memberships"); n != 30 {
		t.Fatal(n)
	}
	if hits, err := s.SearchTopicEvidence(ctx, "grant"); err != nil || len(hits) != 12 {
		t.Fatalf("bounded results %d %v", len(hits), err)
	}
}
