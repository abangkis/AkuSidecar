package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func igAssetBlock(route string, children ...string) domain.Block {
	b := domain.Block{EvidenceKey: "key", Permalink: "https://www.instagram.com/" + route + "/Ab_C/", PlatformID: "instagram:" + route + ":Ab_C", ContentKind: "video"}
	for _, child := range children {
		m := map[string]any{"kind": "video", "playbackMode": "inline", "playbackUrl": "https://s.fbcdn.net/old.mp4", "posterUrl": "https://s.fbcdn.net/p.jpg"}
		if child != "" {
			m["videoBinding"] = "ig1:Ab_C:123:12345678901234567890:" + child
		}
		b.Media = append(b.Media, m)
	}
	return b
}

func projectedRef(m map[string]any) string {
	v, _ := m["videoIdentity"].(map[string]any)
	return stringValue(v, "assetRef")
}

func TestVideoIdentityCarousel(t *testing.T) {
	project := func(id string, b domain.Block) []map[string]any {
		item := domain.TimelineItem{ID: id, Source: domain.SourceInstagram, Evidence: &b}
		projectVideoIdentity(&item)
		return item.Evidence.Media
	}
	original := igAssetBlock("p", "45", "46")
	a := project("card", original)
	changed := igAssetBlock("reel", "46", "45")
	changed.Media[0]["playbackUrl"] = "https://s.fbcdn.net/new.mp4"
	b := project("card", changed)
	first, second := projectedRef(a[0]), projectedRef(a[1])
	if first == "" || second == "" || first == second || first != projectedRef(b[1]) || second != projectedRef(b[0]) {
		t.Fatal("lost child ownership")
	}
	if projectedRef(project("other", original)[0]) == first {
		t.Fatal("cross-card handle")
	}
	if a[0]["videoBinding"] != nil || original.Media[0]["videoBinding"] == nil || original.Media[0]["videoIdentity"] != nil {
		t.Fatal("projection leaked or mutated evidence")
	}
	for _, bad := range []domain.Block{igAssetBlock("p", "", ""), igAssetBlock("p", "45", "45"), igAssetBlock("p", "bad")} {
		bad.Media[0]["videoIdentity"] = map[string]any{"assetRef": "injected"}
		if projectedRef(project("card", bad)[0]) != "" {
			t.Fatal("ambiguous or injected identity accepted")
		}
	}
}

func TestVideoIdentityMatch(t *testing.T) {
	match := func(old domain.Block, other ...domain.Block) bool {
		candidate, ok := instagramVideoMatch(old, domain.Observation{Source: domain.SourceInstagram, Snapshots: []domain.Snapshot{{Blocks: other}}}, domain.MediaRecapture{Source: domain.SourceInstagram, TargetURL: old.Permalink})
		if ok && (candidate.Permalink != old.Permalink || candidate.EvidenceKey != old.EvidenceKey) {
			t.Fatal("locator changed")
		}
		return ok
	}
	old, alias := igAssetBlock("p", "45"), igAssetBlock("reel", "45")
	alias.EvidenceKey = "different"
	if !match(old, alias) || !match(alias, old) || !match(igAssetBlock("p", ""), igAssetBlock("p", "")) {
		t.Fatal("allowed match rejected")
	}
	if match(igAssetBlock("p", ""), alias) || match(old, igAssetBlock("tv", "45")) || match(old, igAssetBlock("p", "46")) || match(old, igAssetBlock("reel", "45", "46")) || match(old, alias, igAssetBlock("p", "46")) {
		t.Fatal("ambiguous match")
	}
	for _, binding := range []string{"ig1:ab_C:123:12345678901234567890:45", "ig1:Ab_C:124:12345678901234567890:45", "ig1:Ab_C:123:1:45", "ig1:Ab_C:123:12345678901234567890:46", ""} {
		other := igAssetBlock("reel", "45")
		other.Media[0]["videoBinding"] = binding
		if match(old, other) {
			t.Fatalf("conflicting binding %q", binding)
		}
	}
	for _, url := range []string{"https://other.example/p/Ab_C/", "https://www.instagram.com/p/ab_C/", "https://www.instagram.com/p/other/"} {
		other := igAssetBlock("p", "45")
		other.Permalink = url
		if match(old, other) {
			t.Fatal("evidence key overrode native mismatch")
		}
	}
}

func TestVideoIdentityQuote(t *testing.T) {
	b := quotePlaybackFixture(t, true)
	b.Media = timelineQuoteMedia(b.QuotedPost["media"])
	item := domain.TimelineItem{ID: "card", Source: domain.SourceX, Evidence: &b}
	projectVideoIdentity(&item)
	primary := projectedRef(b.Media[0])
	quote := projectedRef(timelineQuoteMedia(b.QuotedPost["media"])[0])
	if primary == "" || quote == "" || primary == quote {
		t.Fatalf("roles %q %q", primary, quote)
	}
	b.QuotedPost["permalink"] = b.Permalink
	projectVideoIdentity(&item)
	if projectedRef(timelineQuoteMedia(b.QuotedPost["media"])[0]) != "" {
		t.Fatal("self quote")
	}
}

func TestVideoIdentityCardOnlyTarget(t *testing.T) {
	makeBlock := func(id string) domain.Block {
		return domain.Block{Permalink: "https://x.com/example/status/12345", Media: []map[string]any{{
			"kind": "video", "posterUrl": "https://pbs.twimg.com/ext_tw_video_thumb/" + id + "/poster.jpg",
			"playbackMode": "inline", "playbackUrl": "https://video.twimg.com/ext_tw_video/" + id + "/pu/vid/play.mp4"}}}
	}
	a, b := makeBlock("22222"), makeBlock("33333")
	if samePlaybackTarget(domain.SourceX, a, b) {
		t.Fatal("accepted another X asset")
	}
	a.Media = append(a.Media, makeBlock("22222").Media[0])
	if !samePlaybackTarget(domain.SourceX, a, makeBlock("22222")) {
		t.Fatal("duplicate poster")
	}
	a.Media = append(a.Media, b.Media[0])
	if _, ok := singlePlaybackTarget(domain.SourceX, a); ok {
		t.Fatal("ambiguous X assets")
	}
	b.Media[0]["playbackUrl"] = "https://video.twimg.com/ext_tw_video/99999/foreign.mp4"
	if _, ok := singlePlaybackTarget(domain.SourceX, b); ok {
		t.Fatal("conflicting stream")
	}
	li := linkedInPlaybackObservation("linkedin:activity:7411111111111111111", "").Snapshots[0].Blocks[0]
	other := li
	other.Permalink = "https://www.linkedin.com/feed/update/urn:li:activity:7411111111111111112/"
	if samePlaybackTarget(domain.SourceLinkedIn, li, other) {
		t.Fatal("matching evidence key bypassed owner check")
	}
}

func TestVideoIdentityStore(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []string{"alias", "wrong_child", "ambiguous", "legacy"} {
		t.Run(tc, func(t *testing.T) {
			s := openTestStore(t)
			settings, err := s.GetSettings(ctx)
			if err != nil {
				t.Fatal(err)
			}
			settings.ActiveSources = []domain.Source{domain.SourceInstagram}
			session, err := createVisibleUpdateSession(s, ctx, "fixture", settings)
			if err != nil {
				t.Fatal(err)
			}
			runs, err := s.listRuns(ctx, session.ID)
			if err != nil {
				t.Fatal(err)
			}
			run, now := runs[0], domain.Now()
			b := igAssetBlock("p", "45")
			if tc == "ambiguous" {
				b = igAssetBlock("p", "45", "46")
			}
			if tc == "legacy" {
				b = igAssetBlock("p", "")
			}
			obs := domain.Observation{Source: domain.SourceInstagram, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{b}}}}
			raw, _ := json.Marshal(obs)
			exec := func(sql string, args ...any) {
				t.Helper()
				if _, err := s.db.Exec(sql, args...); err != nil {
					t.Fatal(err)
				}
			}
			exec("INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at,completed_at) VALUES('cmd',?,'collect_visible','completed','{}',?,?)", run.ID, now, now)
			exec("INSERT INTO observations(id,run_id,command_id,source,observation_json,captured_at,created_at) VALUES('obs',?,'cmd',?,?,?,?)", run.ID, run.Source, string(raw), now, now)
			exec("INSERT INTO timeline_items(id,session_id,run_id,source,evidence_key,rank,item_json,assessment_json,created_at) VALUES('card',?,?,?,?,0,'{}','{}',?)", session.ID, run.ID, run.Source, b.EvidenceKey, now)
			read := func() domain.Block {
				item, err := s.TimelineItem(ctx, "card")
				if err != nil {
					t.Fatal(err)
				}
				return *item.Evidence
			}
			ref := projectedRef(read().Media[0])
			if ref == "" {
				t.Fatal("missing ref")
			}
			job, err := s.CreateMediaRecaptureForReason(ctx, "card", domain.MediaRecaptureBackground, domain.MediaRecapturePlaybackError)
			if tc == "ambiguous" {
				if err == nil {
					t.Fatal("card-only request accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.ClaimMediaRecapture(ctx, job.ID, "bridge-test"); err != nil {
				t.Fatal(err)
			}
			next := igAssetBlock("reel", "45")
			next.EvidenceKey = "other"
			if tc == "wrong_child" {
				next = igAssetBlock("p", "46")
			}
			if tc == "legacy" {
				next = igAssetBlock("p", "")
			}
			next.Media[0]["playbackUrl"] = "https://s.fbcdn.net/new.mp4"
			obs.Snapshots[0].Blocks = []domain.Block{next}
			job, err = s.CompleteMediaRecapture(ctx, job.ID, obs)
			after := read()
			if tc == "wrong_child" {
				if err == nil || after.Media[0]["playbackUrl"] != b.Media[0]["playbackUrl"] {
					t.Fatal("wrong child changed stored evidence")
				}
				return
			}
			if err != nil || job.Outcome != "recovered" || after.Permalink != b.Permalink || projectedRef(after.Media[0]) != ref || after.Media[0]["playbackUrl"] != next.Media[0]["playbackUrl"] {
				t.Fatalf("readback %v %s %+v", err, job.Outcome, after)
			}
		})
	}
}

func TestVideoIdentityOwnerAndCandidateVersion(t *testing.T) {
	for _, tc := range []struct {
		src             domain.Source
		url, id, stream string
	}{
		{domain.SourceLinkedIn, "https://www.linkedin.com/feed/update/urn:li:activity:7411111111111111111/", "linkedin:activity:7411111111111111111", "https://dms.licdn.com/playlist/vid/v2/example/mp4-720p-30fp-crf28/example/0/1"},
		{domain.SourceFacebook, "https://www.facebook.com/demo/posts/12345", "facebook:post:12345", "https://s.fbcdn.net/clip.mp4"},
	} {
		project := func(id, query string, generation int) map[string]any {
			b := domain.Block{Permalink: tc.url, PlatformID: id, Media: []map[string]any{{"kind": "video", "playbackUrl": tc.stream + query, "playbackMode": "inline", "videoGeneration": generation}}}
			projectVideoIdentity(&domain.TimelineItem{ID: "card", Source: tc.src, Evidence: &b})
			return b.Media[0]
		}
		a, b, c := project(tc.id, "?token=a", 1), project(tc.id, "?token=b", 1), project(tc.id, "?token=b", 2)
		if projectedRef(a) == "" || projectedRef(a) != projectedRef(b) || projectedRef(b) != projectedRef(c) {
			t.Fatalf("%s unstable asset", tc.src)
		}
		refs := map[string]bool{}
		for _, m := range []map[string]any{a, b, c} {
			id := m["videoIdentity"].(map[string]any)
			candidate := stringValue(id, "candidateRef")
			if id["role"] != "primary" || id["strength"] != "single" || candidate == "" || refs[candidate] {
				t.Fatalf("%s invalid candidate", tc.src)
			}
			refs[candidate] = true
		}
		conflict := project(tc.id+"9", "", 1)
		if projectedRef(conflict) != "" || conflict["playbackUrl"] != nil || conflict["videoConflict"] != true {
			t.Fatalf("%s conflicting owner", tc.src)
		}
	}
}
