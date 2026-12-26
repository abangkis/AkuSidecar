package store

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// The fixture contains synthetic envelopes and media returned by the registered
// Browser adapters. Only ranking is stubbed: keep every known post.
func TestTimelineVideoPipeline(t *testing.T) {
	ctx := context.Background()
	data, err := os.ReadFile("../../test/fixtures/video-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var sample []struct {
		Source domain.Source
		Block  domain.Block
	}
	if err = json.Unmarshal(data, &sample); err != nil {
		t.Fatal(err)
	}
	settings := domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true)
	settings.ActiveSources = []domain.Source{domain.SourceX, domain.SourceInstagram, domain.SourceLinkedIn}
	path := filepath.Join(t.TempDir(), "video.db")
	s, err := Open(path, settings)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	session, err := createVisibleUpdateSession(s, ctx, "video fixture", settings)
	if err != nil {
		t.Fatal(err)
	}
	runs, err := s.listRuns(ctx, session.ID)
	if err != nil || len(runs) != 3 || len(sample) != 3 {
		t.Fatalf("fixture runs %d samples %d: %v", len(runs), len(sample), err)
	}
	refs := map[string]bool{}
	read := func(source domain.Source) domain.Block {
		t.Helper()
		item, err := s.TimelineItem(ctx, "fixture-"+string(source))
		if err != nil || item.Evidence == nil {
			t.Fatalf("%s evidence: %v", source, err)
		}
		return *item.Evidence
	}
	before := map[domain.Source][]byte{}
	for _, run := range runs {
		var block domain.Block
		for _, row := range sample {
			if row.Source == run.Source {
				block = row.Block
			}
		}
		if block.PlatformID == "" || len(block.Media) != 1 {
			t.Fatalf("missing %s input", run.Source)
		}
		block.Author, block.Text, block.ContentKind = "Fixture", "Synthetic post for the Timeline media contract.", "video"
		now := domain.Now()
		cmd := "cmd-" + string(run.Source)
		if _, err = s.db.ExecContext(ctx, "INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at,claimed_at) VALUES(?,?,'collect_visible','claimed','{}',?,?)", cmd, run.ID, now, now); err != nil {
			t.Fatal(err)
		}
		obs := domain.Observation{Source: run.Source, CapturedAt: now, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{block}}}}
		if err = s.SaveObservation(ctx, cmd, run.ID, obs); err != nil {
			t.Fatal(err)
		}
		saved, err := s.Observations(ctx, run.ID)
		if err != nil || len(saved) != 1 {
			t.Fatalf("observation: %v", err)
		}
		b := saved[0].Snapshots[0].Blocks[0]
		item := domain.TimelineItem{ID: "fixture-" + string(run.Source), SessionID: session.ID, RunID: run.ID, Source: run.Source, EvidenceKey: b.EvidenceKey}
		if err = s.CompleteRun(ctx, run, domain.ReasoningResult{}, nil, []domain.TimelineItem{item}, map[string]any{}); err != nil {
			t.Fatal(err)
		}
		projected := read(run.Source)
		check := func(role string, raw, media []map[string]any) {
			t.Helper()
			if len(raw) != 1 || len(media) != 1 || raw[0]["playbackUrl"] == nil || media[0]["playbackUrl"] != raw[0]["playbackUrl"] {
				t.Fatalf("lost %s %s stream", run.Source, role)
			}
			id, _ := media[0]["videoIdentity"].(map[string]any)
			ref := stringValue(id, "assetRef")
			if ref == "" || refs[ref] || id["role"] != role || stringValue(id, "candidateRef") == "" || id["generation"] != int64(1) || media[0]["videoConflict"] == true {
				t.Fatalf("%s %s invalid identity %+v", run.Source, role, id)
			}
			refs[ref] = true
		}
		check("primary", block.Media, projected.Media)
		if run.Source == domain.SourceX {
			check("quote", timelineQuoteMedia(block.QuotedPost["media"]), timelineQuoteMedia(projected.QuotedPost["media"]))
		}
		before[run.Source], err = json.Marshal(projected)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path, settings)
	if err != nil {
		t.Fatal(err)
	}
	var cards []domain.Block
	for _, row := range sample {
		b := read(row.Source)
		after, err := json.Marshal(b)
		if err != nil || string(before[row.Source]) != string(after) {
			t.Fatalf("%s changed across reopen: %v", row.Source, err)
		}
		cards = append(cards, b)
	}
	if len(refs) != 4 {
		t.Fatalf("expected four distinct video slots, got %d", len(refs))
	}
	if os.Getenv("AKU_VIDEO_LAB_PROJECT") == "1" {
		raw, err := json.Marshal(cards)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("SYNTHETIC_CARDS=%s", raw)
	}
}

// The two videos deliberately share a poster. A partial Reel observation
// contains just B. Neither position nor URL similarity can identify the slot.
func TestTimelineVideoCarousel(t *testing.T) {
	ctx := context.Background()
	image := func(name string) map[string]any {
		return map[string]any{"kind": "image", "url": "https://s.cdninstagram.com/" + name + ".jpg"}
	}
	b := igAssetBlock("p", "45", "46")
	a, second := b.Media[0], b.Media[1]
	a["playbackUrl"] = "https://s.cdninstagram.com/other.mp4"
	second["playbackUrl"] = "https://s.cdninstagram.com/stale.mp4?oe=00000001"
	b.Media = []map[string]any{image("first"), a, image("middle"), second, image("last")}
	s, obs, _, read, targetFor := seedRouteVideo(t, b)
	before := read()
	if before.Media[3]["videoIdentity"].(map[string]any)["rejection"] != "expired" {
		t.Fatal("missing expiry hint")
	}
	left, target := targetFor(1), targetFor(3)
	if left.AssetRef == target.AssetRef {
		t.Fatal("shared poster collapsed distinct children")
	}
	job, err := s.CreateTargetedMediaRecapture(ctx, "card", domain.MediaRecaptureBackground, domain.MediaRecapturePlaybackError, nil, nil, &target)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ClaimMediaRecapture(ctx, job.ID, "video-lab"); err != nil {
		t.Fatal(err)
	}
	reel := igAssetBlock("reel", "46")
	reel.Media[0]["playbackUrl"] = "https://s.cdninstagram.com/refreshed.mp4"
	obs.Snapshots[0].Blocks = []domain.Block{reel}
	job, err = s.CompleteMediaRecapture(ctx, job.ID, obs)
	if err != nil || job.Outcome != "recovered" {
		t.Fatalf("refresh failed: %s %v", job.Outcome, err)
	}
	var seq int
	var schema, dbPath string
	if err = s.db.QueryRow("PRAGMA database_list").Scan(&seq, &schema, &dbPath); err != nil {
		t.Fatal(err)
	}
	settings, err := s.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(dbPath, settings)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	item, err := reopened.TimelineItem(ctx, "card")
	if err != nil || item.Evidence == nil || len(item.Evidence.Media) != 5 {
		t.Fatalf("missing carousel: %v", err)
	}
	for _, i := range []int{0, 1, 2, 4} {
		orig, _ := json.Marshal(before.Media[i])
		saved, _ := json.Marshal(item.Evidence.Media[i])
		if string(orig) != string(saved) {
			t.Fatalf("slide %d changed", i)
		}
	}
	refreshed := item.Evidence.Media[3]
	identity := refreshed["videoIdentity"].(map[string]any)
	if identity["assetRef"] != target.AssetRef || identity["generation"] != int64(2) || identity["candidateRef"] == target.CandidateRef || refreshed["playbackUrl"] != reel.Media[0]["playbackUrl"] {
		t.Fatal("the target did not retain identity across refresh")
	}
	if os.Getenv("AKU_VIDEO_LAB_PROJECT") == "1" {
		raw, err := json.Marshal(item.Evidence)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("SYNTHETIC_CAROUSEL=%s", raw)
	}
}
