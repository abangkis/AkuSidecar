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
	invoker := &fakeInvoker{raw: `{"findings":[{"source":2,"text":"A post reports a grant.","quote":"$20,000 grant","check":"Is the deadline still current?"}]}`}
	r := &StructuredResolver{invoker: invoker}
	got, _, _, err := r.Investigate(context.Background(), "Startup Funding Opportunities", items, "luna_high")
	if err != nil || len(got.Findings) != 1 || !got.Findings[0].CitedBy(items) {
		t.Fatal(err, got)
	}
	if !json.Valid([]byte(investigationSchema)) || invoker.profile != InvestigationProfile || invoker.profile == ExecutionProfile || !strings.Contains(invoker.prompt, title) || strings.Contains(invoker.prompt, "retainedText") {
		t.Fatal("unexpected preview profile or payload")
	}
	for _, source := range []int{-1, 0, 1, 3} {
		l := got.Findings[0]
		l.Source = source
		if l.CitedBy(items) {
			t.Fatal("wrong source", source)
		}
	}
	for _, quote := range []string{"", "grant", "$99,000 grant", "Builders can apply...grant"} {
		l := got.Findings[0]
		l.Quote = quote
		if l.CitedBy(items) {
			t.Fatal("invalid quote")
		}
	}
	invoker.raw = `{"findings":[]}`
	if empty, _, _, err := r.Investigate(context.Background(), "Question", items, ""); err != nil || len(empty.Findings) != 0 {
		t.Fatal("empty response", err)
	}
	invoker.raw = `{"claims":[]}`
	if _, _, _, err := r.Investigate(context.Background(), "Question", items, ""); err == nil {
		t.Fatal("accepted snapshot")
	}
}
