package engine

import (
	"fmt"
	"slices"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/livingtopics"
)

func TestDiscoverySelectionRotations(t *testing.T) {
	// Synthetic fixed evaluations isolate selection from provider variance.
	refs := []int{1, 13, 2, 14, 3, 16, 4, 17, 5, 18, 7, 20}
	var baseline, otherBaseline []int
	for shift := range 12 {
		for responseShift := range 12 {
			var items []livingtopics.PreviewEvidence
			var reviewed []domain.TopicHit
			var positions []int
			var evals []livingtopics.Lead
			for i := range 12 {
				n := refs[(i+shift)%12]
				text := fmt.Sprintf("Funding example %02d", n)
				origin := "timeline"
				if n > 12 {
					origin = "candidate"
				}
				items = append(items, livingtopics.PreviewEvidence{Title: text, Platform: domain.SourceX})
				reviewed = append(reviewed, domain.TopicHit{Ref: domain.TopicEvidenceRef{Kind: origin, ID: fmt.Sprint(n)}, Source: domain.SourceX})
				positions = append(positions, n)
				l := livingtopics.Lead{Source: i + 1, Text: text, Quote: text, Check: "Verify eligibility", Kind: "grant", Detail: "detailed", Relevance: "direct"}
				switch n {
				case 20:
					l.Kind = "accelerator"
					l.Detail = "partial"
				case 18:
					l.Kind = "competition"
					l.Detail = "sparse"
				case 7:
					l.Kind = "investment"
					l.Relevance = "related"
				}
				evals = append(evals, l)
			}
			evals = slices.Concat(evals[responseShift:], evals[:responseShift])
			got := selectDiscovery(evals, items, positions, reviewed)
			if got.validated != 12 || got.claims != 12 || len(got.findings) != 8 || got.kinds != 2 {
				t.Fatal(got)
			}
			var ids []int
			for _, f := range got.findings {
				id := f.References[0]
				if slices.Contains(ids, id) || f.Quote != fmt.Sprintf("Funding example %02d", id) {
					t.Fatal("unstable citation", f)
				}
				ids = append(ids, id)
			}
			var other []int
			for _, f := range got.other {
				id := f.References[0]
				if slices.Contains(ids, id) || slices.Contains(other, id) || f.Quote != fmt.Sprintf("Funding example %02d", id) || f.Check == "" {
					t.Fatal("invalid additional finding", f)
				}
				other = append(other, id)
			}
			if baseline == nil {
				otherBaseline = other
				baseline = ids
				t.Log("fixed evaluations selected", ids)
			}
			if len(other) != 4 || !slices.Equal(other, otherBaseline) || !slices.Equal(ids, baseline) || !slices.Contains(ids, 20) || slices.Contains(ids, 18) || slices.Contains(ids, 7) {
				t.Fatal(shift, responseShift, ids)
			}
		}
	}
}

func TestDiscoverySelectionDoesNotPad(t *testing.T) {
	items := []livingtopics.PreviewEvidence{{Title: "Grant available"}, {Title: "Unrelated update"}, {Title: "No program here"}}
	lead := livingtopics.Lead{Source: 1, Text: "Reported offer", Quote: "Grant available", Relevance: "direct", Detail: "partial", Kind: "grant", Check: "Verify"}
	wrong := lead
	wrong.Source = 2
	skip := livingtopics.Lead{Source: 3, Relevance: "irrelevant", Detail: "none", Kind: "other"}
	result := selectDiscovery([]livingtopics.Lead{wrong, skip, lead}, items, []int{14, 8, 19}, make([]domain.TopicHit, 3))
	if len(result.other) != 0 || result.claims != 2 || result.validated != 1 || len(result.findings) != 1 || result.findings[0].References[0] != 14 {
		t.Fatal(result)
	}
}
