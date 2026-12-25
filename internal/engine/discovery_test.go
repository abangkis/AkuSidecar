package engine

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestDiscoveryCitations(t *testing.T) {
	ctx := context.Background()
	e, s := testEngine(t)
	var logs bytes.Buffer
	e.logger = log.New(&logs, "", 0)
	f := &fakeLivingTopicResolver{}
	e.SetLivingTopicsResolver(f)
	if _, err := s.CreateMemoryRecallStub(ctx, livingTopicMemoryInput("Preview one")); err != nil {
		t.Fatal(err)
	}
	second := livingTopicMemoryInput("Preview two")
	second.Identity.CanonicalEvidenceKey = "x:second"
	second.Identity.CanonicalPlatformID = "2"
	second.Identity.CanonicalPermalink = "https://x.com/example/status/2"
	second.Identity.ContentFingerprint = "second"
	if _, err := s.CreateMemoryRecallStub(ctx, second); err != nil {
		t.Fatal(err)
	}
	q := domain.DiscoveryQuery{Sources: []string{"memory"}, Queries: []string{"preview"}}
	hits, err := e.Discover(ctx, q)
	if err != nil || len(hits) != 2 {
		t.Fatal(hits, err)
	}
	in := DiscoveryAnalysis{Question: "What changed?", Query: q, Reviewed: hits[1:], Positions: []int{2}, Provider: e.ProviderName()}
	if _, err = e.AnalyzeDiscovery(ctx, in); err == nil || f.calls != 0 {
		t.Fatal("consent")
	}
	in.AllowAnalysis = true
	for _, bad := range [][]int{{1}, {0}, {3}, {2, 2}} {
		attempt := in
		attempt.Positions = bad
		if len(bad) == 2 {
			attempt.Reviewed = []domain.TopicHit{hits[1], hits[1]}
		}
		if _, err = e.AnalyzeDiscovery(ctx, attempt); err == nil || f.calls != 0 {
			t.Fatal("invalid selection", bad)
		}
	}
	logs.Reset()
	out, err := e.AnalyzeDiscovery(ctx, in)
	if err != nil || len(out) == 0 || out[0].References[0] != 2 {
		t.Fatal(out, err)
	}
	for _, want := range []string{"findings_ready", `"reviewed":1`, `"findings":1`, `"validated":1`} {
		if !strings.Contains(logs.String(), want) {
			t.Fatal(logs.String())
		}
	}
	for _, private := range []string{in.Question, hits[1].Title, out[0].Text} {
		if strings.Contains(logs.String(), private) {
			t.Fatal("private text in diagnostic")
		}
	}
	in.Reviewed[0].Title = "forged"
	if _, err = e.AnalyzeDiscovery(ctx, in); err == nil || f.calls != 1 {
		t.Fatal("stale")
	}
	if topics, err := s.ListLivingTopics(ctx); err != nil || len(topics) != 0 {
		t.Fatal(topics, err)
	}
}

func TestDiscoveryOutcome(t *testing.T) {
	for _, tc := range []struct {
		status           string
		unsupported      bool
		claims, findings int
		want             string
	}{
		{"insufficient_evidence", false, 0, 0, "insufficient_evidence"},
		{"insufficient_evidence", true, 0, 0, "unsupported_central_claim"},
		{"ready", false, 1, 0, "invalid_citation"},
		{"ready", false, 2, 1, "partial_citations"},
		{"ready", false, 0, 0, "no_claims"},
	} {
		result := domain.LivingTopicSnapshotResult{Status: tc.status, UnsupportedCentral: tc.unsupported, Claims: make([]domain.LivingTopicClaim, tc.claims)}
		if got := discoveryOutcome(result, tc.findings); got != tc.want {
			t.Errorf("got %s want %s", got, tc.want)
		}
	}
}
