package engine

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/livingtopics"
)

type previewResolver struct{ fakeLivingTopicResolver }

func (f *previewResolver) Investigate(_ context.Context, _ string, items []livingtopics.PreviewEvidence, _ string) (livingtopics.Investigation, domain.ModelUsage, time.Duration, error) {
	f.calls++
	return livingtopics.Investigation{Evaluations: []livingtopics.Lead{{Relevance: "direct", Detail: "partial", Kind: "other", Text: "A possible lead", Quote: items[0].Title, Source: 1, Check: "Confirm timing"}}}, domain.ModelUsage{}, time.Millisecond, nil
}

func TestDiscoveryCitations(t *testing.T) {
	ctx := context.Background()
	e, s := testEngine(t)
	var logs bytes.Buffer
	e.logger = log.New(&logs, "", 0)
	f := &previewResolver{}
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
	if err != nil || len(out.Findings) == 0 || len(out.OtherOpportunities) != 0 || out.Findings[0].References[0] != 2 || out.Findings[0].Assessment != "Tentative" || out.Findings[0].Quote != hits[1].Title || out.Findings[0].Check == "" {
		t.Fatal(out, err)
	}
	for _, want := range []string{"findings_ready", `"reviewed":1`, `"evaluated":1`, `"findings":1`, `"validated":1`} {
		if !strings.Contains(logs.String(), want) {
			t.Fatal(logs.String())
		}
	}
	for _, private := range []string{in.Question, hits[1].Title, out.Findings[0].Text} {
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
		claims, findings int
		want             string
	}{
		{0, 0, "insufficient_evidence"}, {1, 0, "invalid_citation"}, {2, 1, "partial_citations"}, {1, 1, "findings_ready"},
	} {
		if got := discoveryOutcome(tc.claims, tc.findings); got != tc.want {
			t.Errorf("got %s want %s", got, tc.want)
		}
	}
}

type fullPreview struct {
	fakeLivingTopicResolver
	duplicate bool
}

func (f *fullPreview) Investigate(_ context.Context, _ string, items []livingtopics.PreviewEvidence, _ string) (livingtopics.Investigation, domain.ModelUsage, time.Duration, error) {
	f.calls++
	var answer livingtopics.Investigation
	for i := len(items) - 1; i >= 0; i-- {
		lead := livingtopics.Lead{Source: i + 1, Kind: "grant", Relevance: "direct", Detail: "partial", Text: "A possible grant", Quote: items[i].Title, Check: "Check the deadline"}
		if f.duplicate {
			lead.Source = 1
		}
		answer.Evaluations = append(answer.Evaluations, lead)
	}
	return answer, domain.ModelUsage{}, time.Millisecond, nil
}

func TestDiscoveryFullPreview(t *testing.T) {
	ctx := context.Background()
	e, s := testEngine(t)
	var logs bytes.Buffer
	e.logger = log.New(&logs, "", 0)
	f := &fullPreview{}
	e.SetLivingTopicsResolver(f)
	for i := range 12 {
		id := fmt.Sprint(100 + i)
		input := livingTopicMemoryInput("Startup grant " + id)
		input.Identity.CanonicalEvidenceKey = "x:" + id
		input.Identity.CanonicalPlatformID = id
		input.Identity.CanonicalPermalink = "https://x.com/example/status/" + id
		input.Identity.ContentFingerprint = "grant-" + id
		if _, err := s.CreateMemoryRecallStub(ctx, input); err != nil {
			t.Fatal(err)
		}
	}
	q := domain.DiscoveryQuery{StartupFunding: true, Sources: []string{"memory"}, Queries: []string{"startup grant"}}
	hits, err := e.Discover(ctx, q)
	if err != nil || len(hits) != 12 {
		t.Fatal(len(hits), err)
	}
	in := DiscoveryAnalysis{Question: "Startup Funding Opportunities", Query: q, Reviewed: hits, Provider: e.ProviderName(), AllowAnalysis: true}
	out, err := e.AnalyzeDiscovery(ctx, in)
	if err != nil || f.calls != 1 || out.Evaluated != 12 || len(out.Findings) != 8 || len(out.OtherOpportunities) != 4 {
		t.Fatal(err, f.calls, out)
	}
	for _, row := range append(out.Findings, out.OtherOpportunities...) {
		if hits[row.References[0]-1].Title != row.Quote {
			t.Fatal("mismatched reference")
		}
	}
	for _, want := range []string{`"evaluated":12`, `"validated":12`, `"findings":8`, "findings_ready"} {
		if !strings.Contains(logs.String(), want) {
			t.Fatal(logs.String())
		}
	}
	f.duplicate = true
	if _, err = e.AnalyzeDiscovery(ctx, in); err != livingtopics.ErrEvaluationCoverage || f.calls != 2 || !strings.Contains(logs.String(), "invalid_coverage") {
		t.Fatal(err, f.calls)
	}

	// Non-funding discovery keeps its original eight findings and no overflow.
	f.duplicate = false
	in.Query.StartupFunding = false
	in.Reviewed, err = e.Discover(ctx, in.Query)
	if err != nil || len(in.Reviewed) != 12 {
		t.Fatal(err, len(in.Reviewed))
	}
	generic, err := e.AnalyzeDiscovery(ctx, in)
	if err != nil || len(generic.Findings) != 8 || len(generic.OtherOpportunities) != 0 || f.calls != 3 {
		t.Fatal(err, generic, f.calls)
	}
}
