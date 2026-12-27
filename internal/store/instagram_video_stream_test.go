package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestInstagramVideoStream(t *testing.T) {
	for _, route := range []string{"p", "reel"} {
		t.Run(route, func(t *testing.T) {
			ctx := context.Background()
			b := igAssetBlock(route, "45", "46")
			b.Media[1]["playbackUrl"] = "https://s.fbcdn.net/other.mp4"
			b.Media[0]["videoGeneration"] = 2
			db, _, exec, _, targetFor := seedRouteVideo(t, b)
			setURL := func(u string) {
				data, _ := json.Marshal(map[string]string{"sourceUrl": u})
				exec("UPDATE timeline_items SET item_json=? WHERE id='card'", string(data))
			}
			setURL(b.Permalink)
			exec("UPDATE sessions SET status='completed'")
			first, second := targetFor(0), targetFor(1)
			if first.Generation != 2 || first.AssetRef == second.AssetRef {
				t.Fatal("invalid fixture")
			}
			check := func(id string, target domain.VideoTarget, want string) {
				t.Helper()
				raw, err := db.InstagramVideoStream(ctx, id, target)
				if raw != want || (want == "") != (err != nil) {
					t.Fatalf("unexpected stream availability: got %t err %v", raw != "", err)
				}
			}
			check("card", first, b.Media[0]["playbackUrl"].(string))
			check("card", second, b.Media[1]["playbackUrl"].(string))
			check("missing", first, "")
			stale := first
			stale.Generation--
			check("card", stale, "")
			stale = first
			stale.CandidateRef = second.CandidateRef
			check("card", stale, "")
			stale.CandidateRef = ""
			check("card", stale, "")
			stale = first
			stale.AssetRef = second.AssetRef
			check("card", stale, "")
			setURL("https://www.instagram.com/p/Other/")
			check("card", first, "")
			setURL(b.Permalink)
			exec("UPDATE sessions SET status='running'")
			check("card", first, "")
			exec("UPDATE sessions SET status='partial'")
			check("card", first, b.Media[0]["playbackUrl"].(string))
			exec("UPDATE timeline_items SET source='x'")
			check("card", first, "")
			exec("UPDATE timeline_items SET source='instagram'")
			for name, change := range map[string]func(*domain.Block){
				"account":     func(b *domain.Block) { b.Media[0]["videoBinding"] = "ig1:Ab_C:777:12345678901234567890:45" },
				"owner":       func(b *domain.Block) { b.PlatformID = "instagram:p:Other" },
				"child":       func(b *domain.Block) { b.Media[0]["videoBinding"] = "ig1:Ab_C:123:12345678901234567890:47" },
				"duplicate":   func(b *domain.Block) { b.Media[1]["videoBinding"] = b.Media[0]["videoBinding"] },
				"sibling":     func(b *domain.Block) { b.Media[1]["playbackUrl"] = b.Media[0]["playbackUrl"] },
				"conflict":    func(b *domain.Block) { b.Media[0]["videoConflict"] = true },
				"generation":  func(b *domain.Block) { b.Media[0]["videoGeneration"] = 3 },
				"replacement": func(b *domain.Block) { b.Media[0]["playbackUrl"] = "https://s.fbcdn.net/new.mp4" },
				"unbound":     func(b *domain.Block) { delete(b.Media[0], "videoBinding") },
			} {
				t.Run(name, func(t *testing.T) {
					next := igAssetBlock(route, "45", "46")
					next.Media[0]["videoGeneration"] = 2
					next.Media[1]["playbackUrl"] = "https://s.fbcdn.net/other.mp4"
					change(&next)
					obs := domain.Observation{Source: domain.SourceInstagram, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{next}}}}
					data, _ := json.Marshal(obs)
					exec("UPDATE observations SET observation_json=? WHERE id='obs'", string(data))
					check("card", first, "")
				})
			}
		})
	}
}

func TestInstagramVideoStreamUsesCurrentOverride(t *testing.T) {
	ctx := context.Background()
	b := igAssetBlock("reel", "45")
	db, _, exec, _, targetFor := seedRouteVideo(t, b)
	exec("UPDATE sessions SET status='completed'")
	data, _ := json.Marshal(map[string]string{"sourceUrl": b.Permalink})
	exec("UPDATE timeline_items SET item_json=?", string(data))
	old := targetFor(0)
	job, err := db.CreateTargetedMediaRecapture(ctx, "card", domain.MediaRecaptureBackground, domain.MediaRecapturePlaybackError, nil, nil, &old)
	if err != nil {
		t.Fatal(err)
	}
	const updated = "https://s.fbcdn.net/recovered.mp4"
	b.Media[0]["playbackUrl"] = updated
	b.Media[0]["videoGeneration"] = 2
	evidence, _ := json.Marshal(b)
	exec("INSERT INTO timeline_evidence_overrides VALUES('card',?,?,?)", job.ID, string(evidence), domain.Now())
	next := targetFor(0)
	if next.AssetRef != old.AssetRef || next.CandidateRef == old.CandidateRef || next.Generation != 2 {
		t.Fatal("invalid replacement fixture")
	}
	if raw, err := db.InstagramVideoStream(ctx, "card", old); err == nil || raw != "" {
		t.Fatal("stale URL after override")
	}
	if raw, err := db.InstagramVideoStream(ctx, "card", next); err != nil || raw != updated {
		t.Fatal("missing current override")
	}
	if targetFor(0) != next {
		t.Fatal("range lookup changed the stored slot")
	}
}

func TestInstagramVideoStreamRejectsExpiredAndLegacy(t *testing.T) {
	for _, child := range []string{"", "45"} {
		b := igAssetBlock("p", child)
		if child != "" {
			b.Media[0]["playbackUrl"] = "https://s.fbcdn.net/old.mp4?oe=00000001"
		}
		db, _, exec, _, targetFor := seedRouteVideo(t, b)
		exec("UPDATE sessions SET status='completed'")
		data, _ := json.Marshal(map[string]string{"sourceUrl": b.Permalink})
		exec("UPDATE timeline_items SET item_json=?", string(data))
		target := targetFor(0)
		if target.CandidateRef == "" {
			t.Fatal("missing test candidate")
		}
		if raw, err := db.InstagramVideoStream(context.Background(), "card", target); err == nil || raw != "" {
			t.Fatal("accepted stale or legacy slot")
		}
	}
}
