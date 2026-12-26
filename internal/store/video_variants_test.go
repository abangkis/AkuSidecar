package store

import (
	"context"
	"encoding/json"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

func TestVideoVariantsSurviveReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "variants.db")
	defaults := domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true)
	defaults.ActiveSources = []domain.Source{domain.SourceX}
	s, err := Open(path, defaults)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	session, err := createVisibleUpdateSession(s, ctx, "Variants", defaults)
	if err != nil {
		t.Fatal(err)
	}
	runs, err := s.listRuns(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	b := quotePlaybackFixture(t, true)
	video := timelineQuoteMedia(b.QuotedPost["media"])[0]
	video["playbackUrl"] = "https://video.twimg.com/amplify_video/2120214011451170817/vid/a.mp4"
	video["playbackAlternatives"] = []string{hydratedQuotePlayback}
	b.Media = append(b.Media, maps.Clone(video), map[string]any{"kind": "image", "url": "https://pbs.twimg.com/media/last.jpg"})
	raw, err := json.Marshal(domain.Observation{Source: domain.SourceX, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{b}}}})
	if err != nil {
		t.Fatal(err)
	}
	run, now := runs[0], domain.Now()
	exec := func(query string, args ...any) {
		if _, err := s.db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at,completed_at) VALUES('cmd',?,'collect_visible','completed','{}',?,?)", run.ID, now, now)
	exec("INSERT INTO observations(id,run_id,command_id,source,observation_json,captured_at,created_at) VALUES('obs',?,'cmd',?,?,?,?)", run.ID, run.Source, string(raw), now, now)
	exec("INSERT INTO timeline_items(id,session_id,run_id,source,evidence_key,rank,item_json,assessment_json,created_at) VALUES('card',?,?,?,?,0,'{}','{}',?)", session.ID, run.ID, run.Source, b.EvidenceKey, now)
	read := func() domain.VideoTarget {
		item, err := s.TimelineItem(ctx, "card")
		if err != nil {
			t.Fatal(err)
		}
		media := item.Evidence.Media
		if len(media) != 3 || media[0]["kind"] != "image" || media[1]["kind"] != "video" || media[2]["url"] != b.Media[2]["url"] {
			t.Fatal("changed slide order")
		}
		quote := timelineQuoteMedia(item.Evidence.QuotedPost["media"])[0]
		if projectedRef(quote) == projectedRef(media[1]) {
			t.Fatal("roles merged")
		}
		for _, m := range []map[string]any{media[1], quote} {
			id, _ := m["videoIdentity"].(map[string]any)
			alt, _ := id["alternative"].(map[string]any)
			if alt["playbackUrl"] != hydratedQuotePlayback || alt["candidateRef"] == id["candidateRef"] || m["playbackAlternatives"] != nil {
				t.Fatal("missing or unvalidated alternate")
			}
		}
		id := media[1]["videoIdentity"].(map[string]any)
		return domain.VideoTarget{AssetRef: projectedRef(media[1]), Generation: 1, CandidateRef: stringValue(id["alternative"].(map[string]any), "candidateRef")}
	}
	first := read()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path, defaults)
	if err != nil {
		t.Fatal(err)
	}
	if read() != first {
		t.Fatal("unstable after reopen")
	}
	if slot, ok := storedVideoSlot("card", domain.SourceX, b, first); !ok || slot.index != 1 || slot.role != "primary" {
		t.Fatal("alternate not bound to its slot")
	}
	for _, bad := range [][]string{{hydratedQuotePlayback, hydratedQuotePlayback}, {"https://video.twimg.com/amplify_video/99999/pl/a.m3u8"}} {
		b.Media[1]["playbackAlternatives"] = bad
		if _, ok := storedVideoSlot("card", domain.SourceX, b, first); ok {
			t.Fatal("accepted a stale alternate")
		}
	}
}

func TestVideoDecisionTable(t *testing.T) {
	data, err := os.ReadFile("../../test/fixtures/video-decisions.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Action string
		Media        []map[string]any
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		b := domain.Block{Permalink: "https://x.com/example/status/12345", Media: tc.Media, MediaRecovery: map[string]any{"outcome": "unavailable"}}
		got := "missing"
		if !primaryMediaMissing(b, domain.SourceX) {
			projected := b
			projectVideoIdentity(&domain.TimelineItem{Source: domain.SourceX, ID: "card", Evidence: &projected})
			media := projected.Media[0]
			id, _ := media["videoIdentity"].(map[string]any)
			target := domain.VideoTarget{AssetRef: projectedRef(media), CandidateRef: stringValue(id, "candidateRef"), Generation: 1}
			_, ok := storedVideoSlot("card", domain.SourceX, b, target)
			switch {
			case media["videoConflict"] == true:
				got = "native"
			case !ok:
				got = "reload"
			case unresolvedVideo(b, domain.SourceX):
				got = "recapture"
			default:
				got = "play"
			}
		}
		if got != tc.Action {
			t.Errorf("%s: got %s want %s", tc.Name, got, tc.Action)
		}
	}
}

func TestVideoRecoveryRetainsOnlyNewVariants(t *testing.T) {
	b := quotePlaybackFixture(t, true)
	b.Media = timelineQuoteMedia(b.QuotedPost["media"])
	b.QuotedPost = nil
	const oldMP4 = "https://video.twimg.com/amplify_video/2120214011451170817/vid/a.mp4"
	b.Media[0]["playbackUrl"] = oldMP4
	b.Media[0]["playbackAlternatives"] = []string{hydratedQuotePlayback}
	job := domain.MediaRecapture{TimelineID: "card", Source: domain.SourceX}
	p := projectVideoMedia(domain.TimelineItem{ID: "card", Source: job.Source}, "primary", b, videoOwner(job.Source, b))
	id := p[0]["videoIdentity"].(map[string]any)
	target := domain.VideoTarget{AssetRef: projectedRef(p[0]), Generation: 1, CandidateRef: stringValue(id, "candidateRef")}
	slot, ok := storedVideoSlot("card", job.Source, b, target)
	if !ok {
		t.Fatal("fixture target not found")
	}
	check := func(mp4, hls, want, alt, reason string) {
		next := b
		next.Media = []map[string]any{maps.Clone(b.Media[0])}
		next.Media[0]["playbackUrl"] = mp4
		next.Media[0]["playbackAlternatives"] = []string{hls}
		stream, master, outcome := replacementStream(job, target, slot, domain.Observation{Snapshots: []domain.Snapshot{{Blocks: []domain.Block{next}}}})
		if stream != want || master != alt || reason != outcome {
			t.Fatalf("unexpected replacement %q %q %q", stream, master, outcome)
		}
	}
	fresh := hydratedQuotePlayback + "&new=1"
	check(oldMP4, hydratedQuotePlayback, "", "", "unchanged")
	check(oldMP4, fresh, fresh, "", "replacement")
	check(oldMP4+"?new", fresh, oldMP4+"?new", fresh, "replacement")
	check(oldMP4+"?new", hydratedQuotePlayback, oldMP4+"?new", "", "replacement")
}
