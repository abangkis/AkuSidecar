package store

import (
	"strings"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestLinkedInVideoAssetConflict(t *testing.T) {
	const owner = "linkedin:activity:7411111111111111111"
	const mp4 = "https://dms.licdn.com/playlist/example/mp4-720p/0/video"
	const cover = "https://media.licdn.com/dms/image/v2/example/videocover/0/frame"
	const wrong = "https://dms.licdn.com/playlist/vid/v2/Example/mp4-720p/0/video"
	const source = domain.SourceLinkedIn
	block := func(stream, poster string) domain.Block {
		b := linkedInPlaybackObservation(owner, stream).Snapshots[0].Blocks[0]
		if poster != "" {
			b.Media[0]["posterUrl"], b.Media[0]["url"] = poster, poster
		}
		return b
	}
	job := domain.MediaRecapture{TimelineID: "card", Source: source}
	project := func(b domain.Block) map[string]any {
		return projectVideoMedia(domain.TimelineItem{ID: job.TimelineID, Source: source}, "primary", b, videoOwner(source, b))[0]
	}
	for _, poster := range []string{"", cover} {
		b := block(wrong, poster)
		m := project(b)
		if m["videoConflict"] != true || m["playbackUrl"] != nil || projectedRef(m) != "" || m["posterUrl"] == nil || b.Media[0]["playbackUrl"] != wrong {
			t.Errorf("projection exposed a foreign asset or changed stored evidence")
		}
	}
	for _, old := range []domain.Block{block(mp4, ""), block("", cover)} {
		m := project(old)
		id := m["videoIdentity"].(map[string]any)
		if id["strength"] != "single" {
			t.Fatal("CDN path promoted to a durable native ID")
		}
		target := domain.VideoTarget{AssetRef: projectedRef(m), Generation: 1, CandidateRef: stringValue(id, "candidateRef")}
		slot, ok := storedVideoSlot(job.TimelineID, source, old, target)
		if !ok {
			t.Fatal("fixture target missing")
		}
		fresh := block(mp4+"?new", cover)
		foreign := block(wrong, strings.Replace(cover, "/example/", "/Example/", 1))
		for _, tc := range []struct {
			blocks []domain.Block
			want   string
		}{
			{[]domain.Block{fresh}, mp4 + "?new"},
			{[]domain.Block{foreign}, ""},
			{[]domain.Block{block(wrong, cover)}, ""},
			{[]domain.Block{fresh, foreign}, ""},
			{[]domain.Block{foreign, fresh}, ""},
		} {
			stream, _, _ := replacementStream(job, target, slot, domain.Observation{Snapshots: []domain.Snapshot{{Blocks: tc.blocks}}})
			if stream != tc.want {
				t.Errorf("wrong replacement for %d blocks: %q", len(tc.blocks), stream)
			}
			if len(tc.blocks) == 1 && samePlaybackTarget(source, old, tc.blocks[0]) != (tc.want != "") {
				t.Error("legacy recovery did not enforce asset consistency")
			}
		}
	}
}
