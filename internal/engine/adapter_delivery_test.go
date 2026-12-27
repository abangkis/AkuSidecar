package engine

import (
	"context"
	"errors"
	"io"
	"log"
	"path/filepath"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/reasoning"
	"github.com/abangkis/AkuSidecar/internal/store"
)

type deliveryProbe struct {
	reasoning.Deterministic
	plans   int
	calls   chan []string
	release chan struct{}
	fail    bool
}

func (p *deliveryProbe) Plan(ctx context.Context, run domain.Run, obs domain.Observation, k []domain.ReasonedItem) (reasoning.AcquisitionPlan, domain.ReasoningTelemetry, error) {
	p.plans++
	return p.Deterministic.Plan(ctx, run, obs, k)
}

func (p *deliveryProbe) Analyze(ctx context.Context, run domain.Run, obs domain.Observation, k []domain.ReasonedItem) (domain.ReasoningResult, domain.ReasoningTelemetry, error) {
	var keys []string
	for _, s := range obs.Snapshots {
		for _, b := range s.Blocks {
			keys = append(keys, b.EvidenceKey)
		}
	}
	p.calls <- keys
	select {
	case <-p.release:
	case <-ctx.Done():
		return domain.ReasoningResult{}, domain.ReasoningTelemetry{}, ctx.Err()
	}
	if p.fail {
		return domain.ReasoningResult{}, domain.ReasoningTelemetry{}, errors.New("fixture failure")
	}
	result, telemetry, err := p.Deterministic.Analyze(ctx, run, obs, k)
	zero := int64(0)
	telemetry.InputTokens, telemetry.OutputTokens = &zero, &zero
	return result, telemetry, err
}
func deliveryFixture(t *testing.T, enabled, fail bool) (*Engine, *deliveryProbe, domain.Session, *domain.BridgeCommand) {
	t.Helper()
	return sourceDeliveryFixture(t, domain.SourceLinkedIn, enabled, fail, config.CaptureBehaviorConfig{}, &deliveryClock{})
}
func sourceDeliveryFixture(t *testing.T, source domain.Source, enabled, fail bool, behavior config.CaptureBehaviorConfig, clock store.Clock) (*Engine, *deliveryProbe, domain.Session, *domain.BridgeCommand) {
	t.Helper()
	return sourceDeliveryFixtureWithLimit(t, source, enabled, fail, behavior, clock, 2)
}

func sourceDeliveryFixtureWithLimit(t *testing.T, source domain.Source, enabled, fail bool, behavior config.CaptureBehaviorConfig, clock store.Clock, limit int) (*Engine, *deliveryProbe, domain.Session, *domain.BridgeCommand) {
	t.Helper()
	return sourceDeliveryWithChoice(t, source, enabled, fail, behavior, clock, limit, "")
}

func sourceDeliveryWithChoice(t *testing.T, source domain.Source, enabled, fail bool, behavior config.CaptureBehaviorConfig, clock store.Clock, limit int, choice string) (*Engine, *deliveryProbe, domain.Session, *domain.BridgeCommand) {
	t.Helper()
	ctx := context.Background()
	p := &deliveryProbe{calls: make(chan []string, 5), release: make(chan struct{}), fail: fail}
	settings := domain.DefaultSettings("expanded", "quiet", "guarded_live", true)
	settings.ActiveSources = []domain.Source{source}
	settings.CalibrationEnabled = false
	settings.AutoUpdateEnabled = true
	state, err := store.OpenWithClock(filepath.Join(t.TempDir(), "sidecar.db"), settings, clock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { state.Close() })
	if _, err = state.CompleteOnboarding(ctx, settings.ActiveSources); err != nil {
		t.Fatal(err)
	}
	e := New(state, p, config.Config{Capture: config.CaptureConfig{
		MaxAcquisitionRounds: limit, LinkedInProgressiveV2: enabled, XProgressiveV2: enabled,
		InstagramProgressiveV2: enabled, Behavior: behavior,
	}}, log.New(io.Discard, "", 0))
	t.Cleanup(func() {
		e.Shutdown()
		if !e.WaitForIdle(3 * time.Second) {
			t.Error("worker did not drain")
		}
	})
	e.RecordHeartbeat(ExpectedHeartbeat())
	if choice != "" && choice != domain.RecommendationCurrent {
		if err := e.SetNextRecommendation(ctx, choice); err != nil {
			t.Fatal(err)
		}
	}
	session, err := e.StartPreparedUpdateNow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if choice == domain.RecommendationCurrent {
		pinLegacySession(t, state, session.ID)
	}
	command, err := e.ClaimCommand(ctx, session.Runs[0].ID, "bridge-test")
	if err != nil || command == nil {
		t.Fatalf("initial command: %v %+v", err, session.Runs)
	}
	if enabled {
		assertUncappedDelivery(t, command)
	} else if command.Payload["maxAcquisitionRounds"] != float64(2) {
		t.Fatal("legacy wire contract changed")
	}
	return e, p, session, command
}

func assertUncappedDelivery(t *testing.T, cmd *domain.BridgeCommand) {
	t.Helper()
	if _, capped := cmd.Payload["maxAcquisitionRounds"]; capped || cmd.Payload["adapterGrant"] == nil {
		t.Fatal("expected a grant without the legacy round limit")
	}
}

func frameFixture(command *domain.BridgeCommand, seq int, stop string, ids ...string) domain.Observation {
	var grant capturebudget.Grant
	capturebudget.Decode(command.Payload["adapterGrant"], &grant)
	blocks := []domain.Block{}
	for _, id := range ids {
		blocks = append(blocks, domain.Block{EvidenceKey: "linkedin:" + id, Author: "Author " + id, Text: "Material source update for " + id, Permalink: "https://www.linkedin.com/feed/update/urn:li:activity:" + id})
	}
	return domain.Observation{Source: domain.SourceLinkedIn, PageURL: "https://www.linkedin.com/feed/", CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{Blocks: blocks}}, Coverage: map[string]any{
		"frontier":     map[string]any{"scrollY": 120, "anchorKeys": []string{"linkedin:" + ids[0]}, "hasMoreCandidateSignal": true},
		"adapterFrame": map[string]any{"version": 2, "grantId": grant.ID, "seq": seq, "browserMs": seq * 1000, "stop": stop},
	}}
}

func TestExpiredPreparedGrantDoesNotWaitForAnotherBridgePoll(t *testing.T) {
	for _, tc := range []struct {
		name             string
		age              time.Duration
		enabled, expired bool
	}{
		{"suspend", 130 * time.Minute, true, true},
		{"deadline", time.Duration(capturebudget.DeadlineMS) * time.Millisecond, true, true},
		{"still_open", time.Duration(capturebudget.DeadlineMS-1) * time.Millisecond, true, false},
		{"legacy", 130 * time.Minute, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			clock := &mutableEngineClock{now: time.Now().UTC().Truncate(time.Millisecond)}
			e, state := testEngineWithClock(t, clock)
			t.Cleanup(e.Shutdown)
			settings, err := state.GetSettings(ctx)
			if err != nil {
				t.Fatal(err)
			}
			settings.ActiveSources = []domain.Source{domain.SourceInstagram, domain.SourceLinkedIn, domain.SourceX}
			if err = state.SaveSettings(ctx, settings); err != nil {
				t.Fatal(err)
			}
			e.config.Capture.LinkedInProgressiveV2 = tc.enabled
			e.config.Capture.XProgressiveV2 = tc.enabled
			e.config.Capture.InstagramProgressiveV2 = tc.enabled
			e.RecordHeartbeat(ExpectedHeartbeat())
			session, err := e.startSession(ctx, "simulated resume", domain.UpdatePolicy{
				Trigger: domain.UpdateTriggerScheduler, Delivery: domain.UpdateDeliveryPrepared,
				BudgetAuthority:    domain.BudgetAuthorityAutomatic,
				CaptureBudgetStart: &domain.CaptureBudgetStart{DailyLeft: 100000, AutomaticLeft: 100000},
			})
			if err != nil || len(session.Runs) != 3 {
				t.Fatalf("start: %v, runs=%d", err, len(session.Runs))
			}
			cmd, err := e.ClaimCommand(ctx, session.Runs[0].ID, "fixture")
			if err != nil || cmd == nil {
				t.Fatalf("first claim: %v", err)
			}
			clock.now = clock.now.Add(tc.age)
			if _, err = e.FailCommand(ctx, cmd.ID, cmd.RunID, domain.Failure{Code: "capture_lease_expired", Stage: "capture", Retryable: true}); err != nil {
				t.Fatal(err)
			}
			done, err := state.GetSessionSummary(ctx, session.ID)
			if err != nil {
				t.Fatal(err)
			}
			pending, err := state.PendingBridgeRunID(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !tc.expired {
				if pending != done.Runs[1].ID || done.Runs[1].Status != "waiting_for_bridge" {
					t.Fatalf("live or legacy grant skipped: %s %s", done.Status, done.Runs[1].Status)
				}
				return
			}
			if done.Status != "failed" || pending != "" || done.ActiveSource != nil {
				t.Fatalf("expired batch waits for a poll: status=%s pending=%t", done.Status, pending != "")
			}
			for _, run := range done.Runs[1:] {
				if run.Status != "failed" || run.BridgeCommandStatus != "failed" ||
					run.Error == nil || run.Error.Code != "capture_budget_exhausted" ||
					run.Coverage["adapterAdmissionStop"] != "deadline" || run.StartedAt == nil || run.CompletedAt == nil ||
					*run.StartedAt != *run.CompletedAt {
					t.Fatalf("missing immediate deadline receipt for %s: %s %+v", run.Source, run.Status, run.Error)
				}
			}
		})
	}
}

func TestProgressiveDelivery(t *testing.T) {
	const first = "7000000000000000001"
	const second = "7000000000000000002"
	for _, mode := range []string{"new", "duplicate", "promotion", "fallback", "failure"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			e, p, session, cmd := deliveryFixture(t, true, mode == "failure")
			defer func() {
				select {
				case <-p.release:
				default:
					close(p.release)
				}
			}()
			initial := frameFixture(cmd, 1, "progress", first)
			const article = "Long LinkedIn post with an identical author and exact text that receives a native link after the first snapshot."
			if mode == "promotion" {
				initial.Snapshots[0].Blocks[0].Permalink = ""
				initial.Snapshots[0].Blocks[0].Text = article
			}
			if _, err := e.AcceptObservation(ctx, cmd.ID, cmd.RunID, initial); err != nil {
				t.Fatal(err)
			}
			select {
			case keys := <-p.calls:
				if len(keys) != 1 || keys[0] != "linkedin:"+first {
					t.Fatal(keys)
				}
			case <-time.After(3 * time.Second):
				run, _ := e.store.GetRun(ctx, cmd.RunID)
				t.Fatalf("no prefix: %+v", run)
			}
			next, err := e.ClaimCommand(ctx, cmd.RunID, "bridge-test")
			if err != nil || next == nil {
				t.Fatalf("no concurrent claim: %v", err)
			}
			if next.Payload["maxAcquisitionRounds"] != float64(2) {
				t.Fatal("missing legacy cap on final pilot command")
			}
			if mode == "fallback" {
				_, err = e.FailCommand(ctx, next.ID, cmd.RunID, domain.Failure{Code: "bridge_failure", Stage: "capture"})
			} else {
				ids := []string{first}
				if mode != "duplicate" && mode != "promotion" {
					ids = append(ids, second)
				}
				last := frameFixture(next, 2, "complete", ids...)
				if mode == "promotion" {
					last.Snapshots[0].Blocks[0].EvidenceKey = "linkedin:native"
					last.Snapshots[0].Blocks[0].Text = article
				}
				_, err = e.AcceptObservation(ctx, next.ID, cmd.RunID, last)
			}
			if err != nil {
				t.Fatal(err)
			}
			current, err := e.store.GetSession(ctx, session.ID)
			if err != nil || len(current.Items) != 0 || current.Runs[0].Status == "completed" {
				t.Fatal("early publication", err)
			}
			close(p.release)
			done := waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status != "running" })
			if mode == "failure" {
				if done.Runs[0].Status != "failed" || len(p.calls) != 0 {
					t.Fatal("unexpected provider replay", done.Runs)
				}
				return
			}
			if done.Runs[0].Status != "completed" {
				t.Fatalf("run: %+v", done.Runs)
			}
			if mode == "new" {
				select {
				case keys := <-p.calls:
					if len(keys) != 1 || keys[0] != "linkedin:"+second {
						t.Fatal(keys)
					}
				default:
					t.Fatal("missing delta")
				}
			}
			if len(p.calls) != 0 {
				t.Fatal("extra evaluation")
			}
			if _, found, err := e.store.ProgressiveEvaluation(ctx, cmd.RunID); found || err != nil {
				t.Fatal("checkpoint leaked", err)
			}
		})
	}
}
func TestProgressiveDeliveryDisabled(t *testing.T) {
	_, _, _, cmd := deliveryFixture(t, false, false)
	if cmd.Payload["adapterGrant"] != nil {
		t.Fatal("unexpected grant")
	}
}

func TestProgressiveDeliveryBinding(t *testing.T) {
	payload := map[string]any{}
	offerDelivery(payload, domain.Session{CreatedAt: domain.Now()}, domain.SourceLinkedIn)
	cmd := &domain.BridgeCommand{Payload: payload}
	obs := frameFixture(cmd, 1, "complete", "one")
	delete(obs.Coverage, "adapterFrame")
	if err := acceptDelivery(payload, obs); err != nil {
		t.Fatal(err)
	}
	payload["adapterDelivery"] = map[string]any{"seq": 2, "usedMs": 1500, "final": true}
	if acceptDelivery(payload, obs) == nil {
		t.Fatal("midstream downgrade")
	}
	for k, v := range map[string]any{"version": 1, "seq": 1, "grantId": "other", "stop": "progress", "browserMs": 1000} {
		obs = frameFixture(cmd, 2, "complete", "one")
		obs.Coverage["adapterFrame"].(map[string]any)[k] = v
		if acceptDelivery(payload, obs) == nil {
			t.Fatalf("accepted invalid %s", k)
		}
	}
	if acceptDelivery(nil, frameFixture(cmd, 1, "progress", "one")) == nil {
		t.Fatal("unsolicited frame")
	}
}

func TestProgressiveDeliveryCancellation(t *testing.T) {
	ctx := context.Background()
	e, p, session, cmd := deliveryFixture(t, true, false)
	if _, err := e.AcceptObservation(ctx, cmd.ID, cmd.RunID, frameFixture(cmd, 1, "progress", "7000000000000000001")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-p.calls:
	case <-time.After(3 * time.Second):
		t.Fatal("missing initial evaluation")
	}
	if err := e.CancelSession(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	if !e.WaitForIdle(3 * time.Second) {
		t.Fatal("worker not cancelled")
	}
	if _, found, err := e.store.ProgressiveEvaluation(ctx, cmd.RunID); found || err != nil {
		t.Fatal("pending checkpoint", err)
	}
	if next, err := e.ClaimCommand(ctx, cmd.RunID, "bridge-test"); err == nil && next != nil {
		t.Fatal("cancelled command claimable")
	}
}

func TestProgressiveDeliveryLegacySingleRound(t *testing.T) {
	e, p, session, cmd := sourceDeliveryFixtureWithLimit(t, domain.SourceLinkedIn, true, false, config.CaptureBehaviorConfig{}, &deliveryClock{}, 1)
	close(p.release)
	obs := frameFixture(cmd, 1, "progress", "7000000000000000001")
	if _, err := e.AcceptObservation(context.Background(), cmd.ID, cmd.RunID, obs); err != nil {
		t.Fatal(err)
	}
	done := waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status != "running" })
	if done.Runs[0].Status != "completed" || len(p.calls) != 1 {
		t.Fatal(done.Runs)
	}
}

func TestProgressiveDeliveryTerminal(t *testing.T) {
	for _, stop := range []string{"no_gain", "progress"} {
		t.Run(stop, func(t *testing.T) {
			ctx := context.Background()
			e, p, session, cmd := deliveryFixture(t, true, false)
			close(p.release)
			obs := frameFixture(cmd, 1, stop, "7000000000000000001")
			if stop == "progress" {
				obs.Coverage["adapterFrame"].(map[string]any)["browserMs"] = 45000
			}
			if _, err := e.AcceptObservation(ctx, cmd.ID, cmd.RunID, obs); err != nil {
				t.Fatal(err)
			}
			done := waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status != "running" })
			if done.Runs[0].Status != "completed" || len(p.calls) != 1 {
				t.Fatal(done.Runs)
			}
		})
	}
}

func TestProgressiveDeliveryPrefixStoredBeforeBrowserReturns(t *testing.T) {
	ctx := context.Background()
	e, p, session, cmd := deliveryFixture(t, true, false)
	close(p.release)
	const first = "7000000000000000001"
	if _, err := e.AcceptObservation(ctx, cmd.ID, cmd.RunID, frameFixture(cmd, 1, "progress", first)); err != nil {
		t.Fatal(err)
	}
	if !e.WaitForIdle(3 * time.Second) {
		t.Fatal("prefix worker did not retire")
	}
	prefix, found, err := e.store.ProgressiveEvaluation(ctx, cmd.RunID)
	if err != nil || !found || len(prefix.CandidateAssessments) != 1 {
		t.Fatal("missing durable prefix", err)
	}
	next, err := e.ClaimCommand(ctx, cmd.RunID, "bridge-test")
	if err != nil || next == nil {
		t.Fatal("missing continuation", err)
	}
	if _, err = e.AcceptObservation(ctx, next.ID, cmd.RunID, frameFixture(next, 2, "complete", first)); err != nil {
		t.Fatal(err)
	}
	done := waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status != "running" })
	if done.Runs[0].Status != "completed" || len(p.calls) != 1 {
		t.Fatal("unexpected replay", done.Runs)
	}
	receipt, _ := done.Runs[0].Coverage["progressiveDelivery"].(map[string]any)
	if receipt["initialKeys"] != float64(1) || receipt["additionalKeys"] != float64(0) {
		t.Fatal(receipt)
	}
}

func TestProgressiveDeliveryUnchangedPrefix(t *testing.T) {
	const old = "7000000000000000001"
	const fresh = "7000000000000000002"
	for _, mode := range []string{"fresh", "stream", "repeat", "failure", "terminal", "quota"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			e, p, previous, seed := deliveryFixture(t, true, false)
			close(p.release)
			if _, err := e.AcceptObservation(ctx, seed.ID, seed.RunID, frameFixture(seed, 1, "complete", old)); err != nil {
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
			runID := session.Runs[0].ID
			cmd, err := e.ClaimCommand(ctx, runID, "bridge-test")
			if err != nil || cmd == nil {
				t.Fatal("initial claim", err)
			}
			stop := "progress"
			if mode == "terminal" {
				stop = "no_gain"
			}
			frame := frameFixture
			if mode == "stream" {
				frame = streamFrame
			}
			if _, err = e.AcceptObservation(ctx, cmd.ID, runID, frame(cmd, 1, stop, old)); err != nil {
				t.Fatal(err)
			}
			if !e.WaitForIdle(3*time.Second) || len(p.calls) != 0 {
				t.Fatal("AI called for unchanged prefix")
			}
			if mode != "terminal" {
				result, found, err := e.store.ProgressiveEvaluation(ctx, runID)
				if err != nil || !found || len(result.CandidateAssessments) != 0 {
					t.Fatal("missing empty prefix", err)
				}
				if mode == "quota" {
					tokens := int64(100000)
					if err = e.store.SaveTelemetry(ctx, domain.ReasoningTelemetry{ID: domain.NewID("reasoning"), RunID: runID, Phase: "candidate_evaluation", Provider: "fixture", Model: "fixture", Status: "completed", InputTokens: &tokens, OutputTokens: &tokens, CreatedAt: domain.Now()}); err != nil {
						t.Fatal(err)
					}
				}
				next, err := e.ClaimCommand(ctx, runID, "bridge-test")
				if err != nil {
					t.Fatal(err)
				}
				if mode == "quota" {
					if next != nil {
						t.Fatal("spent exhausted quota")
					}
				} else if next == nil {
					t.Fatal("lost continuation")
				} else if mode == "failure" {
					_, err = e.FailCommand(ctx, next.ID, runID, domain.Failure{Code: "bridge_failure", Stage: "capture"})
				} else {
					o := frame(next, 2, "complete", old)
					if mode == "fresh" || mode == "stream" {
						stop := "complete"
						if mode == "stream" {
							stop = "progress"
						}
						o = frame(next, 2, stop, fresh, old, "7000000000000000003")
						discloseAd(&o.Snapshots[0].Blocks[2], "linkedin", "Promoted")
					}
					_, err = e.AcceptObservation(ctx, next.ID, runID, o)
					if err == nil && mode == "stream" {
						if !e.WaitForIdle(3 * time.Second) {
							t.Fatal("second observation did not settle")
						}
						last, claimErr := e.ClaimCommand(ctx, runID, "bridge-test")
						if claimErr != nil || last == nil {
							t.Fatal("missing third claim", claimErr)
						}
						_, err = e.AcceptObservation(ctx, last.ID, runID, frame(last, 3, "no_gain", fresh, old))
					}
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			done := waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status != "running" })
			run := done.Runs[0]
			if run.Status != "completed" {
				t.Fatal(run.Status, run.Error)
			}
			if mode == "quota" && run.Coverage["adapterAdmissionStop"] != "source_limit" {
				t.Fatal(run.Coverage["adapterAdmissionStop"])
			}
			if mode == "fresh" || mode == "stream" {
				ads, adsErr := e.Ads(ctx)
				if adsErr != nil || len(ads) != 1 || len(done.Items) != 1 {
					t.Fatalf("organic=%d ads=%d err=%v", len(done.Items), len(ads), adsErr)
				}
				if len(p.calls) != 1 {
					t.Fatal("expected one call")
				}
				if keys := <-p.calls; len(keys) != 1 || keys[0] != "linkedin:"+fresh {
					t.Fatal(keys)
				}
			}
			if len(p.calls) != 0 {
				t.Fatal("unexpected evaluation")
			}
			if _, found, err := e.store.ProgressiveEvaluation(ctx, runID); found || err != nil {
				t.Fatal("checkpoint leaked", err)
			}
		})
	}
}
