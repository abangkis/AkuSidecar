package store

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestDiscoveryStartupFunding(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	var seed string
	for i := 0; i < 28; i++ {
		id := createRoutineMemoryTimelineFixture(t, s, ctx, "completed", fmt.Sprintf("x:routine-memory:%d", 9100+i)).Item.ID
		title := "Startup funding rounds"
		if i == 15 {
			title = "Startup funding scarcity offers a perspective on a weak opportunity"
		}
		switch {
		case i == 0:
			title = "Apply for startup grants"
		case i == 1:
			title = "No-strings-attached grant for AI builders"
		case i == 2:
			title = "Pendaftaran hibah untuk pendiri startup"
		case i == 3:
			title = "Investment program offers startup funding"
		case i >= 16:
			title = []string{"Workload Authorization Grant", "Startup granted access", "Vagrant for founders", "Startup engineering"}[i%4]
			seed = id
		}
		_, err := s.db.Exec("UPDATE timeline_items SET item_json=json_set(item_json,'$.whatChanged',?,'$.whyItMatters','','$.author','Grant Slatton'),created_at=? WHERE id=?", title, fmt.Sprintf("2026-12-%02dT00:00:00Z", i+1), id)
		if err != nil {
			t.Fatal(err)
		}
	}
	q := domain.DiscoveryQuery{Queries: []string{"funding", "grant", "hibah"}, Sources: []string{"timeline"}, StartupFunding: true}
	h, err := s.Discover(ctx, q)
	if err != nil || len(h) != 12 {
		t.Fatal(len(h), err)
	}
	for i, want := range []string{
		"Investment program offers startup funding",
		"Pendaftaran hibah untuk pendiri startup",
		"No-strings-attached grant for AI builders",
		"Apply for startup grants",
		"Startup funding scarcity offers a perspective on a weak opportunity",
	} {
		if h[i].Title != want {
			t.Errorf("rank %d: %s", i, h[i].Title)
		}
	}
	q.Seeds = []domain.TopicEvidenceRef{{Kind: "timeline", ID: seed}}
	if h, err = s.Discover(ctx, q); err != nil || len(h) != 13 || h[0].Ref.ID != seed {
		t.Fatal("explicit seed", len(h), err)
	}
	q.StartupFunding = false
	q.Seeds = nil
	if h, err = s.Discover(ctx, q); err != nil || len(h) != 12 || h[0].Ref.ID != seed {
		t.Fatal("manual search", len(h), err)
	}
}

func TestDiscoveryStudy(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	var entry domain.TimelineItem
	for i := 0; i < 5; i++ {
		entry = createRoutineMemoryTimelineFixture(t, s, ctx, "completed", fmt.Sprintf("x:routine-memory:%d", 7100+i)).Item
		if _, err := s.db.Exec("UPDATE timeline_items SET item_json=json_set(item_json,'$.whatChanged','Startup funding') WHERE id=?", entry.ID); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 7; i++ {
		key := fmt.Sprintf("x:%d", 8200+i)
		_, err := s.db.ExecContext(ctx, `INSERT INTO candidate_assessments(run_id,evidence_key,source,assessment_json,item_json,base_score,preference_score,final_score,selected,created_at)
 SELECT run_id,?,source,'{}',json_set(item_json,'$.whatChanged','Startup grants','$.sourceUrl',?,'$.evidenceKey',?),0,0,0,0,created_at FROM timeline_items WHERE id=?`, key, fmt.Sprintf("https://x.com/example/status/%d", 8200+i), key, entry.ID)
		if err != nil {
			t.Fatal(err)
		}
	}
	q := domain.DiscoveryQuery{Queries: []string{"startup funding", "grants"}, Sources: []string{"timeline", "candidate"}, Seeds: []domain.TopicEvidenceRef{{Kind: "timeline", ID: entry.ID}}}
	hits, err := s.Discover(ctx, q)
	if err != nil || len(hits) != 12 {
		t.Fatalf("expected 5+7 with duplicate seed, got %d %v", len(hits), err)
	}
	for i, h := range hits {
		if (h.Ref.Kind == "timeline") != (i < 5) {
			t.Fatal(i, h.Ref)
		}
	}
	q.Sources = []string{"candidate"}
	if hits, err = s.Discover(ctx, q); err != nil || len(hits) != 8 {
		t.Fatal(len(hits), err)
	}
	q.Sources = nil
	if hits, err = s.Discover(ctx, q); err != nil || len(hits) != 1 {
		t.Fatal(len(hits), err)
	}
	for _, table := range []string{"living_topics", "memory_items", "memory_retention_claims"} {
		if storeFeatureCount(t, s, "SELECT count(*) FROM "+table) != 0 {
			t.Fatal(table)
		}
	}
}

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
