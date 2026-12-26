package store

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestLinkedInVideoCoverBounds(t *testing.T) {
	const thumbnail = "https://dms.licdn.com/playlist/vid/v2/abc/thumbnail-low/0/frame"
	image := func(s string) map[string]any { return map[string]any{"kind": "image", "url": s} }
	block := linkedInPlaybackObservation("linkedin:activity:7411111111111111111", "").Snapshots[0].Blocks[0]
	for _, raw := range []string{
		"https://media.licdn.com/dms/image/v2/abc/feedshare/0/image",
		"https://media.licdn.com/dms/image/v2/abc/feedshare/0/image?q=/videocover/",
		strings.Replace(thumbnail, "dms.", "user@dms.", 1),
		strings.Replace(thumbnail, ".com/", ".com:8443/", 1),
		strings.Replace(thumbnail, "https:", "http:", 1),
		strings.Replace(thumbnail, "thumbnail-low", "thumbnail-shrink_123_456_extra", 1),
		strings.Replace(thumbnail, "dms.licdn.com", "dms.licdn.com.invalid", 1),
	} {
		block.Media = []map[string]any{image(raw)}
		if videoCount(linkedInCoverMedia(block)) != 0 {
			t.Fatalf("non-cover promoted: %s", raw)
		}
	}
	block.Media = []map[string]any{image(thumbnail)}
	block.ContentKind = "post"
	if videoCount(linkedInCoverMedia(block)) != 0 {
		t.Fatal("URL inferred a video without capture evidence")
	}
	block.MediaRecovery = map[string]any{"expectedKinds": []string{"video"}}
	if videoCount(linkedInCoverMedia(block)) != 1 || videoEntry(block.Media[0]) {
		t.Fatal("projection mutated capture")
	}
	block.Media = append(block.Media, image(strings.Replace(thumbnail, "/abc/", "/other/", 1)))
	if _, ok := singlePlaybackTarget(domain.SourceLinkedIn, block); ok {
		t.Fatal("multiple cover targets accepted")
	}
	item := domain.TimelineItem{ID: "cover", Source: domain.SourceLinkedIn, Evidence: &block}
	projectVideoIdentity(&item)
	for _, m := range item.Evidence.Media {
		if m["videoConflict"] != true || projectedRef(m) != "" {
			t.Fatal("ambiguous cover has a target")
		}
	}
}

func TestLinkedInCoverOnlyRecovery(t *testing.T) {
	const cover = "https://media.licdn.com/dms/image/v2/example/videocover-low/0/frame"
	const thumbnail = "https://dms.licdn.com/playlist/vid/v2/example/thumbnail-shrink_720_1280/0/frame"
	const other = "https://media.licdn.com/dms/image/v2/other/feedshare/0/photo"
	const stream = "https://dms.licdn.com/playlist/vid/v2/example/mp4-720p/0/video"
	for _, tc := range []struct{ name, poster, next string }{
		{"legacy-conflict", cover, "foreign"}, {"thumbnail", thumbnail, "example"},
		{"cover", cover, "example"}, {"wrong-asset", thumbnail, "foreign"},
		{"recycled-owner", cover, "recycled"}, {"ambiguous", cover, "ambiguous"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s := openTestStore(t)
			item, key, _ := insertLinkedInPlaybackFixture(t, s)
			initial := linkedInPlaybackObservation(key, "")
			original := &initial.Snapshots[0].Blocks[0]
			original.Media = []map[string]any{{"kind": "image", "url": tc.poster}, {"kind": "image", "url": other}}
			original.MediaRecovery = map[string]any{"expectedKinds": []string{"video"}, "outcome": "unresolved"}
			raw, err := json.Marshal(initial)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, "UPDATE observations SET observation_json=? WHERE id='observation-linkedin-playback-fixture'", string(raw)); err != nil {
				t.Fatal(err)
			}
			read := func() domain.Block {
				value, err := s.TimelineItem(ctx, item)
				if err != nil || value.Evidence == nil {
					t.Fatal("no evidence", err)
				}
				return *value.Evidence
			}
			before := read()
			var target *domain.VideoTarget
			if tc.name != "legacy-conflict" {
				if !videoEntry(before.Media[0]) || projectedRef(before.Media[0]) == "" || before.Media[0]["playbackUrl"] != nil {
					t.Fatal("known video cover not addressable as a single unresolved player")
				}
				target = &domain.VideoTarget{AssetRef: projectedRef(before.Media[0]), Generation: 1}
			}
			job, err := s.CreateTargetedMediaRecapture(ctx, item, domain.MediaRecaptureBackground, domain.MediaRecaptureUnresolvedVideo, nil, nil, target)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.ClaimMediaRecapture(ctx, job.ID, "bridge-test"); err != nil {
				t.Fatal(err)
			}
			fresh := linkedInPlaybackObservation(key, stream)
			b := &fresh.Snapshots[0].Blocks[0]
			b.Text = "A subsequent capture must never replace the original text."
			switch tc.next {
			case "foreign":
				for _, field := range []string{"url", "posterUrl", "playbackUrl"} {
					b.Media[0][field] = strings.Replace(stringValue(b.Media[0], field), "/example/", "/foreign/", 1)
				}
			case "recycled":
				b.PlatformID = "linkedin:activity:7411111111111111112"
			case "ambiguous":
				b.Media = append(b.Media, b.Media[0])
			}
			done, err := s.CompleteMediaRecapture(ctx, job.ID, fresh)
			after := read()
			if after.Text != before.Text || len(after.Media) != 2 || after.Media[1]["url"] != other || after.Media[0]["url"] != tc.poster {
				t.Fatal("recovery replaced the saved post, cover or adjacent image")
			}
			if tc.next == "example" {
				if err != nil || done.Outcome != "recovered" || after.Media[0]["playbackUrl"] != stream || projectedRef(after.Media[0]) != target.AssetRef {
					t.Fatal("matching progressive stream did not reach the original slot", err)
				}
				if tc.name == "thumbnail" && os.Getenv("AKU_VIDEO_LAB_PROJECT") == "1" {
					raw, err := json.Marshal(after)
					if err != nil {
						t.Fatal(err)
					}
					t.Logf("SYNTHETIC_LINKEDIN_COVER=%s", raw)
				}
			} else if err != nil || after.Media[0]["playbackUrl"] != nil || done.Outcome != "unavailable" {
				t.Fatal("unverified recovery attached a different video")
			}
		})
	}
}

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
