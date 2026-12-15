package engine

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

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
