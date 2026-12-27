package store

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// This synthetic example is also exercised by the AkuBridge adapter tests.
const (
	embedOwner       = "linkedin:ugcpost:7422222222222222222"
	embedRoute       = "https://www.linkedin.com/feed/update/urn:li:ugcPost:7422222222222222222/"
	embedActivity    = "linkedin:activity:7411111111111111111"
	embedMessage     = "A complete original message about the one published video with its own full text and a verified cover."
	embedPlaylist    = "https://dms.licdn.com/playlist/vid/v2/Example_aB-12/"
	embedPoster      = embedPlaylist + "thumbnail-low/0/original"
	embedStream      = embedPlaylist + "mp4-720p-30fp-crf28/0/video"
	embedFingerprint = "2f50743e6221f27b03f8be2a5aa74d292367a875c92d25665b51863a28b25a97"
)

func embedCoverBlock() domain.Block {
	return domain.Block{
		PlatformID: embedOwner, Permalink: embedRoute, ContentKind: "video", RelationshipType: "original",
		Author: "Cafe\u0301 Example", Text: strings.Replace(embedMessage, "original message", "original \n message", 1),
		Presentation:  map[string]any{"permalinkSource": "embed_urn", "textCompleteness": "no_collapse_observed"},
		Media:         []map[string]any{{"kind": "image", "url": embedPoster}},
		MediaRecovery: map[string]any{"expectedKinds": []string{"video"}, "outcome": "unresolved"},
	}
}

func embedVideoObservation() domain.Observation {
	o := linkedInPlaybackObservation(embedActivity, embedStream)
	o.PageURL = embedRoute
	b := &o.Snapshots[0].Blocks[0]
	b.Author = "Café Example"
	b.Text = embedMessage
	b.RelationshipType = "original"
	b.Media[0]["posterUrl"], b.Media[0]["url"] = embedPlaylist+"thumbnail-high/0/fresh", embedPlaylist+"thumbnail-high/0/fresh"
	b.MediaRecovery = map[string]any{
		"outcome": "recovered", "method": linkedInEmbedPolicy,
		"linkedInEmbedVideo": map[string]any{"policy": linkedInEmbedPolicy, "requestedPost": embedOwner, "link": embedActivity, "article": embedActivity, "meta": embedActivity},
	}
	return o
}

func seedLinkedInEmbed(t *testing.T, s *Store) (string, domain.VideoTarget) {
	t.Helper()
	item, key, _ := insertLinkedInPlaybackFixture(t, s)
	o := linkedInPlaybackObservation(key, "")
	b := embedCoverBlock()
	b.EvidenceKey = key
	o.Snapshots[0].Blocks[0] = b
	raw, err := json.Marshal(o)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("UPDATE observations SET observation_json=? WHERE id='observation-linkedin-playback-fixture'", string(raw)); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("UPDATE timeline_items SET item_json=json_set(item_json,'$.sourceUrl',?) WHERE id=?", embedRoute, item); err != nil {
		t.Fatal(err)
	}
	before, err := s.TimelineItem(context.Background(), item)
	if err != nil || before.Evidence == nil || len(before.Evidence.Media) != 1 {
		t.Fatal("missing cover", err)
	}
	ref := projectedRef(before.Evidence.Media[0])
	if ref != "va1_432eabcb6745d8ee8d129e5da69d624f" {
		t.Fatalf("unexpected target %q", ref)
	}
	return item, domain.VideoTarget{AssetRef: ref, Generation: 1}
}

func TestLinkedInEmbedRecapture(t *testing.T) {
	for _, scenario := range []string{"match", "legacy", "no-stamp", "headless", "stale", "wrong-author", "wrong-post", "wrong-asset", "mixed", "stripped-proof", "provenance-only", "internal"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := context.Background()
			s := openTestStore(t)
			item, target := seedLinkedInEmbed(t, s)
			request := &target
			backend := []string{"bridge"}
			switch scenario {
			case "legacy":
				request = nil
			case "no-stamp":
				backend = nil
			case "headless":
				backend[0] = "headless"
			}
			job, err := s.CreateTargetedMediaRecapture(ctx, item, domain.MediaRecaptureBackground, domain.MediaRecaptureUnresolvedVideo, nil, nil, request, backend...)
			if err != nil {
				t.Fatal(err)
			}
			if scenario == "headless" {
				if job.Payload["linkedInCoverFingerprint"] != nil {
					t.Fatal("issued to a headless collector")
				}
				return
			}
			job, err = s.ClaimMediaRecapture(ctx, job.ID, "bridge-test")
			if err != nil || job.Status != "claimed" {
				t.Fatal("not claimed", err)
			}
			if scenario == "legacy" || scenario == "no-stamp" {
				if job.Payload["linkedInCoverFingerprint"] != nil {
					t.Fatal("issued to an implicit request")
				}
			} else if job.Payload["linkedInCoverFingerprint"] != embedFingerprint {
				t.Fatalf("wrong request digest %v", job.Payload["linkedInCoverFingerprint"])
			}
			o := embedVideoObservation()
			fresh := &o.Snapshots[0].Blocks[0]
			switch scenario {
			case "internal":
				if _, err := s.CompleteHeadlessMediaRecapture(ctx, job.ID, o); err == nil {
					t.Fatal("accepted a different collector")
				}
				return
			case "stale":
				if _, err = s.db.Exec("UPDATE observations SET observation_json=json_set(observation_json,'$.snapshots[0].blocks[0].text',?) WHERE id='observation-linkedin-playback-fixture'", embedMessage+" Changed."); err != nil {
					t.Fatal(err)
				}
			case "wrong-author":
				fresh.Author = "Other"
			case "wrong-post":
				fresh.MediaRecovery["linkedInEmbedVideo"].(map[string]any)["requestedPost"] = embedActivity
			case "wrong-asset":
				fresh.Media[0]["playbackUrl"] = strings.Replace(embedStream, "Example_", "example_", 1)
			case "stripped-proof", "provenance-only":
				// An incomplete Embed cannot fall through to ordinary same-post
				// matching even if the sender rewrites the activity as the UGC ID.
				fresh.PlatformID, fresh.Permalink = embedOwner, embedRoute
				delete(fresh.MediaRecovery, "linkedInEmbedVideo")
				if scenario == "provenance-only" {
					delete(fresh.MediaRecovery, "method")
					fresh.Media[0]["provenance"] = linkedInEmbedPolicy
				}
			case "mixed":
				o.Snapshots[0].Blocks = append(o.Snapshots[0].Blocks, embedCoverBlock())
			}
			before, err := s.TimelineItem(ctx, item)
			if err != nil {
				t.Fatal(err)
			}
			done, err := s.CompleteMediaRecapture(ctx, job.ID, o)
			if err != nil {
				t.Fatal(err)
			}
			after, err := s.TimelineItem(ctx, item)
			if err != nil || after.Evidence == nil || len(after.Evidence.Media) != 1 {
				t.Fatal("lost evidence", err)
			}
			if scenario != "match" {
				if done.Outcome != "unavailable" || !reflect.DeepEqual(before.Evidence, after.Evidence) {
					t.Fatal("changed card after a failed cross-check")
				}
				return
			}
			m := after.Evidence.Media[0]
			id, _ := m["videoIdentity"].(map[string]any)
			if done.Outcome != "recovered" || m["playbackUrl"] != embedStream || m["url"] != embedPoster ||
				projectedRef(m) != target.AssetRef || id["generation"] != int64(2) || stringValue(id, "candidateRef") == "" {
				t.Fatal("failed to update precisely one bound slot", done.Outcome)
			}
			after.Evidence.Media = before.Evidence.Media
			if !reflect.DeepEqual(before.Evidence, after.Evidence) || after.Evidence.PlatformID != embedOwner {
				t.Fatal("replaced original post data with the activity")
			}
			if _, err = s.CreateTargetedMediaRecapture(ctx, item, domain.MediaRecaptureBackground, domain.MediaRecaptureUnresolvedVideo, nil, nil, &target, "bridge"); err == nil {
				t.Fatal("reused a stale generation")
			}
		})
	}
}

func TestLinkedInEmbedIneligibleCover(t *testing.T) {
	target := domain.VideoTarget{Generation: 1, AssetRef: "va1_432eabcb6745d8ee8d129e5da69d624f"}
	for name, mutate := range map[string]func(*domain.Block){
		"unverified locator": func(b *domain.Block) { delete(b.Presentation, "permalinkSource") },
		"truncated":          func(b *domain.Block) { b.Presentation["textCompleteness"] = "collapsed" },
		"ellipsis":           func(b *domain.Block) { b.Text += "…" },
		"short":              func(b *domain.Block) { b.Text = "Brief" },
		"repost":             func(b *domain.Block) { b.RelationshipType = "repost" },
		"quoted":             func(b *domain.Block) { b.QuotedPost = map[string]any{"text": "comment"} },
		"conflict":           func(b *domain.Block) { b.Media[0]["videoConflict"] = true },
		"two covers":         func(b *domain.Block) { b.Media = append(b.Media, b.Media[0]) },
		"not a cover":        func(b *domain.Block) { b.Media[0]["url"] = embedPlaylist + "photo/0/unrelated" },
		"different route":    func(b *domain.Block) { b.Permalink = strings.Replace(embedRoute, "ugcPost", "activity", 1) },
		"stream available":   func(b *domain.Block) { b.Media[0]["playbackUrl"] = embedStream },
	} {
		b := embedCoverBlock()
		mutate(&b)
		if linkedInCoverFingerprint(b, target) != "" {
			t.Errorf("issued a fingerprint for %s", name)
		}
	}
}

func TestLinkedInEmbedRejectsInconsistentEvidence(t *testing.T) {
	target := domain.VideoTarget{Generation: 1, AssetRef: "va1_432eabcb6745d8ee8d129e5da69d624f"}
	job := domain.MediaRecapture{Source: domain.SourceLinkedIn, TargetURL: embedRoute, Payload: map[string]any{
		"captureCollector": map[string]any{"version": 1, "backend": "bridge"}, "linkedInCoverFingerprint": embedFingerprint,
		"foregroundAuthorized": false, "reason": "unresolved_video",
	}}
	slot := videoSlot{owner: embedCoverBlock(), role: "primary", strength: "single"}
	if verifiedLinkedInEmbed(job, target, slot, embedVideoObservation()) != embedStream {
		t.Fatal("positive control failed")
	}
	for name, mutate := range map[string]func(*domain.Block, map[string]any){
		"policy":       func(_ *domain.Block, p map[string]any) { p["policy"] = "unrecognized" },
		"metadata":     func(_ *domain.Block, p map[string]any) { p["meta"] = embedOwner },
		"article":      func(_ *domain.Block, p map[string]any) { delete(p, "article") },
		"link":         func(_ *domain.Block, p map[string]any) { p["link"] = "linkedin:activity:12345" },
		"changed text": func(b *domain.Block, _ map[string]any) { b.Text += "!" },
		"forged route": func(b *domain.Block, _ map[string]any) { b.Permalink = embedRoute },
		"mixed cover":  func(b *domain.Block, _ map[string]any) { b.Media[0]["url"] = embedPoster },
		"unbound stream": func(b *domain.Block, _ map[string]any) {
			b.Media[0]["playbackUrl"] = "https://dms.licdn.com/playlist/other/mp4-720p/0/video"
		},
		"untrusted host": func(b *domain.Block, _ map[string]any) {
			b.Media[0]["playbackUrl"] = strings.Replace(embedStream, "dms.licdn.com", "other.example", 1)
		},
		"path traversal": func(b *domain.Block, _ map[string]any) { b.Media[0]["playbackUrl"] = embedStream + "/../other" },
		"invalid rendition": func(b *domain.Block, _ map[string]any) {
			b.Media[0]["playbackUrl"] = strings.Replace(embedStream, "720p", "9900p", 1)
		},
		"ambiguous player": func(b *domain.Block, _ map[string]any) { b.Media = append(b.Media, b.Media[0]) },
	} {
		o := embedVideoObservation()
		b := &o.Snapshots[0].Blocks[0]
		mutate(b, b.MediaRecovery["linkedInEmbedVideo"].(map[string]any))
		if verifiedLinkedInEmbed(job, target, slot, o) != "" {
			t.Errorf("admitted %s", name)
		}
	}
	o := embedVideoObservation()
	o.PageURL = "https://www.linkedin.com/feed/update/urn:li:share:12345/?next=" + embedRoute
	if verifiedLinkedInEmbed(job, target, slot, o) != "" {
		t.Fatal("accepted a different managed tab")
	}
}
