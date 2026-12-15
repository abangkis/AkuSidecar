package eventengine

import (
	"reflect"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestShortlistParityForMultipleCandidatesAndTies(t *testing.T) {
	candidates := []domain.SemanticCandidate{
		{WhatChanged: "Meridian transit opens central station", EventKey: "station-open", TopicTags: []string{"rail"}},
		{WhatChanged: "Orchid studios announces autumn season", EventKey: "orchid-autumn"},
	}
	catalog := []domain.SemanticEvent{
		{ID: "station", CanonicalClaim: "Meridian transit central station", LastSeenAt: "2026-10-01"},
		{ID: "orchid", CanonicalClaim: "Orchid studios autumn season", LastSeenAt: "2026-10-02"},
		{ID: "tie", CanonicalClaim: "Meridian transit central station", LastSeenAt: "2026-10-01"},
		{ID: "unrelated", CanonicalClaim: "Satellite weather report"},
	}
	for n := 0; n <= len(candidates); n++ {
		for limit := 0; limit <= len(catalog)+1; limit++ {
			want, signal := referenceShortlist(candidates[:n], catalog, limit)
			got, actual := rankShortlist(candidates[:n], catalog, limit)
			if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(signal, actual) {
				t.Fatalf("changed ranking at candidates=%d limit=%d", n, limit)
			}
		}
	}
}

func TestReplayGuardPreservesAliasPrefix(t *testing.T) {
	cs := []domain.SemanticCandidate{{WhatChanged: "Meridian transit central station"}}
	events := make([]domain.SemanticEvent, 10)
	for i := range events {
		events[i].CanonicalClaim = "Meridian transit central"
	}
	events[6].Actor = "Meridian"
	shorter := adaptiveReplayList(cs, events)
	if len(shorter) != 5 {
		t.Fatalf("adaptive size=%d", len(shorter))
	}
	guarded := guardedReplayList(cs, events, shorter)
	if !reflect.DeepEqual(guarded, events[:7]) {
		t.Fatal("actor match lost or event aliases shifted")
	}
}
