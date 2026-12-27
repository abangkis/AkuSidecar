package engine

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

type deliveryClock struct{ offset atomic.Int64 }

func (c *deliveryClock) Now() time.Time { return time.Now().Add(time.Duration(c.offset.Load())) }

func TestXProgressiveDelivery(t *testing.T) {
	for _, mode := range []string{"new", "duplicate", "fallback", "late", "no_window", "failure"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			clock := &deliveryClock{}
			pacing := config.CaptureBehaviorConfig{Enabled: true, MinCaptureIntervalMS: 8000, AdditionalJitterMS: 3000}
			if mode == "no_window" {
				pacing.MinCaptureIntervalMS = 95000
			}
			e, p, session, cmd := sourceDeliveryFixture(t, domain.SourceX, false, mode == "failure", pacing, clock)
			defer func() {
				select {
				case <-p.release:
				default:
					close(p.release)
				}
			}()
			first := domain.Block{EvidenceKey: "x:status:initial", PlatformID: "x:status:initial", Author: "Initial X author", Text: "Initial bounded X evidence"}
			obs := domain.Observation{Source: domain.SourceX, CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{ScrollY: 1208, Blocks: []domain.Block{first}}}, Coverage: map[string]any{
				"performedScrolls": 2, "scrollStopReason": "budget_exhausted", "captureQuality": map[string]any{"verdict": "complete", "candidateReportCount": 1},
				"frontier": map[string]any{"scrollY": 1208, "newCandidateCount": 1, "hasMoreCandidateSignal": true, "anchorKeys": []string{first.EvidenceKey}},
			}}
			if _, err := e.AcceptObservation(ctx, cmd.ID, cmd.RunID, obs); err != nil {
				t.Fatal(err)
			}
			select {
			case keys := <-p.calls:
				if len(keys) != 1 || keys[0] != first.EvidenceKey {
					t.Fatal(keys)
				}
			case <-time.After(3 * time.Second):
				run, _ := e.store.GetRun(ctx, cmd.RunID)
				t.Fatal("prefix did not start", run.Status, run.Error)
			}
			r, err := e.store.GetRun(ctx, cmd.RunID)
			if err != nil {
				t.Fatal(err)
			}
			receipt, _ := r.Coverage["acquisitionPlanning"].(map[string]any)
			if mode == "no_window" {
				if receipt["followUpQueued"] != false || receipt["reason"] != "insufficient_capture_window" {
					t.Fatal(receipt)
				}
			} else {
				if receipt["followUpQueued"] != true || integerCoverageValue(receipt["spacingWaitMs"]) < 6000 {
					t.Fatal(receipt)
				}
				next, err := e.ClaimCommand(ctx, cmd.RunID, "bridge-test")
				if err != nil || next != nil {
					t.Fatal("spacing bypassed", err)
				}
				clock.offset.Store(int64(60 * time.Second))
				if mode == "late" {
					clock.offset.Store(int64(92 * time.Second))
				}
				next, err = e.ClaimCommand(ctx, cmd.RunID, "bridge-test")
				if err != nil {
					t.Fatal(err)
				}
				if mode == "late" {
					if next != nil {
						t.Fatal("stale grant")
					}
				} else {
					if next == nil || next.Payload["adapterGrant"] != nil || integerCoverageValue(next.Payload["captureTimeoutMs"]) > 35000 || integerCoverageValue(next.Payload["captureTimeoutMs"]) < 30000 {
						t.Fatal("invalid X claim", next)
					}
					if mode == "fallback" {
						_, err = e.FailCommand(ctx, next.ID, next.RunID, domain.Failure{Code: "bridge_failure", Stage: "capture"})
					} else {
						if mode != "duplicate" {
							obs.Snapshots[0].Blocks = append(obs.Snapshots[0].Blocks, domain.Block{EvidenceKey: "x:status:new", PlatformID: "x:status:new", Author: "Other author", Text: "Different new X evidence"})
						}
						_, err = e.AcceptObservation(ctx, next.ID, next.RunID, obs)
					}
					if err != nil {
						t.Fatal(err)
					}
				}
			}
			close(p.release)
			done := waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status != "running" })
			if mode == "failure" {
				if done.Runs[0].Status != "failed" || len(p.calls) != 0 {
					t.Fatal("unexpected retry")
				}
				return
			}
			if done.Runs[0].Status != "completed" {
				t.Fatal(done.Runs[0].Error)
			}
			if mode == "new" {
				select {
				case keys := <-p.calls:
					if len(keys) != 1 || keys[0] != "x:status:new" {
						t.Fatal(keys)
					}
				default:
					t.Fatal("missing delta")
				}
			}
			if len(p.calls) != 0 {
				t.Fatal("repeated evaluation")
			}
		})
	}
}

func TestXProgressiveUnchangedPrefix(t *testing.T) {
	ctx := context.Background()
	e, p, previous, seed := sourceDeliveryFixture(t, domain.SourceX, true, false, config.CaptureBehaviorConfig{}, &deliveryClock{})
	close(p.release)
	if _, err := e.AcceptObservation(ctx, seed.ID, seed.RunID, xContinuityFrame(seed, 1, "no_gain")); err != nil {
		t.Fatal(err)
	}
	waitSession(t, e, previous.ID, func(s domain.Session) bool { return s.Status == "completed" })
	if !e.WaitForIdle(3*time.Second) || len(p.calls) != 1 {
		t.Fatal("missing prior evaluation")
	}
	<-p.calls
	session, err := e.StartPreparedUpdateNow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	run := session.Runs[0].ID
	for i, stop := range []string{"progress", "no_gain"} {
		cmd, err := e.ClaimCommand(ctx, run, "bridge-test")
		if err != nil || cmd == nil {
			t.Fatal("expected capture", i+1, err)
		}
		if _, err := e.AcceptObservation(ctx, cmd.ID, run, xContinuityFrame(cmd, i+1, stop)); err != nil {
			t.Fatal(err)
		}
		if !e.WaitForIdle(3*time.Second) || (i == 0 && len(p.calls) != 0) {
			t.Fatal("unchanged prefix must not be reevaluated")
		}
	}
	waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status == "completed" })
	if len(p.calls) != 1 {
		t.Fatal("expected only the delta")
	}
	if got := <-p.calls; len(got) != 1 || got[0] != "x:status:2127000000000000002" {
		t.Fatal(got)
	}
}

func xContinuityFrame(cmd *domain.BridgeCommand, seq int, stop string) domain.Observation {
	var grant capturebudget.Grant
	capturebudget.Decode(cmd.Payload["adapterGrant"], &grant)
	var blocks []domain.Block
	for i := 1; i <= seq; i++ {
		id := fmt.Sprintf("212700000000000000%d", i)
		key := "x:status:" + id
		blocks = append(blocks, domain.Block{PlatformID: key, EvidenceKey: key, Author: "Author " + id,
			Text: "Material update " + id, Permalink: "https://x.com/fixture_author/status/" + id})
	}
	return domain.Observation{Source: domain.SourceX, CapturedAt: domain.Now(),
		Snapshots: []domain.Snapshot{{Blocks: blocks}}, Coverage: map[string]any{
			"frontier":     map[string]any{"scrollY": 120, "anchorKeys": []string{blocks[0].PlatformID}},
			"adapterFrame": map[string]any{"version": 2, "grantId": grant.ID, "seq": seq, "browserMs": seq * 1000, "stop": stop, "stream": true},
		}}
}

func TestXUnchangedPrefixRequiresCompleteEvidence(t *testing.T) {
	latest := domain.Observation{Source: domain.SourceX, Coverage: map[string]any{"frontier": map[string]any{"unseenAhead": false}}}
	decisions := map[string]domain.ContentContinuityDecision{"one": {Status: "resurfaced_unchanged", Action: "fail_fast"}}
	if unchangedXPrefix(latest, 2, decisions) || unchangedXPrefix(latest, 0, nil) {
		t.Fatal("missing classification treated as stale")
	}
	for _, d := range []domain.ContentContinuityDecision{
		{Status: "resurfaced_changed", Action: "evaluate"},
		{Status: "resurfaced_unchanged", Action: "evaluate", EvaluationPending: true},
		{Status: "resurfaced_unchanged", Action: "fail_fast", EvaluationPending: true},
	} {
		decisions["two"] = d
		if unchangedXPrefix(latest, 2, decisions) {
			t.Fatal(d)
		}
	}
}

func TestXUnchangedSecondFrame(t *testing.T) {
	for _, probe := range []any{false, true, nil, "false"} {
		t.Run(fmt.Sprintf("%T_%v", probe, probe), func(t *testing.T) {
			ctx := context.Background()
			e, p, previous, seed := sourceDeliveryFixture(t, domain.SourceX, true, false, config.CaptureBehaviorConfig{}, &deliveryClock{})
			close(p.release)
			// Seed two evaluated posts, then rediscover one per round.
			o := xContinuityFrame(seed, 1, "no_gain")
			o.Snapshots = xContinuityFrame(seed, 2, "no_gain").Snapshots
			if _, err := e.AcceptObservation(ctx, seed.ID, seed.RunID, o); err != nil {
				t.Fatal(err)
			}
			waitSession(t, e, previous.ID, func(s domain.Session) bool { return s.Status == "completed" })
			if !e.WaitForIdle(3*time.Second) || len(p.calls) != 1 {
				t.Fatal("missing seed evaluation")
			}
			<-p.calls
			session, err := e.StartPreparedUpdateNow(ctx)
			if err != nil {
				t.Fatal(err)
			}
			run := session.Runs[0].ID
			for seq := 1; seq <= 2; seq++ {
				cmd, err := e.ClaimCommand(ctx, run, "bridge-test")
				if err != nil || cmd == nil {
					t.Fatal(seq, err)
				}
				o = xContinuityFrame(cmd, seq, "progress")
				frontier := o.Coverage["frontier"].(map[string]any)
				if seq == 1 {
					frontier["unseenAhead"] = false
				} else if probe != nil {
					frontier["unseenAhead"] = probe
				}
				if _, err := e.AcceptObservation(ctx, cmd.ID, run, o); err != nil {
					t.Fatal(err)
				}
				if !e.WaitForIdle(3*time.Second) || len(p.calls) != 0 {
					t.Fatal("unexpected evaluation")
				}
			}
			next, err := e.ClaimCommand(ctx, run, "bridge-test")
			if err != nil {
				t.Fatal(err)
			}
			if probe != false {
				if next == nil {
					t.Fatal("missing third command")
				}
				if _, err := e.AcceptObservation(ctx, next.ID, run, xContinuityFrame(next, 3, "no_gain")); err != nil {
					t.Fatal(err)
				}
				waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status == "completed" })
				return
			}
			if next != nil {
				t.Fatal("queued a third capture")
			}
			done := waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status == "completed" })
			receipt, _ := done.Runs[0].Coverage["acquisitionPlanning"].(map[string]any)
			if receipt["reason"] != "x_unchanged_no_unseen_ahead" || receipt["followUpQueued"] != false || receipt["spacingWaitMs"] != nil {
				t.Fatal(receipt)
			}
		})
	}
}

func TestXProgressiveStream(t *testing.T) {
	for _, mode := range []string{"productive", "duplicate", "late", "partial", "ad", "middle_ad", "overlap", "delta_failure", "deadline", "current", "grant_low"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			clock := &deliveryClock{}
			pacing := config.CaptureBehaviorConfig{Enabled: true, MinCaptureIntervalMS: 8000}
			choice := ""
			if mode == "current" {
				choice = domain.RecommendationCurrent
			}
			e, p, session, cmd := sourceDeliveryWithChoice(t, domain.SourceX, true, false, pacing, clock, 1, choice)
			close(p.release)
			run := cmd.RunID
			var grantID string
			seen := map[string]int{}
			recordCall := func(expected string) {
				t.Helper()
				select {
				case keys := <-p.calls:
					if len(keys) != 1 || keys[0] != expected {
						t.Fatal(keys)
					}
					seen[keys[0]]++
				case <-time.After(3 * time.Second):
					t.Fatal("evaluation did not start", expected)
				}
			}
			want := 3
			for seq := 1; seq <= 3; seq++ {
				if seq > 1 {
					if mode == "overlap" && seq == 3 {
						// The third command must be claimable during the second evaluation.
						recordCall("x:status:2")
					} else if !e.WaitForIdle(3 * time.Second) {
						t.Fatal("pending worker")
					}
					if seq == 2 && mode == "overlap" {
						recordCall("x:status:1")
						p.release = make(chan struct{})
					}
					if seq == 2 && mode == "delta_failure" {
						p.fail = true
					}
					if seq == 3 && mode == "productive" {
						checkpoint, found, err := e.store.ProgressiveEvaluation(ctx, run)
						if err != nil || !found || len(checkpoint.CandidateAssessments) != 2 {
							t.Fatal("missing second checkpoint", err)
						}
					}
					if early, err := e.ClaimCommand(ctx, run, "bridge-test"); err != nil || early != nil {
						t.Fatal("spacing bypassed", err)
					}
					clock.offset.Add(int64(15 * time.Second))
					if mode == "late" {
						clock.offset.Store(int64(92 * time.Second))
					}
					next, err := e.ClaimCommand(ctx, run, "bridge-test")
					if mode == "late" {
						if err != nil || next != nil {
							t.Fatal("stale claim", err)
						}
						want = 1
						break
					}
					if err != nil || next == nil || next.Payload["maxAcquisitionRounds"] != nil {
						t.Fatal("missing stream claim", seq, err)
					}
					cmd = next
					// The store persists completion timestamps on the wall clock.
					// Advance only the claim clock for each simulated pacing wait.
					clock.offset.Store(0)
				}
				var g capturebudget.Grant
				var d capturebudget.Delivery
				if !capturebudget.Decode(cmd.Payload["adapterGrant"], &g) || g.Source != "x" ||
					!capturebudget.Decode(cmd.Payload["adapterDelivery"], &d) || d.Seq != seq || d.Final ||
					d.UsedMS != int64(seq-1)*1000 || d.UsedKeys != seq-1 || (seq > 1 && (!d.Stream || g.ID != grantID)) {
					t.Fatalf("claim %d: %+v %+v", seq, g, d)
				}
				grantID = g.ID
				if seq == 1 {
					missing := domain.Observation{Source: domain.SourceX, Coverage: map[string]any{}}
					if acceptDelivery(cmd.Payload, missing) == nil {
						t.Fatal("missing X frame bypassed grant")
					}
				}
				if seq == 3 && mode == "partial" {
					if _, err := e.FailCommand(ctx, cmd.ID, run, domain.Failure{Code: "bridge_failure", Stage: "capture"}); err != nil {
						t.Fatal(err)
					}
					want = 2
					break
				}
				var blocks []domain.Block
				for i := max(1, seq-1); i <= seq; i++ {
					if mode == "duplicate" && seq == 2 && i == 2 {
						want = 1
						break
					}
					id := fmt.Sprintf("x:status:%d", i)
					b := domain.Block{EvidenceKey: id, PlatformID: id, Text: "New evidence " + id, Author: "Author " + id}
					if (mode == "ad" && i == 1) || (mode == "middle_ad" && i == 2) {
						discloseAd(&b, "x", "Ad")
					}
					blocks = append(blocks, b)
				}
				stop := "progress"
				if seq == 3 {
					stop = "no_gain"
				}
				o := domain.Observation{Source: domain.SourceX, CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{Blocks: blocks}},
					Coverage: map[string]any{
						"frontier":     map[string]any{"scrollY": 120, "anchorKeys": []string{blocks[0].PlatformID}},
						"adapterFrame": map[string]any{"version": 2, "grantId": g.ID, "seq": seq, "browserMs": seq * 1000, "stop": stop, "stream": true},
					}}
				if seq == 2 {
					o.Coverage["frontier"].(map[string]any)["unseenAhead"] = false
					if mode == "grant_low" {
						// The batch has time, but this grant has less than the X minimum.
						o.Coverage["adapterFrame"].(map[string]any)["browserMs"] = g.Browser - 4999
						want = 2
					}
				}
				if seq == 3 && mode == "deadline" {
					clock.offset.Store(int64(91 * time.Second))
					want = 2
				}
				if _, err := e.AcceptObservation(ctx, cmd.ID, run, o); err != nil {
					t.Fatal(err)
				}
				if seq == 3 && mode == "overlap" {
					close(p.release)
				}
				if want == 1 || (mode == "grant_low" && seq == 2) {
					break
				}
			}
			done := waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status != "running" })
			if mode == "grant_low" {
				receipt, _ := done.Runs[0].Coverage["acquisitionPlanning"].(map[string]any)
				if receipt["reason"] != "insufficient_capture_window" || receipt["followUpQueued"] != false {
					t.Fatal(receipt)
				}
			}
			if mode == "delta_failure" {
				if done.Runs[0].Status != "failed" || len(p.calls) != 2 || len(done.Items) != 0 {
					t.Fatal("failed checkpoint retried or published", done.Runs[0].Status, len(p.calls))
				}
				return
			}
			if mode == "deadline" {
				r, _ := done.Runs[0].Coverage["progressiveDelivery"].(map[string]any)
				if r["initialKeys"] != float64(2) || r["deferredKeys"] != float64(1) {
					t.Fatal(r)
				}
			}
			if done.Runs[0].Status != "completed" {
				t.Fatal(done.Runs[0].Error)
			}
			if mode == "productive" {
				done = waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Coverage["captureBudgetShadow"] != nil })
				shadow := done.Coverage["captureBudgetShadow"].(map[string]any)
				resolver, ok := shadow["resolver"].(map[string]any)
				if !ok || resolver["followUps"] != float64(2) || len(resolver["decisions"].([]any)) != 7 {
					t.Fatalf("missing X forecast: %+v", resolver)
				}
			}
			calls := len(seen) + len(p.calls)
			for len(p.calls) > 0 {
				for _, key := range <-p.calls {
					seen[key]++
				}
			}
			wantCalls := want
			if mode == "current" || mode == "ad" || mode == "middle_ad" {
				wantCalls = 2
			}
			if calls != wantCalls {
				t.Fatal("unexpected AI calls", calls)
			}
			for i := 1; i <= 3; i++ {
				expected := 0
				if i <= want && !(mode == "ad" && i == 1) && !(mode == "middle_ad" && i == 2) {
					expected = 1
				}
				if seen[fmt.Sprintf("x:status:%d", i)] != expected {
					t.Fatal(seen)
				}
			}
		})
	}
}
