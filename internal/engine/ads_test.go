package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func discloseAd(b *domain.Block, source, label string) {
	b.Presentation = map[string]any{"adEvidence": map[string]any{"kind": "platform_ad_label", "source": source, "label": label}}
}

func TestDistributionLabels(t *testing.T) {
	for _, tc := range []struct {
		source, label string
		want          bool
	}{
		{"x", "Ad", true}, {"x", "Iklan", true}, {"x", "Ad from example.org", true}, {"x", "Ad from today's post", false},
		{"linkedin", "Sponsored", true}, {"linkedin", "Dipromosikan", true}, {"linkedin", "Promoted to VP", false}, {"instagram", "Sponsored", false},
	} {
		b := domain.Block{Text: "Promoted"}
		discloseAd(&b, tc.source, tc.label)
		if domain.ConfirmedAd(domain.Source(tc.source), b) != tc.want {
			t.Error(tc)
		}
		if domain.ConfirmedAd("other", b) {
			t.Fatal("cross-source evidence")
		}
	}
	var b domain.Block
	discloseAd(&b, "linkedin", "Promoted")
	if domain.ConfirmedAd(domain.SourceX, b) {
		t.Fatal("mismatched source")
	}
}

func TestDistributionAdsOnly(t *testing.T) {
	ctx := context.Background()
	clock := &deliveryClock{}
	e, p, session, cmd := sourceDeliveryFixture(t, domain.SourceLinkedIn, true, false, config.CaptureBehaviorConfig{}, clock)
	close(p.release)
	const id = "7000000000000000001"
	for i := 0; i < 2; i++ {
		if i > 0 {
			var err error
			session, err = e.StartPreparedUpdateNow(ctx)
			if err != nil {
				t.Fatal(err)
			}
			cmd, err = e.ClaimCommand(ctx, session.Runs[0].ID, "bridge-test")
			if err != nil || cmd == nil {
				t.Fatal(err)
			}
		}
		o := frameFixture(cmd, 1, "complete", id)
		b := &o.Snapshots[0].Blocks[0]
		b.Author = "AML Watcher"
		b.Text = "Canada FATF evaluation"
		discloseAd(b, "linkedin", "Promoted")
		if _, err := e.AcceptObservation(ctx, cmd.ID, cmd.RunID, o); err != nil {
			t.Fatal(err)
		}
		done := waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status != "running" })
		if !e.WaitForIdle(3*time.Second) || done.Runs[0].Status != "completed" || len(p.calls) != 0 || len(done.Items) != 0 {
			t.Fatalf("unexpected delivery %s calls %d items %d", done.Runs[0].Status, len(p.calls), len(done.Items))
		}
		ads, err := e.Ads(ctx)
		if err != nil || len(ads) != 1 || ads[0].RunID != cmd.RunID || ads[0].Evidence.Author != "AML Watcher" {
			t.Fatalf("ads=%+v err=%v", ads, err)
		}
	}
	ads, _ := e.Ads(ctx)
	if _, err := e.EvaluateAd(ctx, "invented"); !errors.Is(err, ErrAdUnavailable) {
		t.Fatal(err)
	}
	brief, err := e.EvaluateAd(ctx, ads[0].ID)
	if err != nil || brief.EvidenceKey != ads[0].EvidenceKey || len(p.calls) != 1 {
		t.Fatalf("manual brief %+v %v", brief, err)
	}
	if items, err := e.Timeline(ctx, 1, 0); err != nil || len(items) != 0 {
		t.Fatal("organic quota consumed", err)
	}
	clock.offset.Store(int64(8 * 24 * time.Hour))
	if ads, err := e.Ads(ctx); err != nil || len(ads) != 0 {
		t.Fatal("expired ads", ads, err)
	}
}

func TestDistributionXAdPrefix(t *testing.T) {
	ctx := context.Background()
	clock := &deliveryClock{}
	e, p, session, cmd := sourceDeliveryFixture(t, domain.SourceX, false, false, config.CaptureBehaviorConfig{Enabled: true, MinCaptureIntervalMS: 8000}, clock)
	close(p.release)
	first := domain.Block{EvidenceKey: "x:status:ad", PlatformID: "x:status:ad", Author: "Advertiser", Text: "Sponsored post"}
	discloseAd(&first, "x", "Ad from example.org")
	obs := domain.Observation{Source: domain.SourceX, CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{ScrollY: 1208, Blocks: []domain.Block{first}}}, Coverage: map[string]any{
		"performedScrolls": 2, "scrollStopReason": "budget_exhausted", "captureQuality": map[string]any{"verdict": "complete", "candidateReportCount": 1},
		"frontier": map[string]any{"scrollY": 1208, "newCandidateCount": 1, "hasMoreCandidateSignal": true, "anchorKeys": []string{first.EvidenceKey}},
	}}
	if _, err := e.AcceptObservation(ctx, cmd.ID, cmd.RunID, obs); err != nil {
		t.Fatal(err)
	}
	if !e.WaitForIdle(3*time.Second) || len(p.calls) != 0 {
		t.Fatal("X ad sent for automatic reasoning")
	}
	clock.offset.Store(int64(time.Minute))
	next, err := e.ClaimCommand(ctx, cmd.RunID, "bridge-test")
	if err != nil || next == nil {
		t.Fatal("missing X follow-up", err)
	}
	obs.Snapshots[0].Blocks = append(obs.Snapshots[0].Blocks, domain.Block{EvidenceKey: "x:status:new", PlatformID: "x:status:new", Author: "Other author", Text: "Different new X evidence"})
	if _, err = e.AcceptObservation(ctx, next.ID, next.RunID, obs); err != nil {
		t.Fatal(err)
	}
	waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status != "running" })
	if len(p.calls) != 1 {
		t.Fatal("X reasoning calls", len(p.calls))
	}
	if keys := <-p.calls; len(keys) != 1 || keys[0] != "x:status:new" {
		t.Fatal(keys)
	}
	if ads, err := e.Ads(ctx); err != nil || len(ads) != 1 || ads[0].EvidenceKey != first.EvidenceKey {
		t.Fatal(ads, err)
	}
}

func TestDistributionProgressive(t *testing.T) {
	ctx := context.Background()
	e, p, session, cmd := deliveryFixture(t, true, false)
	close(p.release)
	const ad = "7000000000000000001"
	const organic = "7000000000000000002"
	o := frameFixture(cmd, 1, "progress", ad)
	discloseAd(&o.Snapshots[0].Blocks[0], "linkedin", "Promoted")
	if _, err := e.AcceptObservation(ctx, cmd.ID, cmd.RunID, o); err != nil {
		t.Fatal(err)
	}
	if !e.WaitForIdle(3*time.Second) || len(p.calls) != 0 {
		t.Fatal("ad reached prefix reasoning")
	}
	next, err := e.ClaimCommand(ctx, cmd.RunID, "bridge-test")
	if err != nil || next == nil {
		t.Fatal("missing follow-up", err)
	}
	// The repeated shape no longer exposes the disclosure.
	last := frameFixture(next, 2, "complete", ad, organic)
	if _, err = e.AcceptObservation(ctx, next.ID, next.RunID, last); err != nil {
		t.Fatal(err)
	}
	done := waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status != "running" })
	if done.Runs[0].Status != "completed" || len(p.calls) != 1 {
		t.Fatal(done.Runs[0].Status, len(p.calls))
	}
	if keys := <-p.calls; len(keys) != 1 || keys[0] != "linkedin:"+organic {
		t.Fatal(keys)
	}
	if ads, err := e.Ads(ctx); err != nil || len(ads) != 1 {
		t.Fatal(ads, err)
	}
}
