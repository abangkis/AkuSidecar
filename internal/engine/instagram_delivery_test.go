package engine

import (
	"context"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestInstagramProgressiveDelivery(t *testing.T) {
	for _, mode := range []string{"stop", "fallback", "duplicate", "gain", "exhausted", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			e, p, session, cmd := sourceDeliveryFixtureWithLimit(t, domain.SourceInstagram, mode != "disabled", false, config.CaptureBehaviorConfig{}, &deliveryClock{}, 1)
			close(p.release)
			if mode == "disabled" {
				if cmd.Payload["adapterGrant"] != nil {
					t.Fatal("unexpected grant")
				}
				return
			}
			run := cmd.RunID
			var id string
			for seq := 1; seq <= 2; seq++ {
				if seq == 2 {
					if !e.WaitForIdle(3 * time.Second) {
						t.Fatal("prefix still pending")
					}
					next, err := e.ClaimCommand(ctx, run, "bridge-test")
					if err != nil || next == nil {
						t.Fatal("expected continuation", err)
					}
					cmd = next
					assertUncappedDelivery(t, cmd)
				}
				var grant capturebudget.Grant
				var d capturebudget.Delivery
				if !capturebudget.Decode(cmd.Payload["adapterGrant"], &grant) || grant.Source != "instagram" ||
					!capturebudget.Decode(cmd.Payload["adapterDelivery"], &d) || d.Seq != seq ||
					(seq > 1 && (!d.Stream || grant.ID != id || d.UsedKeys != 1 || d.UsedMS != 1000)) {
					t.Fatal(grant, d)
				}
				id = grant.ID
				stop, method := "no_gain", "native_dom"
				if mode == "fallback" {
					method = "instagram_structured_feed_json"
				}
				if mode == "exhausted" {
					stop = "exhausted"
				}
				if seq == 1 && (mode == "gain" || mode == "duplicate") {
					stop = "progress"
				}
				var blocks []domain.Block
				for _, code := range []string{"Native_A", "Native_B"} {
					if code == "Native_B" && (seq == 1 || mode != "gain") {
						break
					}
					key := "instagram:p:" + code
					blocks = append(blocks, domain.Block{PlatformID: key, EvidenceKey: key, Text: "Material update " + code, Author: "Author " + code, Permalink: "https://www.instagram.com/p/" + code + "/"})
				}
				obs := domain.Observation{Source: domain.SourceInstagram, PageURL: "https://www.instagram.com/", CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{ScrollY: 120, Blocks: blocks}}, Coverage: map[string]any{
					"captureMethod": method,
					"frontier":      map[string]any{"scrollY": 120, "anchorKeys": []string{blocks[0].PlatformID}, "continuationReady": stop == "progress"},
					"adapterFrame":  map[string]any{"version": 2, "stream": true, "grantId": id, "seq": seq, "browserMs": seq * 1000, "stop": stop},
				}}
				if _, err := e.AcceptObservation(ctx, cmd.ID, run, obs); err != nil {
					t.Fatal(err)
				}
				if stop != "progress" {
					break
				}
			}
			done := waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status != "running" })
			if !e.WaitForIdle(3*time.Second) || done.Runs[0].Status != "completed" || p.plans != 0 {
				t.Fatal(done.Runs[0].Error, p.plans)
			}
			want := []string{"instagram:p:Native_A"}
			if mode == "gain" {
				want = append(want, "instagram:p:Native_B")
			}
			if len(p.calls) != len(want) {
				t.Fatal("unexpected evaluations", len(p.calls))
			}
			for _, key := range want {
				if keys := <-p.calls; len(keys) != 1 || keys[0] != key {
					t.Fatal(keys)
				}
			}
		})
	}
}

func TestFacebookAdapterFixtureOnly(t *testing.T) {
	if domain.SupportsAdapterDelivery(domain.SourceFacebook) {
		t.Fatal("Facebook stream enabled")
	}
	payload := map[string]any{}
	offerDelivery(payload, domain.Session{CreatedAt: domain.Now()}, domain.SourceFacebook)
	obs := streamFrame(&domain.BridgeCommand{Payload: payload}, 1, "no_gain", "post")
	obs.Source = domain.SourceFacebook
	if acceptDelivery(payload, obs) == nil {
		t.Fatal("live Facebook frame accepted")
	}
}
