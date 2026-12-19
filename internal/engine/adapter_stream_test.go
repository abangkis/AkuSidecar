package engine

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func streamFrame(cmd *domain.BridgeCommand, seq int, stop string, ids ...string) domain.Observation {
	o := frameFixture(cmd, seq, stop, ids...)
	o.Coverage["adapterFrame"].(map[string]any)["stream"] = true
	return o
}

func TestProgressiveStream(t *testing.T) {
	for _, mode := range []string{"complete", "partial", "cancel", "overlap", "exhausted", "budget"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			e, p, s, cmd := sourceDeliveryFixtureWithLimit(t, domain.SourceLinkedIn, true, false, config.CaptureBehaviorConfig{}, &deliveryClock{}, 1)
			close(p.release)
			id := func(i int) string { return fmt.Sprintf("700000000000000000%d", i) }
			run := cmd.RunID
			want := 4
			for seq := 1; seq <= 4; seq++ {
				if seq > 1 {
					if !e.WaitForIdle(3 * time.Second) {
						t.Fatal("worker stalled")
					}
					next, err := e.ClaimCommand(ctx, run, "bridge-test")
					if err != nil || next == nil {
						r, _ := e.store.GetRun(ctx, run)
						t.Fatalf("claim %d: %v status=%s stage=%s", seq, err, r.Status, r.Stage)
					}
					cmd = next
					assertUncappedDelivery(t, cmd)
					var d capturebudget.Delivery
					if !capturebudget.Decode(cmd.Payload["adapterDelivery"], &d) || d.Seq != seq || d.Final || !d.Stream || d.UsedKeys != seq-1 || d.UsedMS != int64(seq-1)*1000 {
						t.Fatalf("delivery %d: %+v", seq, d)
					}
					if _, err = e.AcceptObservation(ctx, cmd.ID, run, streamFrame(cmd, seq+1, "complete", id(seq))); err == nil {
						t.Fatal("gap accepted")
					}
					if _, err = e.AcceptObservation(ctx, cmd.ID, run, frameFixture(cmd, seq, "complete", id(seq))); err == nil {
						t.Fatal("downgrade accepted")
					}
				}
				if seq == 3 && mode == "cancel" {
					if err := e.CancelSession(ctx, s.ID); err != nil {
						t.Fatal(err)
					}
					if _, err := e.AcceptObservation(ctx, cmd.ID, run, streamFrame(cmd, seq, "complete", id(seq))); err == nil {
						t.Fatal("late result accepted")
					}
					if _, found, err := e.store.ProgressiveEvaluation(ctx, run); found || err != nil || len(p.calls) != 1 {
						t.Fatal("checkpoint or evaluation after cancellation", err)
					}
					return
				}
				if seq == 3 && mode == "partial" {
					if _, err := e.FailCommand(ctx, cmd.ID, run, domain.Failure{Code: "bridge_failure", Stage: "capture"}); err != nil {
						t.Fatal(err)
					}
					want = 2
					break
				}
				stop := "progress"
				ids := []string{id(seq)}
				if seq == 1 {
					ids = append(ids, id(seq))
				}
				if seq > 1 {
					ids = append(ids, id(seq-1))
				}
				if seq == 4 {
					stop = "complete"
				}
				if seq == 3 && mode == "overlap" {
					ids = []string{id(2)}
					want = 2
				}
				if seq == 3 && mode == "exhausted" {
					stop = "exhausted"
					want = 3
				}
				o := streamFrame(cmd, seq, stop, ids...)
				if seq == 3 && mode == "budget" {
					var g capturebudget.Grant
					if !capturebudget.Decode(cmd.Payload["adapterGrant"], &g) {
						t.Fatal("missing grant")
					}
					o.Coverage["adapterFrame"].(map[string]any)["browserMs"] = g.Browser
					want = 3
				}
				if _, err := e.AcceptObservation(ctx, cmd.ID, run, o); err != nil {
					t.Fatal(err)
				}
				if _, err := e.AcceptObservation(ctx, cmd.ID, run, streamFrame(cmd, seq, stop, ids...)); err == nil {
					t.Fatal("replayed command accepted")
				}
				if want < 4 {
					break
				}
			}
			done := waitSession(t, e, s.ID, func(s domain.Session) bool { return s.Status != "running" })
			if done.Runs[0].Status != "completed" {
				t.Fatalf("unexpected run %s %v", done.Runs[0].Status, done.Runs[0].Error)
			}
			if mode != "partial" {
				receipt, _ := done.Runs[0].Coverage["acquisitionPlanning"].(map[string]any)
				expected := map[string]string{"complete": "complete", "overlap": "no_gain", "budget": "continuation_unavailable", "exhausted": "exhausted"}
				if receipt["reason"] != expected[mode] || receipt["followUpQueued"] != false {
					t.Fatalf("incorrect stop receipt: %v", receipt)
				}
			}
			if len(p.calls) != 2 {
				t.Fatalf("expected prefix and delta, got %d calls", len(p.calls))
			}
			seen := map[string]int{}
			for len(p.calls) > 0 {
				for _, key := range <-p.calls {
					seen[key]++
				}
			}
			if len(seen) != want {
				t.Fatal(seen)
			}
			for i := 1; i <= want; i++ {
				if seen["linkedin:"+id(i)] != 1 {
					t.Fatal(seen)
				}
			}
			if _, found, err := e.store.ProgressiveEvaluation(ctx, run); found || err != nil {
				t.Fatal("leaked checkpoint", err)
			}
		})
	}
}
