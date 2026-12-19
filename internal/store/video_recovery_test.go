package store

import (
	"context"
	"encoding/json"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
)

func TestVideoTargetRecovery(t *testing.T) {
	ctx := context.Background()
	b := igAssetBlock("p", "45", "46")
	b.Text = "original"
	b.Media[0]["playbackUrl"] = "https://s.fbcdn.net/A.mp4"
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
	targetFor := func(i int) domain.VideoTarget {
		identity := read().Media[i]["videoIdentity"].(map[string]any)
		return domain.VideoTarget{AssetRef: identity["assetRef"].(string), Generation: identity["generation"].(int64), CandidateRef: stringValue(identity, "candidateRef")}
	}
	a, target := targetFor(0), targetFor(1)
	enqueue := func(v domain.VideoTarget) (domain.MediaRecapture, error) {
		return s.CreateTargetedMediaRecapture(ctx, "card", domain.MediaRecaptureBackground, domain.MediaRecapturePlaybackError, nil, nil, &v)
	}
	wrong := target
	wrong.CandidateRef = a.CandidateRef
	if _, err := enqueue(wrong); err == nil {
		t.Fatal("accepted sibling candidate")
	}
	runJob := func(next domain.Block, reason string, stale bool) {
		t.Helper()
		job, err := enqueue(target)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.ClaimMediaRecapture(ctx, job.ID, "fixture"); err != nil {
			t.Fatal(err)
		}
		if reason == "replacement" {
			// A separate writer refreshed A while the collector was working on B.
			newer := igAssetBlock("p", "45", "46")
			newer.Text = b.Text
			newer.Media[0]["playbackUrl"] = "https://s.fbcdn.net/concurrent-A.mp4"
			newer.Media[0]["videoGeneration"] = 2
			raw, _ := json.Marshal(newer)
			exec("INSERT INTO timeline_evidence_overrides VALUES('card',?,?,?)", job.ID, string(raw), domain.Now())
			a = targetFor(0)
		}
		if stale {
			newer := b
			newer.Media = igAssetBlock("p", "45", "46").Media
			newer.Media[1]["videoGeneration"] = 3
			raw, _ := json.Marshal(newer)
			exec("UPDATE timeline_evidence_overrides SET evidence_json=? WHERE timeline_id='card'", string(raw))
		}
		obs.Snapshots[0].Blocks = []domain.Block{next}
		if _, err = s.CompleteMediaRecapture(ctx, job.ID, obs); err != nil {
			t.Fatal(err)
		}
		done, err := s.MediaRecapture(ctx, job.ID)
		result, _ := done.Payload["assetResult"].(map[string]any)
		if err != nil || done.Status != "completed" || result["reason"] != reason || result["assetRef"] != target.AssetRef {
			t.Fatalf("completion %v %v", result, err)
		}
	}
	next := igAssetBlock("reel", "46", "45")
	next.Media[1]["playbackUrl"] = "https://s.fbcdn.net/new-A.mp4"
	runJob(next, "unchanged", false)
	next.Media[0]["playbackUrl"] = b.Media[0]["playbackUrl"]
	runJob(next, "ambiguous_asset", false)
	next.Media[0]["playbackUrl"] = "https://s.fbcdn.net/b.mp4?oe=00000001"
	runJob(next, "expired", false)
	runJob(igAssetBlock("p", "45"), "asset_mismatch", false)
	if targetFor(0) != a || targetFor(1) != target {
		t.Fatal("changed evidence on rejection")
	}
	next.Media[0]["playbackUrl"] = "https://s.fbcdn.net/new-B.mp4"
	runJob(next, "replacement", false)
	after := read()
	if after.Text != b.Text || after.Media[0]["playbackUrl"] != "https://s.fbcdn.net/concurrent-A.mp4" || targetFor(0) != a || targetFor(1).Generation != 2 || after.Media[1]["playbackUrl"] != next.Media[0]["playbackUrl"] {
		t.Fatal("incorrect targeted merge")
	}
	if _, err := enqueue(target); err == nil {
		t.Fatal("accepted stale generation")
	}
	target = targetFor(1)
	runJob(next, "stale_target", true)
	if targetFor(1).Generation != 3 {
		t.Fatal("overwrote newer evidence")
	}
}
