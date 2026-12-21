package experimental_test

import (
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/recommendation/experimental"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

// This input exists only in tests. No profile cache, operational data or delivery handle.
type sample struct {
	signals    []preference.Signal
	candidates []domain.CandidateAssessment
	options    selection.Options
}

func fixture(hits, limit int) sample {
	f := sample{options: selection.Options{Mode: "guarded_live", Limit: limit}}
	for i := 0; i < 3; i++ {
		tag := "other"
		if i < hits {
			tag = "returning"
		}
		f.signals = append(f.signals, preference.Signal{Direction: "less", Tags: []string{tag}})
	}
	f.candidates = []domain.CandidateAssessment{
		{EvidenceKey: "returning", TopicTags: []string{"returning"}, Materiality: .83, Novelty: .85, Actionability: .8, Urgency: .8, EvidenceStrength: .9},
		{EvidenceKey: "neutral", Materiality: .5, Novelty: .5, EvidenceStrength: .8},
	}
	return f
}

func current(f sample) []recommendation.Proposal {
	p := recommendation.Current{}
	return p.AssessBatch(recommendation.Batch{Candidates: f.candidates, Profile: p.BuildProfile(f.signals), Options: f.options})
}

type delta struct {
	Key           string
	Before, After domain.SelectionDecision
}

// Compare by evidence key because selection changes the output order.
// Ignore policy version alone and expose no publishable New batch.
func compare(f sample, base []recommendation.Proposal) []delta {
	next := experimental.Fit(f.signals).WithRepeatedVeto().Assess(f.candidates, f.options)
	byKey := make(map[string]domain.SelectionDecision, len(next))
	for _, p := range next {
		byKey[p.EvidenceKey] = p.Decision
	}
	var changes []delta
	for _, p := range base {
		a, b := p.Decision, byKey[p.EvidenceKey]
		if a.Selected != b.Selected || a.Reason != b.Reason {
			changes = append(changes, delta{p.EvidenceKey, a, b})
		}
	}
	return changes
}

func TestPassive(t *testing.T) {
	for _, tc := range []struct {
		name              string
		hits, limit, size int
	}{
		{"return", 2, 2, 1}, {"full", 2, 1, 2}, {"discovery", 2, 1, 2}, {"third_negative", 3, 2, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture(tc.hits, tc.limit)
			if tc.name == "full" {
				// A weakly aligned incumbent does not qualify for the discovery slot.
				f.candidates[1].TopicTags = []string{"other"}
				f.candidates[1].EvidenceKey = "incumbent"
			}
			base := current(f)
			changes := compare(f, base)
			t.Logf("%s: Current -> %s: %+v", tc.name, experimental.RepeatedVersion, changes)
			if len(base) != 2 || base[0].EvidenceKey != f.candidates[1].EvidenceKey || !base[0].Decision.Selected || base[1].Decision.Reason != domain.SelectionPreferenceSuppressed || len(changes) != tc.size {
				t.Fatalf("unexpected baseline or delta: %+v", base)
			}
			if tc.name == "discovery" {
				if !changes[0].After.Selected || changes[0].After.Reason != domain.SelectionDiscovery ||
					changes[1].After.Selected || changes[1].After.Reason != domain.SelectionDisplacedByDiscovery {
					t.Fatal(changes)
				}
				return
			}
			if tc.size > 0 {
				d := changes[len(changes)-1]
				if d.Key != "returning" || !d.After.Selected || d.After.Reason != domain.SelectionBaseline {
					t.Fatal(d)
				}
			}
			if tc.size == 2 && (changes[0].Key != "incumbent" || changes[0].After.Selected) {
				t.Fatal(changes)
			}
		})
	}
	t.Run("promotion", func(t *testing.T) {
		f := fixture(3, 3)
		for i := 0; i < 3; i++ {
			f.signals = append(f.signals, preference.Signal{Direction: "more", Tags: []string{"models"}})
		}
		f.candidates = append(f.candidates, domain.CandidateAssessment{EvidenceKey: "promoted", TopicTags: []string{"models"}, Materiality: .2, EvidenceStrength: .8, Novelty: .5, Actionability: .4, Urgency: .3})
		base := current(f)
		if base[0].EvidenceKey != "promoted" || base[0].Decision.Reason != domain.SelectionPreferencePromotion || !base[0].Decision.Selected || len(compare(f, base)) != 0 {
			t.Fatal(base)
		}
		t.Log("promoted by both policies")
	})
}
