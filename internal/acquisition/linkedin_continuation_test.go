package acquisition

import (
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestLinkedInContinuationKeepsZeroWithItsAnchor(t *testing.T) {
	obs := domain.Observation{Source: domain.SourceLinkedIn, Snapshots: []domain.Snapshot{
		{ScrollY: 0, Blocks: []domain.Block{{PlatformID: "linkedin:activity:123456"}}},
		{ScrollY: 430, Blocks: []domain.Block{{PlatformID: "linkedin:activity:789012"}}},
	}, Coverage: map[string]any{"frontier": map[string]any{"scrollY": float64(430), "anchorKeys": []string{"last"}}}}
	got := ContinuationFrom(obs)
	if got["startScrollY"] != 0 || got["anchorKeys"].([]string)[0] != "linkedin:activity:123456" {
		t.Fatal(got)
	}
	obs.Snapshots[0].Blocks = nil
	if got = ContinuationFrom(obs); got["startScrollY"] != 430 {
		t.Fatal(got)
	}
}
