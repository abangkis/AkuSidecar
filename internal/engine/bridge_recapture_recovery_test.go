package engine

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Seed an existing Instagram video and its previous successful replacement.
// The next recovery must never discard that replacement or its Timeline item.
func instagramRecoveryFixture(t *testing.T) recaptureEngineFixture {
	t.Helper()
	f := newRecaptureEngineFixture(t, domain.SourceInstagram)
	block := f.observation.Snapshots[0].Blocks[0]
	block.Permalink = "https://www.instagram.com/reel/Fixture123/"
	block.PlatformID = "instagram:reel:Fixture123"
	block.Media = []map[string]any{{"kind": "video", "playbackMode": "inline", "playbackUrl": "https://instagram.example.fbcdn.net/o1/v/video.mp4"}}
	raw, err := json.Marshal(block)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`INSERT INTO media_recaptures(id,timeline_id,source,target_url,evidence_key,status,outcome,payload_json,created_at)
		VALUES('previous','media-item','instagram',?,?,'completed','recovered','{}',?)`, block.Permalink, block.EvidenceKey, domain.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`INSERT INTO timeline_evidence_overrides VALUES('media-item','previous',?,?)`, string(raw), domain.Now()); err != nil {
		t.Fatal(err)
	}
	return f
}

func assertRecoveryRetired(t *testing.T, f recaptureEngineFixture, id, code string) {
	t.Helper()
	ctx := context.Background()
	job, err := f.state.MediaRecapture(ctx, id)
	if err != nil || job.Status != "failed" || job.CompletedAt == nil || job.Error == nil || !job.Error.Retryable || job.Error.Code != code {
		t.Fatalf("job=%+v err=%v", job, err)
	}
	if ready, reason, err := f.e.RuntimeUpdateReadiness(ctx); err != nil || !ready {
		t.Fatalf("update blocked: %s %v", reason, err)
	}
	item, err := f.state.TimelineItem(ctx, "media-item")
	if err != nil || item.Evidence == nil || len(item.Evidence.Media) != 1 || item.Evidence.Media[0]["playbackUrl"] != "https://instagram.example.fbcdn.net/o1/v/video.mp4" {
		t.Fatalf("previous media lost: %v", err)
	}
}

func TestBridgeRecaptureStartupReconcilesPreviousEpoch(t *testing.T) {
	for _, status := range []string{"queued", "claimed"} {
		t.Run(status, func(t *testing.T) {
			ctx := context.Background()
			f := instagramRecoveryFixture(t)
			stamp := map[string]any{"driver": "browser", "generation": 1, "epoch": "previous"}
			job, err := f.state.CreateOwnedMediaRecapture(ctx, "media-item", domain.MediaRecaptureBackground, domain.MediaRecapturePlaybackError, stamp, "bridge")
			if err != nil {
				t.Fatal(err)
			}
			if status == "claimed" {
				claimed, err := f.state.ClaimMediaRecapture(ctx, job.ID, "prior-worker")
				if err != nil || claimed.Status != status {
					t.Fatalf("claim %v %v", claimed, err)
				}
			}
			if ready, reason, err := f.e.RuntimeUpdateReadiness(ctx); err != nil || ready || reason != "active_media_recapture" {
				t.Fatalf("before attach: %v %s %v", ready, reason, err)
			}
			manager := attachTestCapture(t, f.e)
			waitCaptureLeases(t, manager, 0)
			assertRecoveryRetired(t, f, job.ID, "capture_runtime_changed")
		})
	}
}

func TestBridgeRecaptureQueueDeadlineProtectsLiveClaim(t *testing.T) {
	for _, claim := range []bool{false, true} {
		ctx := context.Background()
		f := instagramRecoveryFixture(t)
		manager := attachTestCapture(t, f.e)
		job, err := f.e.QueueMediaRecaptureForReason(ctx, "media-item", domain.MediaRecaptureBackground, domain.MediaRecapturePlaybackError)
		if err != nil {
			t.Fatal(err)
		}
		f.e.releaseTerminalCaptureSessions(ctx)
		waitCaptureLeases(t, manager, 1)
		if _, err := f.db.Exec("UPDATE media_recaptures SET created_at=? WHERE id=?", time.Now().UTC().Add(-2*time.Minute).Format(time.RFC3339Nano), job.ID); err != nil {
			t.Fatal(err)
		}
		if claim {
			snapshot, err := f.state.MediaRecapture(ctx, job.ID)
			if err != nil {
				t.Fatal(err)
			}
			current, err := f.e.ClaimMediaRecapture(ctx, job.ID, "live-worker")
			if err != nil || current.Status != "claimed" {
				t.Fatalf("claim %v %v", current, err)
			}
			if changed, err := f.state.ExpireQueuedBridgeRecapture(ctx, snapshot, f.e.epoch); err != nil || changed {
				t.Fatalf("stale snapshot changed a live claim: %v %v", changed, err)
			}
			f.e.releaseTerminalCaptureSessions(ctx)
			waitCaptureLeases(t, manager, 1)
			if ready, reason, err := f.e.RuntimeUpdateReadiness(ctx); err != nil || ready || reason != "active_media_recapture" {
				t.Fatalf("live claim unprotected: %v %s %v", ready, reason, err)
			}
			continue
		}
		f.e.releaseTerminalCaptureSessions(ctx)
		waitCaptureLeases(t, manager, 0)
		assertRecoveryRetired(t, f, job.ID, "media_claim_timeout")
		if _, err := f.e.QueueMediaRecaptureForReason(ctx, "media-item", domain.MediaRecaptureBackground, domain.MediaRecapturePlaybackError); err != nil {
			t.Fatalf("retry refused: %v", err)
		}
	}
}

func TestBridgeRecaptureSpacingLeavesJobClaimable(t *testing.T) {
	ctx := context.Background()
	f := instagramRecoveryFixture(t)
	manager := attachTestCapture(t, f.e)
	f.e.config.Capture.Behavior.Enabled = true
	f.e.config.Capture.Behavior.MinCaptureIntervalMS = 8000
	f.e.config.Capture.Behavior.AdditionalJitterMS = 3000
	setPrevious := func(age time.Duration) {
		at := time.Now().UTC().Add(-age).Format(time.RFC3339Nano)
		if _, err := f.db.Exec("UPDATE media_recaptures SET claimed_at=?, completed_at=? WHERE id='previous'", at, at); err != nil {
			t.Fatal(err)
		}
	}
	setPrevious(6086 * time.Millisecond)
	job, err := f.e.QueueMediaRecaptureForReason(ctx, "media-item", domain.MediaRecaptureBackground, domain.MediaRecapturePlaybackError)
	if err != nil {
		t.Fatal(err)
	}
	if first, err := f.e.ClaimMediaRecapture(ctx, job.ID, "worker"); err != nil || first.ID != "" {
		t.Fatalf("expected deferred claim: %v %v", first, err)
	}
	waitCaptureLeases(t, manager, 1)
	setPrevious(12 * time.Second)
	if second, err := f.e.ClaimMediaRecapture(ctx, job.ID, "worker"); err != nil || second.ID != job.ID || second.Status != "claimed" {
		t.Fatalf("retry after spacing: %v %v", second, err)
	}
}
