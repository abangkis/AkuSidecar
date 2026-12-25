package engine

import (
	"context"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
)

func TestDiscoveryCitations(t *testing.T) {
	ctx := context.Background()
	e, s := testEngine(t)
	f := &fakeLivingTopicResolver{}
	e.SetLivingTopicsResolver(f)
	if _, err := s.CreateMemoryRecallStub(ctx, livingTopicMemoryInput("Preview one")); err != nil {
		t.Fatal(err)
	}
	q := domain.DiscoveryQuery{Sources: []string{"memory"}, Queries: []string{"preview"}}
	hits, err := e.Discover(ctx, q)
	if err != nil || len(hits) != 1 {
		t.Fatal(hits, err)
	}
	in := DiscoveryAnalysis{Question: "What changed?", Query: q, Reviewed: hits, Provider: e.ProviderName()}
	if _, err = e.AnalyzeDiscovery(ctx, in); err == nil || f.calls != 0 {
		t.Fatal("consent")
	}
	in.AllowAnalysis = true
	out, err := e.AnalyzeDiscovery(ctx, in)
	if err != nil || len(out) == 0 || out[0].References[0] != 1 {
		t.Fatal(out, err)
	}
	in.Reviewed[0].Title = "forged"
	if _, err = e.AnalyzeDiscovery(ctx, in); err == nil || f.calls != 1 {
		t.Fatal("stale")
	}
	if topics, err := s.ListLivingTopics(ctx); err != nil || len(topics) != 0 {
		t.Fatal(topics, err)
	}
}
