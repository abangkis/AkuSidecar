package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/collection/workerprotocol"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
)

func TestDecisionDiagnosticsAtRuntimeBoundaries(t *testing.T) {
	ctx := context.Background()
	e, state := testEngine(t)
	var logs bytes.Buffer
	logger := log.New(&logs, "", 0)
	e.logger = logger
	state.SetDiagnosticLogger(logger)
	attachTestCapture(t, e)
	defer func() {
		e.Shutdown()
		if !e.WaitForIdle(3 * time.Second) {
			t.Error("engine did not drain")
		}
	}()
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.ActiveSources = []domain.Source{domain.SourceLinkedIn}
	if _, err = e.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	session, err := e.StartVisibleUpdate(ctx, "offline diagnostics test")
	if err != nil {
		t.Fatal(err)
	}
	run := session.Runs[0]
	command, err := e.ClaimCommand(ctx, run.ID, "offline-bridge")
	if err != nil || command == nil {
		t.Fatalf("claim failed: %v", err)
	}
	const private = "private-fixture-canary"
	obs := acquisitionPolicyObservation(run.Source)
	obs.Snapshots[0].Blocks[0].Text = private
	if err = state.SaveObservation(ctx, command.ID, run.ID, obs); err != nil {
		t.Fatal(err)
	}
	if _, err = e.executeAcquisitionPlanning(ctx, run.ID, run, []domain.Observation{obs}, obs, settings, true, nil, nil); err != nil {
		t.Fatal(err)
	}
	failure := e.classifyCaptureFailure(&workerprotocol.CaptureError{Code: private, Message: private}, collection.BackendHeadless, run.Source, run.ID)
	if !strings.Contains(failure.Code, private) {
		t.Fatal("classification unexpectedly changed")
	}
	if _, err = state.UpsertMemoryRecallStub(ctx, domain.MemoryItemInput{Source: run.Source, CanonicalEvidenceKey: private, Title: private}); err != nil {
		t.Fatal(err)
	}
	if _, err = e.adaptiveDecision(ctx, "scheduler", settings, store.AutoUpdateScheduleState{}, nil, state.Now()); err != nil {
		t.Fatal(err)
	}

	recentTick := store.AutoUpdateScheduleState{LastSchedulerTickAt: state.Now().UTC().Format(time.RFC3339Nano)}
	if _, err = e.adaptiveDecision(ctx, "retry", settings, recentTick, nil, state.Now()); err != nil {
		t.Fatal(err)
	}

	if strings.Contains(logs.String(), private) {
		t.Fatal("private test data leaked into diagnostics")
	}
	events := map[string]string{}
	for _, line := range strings.Split(logs.String(), "\n") {
		raw, ok := strings.CutPrefix(line, "sidecar_activity ")
		if !ok {
			continue
		}
		var event struct {
			Operation, Phase, Outcome string
			Detail                    map[string]any
		}
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			t.Fatal(err)
		}
		events[event.Operation+"/"+event.Phase] = event.Outcome
		if event.Operation == "collector_failure" && event.Detail["code"] != "other" {
			t.Fatalf("unexpected diagnostic code: %v", event.Detail["code"])
		}
	}
	for key, want := range map[string]string{
		"collector_routing/select_backend":     "selected",
		"collector_failure/classify":           "classified",
		"memory_normalization/recall_stub":     "normalized",
		"acquisition/first_round":              "finish",
		"content_identity/resolve_observation": "evaluated",
		"adaptive_update/scheduler":            "eligible",
		"adaptive_update/retry":                "cadence_bypassed",
	} {
		if got := events[key]; got != want {
			t.Errorf("%s: got %q, want %q", key, got, want)
		}
	}
}
