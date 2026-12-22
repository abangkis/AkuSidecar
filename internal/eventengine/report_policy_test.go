package eventengine

import (
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestNewOverlapMatrix(t *testing.T) {
	first, next := "2026-01-01T00:00:00Z", "2026-01-03T00:00:00Z"
	target := domain.SemanticEvent{ID: "one", CanonicalClaim: "Plant opened", EventStart: &first, EventEnd: &first, KnownDeltas: []domain.SemanticEventDelta{{Claim: "Capacity increased to 50 MW"}}}
	catalog := []domain.SemanticEvent{target}
	alias := "event_001"
	var missed, falseMerges, repeats, distinct int
	for _, tc := range []struct {
		name, delta, claim string
		otherDay, repeat   bool
	}{
		{"different author", "new_event", "Second report of the opening", false, true},
		{"known fact", "material_update", "Capacity increased to 50 MW", false, true},
		{"known headline", "material_update", "Plant opened", false, true},
		{"different occurrence", "new_event", "Plant opened", true, false},
		{"changed capacity", "material_update", "Capacity increased to 80 MW", false, false},
		{"conflicting report", "contradiction", "Plant remains closed", false, false},
		{"new effect", "new_consequence", "Power exports started", false, false},
	} {
		c := domain.SemanticCandidate{Alias: "c", Source: domain.SourceLinkedIn, Author: "Another reporter", WhatChanged: tc.claim, Item: domain.ReasonedItem{KnowledgeDelta: tc.delta}}
		d := domain.SemanticDecision{CandidateAlias: "c", TargetAlias: &alias, Relation: "duplicate_report", Confidence: .99}
		if tc.otherDay {
			d.Event.EventStart = &next
			d.Event.EventEnd = &next
		}
		resolve := func(guarded bool) domain.ResolvedSemanticReport {
			return (reportPolicy{guarded: guarded, expectComparison: true}).resolveReports([]domain.SemanticCandidate{c}, catalog, catalog, domain.SemanticResolution{Decisions: []domain.SemanticDecision{d}}, nil, nil, 30, .92)[0]
		}
		if resolve(false).Relation != "duplicate_report" {
			t.Fatal(tc.name, "Current changed")
		}
		got := resolve(true)
		if tc.repeat {
			repeats++
			if got.Relation != "duplicate_report" || got.Event.ID != "one" {
				missed++
				t.Error(tc.name)
			}
		} else {
			distinct++
			if got.Relation == "duplicate_report" || got.Event.ID == "one" {
				falseMerges++
				t.Error(tc.name)
			}
			if got.Confidence != 0 || got.Reason != domain.UnresolvedOverlapReason || got.Event.CanonicalClaim != tc.claim {
				t.Error(tc.name, "unverified identity")
			}
		}
	}
	t.Logf("missed duplicates %d/%d, false merges %d/%d", missed, repeats, falseMerges, distinct)
}

func TestNewOverlapTimeoutHonorsExactAndUserConstraints(t *testing.T) {
	catalog := []domain.SemanticEvent{{ID: "known", CanonicalClaim: "Original"}}
	cs := []domain.SemanticCandidate{{Alias: "a", EvidenceKey: "exact"}, {Alias: "b", EvidenceKey: "correction"}, {Alias: "c", EvidenceKey: "other"}}
	constraints := map[string]map[string]string{"exact": {"known": "exact_source_replay"}, "correction": {"known": "must_merge"}}
	novelty := map[string]map[string]string{"correction": {"known": "material_update"}}
	reports := (reportPolicy{guarded: true, expectComparison: true}).resolveReports(cs, nil, catalog, domain.SemanticResolution{}, constraints, novelty, 30, .92)
	if reports[0].Relation != "duplicate_report" || reports[1].Relation != "material_update" || reports[2].Reason != domain.UnresolvedOverlapReason {
		t.Fatal(reports)
	}
}

func TestNewOverlapWithinBatch(t *testing.T) {
	id := "a"
	cs := []domain.SemanticCandidate{{Alias: id, WhatChanged: "Plant opens"}, {Alias: "b", WhatChanged: "Capacity doubled"}, {Alias: "c", WhatChanged: "Capacity doubled", Item: domain.ReasonedItem{KnowledgeDelta: "material_update"}}}
	decisions := []domain.SemanticDecision{{CandidateAlias: id, Relation: "new_event"}, {CandidateAlias: "b", TargetAlias: &id, Relation: "material_update", Confidence: .96}, {CandidateAlias: "c", TargetAlias: &id, Relation: "duplicate_report", Confidence: .97}}
	reports := (reportPolicy{guarded: true, expectComparison: true}).resolveReports(cs, nil, nil, domain.SemanticResolution{Decisions: decisions}, nil, nil, 30, .92)
	if reports[1].Relation != "material_update" || reports[2].Relation != "duplicate_report" || reports[0].Event.ID != reports[2].Event.ID {
		t.Fatal(reports)
	}
}
