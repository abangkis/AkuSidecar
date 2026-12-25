package engine

import (
	"cmp"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/livingtopics"
)

const maxDiscoveryFindings = 8

type discoverySelection struct {
	findings, other          []DiscoveryFinding
	claims, validated, kinds int
}

// Match the reviewed source index before ranking. Original reference numbers
// remain stable across request and response permutations.
func selectDiscovery(evaluations []livingtopics.Lead, items []livingtopics.PreviewEvidence, positions []int, reviewed []domain.TopicHit) discoverySelection {
	result := discoverySelection{findings: []DiscoveryFinding{}}
	var pool []livingtopics.Lead
	for _, lead := range evaluations {
		if lead.Relevance != "direct" && lead.Relevance != "related" {
			continue
		}
		result.claims++
		if lead.CitedBy(items) {
			pool = append(pool, lead)
		}
	}
	result.validated = len(pool)
	kinds := map[string]int{}
	origins := map[string]int{}
	platforms := map[domain.Source]int{}
	// Direct relevance dominates. A new opportunity type can outweigh one
	// detail level, never two. Source diversity breaks otherwise close ties.
	score := func(l livingtopics.Lead) int {
		value := 0
		if l.Relevance == "direct" {
			value += 32
		}
		switch l.Detail {
		case "detailed":
			value += 16
		case "partial":
			value += 8
		}
		if l.Kind != "other" && kinds[l.Kind] == 0 {
			value += 12
		}
		return value
	}
	// Break remaining ties by stable post identity, never array order.
	prefer := func(a, b livingtopics.Lead) bool {
		x, y := reviewed[a.Source-1], reviewed[b.Source-1]
		return cmp.Or(
			cmp.Compare(score(b), score(a)),
			cmp.Compare(kinds[a.Kind], kinds[b.Kind]),
			cmp.Compare(origins[x.Ref.Kind], origins[y.Ref.Kind]),
			cmp.Compare(platforms[x.Source], platforms[y.Source]),
			cmp.Compare(x.Ref.ID, y.Ref.ID),
			cmp.Compare(x.Ref.Candidate, y.Ref.Candidate),
			cmp.Compare(x.Ref.Kind, y.Ref.Kind),
			cmp.Compare(positions[a.Source-1], positions[b.Source-1]),
		) < 0
	}
	for len(pool) > 0 {
		best := 0
		for i := 1; i < len(pool); i++ {
			if prefer(pool[i], pool[best]) {
				best = i
			}
		}
		l := pool[best]
		pool = append(pool[:best], pool[best+1:]...)
		idx := l.Source - 1
		kinds[l.Kind]++
		origins[reviewed[idx].Ref.Kind]++
		platforms[items[idx].Platform]++
		finding := DiscoveryFinding{
			Text: l.Text, Quote: l.Quote, Check: l.Check, Assessment: "Tentative", References: []int{positions[idx]},
		}
		if len(result.findings) < maxDiscoveryFindings {
			result.findings = append(result.findings, finding)
			result.kinds = len(kinds)
		} else {
			result.other = append(result.other, finding)
		}
	}
	return result
}
