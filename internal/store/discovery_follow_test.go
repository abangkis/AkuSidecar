package store

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestDiscoveryFollow(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	var refs []domain.TopicEvidenceRef
	for i := 0; i < 31; i++ {
		m, err := s.CreateMemoryRecallStub(ctx, libraryInput(fmt.Sprintf("follow-%d", i), domain.SourceX, fmt.Sprintf("Funding %d", i), "New offer", "2026-08-20T00:00:00Z"))
		if err != nil {
			t.Fatal(err)
		}
		refs = append(refs, domain.TopicEvidenceRef{Kind: "memory", ID: m.ID})
	}
	first := domain.TopicInvestigation{Name: "Startup Funding Opportunities", Evidence: refs[:1], Follow: &domain.DiscoveryFollow{RequestID: "c437ac23-56cd-4fa5-a1eb-9e148949d432", Description: "Initial", Notify: true}}
	id, replay, err := s.ApplyDiscovery(ctx, first)
	if err != nil || replay {
		t.Fatal(id, replay, err)
	}
	if again, replay, err := s.ApplyDiscovery(ctx, first); again != id || !replay || err != nil {
		t.Fatal(again, replay, err)
	}
	collision := first
	collision.Name = "Changed"
	if _, err := s.InvestigateTopic(ctx, collision); !errors.Is(err, ErrDiscoveryConflict) {
		t.Fatal(err)
	}
	collision.Follow = &domain.DiscoveryFollow{RequestID: "ae1c591f-fe51-48bb-909d-094fa71f7b26"}
	collision.Name = first.Name
	if _, err := s.InvestigateTopic(ctx, collision); !errors.Is(err, ErrDiscoveryConflict) {
		t.Fatal(err)
	}
	add := func(n int) bool {
		key := fmt.Sprintf("x:follow:%d", n)
		item := domain.TimelineItem{ID: key, Source: domain.SourceX, EvidenceKey: key, Item: domain.ReasonedItem{Source: domain.SourceX, EvidenceKey: key, WhatChanged: key, SourceURL: fmt.Sprintf("https://x.com/example/status/%d", 9000+n)}}
		ok, err := s.AddAutomaticLivingTopicMember(ctx, id, item, domain.LivingTopicRoutingDecision{TopicID: id, Match: true, Mode: "llm", Confidence: 0.95, Reason: "grant"})
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !add(1) || add(1) {
		t.Fatal("duplicate routing")
	}
	summary, err := s.LivingTopicNotificationSummary(ctx)
	if err != nil || summary.NewEvidenceCount != 1 {
		t.Fatal(summary, err)
	}
	topic, err := s.LivingTopic(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	req := domain.TopicInvestigation{TopicID: id, Evidence: refs[1:], Follow: &domain.DiscoveryFollow{RequestID: "9a703be1-f542-48ab-a878-7c1175e05e32", ExpectedRevision: topic.CriteriaRevision, ExpectedUpdatedAt: topic.UpdatedAt, Description: "Indonesia", Notify: false}}
	if _, err := s.InvestigateTopic(ctx, req); !errors.Is(err, ErrLivingTopicMemberMax) {
		t.Fatalf("over cap: %v", err)
	}
	now, err := s.LivingTopic(ctx, id)
	if err != nil || now.MemberCount != 2 || now.Description != "Initial" || now.NotificationsMuted {
		t.Fatal(now, err)
	}
	req.Evidence = refs[1:2]
	if _, err := s.InvestigateTopic(ctx, req); err != nil {
		t.Fatal(err)
	}
	req.Follow.RequestID = "ce76df91-d493-4473-99ce-b77606071760"
	if _, err := s.InvestigateTopic(ctx, req); !errors.Is(err, ErrDiscoveryConflict) {
		t.Fatal("stale", err)
	}
	if !add(2) {
		t.Fatal("muting changed membership")
	}
	now, err = s.LivingTopic(ctx, id)
	if err != nil || now.Description != "Indonesia" || !now.NotificationsMuted || now.NewEvidenceCount != 1 || now.MemberCount != 4 {
		t.Fatal(now, err)
	}
	if _, err := s.RenameLivingTopic(ctx, id, "Managed manually"); err != nil {
		t.Fatal(err)
	}
	if storeFeatureCount(t, s, "SELECT count(*) FROM memory_retention_claims") != 0 {
		t.Fatal("library modified")
	}
}
