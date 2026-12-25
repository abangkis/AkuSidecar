package livingtopics

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestInvestigationEvidence(t *testing.T) {
	const title = "Builders can apply for a $20,000 grant."
	items := []PreviewEvidence{{Title: "Context only"}, {Title: title}}
	invoker := &fakeInvoker{raw: `{"evaluations":[{"relevance":"direct","detail":"partial","kind":"grant","source":2,"text":"A post reports a grant.","quote":"$20,000 grant","check":"Is the deadline still current?"},{"source":1,"relevance":"insufficient","detail":"none","kind":"other","text":"","quote":"","check":""}]}`}
	r := &StructuredResolver{invoker: invoker}
	got, _, _, err := r.Investigate(context.Background(), "Startup Funding Opportunities", items, "luna_high")
	if err != nil || len(got.Evaluations) != 2 || !got.Evaluations[0].CitedBy(items) {
		t.Fatal(err, got)
	}
	if !json.Valid([]byte(investigationSchema)) || invoker.profile != InvestigationProfile || invoker.profile == ExecutionProfile || !strings.Contains(invoker.prompt, title) || strings.Contains(invoker.prompt, "retainedText") {
		t.Fatal("unexpected preview profile or payload")
	}
	if !strings.Contains(invoker.prompt, `"expectedEvaluations":2`) || !strings.Contains(invoker.prompt, `"source":2`) {
		t.Fatal("missing explicit evidence indices")
	}
	for _, source := range []int{-1, 0, 1, 3} {
		l := got.Evaluations[0]
		l.Source = source
		if l.CitedBy(items) {
			t.Fatal("wrong source", source)
		}
	}
	for _, quote := range []string{"", "grant", "$99,000 grant", "Builders can apply...grant"} {
		l := got.Evaluations[0]
		l.Quote = quote
		if l.CitedBy(items) {
			t.Fatal("invalid quote")
		}
	}
	invoker.raw = `{"evaluations":[]}`
	if _, _, _, err := r.Investigate(context.Background(), "Question", items, ""); err != ErrEvaluationCoverage {
		t.Fatal("empty response", err)
	}
	invoker.raw = `{"claims":[]}`
	if _, _, _, err := r.Investigate(context.Background(), "Question", items, ""); err == nil {
		t.Fatal("accepted snapshot")
	}
}
func TestInvestigationCoverage(t *testing.T) {
	var result Investigation
	for i := 12; i > 0; i-- {
		result.Evaluations = append(result.Evaluations, Lead{Source: i, Relevance: "irrelevant", Kind: "other", Detail: "none"})
	}
	if !result.Complete(12) || result.Complete(11) {
		t.Fatal("wrong coverage")
	}
	for _, idx := range []int{0, -1, 13, 2} {
		result.Evaluations[11].Source = idx
		if result.Complete(12) {
			t.Fatalf("accepted index %d", idx)
		}
	}
	result.Evaluations[11].Source = 1
	result.Evaluations[11].Text = "unsupported"
	if result.Complete(12) {
		t.Fatal("accepted text in excluded item")
	}
}
