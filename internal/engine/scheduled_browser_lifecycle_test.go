//go:build legacy_headless && !without_legacy_headless

package engine

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/collection/headless"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/reasoning"
	"github.com/abangkis/AkuSidecar/internal/store"
)

type browserLifecycleLog struct {
	Operation string `json:"operation"`
	Phase     string `json:"phase"`
	Outcome   string `json:"outcome"`
	Detail    struct {
		RunID      string `json:"run_id"`
		CommandID  string `json:"command_id"`
		Trigger    string `json:"trigger"`
		Collector  string `json:"collector"`
		ID         string `json:"browser_lifecycle_id"`
		PreviousID string `json:"previous_browser_lifecycle_id"`
	} `json:"detail"`
}

type browserLifecycleLogs struct {
	rows           chan browserLifecycleLog
	droppedCapture chan struct{}
}

func (sink browserLifecycleLogs) Write(payload []byte) (int, error) {
	if raw, ok := bytes.CutPrefix(payload, []byte("sidecar_activity ")); ok {
		var row browserLifecycleLog
		if json.Unmarshal(raw, &row) == nil && (row.Operation == "headless_capture" || row.Operation == "headless_worker") {
			select {
			case sink.rows <- row:
			default:
				if row.Operation == "headless_capture" {
					select {
					case sink.droppedCapture <- struct{}{}:
					default:
					}
				}
			}
		}
	}
	return len(payload), nil
}

func TestScheduledHeadlessCommandsMatchTheBrowserThatCapturedThem(t *testing.T) {
	testScheduledBrowserReadback(t, false)
}

func TestScheduledHeadlessDeliveryWithSaturatedDiagnostics(t *testing.T) {
	testScheduledBrowserReadback(t, true)
}

func testScheduledBrowserReadback(t *testing.T, saturate bool) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Node is required for the offline worker fixture")
	}
	binary, err := os.ReadFile(node)
	if err != nil {
		t.Fatal(err)
	}
	worker, err := filepath.Abs(filepath.Join("..", "collection", "headless", "worker", "worker.mjs"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	pin, fixture := filepath.Join(dir, "node.pin.json"), filepath.Join(dir, "worker-fixture.mjs")
	if err := os.WriteFile(pin, []byte(fmt.Sprintf(`{"protocol":1,"nodeSha256":"%x"}`, sha256.Sum256(binary))), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fixture, []byte(fmt.Sprintf(`
import { pathToFileURL } from 'node:url';
import { Writable } from 'node:stream';
const { runWorker } = await import(pathToFileURL(%q).href);
let captures = 0;
let previousCaptureReply;
const output = new Writable({
  write(chunk, encoding, callback) {
    const reply = JSON.parse(chunk.toString());
    if (reply.error && reply.browserLifecycle) {
      const currentReply = reply.id;
      if (captures === 3) delete reply.browserLifecycle;
      if (captures === 4) reply.id = previousCaptureReply;
      previousCaptureReply = currentReply;
    }
    process.stdout.write(JSON.stringify(reply) + '\n', callback);
  },
});
await runWorker({
  output,
  idleTimeoutMs: 2200,
  sourceAssetsImpl: async () => [],
  launchChromeImpl: async () => ({ pid: 120, version: {}, async close() {} }),
  captureImpl: async () => {
    captures++;
    if (captures === 1) return {
      source:'x', pageUrl:'https://x.com/home', capturedAt:new Date().toISOString(),
      snapshots:[{blocks:[{evidenceKey:'x:status:12345678901', author:'Fixture', text:'Material source update',
        permalink:'https://x.com/fixture/status/12345678901'}]}], coverage:{quality:'complete'},
    };
    throw Object.assign(new Error('fixture navigation failure'), {code:'navigation_failed'});
  },
});
`, worker)), 0600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	e, state := singleSourceEngine(t, reasoning.Deterministic{})
	logs := browserLifecycleLogs{rows: make(chan browserLifecycleLog, 16), droppedCapture: make(chan struct{}, 1)}
	logger := log.New(logs, "", 0)
	e.logger = logger
	manager := attachTestCapture(t, e)
	coordinator := collection.NewCoordinator(manager, func(launchCtx context.Context, mode string, _ uint64) (captureruntime.Process, error) {
		if mode != "headless" {
			return nil, fmt.Errorf("unexpected fixture collector: %s", mode)
		}
		return headless.Launch(launchCtx, headless.Options{
			Diagnostics: headless.NewWorkerDiagnostics(ctx, logger),
			Node:        node, Pin: pin, Worker: fixture, Chrome: fixture,
			Profile: dir, ProfileDirectory: "Default", BridgePath: dir,
		})
	}, func() error { return nil })
	e.AttachCollectionCoordinator(coordinator)
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.CollectionMode = "headless"
	settings.AutoUpdateEnabled = true
	settings.AutoUpdateMode = "fixed"
	if _, err := e.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	coordinator.Request("headless")
	coordinator.Start(ctx)
	t.Cleanup(cancel)
	e.StartHeadlessCollection(ctx)

	nextEvent := func(operation, phase string) browserLifecycleLog {
		t.Helper()
		for {
			select {
			case row := <-logs.rows:
				if row.Operation == operation && row.Phase == phase {
					return row
				}
			case <-ctx.Done():
				t.Fatalf("waiting for %s/%s: %v (runtime=%+v, owner=%+v)", operation, phase, ctx.Err(), coordinator.Status(), manager.Snapshot())
			}
		}
	}
	released := nextEvent("headless_worker", "idle_close")
	if released.Outcome != "verified" || released.Detail.ID == "" {
		t.Fatalf("collector did not let the idle timer run: %+v", released)
	}
	if saturate {
		// Retain older receipts and leave the bounded sink full during capture.
		for i := 0; i < cap(logs.rows); i++ {
			select {
			case logs.rows <- released:
			default:
				t.Fatal("unexpected diagnostic before scheduled capture")
			}
		}
	}
	e.ResetCaptureHeartbeat()
	policy := domain.UpdatePolicy{Trigger: domain.UpdateTriggerScheduler, Delivery: domain.UpdateDeliveryPrepared, BudgetAuthority: domain.BudgetAuthorityAutomatic}
	var activeID string
	for _, want := range []string{"cold_resume", "warm_reuse", "unknown", "unknown"} {
		var session domain.Session
		if want == "cold_resume" {
			session, err = e.startAutoUpdate(ctx, false)
		} else {
			session, err = e.startSession(ctx, "scheduled lifecycle fixture", policy)
		}
		if err != nil {
			t.Fatal(err)
		}
		if len(session.Runs) != 1 || session.Trigger != policy.Trigger || session.Delivery != policy.Delivery {
			t.Fatalf("expected one scheduled prepared run: %+v", session)
		}
		if saturate {
			select {
			case <-logs.droppedCapture:
			case <-ctx.Done():
				t.Fatal("capture could not settle with the diagnostic sink full")
			}
			verifyScheduledOutcome(t, ctx, e, state, session)
			for i := 0; i < cap(logs.rows); i++ {
				select {
				case retained := <-logs.rows:
					if retained != released {
						t.Fatal("unexpected retained receipt for the dropped capture")
					}
				default:
					t.Fatal("older receipts disappeared from the saturated sink")
				}
			}
			return
		}
		row := nextEvent("headless_capture", "browser_lifecycle")
		run := session.Runs[0]
		payload, err := state.CaptureCommandPayload(ctx, row.Detail.CommandID, run.ID)
		if err != nil {
			t.Fatalf("capture evidence did not name this run's exact command: %v", err)
		}
		collector, err := store.CaptureCollector(payload)
		if err != nil || collector != collection.BackendHeadless || row.Detail.Collector != collector ||
			row.Detail.RunID != run.ID || row.Detail.Trigger != string(policy.Trigger) || row.Outcome != want {
			t.Fatalf("unexpected scheduled capture evidence: %+v (collector=%q, err=%v)", row, collector, err)
		}
		switch want {
		case "cold_resume":
			if row.Detail.PreviousID != released.Detail.ID || row.Detail.ID == "" || row.Detail.ID == released.Detail.ID {
				t.Fatalf("cold resume didn't replace the verified retired browser: %+v", row)
			}
			activeID = row.Detail.ID
			verifyScheduledOutcome(t, ctx, e, state, session)
			db, err := sql.Open("sqlite", state.Path())
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			var count int
			err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM observations
				WHERE command_id=? AND run_id=? AND source='x'`, row.Detail.CommandID, run.ID).Scan(&count)
			if err != nil || count != 1 {
				t.Fatalf("expected one stored observation for the resumed command: %d, %v", count, err)
			}
		case "warm_reuse":
			if row.Detail.ID != activeID || row.Detail.PreviousID != "" {
				t.Fatalf("warm reuse didn't retain the current browser: %+v", row)
			}
		case "unknown":
			if row.Detail.ID != "" || row.Detail.PreviousID != "" {
				t.Fatalf("missing evidence inherited another command's lifecycle: %+v", row)
			}
		}
	}
}

func verifyScheduledOutcome(t *testing.T, ctx context.Context, e *Engine, state *store.Store, session domain.Session) {
	t.Helper()
	ticks, err := state.AutoUpdateSchedulerReceipts(ctx, 2)
	if err != nil || len(ticks) != 1 || ticks[0].Outcome != "started" || ticks[0].SessionID != session.ID {
		t.Fatalf("scheduler receipt does not match the session: %+v, %v", ticks, err)
	}
	waitSession(t, e, session.ID, func(s domain.Session) bool { return s.Status == "completed" })
	runID := session.Runs[0].ID
	prepared, err := state.RunOutcome(ctx, runID)
	if err != nil || prepared.RunID != runID || prepared.StoredObservations != 1 || prepared.AssessedCandidates != 1 ||
		prepared.SelectedCandidates != 1 || prepared.DeliveredItems != 0 || prepared.FurthestObserved != "timeline_stored" {
		t.Fatalf("expected a stored item awaiting reveal: %+v, %v", prepared, err)
	}
	if _, err := e.RevealPreparedBatch(ctx, session.ID, "prepend"); err != nil {
		t.Fatal(err)
	}
	visible, err := state.RunOutcome(ctx, runID)
	if err != nil || visible.RunID != runID || visible.DeliveredItems != 1 || visible.FurthestObserved != "timeline_delivered" ||
		visible.FirstFailure != "not_observed" {
		t.Fatalf("missing same-run Timeline delivery after reveal: %+v, %v", visible, err)
	}
}
