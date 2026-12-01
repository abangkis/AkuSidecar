package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"log"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/eventengine"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/reasoning"
	"github.com/abangkis/AkuSidecar/internal/store"
	"github.com/abangkis/ai4u-inference-sdk-go/inference"
)

func testEngine(t *testing.T) (*Engine, *store.Store) {
	t.Helper()
	settings := domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true)
	state, err := store.Open(filepath.Join(t.TempDir(), "sidecar.db"), settings)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := state.CompleteOnboarding(context.Background(), settings.ActiveSources); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { state.Close() })
	cfg := config.Config{Capture: config.CaptureConfig{MaxAcquisitionRounds: 2}}
	runtime := New(state, reasoning.Deterministic{}, cfg, log.New(io.Discard, "", 0))
	runtime.RecordHeartbeat(ExpectedHeartbeat())
	return runtime, state
}

type mutableEngineClock struct {
	now time.Time
}

func (clock *mutableEngineClock) Now() time.Time { return clock.now }

func testEngineWithClock(t *testing.T, clock store.Clock) (*Engine, *store.Store) {
	t.Helper()
	settings := domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true)
	state, err := store.OpenWithClock(filepath.Join(t.TempDir(), "sidecar.db"), settings, clock)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := state.CompleteOnboarding(context.Background(), settings.ActiveSources); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { state.Close() })
	runtime := New(state, reasoning.Deterministic{}, config.Config{}, log.New(io.Discard, "", 0))
	return runtime, state
}

func TestShutdownCancelsButRetainsActiveWorkUntilWorkerExits(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	runtime := &Engine{work: engineWorkState{active: map[string]context.CancelFunc{"work": cancel}}}
	runtime.Shutdown()
	select {
	case <-ctx.Done():
	default:
		t.Fatal("shutdown did not cancel active work")
	}
	if runtime.WaitForIdle(50 * time.Millisecond) {
		t.Fatal("work must remain registered until its worker exits")
	}
	runtime.mu.Lock()
	delete(runtime.work.active, "work")
	runtime.mu.Unlock()
	if !runtime.WaitForIdle(50 * time.Millisecond) {
		t.Fatal("runtime did not become idle after worker exit")
	}
}

func TestRuntimeUpdateReadinessFailsClosedWhileWorkIsActive(t *testing.T) {
	runtime, _ := testEngine(t)
	ready, reason, err := runtime.RuntimeUpdateReadiness(context.Background())
	if err != nil || !ready || reason != "idle" {
		t.Fatalf("idle readiness ready=%v reason=%q err=%v", ready, reason, err)
	}
	_, cancel := context.WithCancel(context.Background())
	runtime.mu.Lock()
	runtime.work.active["candidate_evaluation"] = cancel
	runtime.mu.Unlock()
	ready, reason, err = runtime.RuntimeUpdateReadiness(context.Background())
	if err != nil || ready || reason != "background_work" {
		t.Fatalf("active readiness ready=%v reason=%q err=%v", ready, reason, err)
	}
	cancel()
	runtime.mu.Lock()
	delete(runtime.work.active, "candidate_evaluation")
	runtime.work.processWorkers = 1
	runtime.mu.Unlock()
	ready, reason, err = runtime.RuntimeUpdateReadiness(context.Background())
	if err != nil || ready || reason != "background_work" {
		t.Fatalf("draining worker readiness ready=%v reason=%q err=%v", ready, reason, err)
	}
	runtime.mu.Lock()
	runtime.work.processWorkers = 0
	runtime.mu.Unlock()
	ready, reason, err = runtime.RuntimeUpdateReadiness(context.Background())
	if err != nil || !ready || reason != "idle" {
		t.Fatalf("drained readiness ready=%v reason=%q err=%v", ready, reason, err)
	}
}

func TestRuntimeUpdateReadinessFindsActiveSessionBeyondFirstInboxPage(t *testing.T) {
	ctx := context.Background()
	clock := &mutableEngineClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	runtime, state := testEngineWithClock(t, clock)
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	create := func() domain.Session {
		t.Helper()
		session, err := state.CreateUpdateSession(ctx, "offline readiness fixture", settings, admissionVisiblePolicy())
		if err != nil {
			t.Fatal(err)
		}
		return session
	}
	const pageSize = 25
	for range pageSize {
		if err := state.CancelSession(ctx, create().ID); err != nil {
			t.Fatal(err)
		}
	}
	// Place the only active session behind a full page of terminal sessions.
	clock.now = clock.now.Add(-time.Hour)
	active := create()
	first, total, err := runtime.Inbox(ctx, pageSize, 0)
	if err != nil || total != pageSize+1 || len(first) != pageSize {
		t.Fatalf("first page: len=%d total=%d err=%v", len(first), total, err)
	}
	for _, session := range first {
		if session.ID == active.ID || session.CompletedAt == nil {
			t.Fatalf("expected only terminal sessions on the first page, got %s", session.ID)
		}
	}
	ready, reason, err := runtime.RuntimeUpdateReadiness(ctx)
	if err != nil || ready || reason != "active_session" {
		t.Fatalf("expected hidden session to block stop: ready=%v reason=%q err=%v", ready, reason, err)
	}
}

func TestUpdateStopsBeforeSessionCreationWithoutGrantedActiveSource(t *testing.T) {
	runtime, state := testEngine(t)
	heartbeat := ExpectedHeartbeat()
	heartbeat.SourceAccess = domain.BridgeSourceAccess{GrantedSources: []string{}, Sources: []domain.BridgeSourceReadiness{
		{Source: "x", Reason: "permission_not_granted"},
		{Source: "linkedin", Reason: "permission_not_granted"},
		{Source: "facebook", Reason: "permission_not_granted"},
		{Source: "instagram", Reason: "permission_not_granted"},
	}, ObservedAt: domain.Now()}
	runtime.RecordHeartbeat(heartbeat)

	_, err := runtime.StartVisibleUpdate(context.Background(), "must stop before creating a session")
	if err == nil || !strings.Contains(err.Error(), "No active source is ready") {
		t.Fatalf("start error=%v", err)
	}
	active, activeErr := state.ActiveSession(context.Background())
	if activeErr != nil || active != nil {
		t.Fatalf("active session=%+v err=%v", active, activeErr)
	}
	status, statusErr := runtime.AutoUpdateStatus(context.Background())
	if statusErr != nil || status.State != "paused" || !strings.Contains(status.Reason, "No active source") {
		t.Fatalf("auto update status=%+v err=%v", status, statusErr)
	}
}

func TestUpdateCreatesRunsOnlyForGrantedActiveSources(t *testing.T) {
	runtime, _ := testEngine(t)
	heartbeat := ExpectedHeartbeat()
	heartbeat.SourceAccess = domain.BridgeSourceAccess{GrantedSources: []string{"linkedin"}, Sources: []domain.BridgeSourceReadiness{
		{Source: "x", Reason: "permission_not_granted"},
		{Source: "linkedin", PermissionGranted: true, ScriptRegistered: true, Ready: true, Reason: "ready"},
		{Source: "facebook", Reason: "permission_not_granted"},
		{Source: "instagram", Reason: "permission_not_granted"},
	}, ObservedAt: domain.Now()}
	runtime.RecordHeartbeat(heartbeat)

	session, err := runtime.StartVisibleUpdate(context.Background(), "use only valid sources")
	if err != nil {
		t.Fatal(err)
	}
	if len(session.Runs) != 1 || session.Runs[0].Source != domain.SourceLinkedIn {
		t.Fatalf("runs=%+v", session.Runs)
	}
}

func TestUpdateUsesEffectiveSourceReadinessInsteadOfPermissionAlone(t *testing.T) {
	runtime, _ := testEngine(t)
	heartbeat := ExpectedHeartbeat()
	heartbeat.SourceAccess = domain.BridgeSourceAccess{
		GrantedSources: []string{"x", "linkedin"},
		Sources: []domain.BridgeSourceReadiness{
			{Source: "x", PermissionGranted: true, ScriptRegistered: false, Ready: false, Reason: "content_script_not_registered"},
			{Source: "linkedin", PermissionGranted: true, ScriptRegistered: true, Ready: true, Reason: "ready"},
			{Source: "facebook", PermissionGranted: false, ScriptRegistered: false, Ready: false, Reason: "permission_not_granted"},
			{Source: "instagram", PermissionGranted: false, ScriptRegistered: false, Ready: false, Reason: "permission_not_granted"},
		},
		ObservedAt: domain.Now(),
	}
	runtime.RecordHeartbeat(heartbeat)

	session, err := runtime.StartVisibleUpdate(context.Background(), "skip granted but unready source")
	if err != nil {
		t.Fatal(err)
	}
	if len(session.Runs) != 1 || session.Runs[0].Source != domain.SourceLinkedIn {
		t.Fatalf("runs=%+v", session.Runs)
	}
}

func TestMultipleLiveBridgeOriginsStopDispatch(t *testing.T) {
	runtime, _ := testEngine(t)
	first := ExpectedHeartbeat()
	first.ExtensionOrigin = "chrome-extension://aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	runtime.RecordHeartbeat(first)
	second := ExpectedHeartbeat()
	second.ExtensionOrigin = "chrome-extension://bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	status := runtime.RecordHeartbeat(second)
	if status.Compatible || status.State != "incompatible" || !strings.Contains(strings.Join(status.Reasons, ";"), "multiple AkuBridge") {
		t.Fatalf("status=%+v", status)
	}
}

func TestAcceptedObservationQueuesRelaunchWhilePriorPassIsActive(t *testing.T) {
	_, cancel := context.WithCancel(context.Background())
	runtime := &Engine{work: engineWorkState{active: map[string]context.CancelFunc{"run": cancel},
		pending: map[string]bool{}},
	}
	runtime.launchProcessWithPolicy("run", true, true)
	if allowPlanning, queued := runtime.work.pending["run"]; !queued || !allowPlanning {
		t.Fatalf("pending relaunch=%v allowPlanning=%v", queued, allowPlanning)
	}
	runtime.launchProcessWithPolicy("run", false, false)
	if allowPlanning := runtime.work.pending["run"]; !allowPlanning {
		t.Fatal("a non-observation launch must not erase the accepted-observation relaunch")
	}
	cancel()
}

func TestCancelSessionSuppressesQueuedRelaunchUntilWorkerExits(t *testing.T) {
	ctx := context.Background()
	runtime, _ := testEngine(t)
	session, err := runtime.StartVisibleUpdate(ctx, "cancel queued relaunch")
	if err != nil {
		t.Fatal(err)
	}
	runID := session.Runs[0].ID
	workerContext, cancel := context.WithCancel(context.Background())
	runtime.mu.Lock()
	runtime.work.active[runID] = cancel
	runtime.work.pending[runID] = true
	runtime.mu.Unlock()

	if err := runtime.CancelSession(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	select {
	case <-workerContext.Done():
	default:
		t.Fatal("active worker was not cancelled")
	}
	runtime.mu.RLock()
	_, active := runtime.work.active[runID]
	_, pending := runtime.work.pending[runID]
	cancelled := runtime.work.cancelled[runID]
	runtime.mu.RUnlock()
	if !active {
		t.Fatal("cancel removed active ownership before the worker exited")
	}
	if pending || !cancelled {
		t.Fatalf("cancel state pending=%v cancelled=%v", pending, cancelled)
	}

	runtime.launchProcessWithPolicy(runID, true, true)
	runtime.mu.RLock()
	_, pending = runtime.work.pending[runID]
	runtime.mu.RUnlock()
	if pending {
		t.Fatal("cancelled work accepted another queued relaunch")
	}

	runtime.mu.Lock()
	delete(runtime.work.active, runID)
	runtime.mu.Unlock()
	runtime.launchProcess(runID, true)
	runtime.mu.RLock()
	_, active = runtime.work.active[runID]
	runtime.mu.RUnlock()
	if active {
		t.Fatal("cancelled work relaunched after its worker exited")
	}
}

func TestCancelSessionSuppressesRelaunchAfterActiveOwnershipGap(t *testing.T) {
	ctx := context.Background()
	runtime, _ := testEngine(t)
	session, err := runtime.StartVisibleUpdate(ctx, "cancel relaunch ownership gap")
	if err != nil {
		t.Fatal(err)
	}
	runID := session.Runs[0].ID
	runtime.mu.Lock()
	runtime.work.pending[runID] = true
	runtime.mu.Unlock()

	if err := runtime.CancelSession(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	runtime.launchProcess(runID, true)
	runtime.mu.RLock()
	_, active := runtime.work.active[runID]
	_, pending := runtime.work.pending[runID]
	cancelled := runtime.work.cancelled[runID]
	runtime.mu.RUnlock()
	if active || pending || !cancelled {
		t.Fatalf("cancel gap state active=%v pending=%v cancelled=%v", active, pending, cancelled)
	}
}

type shutdownBlockingProvider struct {
	reasoning.Deterministic
	started chan struct{}
	once    sync.Once
}

func TestProgressiveWaitStartsNextCaptureWhileReasoningContinues(t *testing.T) {
	ctx := context.Background()
	runtime, _ := testEngine(t)
	provider := &shutdownBlockingProvider{started: make(chan struct{})}
	runtime.provider = provider
	session, err := runtime.StartVisibleUpdate(ctx, "progressive sources")
	if err != nil {
		t.Fatal(err)
	}
	first := session.Runs[0]
	command, err := runtime.ClaimCommand(ctx, first.ID, "bridge-test")
	if err != nil || command == nil {
		t.Fatalf("claim=%+v err=%v", command, err)
	}
	observation := domain.Observation{Source: first.Source, CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{EvidenceKey: "x:progressive", Text: "First source"}}}}, Coverage: map[string]any{"status": "complete"}}
	if _, err := runtime.AcceptObservation(ctx, command.ID, first.ID, observation); err != nil {
		t.Fatal(err)
	}
	progressive := waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return value.Runs[0].Status == "reasoning" && value.Runs[1].Status == "waiting_for_bridge"
	})
	if progressive.Coverage["sourceWaitMode"] != "progressive_wait" {
		t.Fatalf("session did not preserve scheduling mode: %+v", progressive.Coverage)
	}
	if _, err := runtime.startNext(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.startNext(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	barrier, err := runtime.Session(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if barrier.Status != "running" || barrier.Coverage["pipelineStage"] != nil {
		t.Fatalf("global pipeline crossed nonterminal source barrier: %+v", barrier)
	}
	runtime.Shutdown()
	if !runtime.WaitForIdle(time.Second) {
		t.Fatal("progressive reasoning did not stop")
	}
}

func TestFullWaitKeepsNextSourceQueuedUntilReasoningCompletes(t *testing.T) {
	ctx := context.Background()
	runtime, state := testEngine(t)
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.SourceWaitMode = "full_wait"
	if err := state.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	provider := &shutdownBlockingProvider{started: make(chan struct{})}
	runtime.provider = provider
	session, err := runtime.StartVisibleUpdate(ctx, "full wait sources")
	if err != nil {
		t.Fatal(err)
	}
	first := session.Runs[0]
	command, err := runtime.ClaimCommand(ctx, first.ID, "bridge-test")
	if err != nil || command == nil {
		t.Fatalf("claim=%+v err=%v", command, err)
	}
	observation := domain.Observation{Source: first.Source, CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{EvidenceKey: "x:full-wait", Text: "First source"}}}}, Coverage: map[string]any{"status": "complete"}}
	if _, err := runtime.AcceptObservation(ctx, command.ID, first.ID, observation); err != nil {
		t.Fatal(err)
	}
	select {
	case <-provider.started:
	case <-time.After(time.Second):
		t.Fatal("reasoning did not start")
	}
	current, err := runtime.Session(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Runs[1].Status != "queued" || current.Coverage["sourceWaitMode"] != "full_wait" {
		t.Fatalf("full wait advanced early: %+v", current)
	}
	runtime.Shutdown()
	if !runtime.WaitForIdle(time.Second) {
		t.Fatal("full-wait reasoning did not stop")
	}
}

func TestExpiredBridgeClaimFailsBlockedSourceAndAdvancesSession(t *testing.T) {
	ctx := context.Background()
	runtime, _ := testEngine(t)
	session, err := runtime.StartVisibleUpdate(ctx, "recover an abandoned capture lease")
	if err != nil {
		t.Fatal(err)
	}
	first := session.Runs[0]
	command, err := runtime.ClaimCommand(ctx, first.ID, "bridge-test")
	if err != nil || command == nil {
		t.Fatalf("claim=%+v err=%v", command, err)
	}
	if err := runtime.recoverExpiredBridgeCommands(ctx, time.Now().Add(4*time.Minute)); err != nil {
		t.Fatal(err)
	}
	recovered, err := runtime.Session(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if recovered.Runs[0].Status != "failed" || recovered.Runs[0].Error == nil ||
		recovered.Runs[0].Error.Code != "capture_lease_expired" {
		t.Fatalf("expired source was not failed explicitly: %+v", recovered.Runs[0])
	}
	if recovered.Runs[1].Status != "waiting_for_bridge" || recovered.ActiveSource == nil ||
		*recovered.ActiveSource != recovered.Runs[1].Source {
		t.Fatalf("next source did not become the visible capture blocker: %+v", recovered)
	}
}

func (provider *shutdownBlockingProvider) Analyze(ctx context.Context, run domain.Run, _ domain.Observation, _ []domain.ReasonedItem) (domain.ReasoningResult, domain.ReasoningTelemetry, error) {
	provider.once.Do(func() { close(provider.started) })
	<-ctx.Done()
	telemetry := domain.ReasoningTelemetry{
		ID: domain.NewID("reasoning"), RunID: run.ID, Phase: "candidate_evaluation",
		Provider: "shutdown-fixture", Model: "fixture", Effort: "none",
		Status: "failed", CreatedAt: domain.Now(),
	}
	return domain.ReasoningResult{}, telemetry, ctx.Err()
}

func TestShutdownPreservesAcceptedCaptureAndRestartResumesReasoning(t *testing.T) {
	ctx := context.Background()
	provider := &shutdownBlockingProvider{started: make(chan struct{})}
	runtime, state := singleSourceEngine(t, provider)
	session, err := runtime.StartVisibleUpdate(ctx, "What changed?")
	if err != nil {
		t.Fatal(err)
	}
	active := waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return value.Runs[0].Status == "waiting_for_bridge"
	})
	run := active.Runs[0]
	command, err := runtime.ClaimCommand(ctx, run.ID, "bridge-test")
	if err != nil || command == nil {
		t.Fatalf("claim command=%+v err=%v", command, err)
	}
	observation := domain.Observation{
		Source: domain.SourceX, CapturedAt: domain.Now(),
		Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{EvidenceKey: "x:durable-restart", Text: "Durable captured evidence"}}}},
		Coverage:  map[string]any{"status": "partial", "observedBlockCount": 1},
	}
	if _, err := runtime.AcceptObservation(ctx, command.ID, run.ID, observation); err != nil {
		t.Fatal(err)
	}
	select {
	case <-provider.started:
	case <-time.After(time.Second):
		t.Fatal("reasoning did not start")
	}
	runtime.Shutdown()
	if !runtime.WaitForIdle(time.Second) {
		t.Fatal("interrupted reasoning did not stop")
	}
	paused, err := state.GetRun(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if paused.Status != "reasoning" || paused.Coverage["acquisitionRounds"] != float64(1) {
		t.Fatalf("paused run lost durable capture: %+v", paused)
	}

	restarted := New(state, reasoning.Deterministic{}, config.Config{Capture: config.CaptureConfig{MaxAcquisitionRounds: 1}}, log.New(io.Discard, "", 0))
	resumed, err := restarted.ResumePendingReasoning(ctx)
	if err != nil || resumed != 1 {
		t.Fatalf("resume count=%d err=%v", resumed, err)
	}
	completed := waitSession(t, restarted, session.ID, func(value domain.Session) bool { return value.Status == "completed" })
	if len(completed.Items) != 1 || completed.Items[0].EvidenceKey != "x:durable-restart" {
		t.Fatalf("resumed items=%+v", completed.Items)
	}
}

type followUpProvider struct{ reasoning.Deterministic }

func (provider followUpProvider) Plan(ctx context.Context, run domain.Run, observation domain.Observation, knowledge []domain.ReasonedItem) (reasoning.AcquisitionPlan, domain.ReasoningTelemetry, error) {
	plan, telemetry, err := provider.Deterministic.Plan(ctx, run, observation, knowledge)
	plan.Decision = "request_follow_up"
	plan.Reason = "test optional frontier"
	return plan, telemetry, err
}

type failOnceAnalysisProvider struct {
	reasoning.Deterministic
	mu     sync.Mutex
	failed bool
}

func (provider *failOnceAnalysisProvider) Analyze(ctx context.Context, run domain.Run, observation domain.Observation, knowledge []domain.ReasonedItem) (domain.ReasoningResult, domain.ReasoningTelemetry, error) {
	provider.mu.Lock()
	if !provider.failed {
		provider.failed = true
		provider.mu.Unlock()
		return domain.ReasoningResult{}, domain.ReasoningTelemetry{ID: domain.NewID("reasoning"), RunID: run.ID, Phase: "candidate_evaluation", Provider: "fail-once", Model: "fixture", Effort: "none", Status: "failed", CreatedAt: domain.Now()}, errors.New("temporary reasoning failure")
	}
	provider.mu.Unlock()
	return provider.Deterministic.Analyze(ctx, run, observation, knowledge)
}

func TestFailedFollowUpFallsBackToAcceptedObservation(t *testing.T) {
	ctx := context.Background()
	settings := domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true)
	settings.CalibrationEnabled = false
	state, err := store.Open(filepath.Join(t.TempDir(), "sidecar.db"), settings)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := state.CompleteOnboarding(ctx, settings.ActiveSources); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { state.Close() })
	runtime := New(state, followUpProvider{}, config.Config{Capture: config.CaptureConfig{MaxAcquisitionRounds: 2}}, log.New(io.Discard, "", 0))
	runtime.RecordHeartbeat(ExpectedHeartbeat())
	session, err := runtime.StartVisibleUpdate(ctx, "What changed?")
	if err != nil {
		t.Fatal(err)
	}
	active := waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Runs[0].Status == "waiting_for_bridge" })
	run := active.Runs[0]
	command, err := runtime.ClaimCommand(ctx, run.ID, "bridge-test")
	if err != nil || command == nil {
		t.Fatalf("initial command=%+v err=%v", command, err)
	}
	evidenceKey := "x:000000000000000000000099"
	observation := domain.Observation{Source: domain.SourceX, CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{EvidenceKey: evidenceKey, Text: "Valid initial evidence"}}}}, Coverage: map[string]any{"performedScrolls": 4}}
	if _, err := runtime.AcceptObservation(ctx, command.ID, run.ID, observation); err != nil {
		t.Fatal(err)
	}
	waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Runs[0].Stage == "follow_up_capture" })
	time.Sleep(20 * time.Millisecond)
	followUp, err := runtime.ClaimCommand(ctx, run.ID, "bridge-test")
	if err != nil || followUp == nil {
		t.Fatalf("follow-up command=%+v err=%v", followUp, err)
	}
	if _, err := runtime.FailCommand(ctx, followUp.ID, run.ID, domain.Failure{Code: "frontier_mismatch", Stage: "capture", Message: "frontier changed"}); err != nil {
		t.Fatal(err)
	}
	completed := waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Runs[0].Status == "completed" })
	if len(completed.Items) != 1 || completed.Items[0].EvidenceKey != evidenceKey {
		t.Fatalf("fallback items=%+v", completed.Items)
	}
	inbox, _, err := runtime.Inbox(ctx, 1, 0)
	if err != nil || len(inbox) != 1 || inbox[0].Runs[0].FollowUpFallback == nil || inbox[0].Runs[0].FollowUpFallback.Code != "frontier_mismatch" {
		t.Fatalf("fallback inbox=%+v err=%v", inbox, err)
	}
}

func TestLinkedInFollowUpCaptureCompletesWithDurablePlanningReceipt(t *testing.T) {
	ctx := context.Background()
	settings := domain.DefaultSettings("expanded", "quiet", "guarded_live", true)
	settings.ActiveSources = []domain.Source{domain.SourceLinkedIn}
	settings.CalibrationEnabled = false
	settings.AIDetectionEnabled = false
	state, err := store.Open(filepath.Join(t.TempDir(), "sidecar.db"), settings)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := state.CompleteOnboarding(ctx, settings.ActiveSources); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { state.Close() })
	runtime := New(
		state,
		followUpProvider{},
		config.Config{Capture: config.CaptureConfig{MaxAcquisitionRounds: 2}},
		log.New(io.Discard, "", 0),
	)
	runtime.RecordHeartbeat(ExpectedHeartbeat())
	captureOwner := attachTestCapture(t, runtime)

	session, err := runtime.StartVisibleUpdate(ctx, "LinkedIn follow-up acceptance")
	if err != nil {
		t.Fatal(err)
	}
	active := waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return value.Runs[0].Status == "waiting_for_bridge"
	})
	run := active.Runs[0]
	command, err := runtime.ClaimCommand(ctx, run.ID, "bridge-test")
	if err != nil || command == nil {
		t.Fatalf("initial command=%+v err=%v", command, err)
	}
	overlapText := strings.Repeat("A durable LinkedIn overlap item anchors the next bounded capture round. ", 2)
	initial := domain.Observation{
		Source:     domain.SourceLinkedIn,
		CapturedAt: domain.Now(),
		Snapshots: []domain.Snapshot{{
			ScrollY: 640,
			Blocks: []domain.Block{{
				EvidenceKey: "linkedin:activity:7411111111111111111",
				PlatformID:  "linkedin:activity:7411111111111111111",
				Permalink:   "https://www.linkedin.com/feed/update/urn:li:activity:7411111111111111111",
				Author:      "LinkedIn Author",
				Text:        overlapText,
				ContentKind: "post",
			}},
		}},
		Coverage: map[string]any{
			"performedScrolls": float64(2),
			"captureQuality":   map[string]any{"verdict": "usable_degraded"},
			"frontier": map[string]any{
				"scrollY":                float64(640),
				"newCandidateCount":      float64(1),
				"hasMoreCandidateSignal": true,
			},
		},
	}
	if _, err := runtime.AcceptObservation(ctx, command.ID, run.ID, initial); err != nil {
		t.Fatal(err)
	}
	waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return value.Runs[0].Stage == "follow_up_capture"
	})
	followUp, err := runtime.ClaimCommand(ctx, run.ID, "bridge-test")
	if err != nil || followUp == nil {
		t.Fatalf("follow-up command=%+v err=%v", followUp, err)
	}
	if round := integerCoverageValue(followUp.Payload["acquisitionRound"]); round != 2 {
		t.Fatalf("follow-up acquisition round=%d payload=%+v", round, followUp.Payload)
	}
	if continuation, ok := followUp.Payload["continuation"].(map[string]any); !ok || len(continuation) == 0 {
		t.Fatalf("follow-up continuation=%+v", followUp.Payload["continuation"])
	}
	assertSameCaptureStamp(t, command.Payload, followUp.Payload)
	waitCaptureLeases(t, captureOwner, 1)

	newText := strings.Repeat("A second distinct LinkedIn item appears beyond the proven overlap frontier. ", 2)
	second := domain.Observation{
		Source:     domain.SourceLinkedIn,
		CapturedAt: domain.Now(),
		Snapshots: []domain.Snapshot{{
			ScrollY: 640,
			Blocks: []domain.Block{{
				EvidenceKey: "linkedin:activity:7411111111111111111",
				PlatformID:  "linkedin:activity:7411111111111111111",
				Permalink:   "https://www.linkedin.com/feed/update/urn:li:activity:7411111111111111111",
				Author:      "LinkedIn Author",
				Text:        overlapText,
				ContentKind: "post",
			}},
		}, {
			ScrollY: 1280,
			Blocks: []domain.Block{{
				EvidenceKey: "linkedin:activity:7422222222222222222",
				PlatformID:  "linkedin:activity:7422222222222222222",
				Permalink:   "https://www.linkedin.com/feed/update/urn:li:activity:7422222222222222222",
				Author:      "Second LinkedIn Author",
				Text:        newText,
				ContentKind: "post",
			}},
		}},
		Coverage: map[string]any{"performedScrolls": float64(2)},
	}
	if _, err := runtime.AcceptObservation(ctx, followUp.ID, run.ID, second); err != nil {
		t.Fatal(err)
	}
	completed := waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return value.Status == "completed"
	})
	if len(completed.Items) != 2 {
		t.Fatalf("completed LinkedIn items=%d session=%+v", len(completed.Items), completed)
	}
	waitCaptureLeases(t, captureOwner, 0)
	inbox, _, err := runtime.Inbox(ctx, 1, 0)
	if err != nil || len(inbox) != 1 || len(inbox[0].Runs) != 1 {
		t.Fatalf("Inbox=%+v err=%v", inbox, err)
	}
	receipt := inbox[0].Runs[0].AcquisitionPlanning
	if receipt == nil || receipt.Mode != "model" || !receipt.FollowUpQueued || receipt.FollowUpNewCandidates != 1 {
		t.Fatalf("acquisition planning receipt=%+v", receipt)
	}
}

func TestUnifiedSessionCompletesAllDefaultSources(t *testing.T) {
	ctx := context.Background()
	runtime, state := testEngine(t)
	session, err := runtime.StartVisibleUpdate(ctx, "What changed?")
	if err != nil {
		t.Fatal(err)
	}
	completeActiveRun(t, runtime, state, session.ID, domain.SourceX, "x:000000000000000000000001")
	waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return len(value.Runs) == 4 && value.Runs[1].Status == "waiting_for_bridge"
	})
	completeActiveRun(t, runtime, state, session.ID, domain.SourceLinkedIn, "linkedin:000000000000000000000002")
	waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return value.Runs[2].Status == "waiting_for_bridge"
	})
	completeActiveRun(t, runtime, state, session.ID, domain.SourceFacebook, "facebook:post:000000000000000000000003")
	waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return value.Runs[3].Status == "waiting_for_bridge"
	})
	completeActiveRun(t, runtime, state, session.ID, domain.SourceInstagram, "instagram:p:000000000000000000000004")
	completed := waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Status == "completed" })
	if len(completed.Items) != 4 {
		t.Fatalf("items=%d session=%+v", len(completed.Items), completed)
	}
	timeline, err := runtime.Timeline(ctx, 10, 0)
	if err != nil || len(timeline) != 4 {
		t.Fatalf("timeline=%d err=%v", len(timeline), err)
	}
}

func TestRepeatedExactEvidenceProducesZeroAdditions(t *testing.T) {
	ctx := context.Background()
	runtime, state := singleSourceEngine(t, reasoning.Deterministic{})
	evidence := "x:000000000000000000000401"

	first, err := runtime.StartVisibleUpdate(ctx, "What changed?")
	if err != nil {
		t.Fatal(err)
	}
	completeActiveRun(t, runtime, state, first.ID, domain.SourceX, evidence)
	first = waitSession(t, runtime, first.ID, func(value domain.Session) bool { return value.Status == "completed" })
	if len(first.Items) != 1 {
		t.Fatalf("first items=%d", len(first.Items))
	}

	second, err := runtime.StartVisibleUpdate(ctx, "What changed now?")
	if err != nil {
		t.Fatal(err)
	}
	completeActiveRun(t, runtime, state, second.ID, domain.SourceX, evidence)
	second = waitSession(t, runtime, second.ID, func(value domain.Session) bool { return value.Status == "completed" })
	if len(second.Items) != 0 {
		t.Fatalf("repeated evidence added again: %+v", second.Items)
	}
}

type continuityProvider struct {
	reasoning.Deterministic
	mu    sync.Mutex
	calls int
}

func TestBindReasoningSourceURLsUsesOnlyCapturedCanonicalEvidence(t *testing.T) {
	observation := domain.Observation{Source: domain.SourceX, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{
		{EvidenceKey: "x:000000000000000000000901", Permalink: "https://x.com/author/status/901"},
		{EvidenceKey: "x:000000000000000000000902", Permalink: "https://attacker.example/redirect"},
	}}}}
	result := domain.ReasoningResult{Items: []domain.ReasonedItem{
		{EvidenceKey: "x:000000000000000000000901", Source: domain.SourceLinkedIn, SourceURL: "https://attacker.example/model-controlled", SourceURLKind: "external_reference"},
		{EvidenceKey: "x:000000000000000000000902", Source: domain.SourceX, SourceURL: "https://attacker.example/model-controlled", SourceURLKind: "native_post"},
	}}

	bindReasoningSourceURLs(observation, &result)
	if result.Items[0].Source != domain.SourceX || result.Items[0].SourceURL != "https://x.com/author/status/901" || result.Items[0].SourceURLKind != "native_post" {
		t.Fatalf("canonical item=%+v", result.Items[0])
	}
	if result.Items[1].Source != domain.SourceX || result.Items[1].SourceURL != "" || result.Items[1].SourceURLKind != "" {
		t.Fatalf("invalid captured URL must not survive: %+v", result.Items[1])
	}
}

func TestValidateObservationRejectsNonCanonicalPermalink(t *testing.T) {
	observation := domain.Observation{
		Source:    domain.SourceX,
		Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{EvidenceKey: "x:000000000000000000000903", Text: "Untrusted permalink fixture", Permalink: "https://attacker.example/post"}}}},
		Coverage:  map[string]any{"browserAdapter": "test"},
	}
	if err := validateObservation(observation); err == nil || !strings.Contains(err.Error(), "permalink") {
		t.Fatalf("validateObservation error=%v", err)
	}
}

func TestValidateObservationAcceptsNativeFacebookWatchVideo(t *testing.T) {
	for _, mode := range []string{"browser", "headless"} {
		observation := domain.Observation{Source: domain.SourceFacebook,
			Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{
				EvidenceKey: "facebook:watch-fixture", PlatformID: "facebook:post:12345",
				Author: "Fixture", Permalink: "https://www.facebook.com/watch/?v=12345",
				Media: []map[string]any{{"kind": "video_poster", "url": "https://fixture.fbcdn.net/poster.jpg"}},
			}}}}, Coverage: map[string]any{"captureMode": mode}}
		if err := validateObservation(observation); err != nil {
			t.Fatalf("%s native video observation rejected: %v", mode, err)
		}
	}
}

func TestValidateObservationAcceptsNativeMediaOnlyEvidence(t *testing.T) {
	observation := domain.Observation{
		Source: domain.SourceFacebook,
		Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{
			EvidenceKey: "facebook:000000000000000000000904",
			PlatformID:  "facebook:post:904",
			Author:      "Example",
			Media:       []map[string]any{{"kind": "image", "url": "https://scontent.example.fbcdn.net/example.jpg"}},
		}}}},
		Coverage: map[string]any{"browserAdapter": "test"},
	}
	if err := validateObservation(observation); err != nil {
		t.Fatalf("validateObservation error=%v", err)
	}
}

func TestInstagramMediaOnlyCandidatesAreHeldOutsideTextReasoningLane(t *testing.T) {
	observation := domain.Observation{Source: domain.SourceInstagram, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{
		{EvidenceKey: "instagram:p:visual", PlatformID: "instagram:p:visual", Text: "", Media: []map[string]any{{"kind": "image", "url": "https://instagram.example.fbcdn.net/visual.jpg"}}},
		{EvidenceKey: "instagram:p:caption", PlatformID: "instagram:p:caption", Text: "A real caption stays in the normal reasoning lane.", Media: []map[string]any{{"kind": "image", "url": "https://instagram.example.fbcdn.net/caption.jpg"}}},
	}}}, Coverage: map[string]any{"captureMethod": "instagram_structured_feed_json"}}
	filtered, held := splitVisionLaneCandidates(observation)
	if len(held) != 1 || held[0].EvidenceKey != "instagram:p:visual" {
		t.Fatalf("held=%+v", held)
	}
	if len(filtered.Snapshots[0].Blocks) != 1 || filtered.Snapshots[0].Blocks[0].EvidenceKey != "instagram:p:caption" {
		t.Fatalf("filtered=%+v", filtered.Snapshots[0].Blocks)
	}

	other := observation
	other.Source = domain.SourceFacebook
	filtered, held = splitVisionLaneCandidates(other)
	if len(held) != 0 || len(filtered.Snapshots[0].Blocks) != 2 {
		t.Fatalf("generic source changed: held=%+v blocks=%+v", held, filtered.Snapshots[0].Blocks)
	}
}

func TestValidateObservationRejectsIdentityOnlyBlock(t *testing.T) {
	observation := domain.Observation{
		Source: domain.SourceFacebook,
		Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{
			EvidenceKey: "facebook:000000000000000000000905",
			PlatformID:  "facebook:post:905",
			Author:      "Example",
		}}}},
		Coverage: map[string]any{"browserAdapter": "test"},
	}
	if err := validateObservation(observation); err == nil || !strings.Contains(err.Error(), "no admissible") {
		t.Fatalf("validateObservation error=%v", err)
	}
}

func (provider *continuityProvider) Analyze(_ context.Context, run domain.Run, observation domain.Observation, _ []domain.ReasonedItem) (domain.ReasoningResult, domain.ReasoningTelemetry, error) {
	provider.mu.Lock()
	provider.calls++
	call := provider.calls
	provider.mu.Unlock()
	block := observation.Snapshots[0].Blocks[0]
	delta := []string{"new_event", "context", "material_update", "new_event"}[call-1]
	claim := []string{
		"Moonshot launched the Kimi K3 open-weight model.",
		"A second reporter confirmed the Moonshot Kimi K3 model launch.",
		"Moonshot expanded the Kimi K3 model launch to additional regions.",
		"Jakarta restored its commuter rail service after flooding.",
	}[call-1]
	materiality := .6
	if delta == "material_update" {
		materiality = .1
	}
	result := domain.ReasoningResult{
		Summary: "continuity fixture",
		Items: []domain.ReasonedItem{{
			ID: domain.NewID("item"), WhatChanged: claim, WhyItMatters: "Fixture",
			Source: run.Source, SourceURL: "https://example.test/post", SourceURLKind: "native_post",
			EvidenceKey: block.EvidenceKey, EventKey: "event_003", KnowledgeDelta: delta,
			Author: "author", Confidence: .9, EvidenceState: "primary",
		}},
		CandidateAssessments: []domain.CandidateAssessment{{
			EvidenceKey: block.EvidenceKey, TopicFacets: []string{"other"}, ContentType: "news",
			Novelty: .5, Urgency: .2, Actionability: .2, Materiality: materiality,
			EvidenceStrength: .8, Rationale: "continuity fixture",
		}},
		Limitations: []string{},
	}
	telemetry := domain.ReasoningTelemetry{ID: domain.NewID("reasoning"), RunID: run.ID, Phase: "candidate_evaluation", Provider: "continuity", Model: "fixture", Effort: "none", Status: "completed", CreatedAt: domain.Now()}
	return result, telemetry, nil
}

func TestHistoricalSemanticEventSeparatesDuplicatesUpdatesAndReusedLabels(t *testing.T) {
	ctx := context.Background()
	provider := &continuityProvider{}
	runtime, state := singleSourceEngine(t, provider)
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.SemanticEventMode, settings.AIDetectionEnabled = "hide", false
	if err := state.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	var launchEventID string
	resolver := &semanticAcceptanceResolver{resolve: func(candidates []domain.SemanticCandidate, events []domain.SemanticEvent) domain.SemanticResolution {
		if len(candidates) != 1 || len(events) != 1 || events[0].ID != launchEventID {
			t.Errorf("expected one candidate and the historical launch, got %d candidates and %d events", len(candidates), len(events))
			return domain.SemanticResolution{}
		}
		relation := "duplicate_report"
		if candidates[0].Item.KnowledgeDelta == "material_update" {
			relation = "material_update"
		}
		target := "event_001" // Resolver alias for the shortlisted historical event.
		return domain.SemanticResolution{Decisions: []domain.SemanticDecision{{
			CandidateAlias: candidates[0].Alias, Relation: relation, TargetAlias: &target, Confidence: .99,
		}}}
	}}
	runtime.events = eventengine.New(state, resolver)
	wantRelations := []string{"new_event", "duplicate_report", "material_update", "new_event"}
	for index, evidence := range []string{
		"x:000000000000000000000411",
		"x:000000000000000000000412",
		"x:000000000000000000000413",
		"x:000000000000000000000414",
	} {
		session, err := runtime.StartVisibleUpdate(ctx, "What changed?")
		if err != nil {
			t.Fatal(err)
		}
		completeActiveRun(t, runtime, state, session.ID, domain.SourceX, evidence)
		session = waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Status == "completed" })
		if len(session.Items) != 1 || session.Items[0].SemanticEvent == nil || session.Items[0].SemanticEvent.Relation != wantRelations[index] {
			t.Fatalf("session %d: expected %s, got %+v", index, wantRelations[index], session.Items)
		}
		id := session.Items[0].SemanticEvent.EventID
		if index == 0 {
			launchEventID = id
		} else if (id == launchEventID) != (index < 3) {
			t.Fatalf("session %d: unexpected semantic event ID %q (launch %q)", index, id, launchEventID)
		}
	}
	if items := acceptanceTimeline(t, runtime); len(items) != 3 || resolver.callCount() != 2 {
		t.Fatalf("visible items=%d, resolver calls=%d; want 3 and 2", len(items), resolver.callCount())
	}
}

func singleSourceEngine(t *testing.T, provider reasoning.Provider) (*Engine, *store.Store) {
	t.Helper()
	settings := domain.DefaultSettings("expanded", "quiet", "guarded_live", true)
	settings.ActiveSources = []domain.Source{domain.SourceX}
	settings.CalibrationEnabled = false
	state, err := store.Open(filepath.Join(t.TempDir(), "sidecar.db"), settings)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := state.CompleteOnboarding(context.Background(), settings.ActiveSources); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { state.Close() })
	runtime := New(state, provider, config.Config{Capture: config.CaptureConfig{MaxAcquisitionRounds: 1}}, log.New(io.Discard, "", 0))
	runtime.RecordHeartbeat(ExpectedHeartbeat())
	return runtime, state
}

func TestAIDetectionSettingDisablesFastAndDeepPaths(t *testing.T) {
	ctx := context.Background()
	runtime, state := singleSourceEngine(t, reasoning.Deterministic{})
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.AIDetectionEnabled = false
	if err := state.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	session, err := runtime.StartVisibleUpdate(ctx, "AI detection disabled")
	if err != nil {
		t.Fatal(err)
	}
	completeActiveRun(t, runtime, state, session.ID, domain.SourceX, "x:ai-disabled")
	completed := waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Status == "completed" })
	if len(completed.Items) != 1 || completed.Items[0].AIDetection != nil {
		t.Fatalf("disabled AI detection still produced an assessment: %+v", completed.Items)
	}
	job, err := state.AIDetectionJob(ctx, session.ID)
	if err != nil || job != nil {
		t.Fatalf("disabled AI detection job=%+v err=%v", job, err)
	}
}

type feedbackDeepResolver struct {
	called chan []domain.TimelineItem
}

func (r *feedbackDeepResolver) Name() string { return "feedback-deep-test" }
func (r *feedbackDeepResolver) Model() config.ModelConfig {
	return config.ModelConfig{Model: "feedback-deep-test", Effort: "high"}
}
func (r *feedbackDeepResolver) Resolve(_ context.Context, items []domain.TimelineItem) (domain.DeepAIResult, domain.ModelUsage, time.Duration, error) {
	r.called <- items
	assessments := make([]domain.DeepAIAssessment, len(items))
	for index := range assessments {
		assessments[index] = domain.DeepAIAssessment{
			Status: "no_signal_detected", ConfidenceBand: "medium",
			EvidenceCodes: []string{}, AssessedObject: "social_post", SignalScope: "social_post",
			Rationale: "The bounded deep review did not find a strong AI-origin signal.",
		}
	}
	return domain.DeepAIResult{Assessments: assessments}, domain.ModelUsage{}, 5 * time.Millisecond, nil
}

func TestUnsureAIFeedbackImmediatelyRunsAndClosesBoundedDeepReview(t *testing.T) {
	ctx := context.Background()
	runtime, state := singleSourceEngine(t, reasoning.Deterministic{})
	session, err := runtime.StartVisibleUpdate(ctx, "Create one retained item")
	if err != nil {
		t.Fatal(err)
	}
	completeActiveRun(t, runtime, state, session.ID, domain.SourceX, "x:ai-feedback-deep-review")
	completed := waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Status == "completed" })
	if len(completed.Items) != 1 {
		t.Fatalf("completed items=%d want=1", len(completed.Items))
	}

	resolver := &feedbackDeepResolver{called: make(chan []domain.TimelineItem, 1)}
	runtime.SetAIDeepResolver(resolver)
	feedback, err := runtime.AddAIFeedback(ctx, completed.Items[0].ID, domain.AIFeedbackInput{
		TargetType: "post", Verdict: "unsure", SignalScope: "social_post",
	})
	if err != nil {
		t.Fatal(err)
	}
	if feedback.Verdict != "unsure" {
		t.Fatalf("feedback=%+v", feedback)
	}

	select {
	case candidates := <-resolver.called:
		if len(candidates) != 1 || candidates[0].ID != completed.Items[0].ID {
			t.Fatalf("deep candidates=%+v", candidates)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("unsure feedback did not invoke Deep Detection")
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		job, jobErr := state.AIDetectionJob(ctx, session.ID)
		if jobErr != nil {
			t.Fatal(jobErr)
		}
		if job != nil && job.Status == "completed" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	item, err := state.TimelineItem(ctx, completed.Items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if item.AIDetection == nil || item.AIDetection.Stage != "deep" {
		t.Fatalf("deep assessment not applied: %+v", item.AIDetection)
	}
	if item.AIDetection.PersonalPolicy == nil || item.AIDetection.PersonalPolicy.ReviewRequested {
		t.Fatalf("completed review must retain feedback history without remaining pending: detection=%+v policy=%+v", item.AIDetection, item.AIDetection.PersonalPolicy)
	}
	history, err := state.AIFeedbackHistory(ctx, item.ID)
	if err != nil || len(history) != 1 || history[0].ID != feedback.ID {
		t.Fatalf("feedback history=%+v err=%v", history, err)
	}
}

func TestUnchangedResurfaceFailsFastBeforeReasoning(t *testing.T) {
	ctx := context.Background()
	runtime, state := singleSourceEngine(t, reasoning.Deterministic{})
	first, err := runtime.StartVisibleUpdate(ctx, "First observation")
	if err != nil {
		t.Fatal(err)
	}
	completeActiveRun(t, runtime, state, first.ID, domain.SourceX, "x:resurface")
	waitSession(t, runtime, first.ID, func(value domain.Session) bool { return value.Status == "completed" })

	second, err := runtime.StartVisibleUpdate(ctx, "Repeated observation")
	if err != nil {
		t.Fatal(err)
	}
	completeActiveRun(t, runtime, state, second.ID, domain.SourceX, "x:resurface")
	completed := waitSession(t, runtime, second.ID, func(value domain.Session) bool { return value.Status == "completed" })
	run := completed.Runs[0]
	trace, err := runtime.InboxRunTrace(ctx, run.ID, "captured", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(trace.Items) != 1 || trace.Items[0].Outcome != "resurfaced_unchanged" || trace.Items[0].Evaluated {
		t.Fatalf("unexpected resurface trace: %+v", trace)
	}
	skippedTrace, err := runtime.InboxRunTrace(ctx, run.ID, "skipped", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if skippedTrace.Counts.Skipped != 1 || skippedTrace.Total != 1 || len(skippedTrace.Items) != 1 || skippedTrace.Items[0].Outcome != "resurfaced_unchanged" {
		t.Fatalf("unexpected skipped trace: %+v", skippedTrace)
	}
	inbox, _, err := state.ListInboxSessions(ctx, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(inbox) != 2 || inbox[0].Runs[0].CapturedCandidates != 1 || inbox[0].Runs[0].EvaluatedCandidates != 0 || inbox[0].Runs[0].SkippedResurfaces != 1 {
		t.Fatalf("unexpected resurface inbox: %+v", inbox)
	}
	planning := inbox[0].Runs[0].AcquisitionPlanning
	if planning == nil || planning.Mode != "continuity_bypass" || planning.Decision != "finish" || planning.FollowUpQueued {
		t.Fatalf("unexpected continuity bypass receipt: %+v", planning)
	}
	for _, stage := range []string{"captured", "evaluated", "selected", "added"} {
		if _, ok := inbox[1].Runs[0].StageDurationsMS[stage]; !ok {
			t.Fatalf("first run missing %s timing: %+v", stage, inbox[1].Runs[0].StageDurationsMS)
		}
	}
}

func TestSelectionCorrectionPromotesAndUndoesAnEvaluatedCandidate(t *testing.T) {
	ctx := context.Background()
	runtime, _ := singleSourceEngine(t, reasoning.Deterministic{})
	session, err := runtime.StartVisibleUpdate(ctx, "Correction integration")
	if err != nil {
		t.Fatal(err)
	}
	active := waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Runs[0].Status == "waiting_for_bridge" })
	run := active.Runs[0]
	command, err := runtime.ClaimCommand(ctx, run.ID, "bridge-test")
	if err != nil || command == nil {
		t.Fatalf("claim=%+v err=%v", command, err)
	}
	blocks := make([]domain.Block, 0, 11)
	for index := 0; index < 11; index++ {
		blocks = append(blocks, domain.Block{
			EvidenceKey: fmt.Sprintf("x:%024d", index+1), Author: fmt.Sprintf("Author %d", index+1),
			Text:      fmt.Sprintf("Material source update number %d with sufficient durable evidence for deterministic correction testing.", index+1),
			Permalink: fmt.Sprintf("https://x.com/example/status/%d", index+1),
		})
	}
	observation := domain.Observation{Source: domain.SourceX, CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{Blocks: blocks}}, Coverage: map[string]any{"quality": "complete"}}
	if _, err := runtime.AcceptObservation(ctx, command.ID, run.ID, observation); err != nil {
		t.Fatal(err)
	}
	completed := waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Status == "completed" })
	if len(completed.Items) != 10 {
		t.Fatalf("initial items=%d", len(completed.Items))
	}
	trace, err := runtime.InboxRunTrace(ctx, run.ID, "evaluated", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	var missed domain.InboxFlowItem
	for _, item := range trace.Items {
		if item.Outcome == "not_selected" {
			missed = item
			break
		}
	}
	if missed.CandidateRef == "" {
		t.Fatalf("missing correction candidate in trace: %+v", trace)
	}
	correction, restored, err := runtime.CorrectSelection(ctx, run.ID, missed.CandidateRef)
	if err != nil {
		t.Fatal(err)
	}
	if correction.TimelineID != restored.ID {
		t.Fatalf("correction=%+v restored=%+v", correction, restored)
	}
	items, err := runtime.Timeline(ctx, 24, 0)
	if err != nil || len(items) != 11 {
		t.Fatalf("restored timeline=%d err=%v", len(items), err)
	}
	if _, err := runtime.UndoSelectionCorrection(ctx, correction.ID); err != nil {
		t.Fatal(err)
	}
	items, err = runtime.Timeline(ctx, 24, 0)
	if err != nil || len(items) != 10 {
		t.Fatalf("timeline after undo=%d err=%v", len(items), err)
	}
}

func TestReevaluateFailedRunReusesDurableCapture(t *testing.T) {
	ctx := context.Background()
	provider := &failOnceAnalysisProvider{}
	runtime, _ := singleSourceEngine(t, provider)
	session, err := runtime.StartVisibleUpdate(ctx, "Retry durable evidence")
	if err != nil {
		t.Fatal(err)
	}
	active := waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return len(value.Runs) == 1 && value.Runs[0].Status == "waiting_for_bridge"
	})
	run := active.Runs[0]
	command, err := runtime.ClaimCommand(ctx, run.ID, "bridge-test")
	if err != nil || command == nil {
		t.Fatalf("claim=%+v err=%v", command, err)
	}
	observation := domain.Observation{
		Source: domain.SourceX, CapturedAt: domain.Now(), Coverage: map[string]any{"quality": "complete"},
		Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{
			EvidenceKey: "x:000000000000000000000701",
			Author:      "Durable Author",
			Text:        "A material source update with enough evidence to evaluate after a temporary reasoning failure.",
			Permalink:   "https://x.com/example/status/701",
		}}}},
	}
	if _, err := runtime.AcceptObservation(ctx, command.ID, run.ID, observation); err != nil {
		t.Fatal(err)
	}
	waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Status == "failed" })
	trace, err := runtime.InboxRunTrace(ctx, run.ID, "all", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if trace.Counts.Captured != 1 || trace.Counts.Evaluated != 0 {
		t.Fatalf("failed trace counts=%+v", trace.Counts)
	}
	if _, err := runtime.ReevaluateFailedRun(ctx, run.ID); err != nil {
		t.Fatal(err)
	}
	waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Status == "completed" })
	inbox, _, err := runtime.Inbox(ctx, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(inbox) != 1 || len(inbox[0].Runs) != 1 || inbox[0].Runs[0].AcquisitionRounds != 1 {
		t.Fatalf("re-evaluated run requested another capture: %+v", inbox)
	}
	trace, err = runtime.InboxRunTrace(ctx, run.ID, "all", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if trace.Counts.Captured != 1 || trace.Counts.Evaluated != 1 {
		t.Fatalf("re-evaluated trace counts=%+v", trace.Counts)
	}
	for _, item := range trace.Items {
		if item.Outcome == "captured_only" {
			t.Fatalf("durable capture remained unevaluated: %+v", item)
		}
	}
}

func TestFirstRunCalibrationFollowsTheInitialUnifiedSession(t *testing.T) {
	ctx := context.Background()
	runtime, state := testEngine(t)
	// The provider always requests another observation when planning runs. The
	// first-run path must bypass that model stage and remain one round/source.
	runtime.provider = followUpProvider{}
	session, err := runtime.StartVisibleUpdate(ctx, "What changed?")
	if err != nil {
		t.Fatal(err)
	}
	completeActiveRun(t, runtime, state, session.ID, domain.SourceX, "x:000000000000000000000011")
	waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return len(value.Runs) == 4 && value.Runs[1].Status == "waiting_for_bridge"
	})
	completeActiveRun(t, runtime, state, session.ID, domain.SourceLinkedIn, "linkedin:000000000000000000000012")
	waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return value.Runs[2].Status == "waiting_for_bridge"
	})
	completeActiveRun(t, runtime, state, session.ID, domain.SourceFacebook, "facebook:post:000000000000000000000013")
	waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return value.Runs[3].Status == "waiting_for_bridge"
	})
	completeActiveRun(t, runtime, state, session.ID, domain.SourceInstagram, "instagram:p:000000000000000000000014")
	completedSession := waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Status == "completed" })
	for _, run := range completedSession.Runs {
		observations, observationErr := state.Observations(ctx, run.ID)
		if observationErr != nil {
			t.Fatal(observationErr)
		}
		if len(observations) != 1 {
			t.Fatalf("onboarding run %s used %d capture rounds; expected one without acquisition planning", run.ID, len(observations))
		}
	}
	onboardingItems, err := state.ListSessionItems(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range onboardingItems {
		if item.AIDetection != nil {
			t.Fatalf("onboarding must not run AI Fast Detection: %+v", item.AIDetection)
		}
	}
	if job, jobErr := state.AIDetectionJob(ctx, session.ID); jobErr != nil || job != nil {
		t.Fatalf("onboarding must not queue AI Deep Detection: job=%+v err=%v", job, jobErr)
	}
	calibration := waitActiveCalibration(t, runtime)
	if calibration.Status != "reviewing" || calibration.SampleCount != 4 || calibration.Samples[0].Source != domain.SourceX || calibration.Samples[1].Source != domain.SourceLinkedIn || calibration.Samples[2].Source != domain.SourceFacebook || calibration.Samples[3].Source != domain.SourceInstagram {
		t.Fatalf("calibration=%+v", calibration)
	}
	if _, err := runtime.StartVisibleUpdate(ctx, "must be blocked"); err == nil {
		t.Fatal("an active forced calibration must block another update")
	}
	more := "more_like_this"
	calibration, err = runtime.DecideCalibration(ctx, calibration.ID, 0, domain.CalibrationDecision{Label: &more})
	if err != nil || calibration.Status != "reviewing" || calibration.ResolvedCount != 1 {
		t.Fatalf("first decision calibration=%+v err=%v", calibration, err)
	}
	neutral := "neutral"
	calibration, err = runtime.DecideCalibration(ctx, calibration.ID, 1, domain.CalibrationDecision{Label: &neutral})
	if err != nil {
		t.Fatal(err)
	}
	less := "less_like_this"
	calibration, err = runtime.DecideCalibration(ctx, calibration.ID, 2, domain.CalibrationDecision{Label: &less})
	if err != nil {
		t.Fatal(err)
	}
	calibration, err = runtime.DecideCalibration(ctx, calibration.ID, 3, domain.CalibrationDecision{Label: &neutral})
	if err != nil {
		t.Fatal(err)
	}
	if calibration.Status != "completed" || calibration.Snapshot == nil || calibration.Snapshot.Labels["moreLikeThis"] != 1 || calibration.Snapshot.Labels["neutral"] != 2 || calibration.Snapshot.Labels["lessLikeThis"] != 1 || calibration.Snapshot.ActivationState != "feeds_local_fit" {
		t.Fatalf("completed calibration=%+v", calibration)
	}
	settingsAfterCalibration, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if settingsAfterCalibration.ShowLearningPanel {
		t.Fatal("first-run calibration completion must turn the learning panel off")
	}
	timeline, err := state.ListTimeline(ctx, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	bySource := map[domain.Source]domain.TimelineItem{}
	for _, item := range timeline {
		bySource[item.Source] = item
	}
	if bySource[domain.SourceX].Feedback == nil || bySource[domain.SourceX].Feedback.Direction != "more" || bySource[domain.SourceX].Feedback.Origin != "calibration" {
		t.Fatalf("X calibration choice was not projected onto Timeline: %+v", bySource[domain.SourceX].Feedback)
	}
	if bySource[domain.SourceLinkedIn].Feedback != nil {
		t.Fatalf("neutral LinkedIn calibration choice must remain visually neutral: %+v", bySource[domain.SourceLinkedIn].Feedback)
	}
	if bySource[domain.SourceFacebook].Feedback == nil || bySource[domain.SourceFacebook].Feedback.Direction != "less" || bySource[domain.SourceFacebook].Feedback.Origin != "calibration" {
		t.Fatalf("Facebook calibration choice was not projected onto Timeline: %+v", bySource[domain.SourceFacebook].Feedback)
	}
	reason := "not_interested"
	if _, err := state.AddFeedback(ctx, bySource[domain.SourceX].ID, domain.Feedback{Direction: "less", Reason: &reason}); err != nil {
		t.Fatal(err)
	}
	timeline, err = state.ListTimeline(ctx, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range timeline {
		if item.Source == domain.SourceX && (item.Feedback == nil || item.Feedback.Direction != "less" || item.Feedback.Origin != "routine") {
			t.Fatalf("later routine feedback did not replace calibration choice: %+v", item.Feedback)
		}
	}
	inbox, _, err := state.ListInboxSessions(ctx, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	var decisions []domain.InboxPreferenceDecision
	for _, entry := range inbox {
		if entry.ID == session.ID {
			decisions = entry.PreferenceDecisions
			break
		}
	}
	byDecisionSource := map[domain.Source]domain.InboxPreferenceDecision{}
	for _, decision := range decisions {
		byDecisionSource[decision.Source] = decision
	}
	if len(decisions) != 2 || byDecisionSource[domain.SourceX].Direction != "less" || byDecisionSource[domain.SourceX].Origin != "routine" {
		t.Fatalf("Inbox did not project the latest X preference decision: %+v", decisions)
	}
	if byDecisionSource[domain.SourceFacebook].Direction != "less" || byDecisionSource[domain.SourceFacebook].Origin != "calibration" {
		t.Fatalf("Inbox did not project the Facebook calibration decision: %+v", decisions)
	}
	if _, exists := byDecisionSource[domain.SourceLinkedIn]; exists {
		t.Fatalf("neutral calibration choice must not appear as an Inbox preference decision: %+v", decisions)
	}
	status, err := state.CalibrationFirstRunStatus(ctx)
	if err != nil || status != "completed" {
		t.Fatalf("first-run status=%q err=%v", status, err)
	}
	if err := runtime.ResetLearning(ctx); err != nil {
		t.Fatal(err)
	}
	status, err = state.CalibrationFirstRunStatus(ctx)
	if err != nil || status != "not_started" {
		t.Fatalf("reset first-run status=%q err=%v", status, err)
	}
	if active, err := state.ActiveCalibration(ctx); err != nil || active != nil {
		t.Fatalf("active calibration after reset=%+v err=%v", active, err)
	}
	if onboarding, err := state.Onboarding(ctx); err != nil || onboarding.Status != "completed" {
		t.Fatalf("onboarding after learning reset=%+v err=%v", onboarding, err)
	}
}

func TestCalibrationSnapshotReflectsAnyReadyPreferenceAuthority(t *testing.T) {
	session := domain.CalibrationSession{ID: "calibration-authority"}
	profile := preference.Profile{AuthorityReady: true, SuppressionReady: true}

	snapshot := buildCalibrationSnapshot(session, profile)
	if !snapshot.LiveInfluence {
		t.Fatal("suppression-only authority must be reported as live influence")
	}
}

func TestPreferenceProjectionRejectsStaleMetadataAndPersistsValidatedEnvelope(t *testing.T) {
	ctx := context.Background()
	runtime, state := testEngine(t)
	forged := preferenceProjection{
		AlgorithmVersion: preferenceAlgorithmVersion,
		SourceWatermark:  "stale",
		SourceDigest:     "stale",
		FittedAt:         domain.Now(),
		Profile:          preference.Profile{AuthorityReady: true},
	}
	if err := state.SavePreferenceModel(ctx, forged, 0); err != nil {
		t.Fatal(err)
	}
	profile, err := runtime.preferenceProfile(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if profile.AuthorityReady {
		t.Fatal("stale projection metadata was treated as authoritative")
	}
	if _, err := runtime.preferenceProfile(ctx, true); err != nil {
		t.Fatal(err)
	}
	var stored preferenceProjection
	found, err := state.LoadPreferenceModel(ctx, &stored)
	if err != nil || !found {
		t.Fatalf("stored projection found=%v err=%v", found, err)
	}
	_, digest, err := preferenceSignalSignature(nil)
	if err != nil {
		t.Fatal(err)
	}
	if stored.AlgorithmVersion != preferenceAlgorithmVersion ||
		stored.SourceWatermark != "" ||
		stored.SourceDigest != digest ||
		stored.EffectiveSignalCount != 0 ||
		stored.FittedAt == "" {
		t.Fatalf("stored projection metadata=%+v", stored)
	}
	stored.Profile.AuthorityReady = true
	if err := state.SavePreferenceModel(ctx, stored, 0); err != nil {
		t.Fatal(err)
	}
	profile, err = runtime.preferenceProfile(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if !profile.AuthorityReady {
		t.Fatal("projection with matching validation metadata was not reused")
	}
}

func TestPartialFirstUpdateStillSuppliesCalibration(t *testing.T) {
	ctx := context.Background()
	runtime, state := testEngine(t)
	session, err := runtime.StartVisibleUpdate(ctx, "What changed?")
	if err != nil {
		t.Fatal(err)
	}
	completeActiveRun(t, runtime, state, session.ID, domain.SourceX, "x:000000000000000000000021")
	current := waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return len(value.Runs) == 4 && value.Runs[1].Status == "waiting_for_bridge"
	})
	linkedin := current.Runs[1]
	command, err := runtime.ClaimCommand(ctx, linkedin.ID, "bridge-test")
	if err != nil || command == nil {
		t.Fatalf("claim=%+v err=%v", command, err)
	}
	if _, err := runtime.FailCommand(ctx, command.ID, linkedin.ID, domain.Failure{Code: "capture_failed", Stage: "capture", Message: "test failure"}); err != nil {
		t.Fatal(err)
	}
	waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return value.Runs[2].Status == "waiting_for_bridge"
	})
	completeActiveRun(t, runtime, state, session.ID, domain.SourceFacebook, "facebook:post:000000000000000000000022")
	waitSession(t, runtime, session.ID, func(value domain.Session) bool {
		return value.Runs[3].Status == "waiting_for_bridge"
	})
	completeActiveRun(t, runtime, state, session.ID, domain.SourceInstagram, "instagram:p:000000000000000000000023")
	waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Status == "partial" })
	calibration := waitActiveCalibration(t, runtime)
	if calibration.SampleCount != 3 || calibration.Samples[0].Source != domain.SourceX || calibration.Samples[1].Source != domain.SourceFacebook || calibration.Samples[2].Source != domain.SourceInstagram {
		t.Fatalf("partial calibration=%+v", calibration)
	}
}

func TestCalibrationSamplerPreservesSourceOrderAndCapsEachSource(t *testing.T) {
	var candidates []domain.CalibrationCandidate
	for index := 0; index < 6; index++ {
		candidates = append(candidates,
			domain.CalibrationCandidate{RunID: "run-x", EvidenceKey: fmt.Sprintf("x:%d", index), Source: domain.SourceX, FeedPosition: index},
			domain.CalibrationCandidate{RunID: "run-li", EvidenceKey: fmt.Sprintf("linkedin:%d", index), Source: domain.SourceLinkedIn, FeedPosition: index},
		)
	}
	runs := []domain.Run{{Source: domain.SourceX, Ordinal: 0}, {Source: domain.SourceLinkedIn, Ordinal: 1}}
	samples := sampleCalibrationCandidates(candidates, runs, 10)
	if len(samples) != 10 {
		t.Fatalf("samples=%d", len(samples))
	}
	for index, sample := range samples {
		expected := domain.SourceX
		if index%2 == 1 {
			expected = domain.SourceLinkedIn
		}
		if sample.Source != expected || sample.Candidate.FeedPosition != index/2 {
			t.Fatalf("sample[%d]=%+v", index, sample)
		}
	}
}

func TestBridgeCompatibilityUsesProtocolAndRequiredCapabilitySubsets(t *testing.T) {
	runtime, _ := testEngine(t)
	exactStatus := runtime.BridgeStatus()
	if !exactStatus.Compatible || exactStatus.State != "healthy" {
		t.Fatalf("expected exact heartbeat to pass: %+v", exactStatus)
	}
	requiredCapabilities := exactStatus.Expected["requiredCapabilities"].([]string)
	if len(requiredCapabilities) != len(expectedBridgeActions)+2 || requiredCapabilities[len(requiredCapabilities)-2] != "authority.read_only_bounded" || requiredCapabilities[len(requiredCapabilities)-1] != "capture.bounded" {
		t.Fatalf("required Bridge capabilities=%+v", requiredCapabilities)
	}
	value := ExpectedHeartbeat()
	value.ExtensionVersion = "0.8.1"
	value.RuntimeRevision = "source-adapters-v106"
	value.BuildID = "aku-bridge-0.8.1-source-adapters-v108"
	value.AdapterVersions["x"] = domain.ExpectedAdapterVersions()["x"] + "-future"
	value.MediaEvidenceAdapterVersions["x"] = "x-response-evidence-v3"
	value.Actions = append(value.Actions, "future_optional_action")
	value.UpdateCapabilities = append(value.UpdateCapabilities, "future_update_capability")
	status := runtime.RecordHeartbeat(value)
	if !status.Compatible || status.State != "degraded" || len(status.Reasons) != 0 {
		t.Fatalf("independent compatible Bridge release was rejected: %+v", status)
	}
	if status.NegotiatedProtocol == nil || status.NegotiatedProtocol.Major != BridgeProtocolMajor || status.NegotiatedProtocol.Minor != BridgeProtocolMinor || status.NegotiatedProtocol.LegacyHeartbeat {
		t.Fatalf("protocol negotiation=%+v", status.NegotiatedProtocol)
	}
	warnings := strings.Join(status.Warnings, " | ")
	for _, expected := range []string{"extension version", "runtime revision", "bridge build", "source adapter versions", "media evidence adapter versions"} {
		if !strings.Contains(warnings, expected) {
			t.Fatalf("missing %q advisory: %+v", expected, status)
		}
	}

	value = ExpectedHeartbeat()
	value.FocusPolicyRevision = ""
	status = runtime.RecordHeartbeat(value)
	if status.Compatible || status.State != "incompatible" || !strings.Contains(strings.Join(status.Reasons, " | "), "focus policy revision") {
		t.Fatalf("missing focus policy revision must fail closed: %+v", status)
	}
	value = ExpectedHeartbeat()
	value.Actions = value.Actions[:len(value.Actions)-1]
	status = runtime.RecordHeartbeat(value)
	if status.Compatible || status.State != "incompatible" {
		t.Fatalf("missing reload_self action must fail closed: %+v", status)
	}
	value = ExpectedHeartbeat()
	delete(value.MediaEvidenceAdapterVersions, "x")
	status = runtime.RecordHeartbeat(value)
	if status.Compatible || status.State != "incompatible" {
		t.Fatalf("missing X media evidence adapter version must fail closed: %+v", status)
	}
	value = ExpectedHeartbeat()
	value.MediaEvidenceAdapterVersions["x"] = "x-response-evidence-v0"
	status = runtime.RecordHeartbeat(value)
	if !status.Compatible || status.State != "degraded" {
		t.Fatalf("different but present X media evidence capability should be advisory: %+v", status)
	}
}

func TestBridgeProtocolNegotiationPreservesLegacyV2Heartbeat(t *testing.T) {
	runtime, _ := testEngine(t)
	legacy := ExpectedHeartbeat()
	legacy.ProtocolMajor = 0
	legacy.ProtocolMinor = 0
	legacy.UpdateCapabilities = nil
	status := runtime.RecordHeartbeat(legacy)
	if !status.Compatible || status.State != "degraded" || status.NegotiatedProtocol == nil || !status.NegotiatedProtocol.LegacyHeartbeat || status.NegotiatedProtocol.Major != 2 || status.NegotiatedProtocol.Minor != 0 {
		t.Fatalf("legacy v2 heartbeat was not negotiated as protocol 2.0: %+v", status)
	}

	newerMinor := ExpectedHeartbeat()
	newerMinor.ProtocolMinor = BridgeProtocolMinor + 1
	status = runtime.RecordHeartbeat(newerMinor)
	if !status.Compatible || status.NegotiatedProtocol == nil || status.NegotiatedProtocol.Minor != BridgeProtocolMinor {
		t.Fatalf("newer compatible protocol minor was rejected: %+v", status)
	}

	outOfBoundsMinor := ExpectedHeartbeat()
	outOfBoundsMinor.ProtocolMinor = MaximumBridgeProtocolMinor + 1
	status = runtime.RecordHeartbeat(outOfBoundsMinor)
	if status.Compatible || !strings.Contains(strings.Join(status.Reasons, " | "), "out of bounds") {
		t.Fatalf("out-of-bounds protocol minor was accepted: %+v", status)
	}

	wrongMajor := ExpectedHeartbeat()
	wrongMajor.ProtocolMajor = BridgeProtocolMajor + 1
	status = runtime.RecordHeartbeat(wrongMajor)
	if status.Compatible || !strings.Contains(strings.Join(status.Reasons, " | "), "protocol major") {
		t.Fatalf("incompatible protocol major was accepted: %+v", status)
	}
}

func TestBridgeUpdateCapabilityAdvertisementIsBoundedAndForwardCompatible(t *testing.T) {
	runtime, _ := testEngine(t)
	forwardCompatible := ExpectedHeartbeat()
	forwardCompatible.UpdateCapabilities = append(forwardCompatible.UpdateCapabilities, "future_capability_v2")
	if status := runtime.RecordHeartbeat(forwardCompatible); !status.Compatible {
		t.Fatalf("well-formed future update capability was rejected: %+v", status)
	}

	invalid := map[string][]string{
		"duplicate":  {"background_check", "background_check"},
		"bad format": {"Background-Check"},
		"too many":   make([]string, MaxBridgeUpdateCapabilities+1),
	}
	for name, capabilities := range invalid {
		t.Run(name, func(t *testing.T) {
			value := ExpectedHeartbeat()
			value.UpdateCapabilities = capabilities
			status := runtime.RecordHeartbeat(value)
			if status.Compatible || !strings.Contains(strings.Join(status.Reasons, " | "), "update capabilities") {
				t.Fatalf("invalid update capabilities were accepted: %+v", status)
			}
		})
	}
}

func TestBridgeCompatibilityKeepsSecurityBoundaryStrict(t *testing.T) {
	runtime, _ := testEngine(t)
	value := ExpectedHeartbeat()
	value.Authority = "write_anywhere"
	status := runtime.RecordHeartbeat(value)
	if status.Compatible || !strings.Contains(strings.Join(status.Reasons, " | "), "authority") {
		t.Fatalf("unsafe authority was accepted: %+v", status)
	}

	value = ExpectedHeartbeat()
	value.CaptureLimits.MaxSnapshots++
	status = runtime.RecordHeartbeat(value)
	if status.Compatible || !strings.Contains(strings.Join(status.Reasons, " | "), "capture limits") {
		t.Fatalf("expanded capture limit was accepted: %+v", status)
	}
}

func TestObservationGetsStableGoEvidenceIdentity(t *testing.T) {
	value := domain.Observation{Source: domain.SourceX, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{PlatformID: "1890000000000000000", Text: "Material source update"}}}}}
	normalizeObservation(&value)
	first := value.Snapshots[0].Blocks[0].EvidenceKey
	if !regexp.MustCompile(`^x:[a-f0-9]{24}$`).MatchString(first) {
		t.Fatalf("evidenceKey=%q", first)
	}
	normalizeObservation(&value)
	if value.Snapshots[0].Blocks[0].EvidenceKey != first {
		t.Fatal("normalization must be idempotent")
	}
}

func TestLinkedInPermalinkRecoveryReconcilesDuplicateCaptureBeforeReasoning(t *testing.T) {
	text := "A sufficiently long LinkedIn post body is repeated across bounded snapshots and later exposes an exact native post permalink for the same author and content."
	fallback := domain.Observation{
		Source: domain.SourceLinkedIn,
		Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{
			EvidenceKey: "linkedin:fallback", Author: "Example Company", Text: text,
			Attachments:  []domain.Attachment{{Kind: "link_preview", URL: "https://example.com/job", Title: "Head of IT"}},
			Presentation: map[string]any{"permalinkSource": "unavailable"}, FeedPosition: 3,
		}}}},
		Coverage: map[string]any{"round": 1},
	}
	native := domain.Observation{
		Source: domain.SourceLinkedIn,
		Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{
			EvidenceKey: "linkedin:native", Author: "Example Company", Text: text,
			Permalink:    "https://www.linkedin.com/feed/update/urn:li:share:7412345678901234567/",
			PlatformID:   "linkedin:share:7412345678901234567",
			Presentation: map[string]any{"permalinkSource": "embed_urn"}, FeedPosition: 5,
		}}}},
		Coverage: map[string]any{"round": 2},
	}

	for _, observations := range [][]domain.Observation{{fallback, native}, {native, fallback}} {
		merged := mergeObservations(observations)
		blocks := []domain.Block{merged.Snapshots[0].Blocks[0], merged.Snapshots[1].Blocks[0]}
		for index, block := range blocks {
			if block.EvidenceKey != "linkedin:native" || block.PlatformID != "linkedin:share:7412345678901234567" {
				t.Fatalf("block[%d] identity=%+v", index, block)
			}
			if block.Permalink != native.Snapshots[0].Blocks[0].Permalink || block.Presentation["permalinkSource"] != "embed_urn" {
				t.Fatalf("block[%d] permalink recovery=%+v", index, block)
			}
			if len(block.Attachments) != 1 || block.Attachments[0].URL != "https://example.com/job" {
				t.Fatalf("block[%d] attachments=%+v", index, block.Attachments)
			}
		}
		if blocks[0].FeedPosition != observations[0].Snapshots[0].Blocks[0].FeedPosition || blocks[1].FeedPosition != observations[1].Snapshots[0].Blocks[0].FeedPosition {
			t.Fatalf("feed positions changed: %+v", blocks)
		}
	}
}

func TestCapturedContentSignatureDoesNotCollapseShortGenericEntries(t *testing.T) {
	first := domain.Block{Author: "Example", Text: "Short repeated status", EvidenceKey: "linkedin:first"}
	second := domain.Block{Author: "Example", Text: "Short repeated status", EvidenceKey: "linkedin:second", PlatformID: "linkedin:share:2"}
	merged := reconcileCapturedSnapshots(domain.SourceLinkedIn, []domain.Snapshot{{Blocks: []domain.Block{first, second}}})
	if merged[0].Blocks[0].EvidenceKey == merged[0].Blocks[1].EvidenceKey {
		t.Fatal("short generic entries must retain distinct identities")
	}
}

func TestContinuationPreservesBridgeFrontierIdentity(t *testing.T) {
	value := domain.Observation{
		Source: domain.SourceLinkedIn,
		Snapshots: []domain.Snapshot{{
			ScrollY: 1600,
			Blocks: []domain.Block{{
				EvidenceKey: "linkedin:0123456789abcdef01234567",
				PlatformID:  "linkedin:activity:7420000000000000000",
			}},
		}},
		Coverage: map[string]any{
			"frontier": map[string]any{
				"scrollY":    float64(1600),
				"anchorKeys": []any{"linkedin:activity:7420000000000000000"},
			},
		},
	}

	continuation := continuationFrom(value)
	anchors, ok := continuation["anchorKeys"].([]string)
	if !ok || len(anchors) != 1 || anchors[0] != "linkedin:activity:7420000000000000000" {
		t.Fatalf("continuation anchors=%#v", continuation["anchorKeys"])
	}
	if anchors[0] == value.Snapshots[0].Blocks[0].EvidenceKey {
		t.Fatal("Bridge continuation must not use the Go-derived evidence key")
	}
	if continuation["startScrollY"] != 1600 {
		t.Fatalf("startScrollY=%#v", continuation["startScrollY"])
	}
}

func TestLinkedInContinuationUsesPriorObservedOverlapCheckpoint(t *testing.T) {
	value := domain.Observation{
		Source: domain.SourceLinkedIn,
		Snapshots: []domain.Snapshot{
			{ScrollY: 0, Blocks: []domain.Block{{Text: "First LinkedIn post with enough stable content to identify the captured block."}}},
			{ScrollY: 560, Blocks: []domain.Block{{PlatformID: "linkedin:activity:7411111111111111111"}}},
			{ScrollY: 1120, Blocks: []domain.Block{{Text: "Final text-only frontier that can move after LinkedIn remeasures its virtualized feed."}}},
		},
		Coverage: map[string]any{
			"frontier": map[string]any{
				"scrollY":    float64(1120),
				"anchorKeys": []any{"final text-only frontier that can move"},
			},
		},
	}

	continuation := continuationFrom(value)
	anchors, ok := continuation["anchorKeys"].([]string)
	if !ok || len(anchors) != 1 || anchors[0] != "linkedin:activity:7411111111111111111" {
		t.Fatalf("continuation anchors=%#v", continuation["anchorKeys"])
	}
	if continuation["startScrollY"] != 560 {
		t.Fatalf("startScrollY=%#v", continuation["startScrollY"])
	}
}

func TestGuardedLocalFrontierCanFinishWithoutModelPlanning(t *testing.T) {
	base := domain.Observation{
		Source: domain.SourceFacebook,
		Coverage: map[string]any{
			"performedScrolls": float64(1),
			"captureQuality":   map[string]any{"verdict": "complete"},
			"scrollStopReason": "no_movement",
			"frontier": map[string]any{
				"newCandidateCount":      float64(0),
				"hasMoreCandidateSignal": false,
			},
		},
	}
	if !localFrontierFinishesAcquisition(domain.SourceFacebook, base) {
		t.Fatal("Facebook exhausted local frontier should finish without model planning")
	}
	if !localFrontierFinishesAcquisition(domain.SourceLinkedIn, base) {
		t.Fatal("LinkedIn complete exhausted frontier should finish without model planning")
	}
	if localFrontierFinishesAcquisition(domain.SourceX, base) {
		t.Fatal("X must not use the local finish-frontier policy")
	}
	base.Coverage["frontier"].(map[string]any)["newCandidateCount"] = float64(1)
	base.Coverage["frontier"].(map[string]any)["hasMoreCandidateSignal"] = true
	if _, finished := localAcquisitionCompletionReason(domain.SourceLinkedIn, base, 1); !finished {
		t.Fatal("a complete LinkedIn round that reaches its candidate target should defer older-feed coverage")
	}
	if localFrontierFinishesAcquisition(domain.SourceFacebook, base) {
		t.Fatal("a new Facebook frontier candidate must retain planning")
	}
	base.Coverage["frontier"].(map[string]any)["newCandidateCount"] = float64(0)
	base.Coverage["frontier"].(map[string]any)["hasMoreCandidateSignal"] = false
	base.Coverage["performedScrolls"] = float64(0)
	if localFrontierFinishesAcquisition(domain.SourceFacebook, base) {
		t.Fatal("Facebook must perform a bounded scroll before the local fast path")
	}
	base.Coverage["performedScrolls"] = float64(1)
	base.Coverage["captureQuality"] = map[string]any{"verdict": "usable_degraded"}
	if !localFrontierFinishesAcquisition(domain.SourceFacebook, base) {
		t.Fatal("Facebook must retain its established frontier behavior")
	}
	if localFrontierFinishesAcquisition(domain.SourceLinkedIn, base) {
		t.Fatal("degraded LinkedIn capture must retain model planning")
	}
	base.Coverage["captureQuality"] = map[string]any{"verdict": "complete"}
	base.Coverage["scrollStopReason"] = "deadline"
	if localFrontierFinishesAcquisition(domain.SourceLinkedIn, base) {
		t.Fatal("deadline-exhausted LinkedIn capture must retain model planning")
	}
}

func TestGuardedXFrontierQueuesExactlyOneLocalFollowUpAndPreservesYield(t *testing.T) {
	ctx := context.Background()
	settings := domain.DefaultSettings("expanded", "quiet", "guarded_live", true)
	settings.ActiveSources = []domain.Source{domain.SourceX}
	settings.CalibrationEnabled = false
	settings.AIDetectionEnabled = false
	state, err := store.Open(filepath.Join(t.TempDir(), "sidecar.db"), settings)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := state.CompleteOnboarding(ctx, settings.ActiveSources); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { state.Close() })
	runtime := New(state, reasoning.Deterministic{}, config.Config{Capture: config.CaptureConfig{MaxAcquisitionRounds: 2}}, log.New(io.Discard, "", 0))
	runtime.RecordHeartbeat(ExpectedHeartbeat())

	session, err := runtime.StartVisibleUpdate(ctx, "X local frontier gate")
	if err != nil {
		t.Fatal(err)
	}
	active := waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Runs[0].Status == "waiting_for_bridge" })
	run := active.Runs[0]
	command, err := runtime.ClaimCommand(ctx, run.ID, "bridge-test")
	if err != nil || command == nil {
		t.Fatalf("initial command=%+v err=%v", command, err)
	}
	firstBlock := domain.Block{EvidenceKey: "x:status:initial", PlatformID: "x:status:initial", Author: "Initial X author", Text: "Initial bounded X evidence"}
	initial := domain.Observation{
		Source: domain.SourceX, CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{ScrollY: 1208, Blocks: []domain.Block{firstBlock}}},
		Coverage: map[string]any{
			"performedScrolls": float64(2), "scrollStopReason": "budget_exhausted",
			"captureQuality": map[string]any{"verdict": "complete", "candidateReportCount": float64(5)},
			"frontier":       map[string]any{"scrollY": float64(1208), "newCandidateCount": float64(1), "hasMoreCandidateSignal": true, "anchorKeys": []any{"x:status:initial"}},
		},
	}
	if reason, ok := localXFollowUpReason(domain.SourceX, initial); !ok || !strings.Contains(reason, "queue one adjacent follow-up") {
		t.Fatalf("local X decision reason=%q ok=%t", reason, ok)
	}
	if _, err := runtime.AcceptObservation(ctx, command.ID, run.ID, initial); err != nil {
		t.Fatal(err)
	}
	waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Runs[0].Stage == "follow_up_capture" })
	followUp, err := runtime.ClaimCommand(ctx, run.ID, "bridge-test")
	if err != nil || followUp == nil {
		t.Fatalf("follow-up command=%+v err=%v", followUp, err)
	}
	if round := integerCoverageValue(followUp.Payload["acquisitionRound"]); round != 2 {
		t.Fatalf("follow-up acquisition round=%d", round)
	}
	second := domain.Observation{
		Source: domain.SourceX, CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{ScrollY: 2416, Blocks: []domain.Block{
			firstBlock,
			{EvidenceKey: "x:status:new-1", PlatformID: "x:status:new-1", Author: "Second X author", Text: "First new bounded follow-up candidate"},
			{EvidenceKey: "x:status:new-2", PlatformID: "x:status:new-2", Author: "Third X author", Text: "Second new bounded follow-up candidate"},
			{EvidenceKey: "x:status:new-3", PlatformID: "x:status:new-3", Author: "Fourth X author", Text: "Third new bounded follow-up candidate"},
		}}}, Coverage: map[string]any{"performedScrolls": float64(2)},
	}
	if _, err := runtime.AcceptObservation(ctx, followUp.ID, run.ID, second); err != nil {
		t.Fatal(err)
	}
	waitSession(t, runtime, session.ID, func(value domain.Session) bool { return value.Status == "completed" })
	inbox, _, err := runtime.Inbox(ctx, 1, 0)
	if err != nil || len(inbox) != 1 || len(inbox[0].Runs) != 1 {
		t.Fatalf("inbox=%+v err=%v", inbox, err)
	}
	receipt := inbox[0].Runs[0].AcquisitionPlanning
	if receipt == nil || receipt.Mode != "local_frontier" || receipt.Decision != "request_follow_up" || !receipt.FollowUpQueued || receipt.FollowUpNewCandidates != 3 {
		t.Fatalf("local X planning receipt=%+v", receipt)
	}
}

func TestGuardedXFrontierFallsBackToModelWhenAmbiguous(t *testing.T) {
	base := domain.Observation{Source: domain.SourceX, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{EvidenceKey: "x:one", PlatformID: "x:one", Text: "bounded"}}}}, Coverage: map[string]any{
		"performedScrolls": float64(2), "scrollStopReason": "budget_exhausted", "captureQuality": map[string]any{"verdict": "complete"},
		"frontier": map[string]any{"newCandidateCount": float64(1), "hasMoreCandidateSignal": true, "anchorKeys": []any{"x:one"}},
	}}
	mutations := []func(domain.Observation){
		func(value domain.Observation) { value.Coverage["scrollStopReason"] = "deadline" },
		func(value domain.Observation) {
			value.Coverage["captureQuality"] = map[string]any{"verdict": "usable_degraded"}
		},
		func(value domain.Observation) {
			value.Coverage["frontier"].(map[string]any)["hasMoreCandidateSignal"] = false
		},
		func(value domain.Observation) { value.Coverage["frontier"].(map[string]any)["anchorKeys"] = []any{} },
	}
	for index, mutate := range mutations {
		candidate := base
		candidate.Coverage = cloneCoverageMap(base.Coverage)
		candidate.Coverage["frontier"] = cloneCoverageMap(base.Coverage["frontier"].(map[string]any))
		mutate(candidate)
		if reason, ok := localXFollowUpReason(domain.SourceX, candidate); ok {
			t.Fatalf("ambiguous case %d unexpectedly used local gate: %q", index, reason)
		}
	}
}

func TestInstagramStructuredFallbackFinishesWithoutRepeatingIdenticalEvidence(t *testing.T) {
	observation := domain.Observation{
		Source: domain.SourceInstagram,
		Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{
			EvidenceKey: "instagram:bounded123",
			PlatformID:  "instagram:shortcode:bounded123",
			Permalink:   "https://www.instagram.com/p/bounded123/",
			Text:        "A bounded structured Instagram candidate.",
		}}}},
		Coverage: map[string]any{
			"captureMethod":    "instagram_structured_feed_json",
			"scrollStopReason": "structured_fallback",
			"performedScrolls": float64(0),
			"frontier": map[string]any{
				"anchorKeys":             []any{},
				"newCandidateCount":      float64(1),
				"hasMoreCandidateSignal": false,
			},
		},
	}

	reason, finished := localStructuredFallbackCompletionReason(domain.SourceInstagram, observation)
	if !finished || !strings.Contains(reason, "no navigable continuation frontier") {
		t.Fatalf("structured fallback completion reason=%q finished=%t", reason, finished)
	}
	observation.Coverage["frontier"].(map[string]any)["anchorKeys"] = []any{"instagram:shortcode:bounded123"}
	if _, finished := localStructuredFallbackCompletionReason(domain.SourceInstagram, observation); finished {
		t.Fatal("a structured fallback with a navigable frontier must retain continuation planning")
	}
}

func TestFollowUpNewCandidateCountExcludesOverlap(t *testing.T) {
	first := domain.Observation{
		Source: domain.SourceLinkedIn,
		Snapshots: []domain.Snapshot{{Blocks: []domain.Block{
			{EvidenceKey: "linkedin:overlap", Author: "Author", Text: strings.Repeat("First exact LinkedIn overlap content. ", 4)},
		}}},
	}
	overlapOnly := domain.Observation{
		Source: domain.SourceLinkedIn,
		Snapshots: []domain.Snapshot{{Blocks: []domain.Block{
			{EvidenceKey: "linkedin:overlap", Author: "Author", Text: strings.Repeat("First exact LinkedIn overlap content. ", 4)},
		}}},
	}
	if got := followUpNewCandidateCount([]domain.Observation{first, overlapOnly}); got != 0 {
		t.Fatalf("overlap-only follow-up yield=%d want=0", got)
	}
	withNew := overlapOnly
	withNew.Snapshots = append(withNew.Snapshots, domain.Snapshot{Blocks: []domain.Block{
		{EvidenceKey: "linkedin:new", Author: "New Author", Text: strings.Repeat("Distinct newly discovered LinkedIn content. ", 4)},
	}})
	if got := followUpNewCandidateCount([]domain.Observation{first, withNew}); got != 1 {
		t.Fatalf("follow-up yield=%d want=1", got)
	}
}

func completeActiveRun(t *testing.T, runtime *Engine, state *store.Store, sessionID string, source domain.Source, evidenceKey string) {
	t.Helper()
	session := waitSession(t, runtime, sessionID, func(value domain.Session) bool {
		for _, run := range value.Runs {
			if run.Source == source && run.Status == "waiting_for_bridge" {
				return true
			}
		}
		return false
	})
	var run domain.Run
	for _, value := range session.Runs {
		if value.Source == source {
			run = value
			break
		}
	}
	command, err := runtime.ClaimCommand(context.Background(), run.ID, "bridge-test")
	if err != nil || command == nil {
		t.Fatalf("claim: %+v %v", command, err)
	}
	permalink := "https://x.com/example/status/" + fixtureXStatusID(evidenceKey)
	if source == domain.SourceLinkedIn {
		permalink = "https://www.linkedin.com/feed/update/urn:li:activity:" + strings.TrimPrefix(evidenceKey, "linkedin:")
	} else if source == domain.SourceFacebook {
		permalink = "https://www.facebook.com/example/posts/" + strings.TrimPrefix(evidenceKey, "facebook:post:")
	} else if source == domain.SourceInstagram {
		permalink = "https://www.instagram.com/p/" + strings.TrimPrefix(evidenceKey, "instagram:p:") + "/"
	}
	value := domain.Observation{Source: source, PageURL: "https://example.test", CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{EvidenceKey: evidenceKey, Text: "Material source update", Author: "author", Permalink: permalink}}}}, Coverage: map[string]any{"quality": "complete"}}
	if _, err := runtime.AcceptObservation(context.Background(), command.ID, run.ID, value); err != nil {
		t.Fatal(err)
	}
}

func fixtureXStatusID(value string) string {
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(value))
	return strconv.FormatUint(hash.Sum64(), 10)
}

func waitSession(t *testing.T, runtime *Engine, id string, predicate func(domain.Session) bool) domain.Session {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		value, err := runtime.Session(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		if predicate(value) {
			return value
		}
		time.Sleep(20 * time.Millisecond)
	}
	value, _ := runtime.Session(context.Background(), id)
	t.Fatalf("session did not reach expected state: %+v", value)
	return domain.Session{}
}

func waitActiveCalibration(t *testing.T, runtime *Engine) domain.CalibrationSession {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		overview, err := runtime.CalibrationOverview(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if overview.Active != nil {
			return *overview.Active
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("first-run calibration did not start automatically")
	return domain.CalibrationSession{}
}

func TestCapturePayloadCarriesPerSourceHydrationTimeout(t *testing.T) {
	settings := domain.DefaultSettings("standard", "quiet", "guarded_live", true)
	settings.SourceHydrationTimeoutMS[domain.SourceFacebook] = 29000
	payload := capturePayload(domain.Run{Source: domain.SourceFacebook}, "lease", settings, 1, nil, "")
	if payload["sourceHydrationTimeoutMs"] != 29000 {
		t.Fatalf("source hydration timeout=%v", payload["sourceHydrationTimeoutMs"])
	}
}

func TestScheduledAutoUpdateCadenceUsesContinuousInterval(t *testing.T) {
	settings := domain.DefaultSettings("standard", "quiet", "guarded_live", true)
	settings.AutoUpdateMode = "fixed"
	settings.AutoUpdateRefillMinutes = 30
	cadence := scheduledAutoUpdateCadence(settings)
	if cadence.Tier != "continuous" || cadence.Duration != 30*time.Minute {
		t.Fatalf("cadence=%+v", cadence)
	}
}

func TestScheduledAutoUpdateTickUsesSelectedCadence(t *testing.T) {
	now := time.Now().UTC()

	next, due := nextScheduledAutoUpdateTick(store.AutoUpdateScheduleState{}, 15*time.Minute, now)
	if !due || !next.Equal(now) {
		t.Fatalf("first tick next=%v due=%v, want due now", next, due)
	}

	lastTick := now.Add(-14 * time.Minute)
	next, due = nextScheduledAutoUpdateTick(store.AutoUpdateScheduleState{
		LastSchedulerTickAt: lastTick.Format(time.RFC3339Nano),
	}, 15*time.Minute, now)
	if due || !next.Equal(lastTick.Add(15*time.Minute)) {
		t.Fatalf("next=%v due=%v, want %v and not due", next, due, lastTick.Add(15*time.Minute))
	}

	lastTick = now.Add(-16 * time.Minute)
	_, due = nextScheduledAutoUpdateTick(store.AutoUpdateScheduleState{
		LastSchedulerTickAt: lastTick.Format(time.RFC3339Nano),
	}, 15*time.Minute, now)
	if !due {
		t.Fatal("tick older than the selected cadence must be due")
	}
}

func TestCodexUsageLimitPausesSchedulerUntilUserConfirmation(t *testing.T) {
	runtime, state := testEngine(t)
	ctx := context.Background()
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.AutoUpdateMode = "fixed"
	if err := state.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}

	if !runtime.pauseAutoUpdateForUsageLimit(ctx, "session-limited", errors.New("You've hit your usage limit. Try again later.")) {
		t.Fatal("usage-limit error did not create an Auto Update stopper")
	}
	status, err := runtime.AutoUpdateStatus(ctx)
	if err != nil || status.State != "usage_limit_paused" || status.UsageLimitPausedAt == "" || status.UsageLimitMessage == "" || status.NextCheckAt != "" {
		t.Fatalf("paused status=%+v err=%v", status, err)
	}
	if _, err := runtime.startAutoUpdate(ctx, false); err == nil || !strings.Contains(err.Error(), "confirm restored usage") {
		t.Fatalf("paused scheduler error=%v", err)
	}
	if receipts, err := state.AutoUpdateSchedulerReceipts(ctx, 10); err != nil || len(receipts) != 0 {
		t.Fatalf("usage-limit stopper must run before scheduler receipt: receipts=%+v err=%v", receipts, err)
	}
	select {
	case <-runtime.scheduler.wake:
	default:
	}

	restored, err := runtime.ConfirmAutoUpdateUsageRestored(ctx)
	if err != nil || restored.State == "usage_limit_paused" || restored.UsageLimitPausedAt != "" {
		t.Fatalf("restored status=%+v err=%v", restored, err)
	}
	select {
	case <-runtime.scheduler.wake:
	default:
		t.Fatal("restored usage did not wake scheduler")
	}
}

func TestModelUsageProvesCodexRestoredOnlyAfterCleanModelBackedSuccess(t *testing.T) {
	completed := domain.ModelUsageEntry{Status: "completed", Provider: "codex-app-server", Model: "gpt-5.6-luna"}
	failed := domain.ModelUsageEntry{Status: "failed", Provider: "structured-inference", Model: "gpt-5.6-luna"}

	if modelUsageProvesCodexRestored(domain.ModelUsageReport{}) {
		t.Fatal("empty usage must not prove restored Codex access")
	}
	if modelUsageProvesCodexRestored(domain.ModelUsageReport{Categories: []domain.ModelUsageCategory{{Entries: []domain.ModelUsageEntry{{Status: "completed", Provider: "local-index", Model: "none"}}}}}) {
		t.Fatal("local-only completion must not prove restored Codex access")
	}
	if modelUsageProvesCodexRestored(domain.ModelUsageReport{Categories: []domain.ModelUsageCategory{{Entries: []domain.ModelUsageEntry{completed, failed}}}}) {
		t.Fatal("a failed model invocation must keep the usage-limit pause")
	}
	if !modelUsageProvesCodexRestored(domain.ModelUsageReport{Categories: []domain.ModelUsageCategory{{Entries: []domain.ModelUsageEntry{completed}}}}) {
		t.Fatal("clean model-backed completion should prove restored Codex access")
	}
}

func TestSuccessfulModelBackedUserSessionClearsUsageLimitPause(t *testing.T) {
	runtime, state := testEngine(t)
	ctx := context.Background()
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	session, err := state.CreateUpdateSession(ctx, "restored usage proof", settings, domain.UpdatePolicy{
		Trigger: domain.UpdateTriggerUser, Delivery: domain.UpdateDeliveryVisible, BudgetAuthority: domain.BudgetAuthorityUser,
	})
	if err != nil || len(session.Runs) == 0 {
		t.Fatalf("session=%+v err=%v", session, err)
	}
	if err := state.SaveTelemetry(ctx, domain.ReasoningTelemetry{
		ID: domain.NewID("reasoning"), RunID: session.Runs[0].ID, Phase: "candidate_evaluation",
		Provider: "codex-app-server", Model: "gpt-5.6-luna", Effort: "high", Status: "completed", CreatedAt: domain.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	if !runtime.pauseAutoUpdateForUsageLimit(ctx, "older-limited-session", errors.New("You've hit your usage limit. Try again later.")) {
		t.Fatal("usage-limit pause was not stored")
	}
	session.Status = "completed"
	runtime.clearAutoUpdateUsageLimitAfterSuccessfulUserSession(ctx, session)
	pause, err := state.AutoUpdateUsageLimitPause(ctx)
	if err != nil || pause != nil {
		t.Fatalf("pause=%+v err=%v", pause, err)
	}
}

func TestCodexUsageLimitFailsRemainingSourceLanesWithoutMoreReasoning(t *testing.T) {
	runtime, _ := testEngine(t)
	ctx := context.Background()
	session, err := runtime.StartVisibleUpdate(ctx, "usage limit fixture")
	if err != nil || len(session.Runs) < 2 {
		t.Fatalf("session=%+v err=%v", session, err)
	}
	if err := runtime.failRunAfterProcessError(ctx, session.Runs[0].ID, errors.New("You've hit your usage limit. Try again later.")); err != nil {
		t.Fatal(err)
	}
	completed, err := runtime.Session(ctx, session.ID)
	if err != nil || completed.Status != "failed" {
		t.Fatalf("completed session=%+v err=%v", completed, err)
	}
	for _, run := range completed.Runs {
		if run.Status != "failed" || run.Error == nil || run.Error.Code != "codex_usage_limit" || run.Error.Retryable {
			t.Fatalf("usage-limited run=%+v", run)
		}
	}
}

func TestProviderFailureMetadataPersistsWithoutRawCause(t *testing.T) {
	runtime, state := testEngine(t)
	ctx := context.Background()
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.ActiveSources = []domain.Source{domain.SourceX}
	session, err := state.CreateUpdateSession(ctx, "provider failure fixture", settings, domain.UpdatePolicy{
		Trigger: domain.UpdateTriggerUser, Delivery: domain.UpdateDeliveryVisible, BudgetAuthority: domain.BudgetAuthorityUser,
	})
	if err != nil || len(session.Runs) != 1 {
		t.Fatalf("session=%+v err=%v", session, err)
	}
	const secret = "raw-provider-payload-must-not-persist"
	processErr := &inference.Error{
		Code: inference.FailureCodeProvider, Category: inference.FailureCategoryAuthentication,
		Reason: inference.FailureReason("unauthorized"), ProviderResponseStatus: "incomplete",
		PartialOutputSeen: true, DiagnosticCodes: []string{"provider_capacity"}, ProviderStatus: 401,
		Stage: inference.FailureStageProvider, Retry: inference.RetryNever,
		RequestID: "request-safe-123", Operation: "initialize", RPCCode: 401, ProcessExitCode: 23, Message: "Codex authentication failed",
		Cause: errors.New(secret),
	}
	if err := runtime.failRunAfterProcessError(ctx, session.Runs[0].ID, processErr); err != nil {
		t.Fatal(err)
	}
	stored, err := state.GetRun(ctx, session.Runs[0].ID)
	if err != nil || stored.Error == nil {
		t.Fatalf("stored run=%+v err=%v", stored, err)
	}
	want := map[string]any{
		"sdkCode": "provider", "sdkCategory": "authentication", "sdkStage": "provider", "sdkRetry": "never",
		"sdkReason": "unauthorized", "sdkProviderResponseStatus": "incomplete", "sdkPartialOutputSeen": true,
		"sdkProviderStatus": float64(401), "sdkRequestID": "request-safe-123", "sdkOperation": "initialize",
		"sdkRPCCode": float64(401), "sdkProcessExitCode": float64(23),
	}
	for key, value := range want {
		if stored.Error.Details[key] != value {
			t.Fatalf("details[%q]=%#v, want %#v; details=%+v", key, stored.Error.Details[key], value, stored.Error.Details)
		}
	}
	if got, ok := stored.Error.Details["sdkDiagnosticCodes"].([]any); !ok || len(got) != 1 || got[0] != "provider_capacity" {
		t.Fatalf("diagnostic codes=%#v; details=%+v", stored.Error.Details["sdkDiagnosticCodes"], stored.Error.Details)
	}
	encoded, err := json.Marshal(stored.Error)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), secret) {
		t.Fatalf("persisted failure leaked raw cause: %s", encoded)
	}
}

func TestProviderFailureDetailsOmitAbsentMetadata(t *testing.T) {
	details := providerFailureDetails(reasoning.ProviderFailure{Code: "provider", Stage: "provider", Retry: "never"})
	if len(details) != 3 || details["sdkCode"] != "provider" || details["sdkStage"] != "provider" || details["sdkRetry"] != "never" {
		t.Fatalf("details=%+v", details)
	}
	for _, key := range []string{"sdkCategory", "sdkReason", "sdkProviderResponseStatus", "sdkPartialOutputSeen", "sdkDiagnosticCodes", "sdkProviderStatus", "sdkRequestID", "sdkOperation", "sdkRPCCode", "sdkProcessExitCode"} {
		if _, ok := details[key]; ok {
			t.Fatalf("absent %s must be omitted: %+v", key, details)
		}
	}
}

func TestBothSchedulerModesConsumeTickBeforeSharedStopperCheck(t *testing.T) {
	for _, mode := range []string{"fixed", "adaptive"} {
		t.Run(mode, func(t *testing.T) {
			_, state := testEngine(t)
			ctx := context.Background()
			settings, err := state.GetSettings(ctx)
			if err != nil {
				t.Fatal(err)
			}
			settings.AutoUpdateMode = mode
			if err := state.SaveSettings(ctx, settings); err != nil {
				t.Fatal(err)
			}

			// A new engine has no compatible Bridge heartbeat, providing a stable
			// stopper without starting any background work.
			blocked := New(state, reasoning.Deterministic{}, config.Config{}, log.New(io.Discard, "", 0))
			if mode == "adaptive" {
				blocked.RecordUIAccess(ctx)
				<-blocked.scheduler.wake
			}
			if _, err := blocked.startAutoUpdate(ctx, false); err == nil || !strings.Contains(err.Error(), "AkuBridge is not ready") {
				t.Fatalf("first scheduled tick error=%v", err)
			}
			first, err := state.AutoUpdateScheduleState(ctx)
			if err != nil || first.LastSchedulerTickAt == "" {
				t.Fatalf("first scheduler tick=%+v err=%v", first, err)
			}

			if _, err := blocked.startAutoUpdate(ctx, false); err != nil {
				t.Fatalf("stopper was rechecked before the next cadence: %v", err)
			}
			second, err := state.AutoUpdateScheduleState(ctx)
			if err != nil || second.LastSchedulerTickAt != first.LastSchedulerTickAt {
				t.Fatalf("scheduler tick changed before cadence: first=%+v second=%+v err=%v", first, second, err)
			}
			receipts, err := state.AutoUpdateSchedulerReceipts(ctx, 10)
			if err != nil || len(receipts) != 1 || receipts[0].Mode != mode || receipts[0].Outcome != "skipped" || receipts[0].Reason != "AkuBridge is not ready" || receipts[0].NextTickAt == "" {
				t.Fatalf("scheduler receipts=%+v err=%v", receipts, err)
			}
			status, err := blocked.AutoUpdateStatus(ctx)
			if err != nil || status.LastSchedulerTickAt != first.LastSchedulerTickAt || status.NextCheckAt == "" || len(status.SchedulerReceipts) != 1 || status.SchedulerReceipts[0].Outcome != "skipped" {
				t.Fatalf("scheduler status=%+v err=%v", status, err)
			}
			if _, err := blocked.StartPreparedUpdateNow(ctx); err == nil {
				t.Fatal("manual prepared update unexpectedly bypassed the Bridge stopper")
			}
			receiptsAfterManual, err := state.AutoUpdateSchedulerReceipts(ctx, 10)
			if err != nil || len(receiptsAfterManual) != 1 {
				t.Fatalf("manual action created a scheduler receipt: %+v err=%v", receiptsAfterManual, err)
			}
		})
	}
}

func TestAdaptiveSchedulerUsesRecentDemandAndBoundedRefillCadence(t *testing.T) {
	location := time.FixedZone("WIB", 7*60*60)
	initial := time.Date(2026, time.August, 10, 20, 0, 0, 0, location)
	clock := &mutableEngineClock{now: initial}
	blocked, state := testEngineWithClock(t, clock)
	ctx := context.Background()

	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.AutoUpdateMode = "adaptive"
	settings.PreparedBatchLimit = 3
	if err := state.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}

	status, err := blocked.AutoUpdateStatus(ctx)
	if err != nil || status.CadenceTier != "standby" || status.CadenceMinutes != 15 || status.AdaptiveTargetBatches != 1 || status.NextCheckAt != initial.Format(time.RFC3339Nano) {
		t.Fatalf("standby status=%+v err=%v", status, err)
	}
	if _, err := blocked.startAutoUpdate(ctx, false); err == nil || !strings.Contains(err.Error(), "AkuBridge is not ready") {
		t.Fatalf("standby floor tick error=%v", err)
	}
	if receipts, err := state.AutoUpdateSchedulerReceipts(ctx, 10); err != nil || len(receipts) != 1 || receipts[0].CadenceTier != "standby" {
		t.Fatalf("standby receipts=%+v err=%v", receipts, err)
	}

	blocked.RecordUIAccess(ctx)
	select {
	case <-blocked.scheduler.wake:
	default:
		t.Fatal("user activity did not wake the scheduler")
	}
	status, err = blocked.AutoUpdateStatus(ctx)
	wantResetAt := time.Date(2026, time.August, 11, 0, 0, 0, 0, location).Format(time.RFC3339Nano)
	if err != nil || status.BudgetResetAt != wantResetAt || status.CadenceTier != "demand" || status.CadenceMinutes != 5 || status.AdaptiveTargetBatches != 1 {
		t.Fatalf("initial status=%+v err=%v", status, err)
	}
	if _, err := blocked.startAutoUpdate(ctx, false); err != nil {
		t.Fatalf("demand cadence should wait after standby tick: %v", err)
	}

	clock.now = initial.Add(4 * time.Minute)
	if _, err := blocked.startAutoUpdate(ctx, false); err != nil {
		t.Fatalf("adaptive refill cadence ran early: %v", err)
	}
	clock.now = initial.Add(6 * time.Minute)
	if _, err := blocked.startAutoUpdate(ctx, false); err == nil || !strings.Contains(err.Error(), "AkuBridge is not ready") {
		t.Fatalf("second demand tick error=%v", err)
	}
	clock.now = initial.Add(31 * time.Minute)
	status, err = blocked.AutoUpdateStatus(ctx)
	if err != nil || status.CadenceTier != "standby" || status.CadenceMinutes != 15 || status.NextCheckAt != clock.now.Format(time.RFC3339Nano) {
		t.Fatalf("expired demand status=%+v err=%v", status, err)
	}

	clock.now = initial.Add(40 * time.Minute)
	blocked.RecordUIAccess(ctx)
	select {
	case <-blocked.scheduler.wake:
	default:
		t.Fatal("new user activity did not wake the scheduler")
	}
	if _, err := blocked.startAutoUpdate(ctx, false); err == nil || !strings.Contains(err.Error(), "AkuBridge is not ready") {
		t.Fatalf("renewed demand tick error=%v", err)
	}
	status, err = blocked.AutoUpdateStatus(ctx)
	if err != nil || status.CadenceTier != "demand" || status.CadenceMinutes != 5 {
		t.Fatalf("renewed demand status=%+v err=%v", status, err)
	}
	receipts, err := state.AutoUpdateSchedulerReceipts(ctx, 10)
	if err != nil || len(receipts) != 3 {
		t.Fatalf("receipts=%+v err=%v", receipts, err)
	}
	for index, receipt := range receipts {
		wantTier := "demand"
		if index == len(receipts)-1 {
			wantTier = "standby"
		}
		if receipt.CadenceTier != wantTier || receipt.Outcome != "skipped" || receipt.Reason != "AkuBridge is not ready" {
			t.Fatalf("demand receipt=%+v", receipt)
		}
	}
}

func TestAdaptivePreparedTargetUsesConsumptionPaceWithinUserCeiling(t *testing.T) {
	tests := []struct {
		name    string
		limit   int
		pace    time.Duration
		samples int
		lead    time.Duration
		want    int
	}{
		{name: "unknown pace starts conservatively", limit: 3, lead: 8 * time.Minute, want: 1},
		{name: "relaxed consumption", limit: 3, pace: 15 * time.Minute, samples: 2, lead: 8 * time.Minute, want: 1},
		{name: "steady consumption", limit: 3, pace: 5 * time.Minute, samples: 2, lead: 8 * time.Minute, want: 2},
		{name: "fast consumption", limit: 3, pace: 2 * time.Minute, samples: 2, lead: 8 * time.Minute, want: 3},
		{name: "user ceiling wins", limit: 2, pace: 2 * time.Minute, samples: 2, lead: 8 * time.Minute, want: 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := adaptivePreparedTarget(test.limit, test.pace, test.samples, test.lead); got != test.want {
				t.Fatalf("target=%d want=%d", got, test.want)
			}
		})
	}
}

func TestAdaptivePressurePolicySoftensTargetAndSpacesRefill(t *testing.T) {
	tests := []struct {
		pressure int
		target   int
		tier     string
		delay    time.Duration
	}{
		{pressure: 0, target: 3, tier: "low", delay: 0},
		{pressure: 25, target: 3, tier: "moderate", delay: 5 * time.Minute},
		{pressure: 45, target: 1, tier: "high", delay: 10 * time.Minute},
		{pressure: 65, target: 1, tier: "elevated", delay: 15 * time.Minute},
	}
	for _, test := range tests {
		target, tier, delay := adaptivePressurePolicy(3, test.pressure)
		if target != test.target || tier != test.tier || delay != test.delay {
			t.Fatalf("pressure=%d target=%d tier=%s delay=%v", test.pressure, target, tier, delay)
		}
	}
}

func TestAdaptivePlanSeparatesDemandTargetAllowanceAndSupply(t *testing.T) {
	now := time.Date(2026, time.August, 10, 12, 0, 0, 0, time.UTC)
	settings := domain.DefaultSettings("standard", "quiet", "guarded_live", true)
	settings.AutoUpdateMode = "adaptive"
	settings.PreparedBatchLimit = 3
	schedule := store.AutoUpdateScheduleState{
		LastUIAccessAt:      now.Format(time.RFC3339Nano),
		LastSchedulerTickAt: now.Add(-6 * time.Minute).Format(time.RFC3339Nano),
	}
	signals := store.AutoUpdateAdaptiveSignals{
		ConsumptionPace:    5 * time.Minute,
		ConsumptionSamples: 2,
		PreparationLead:    8 * time.Minute,
	}

	ready := buildAdaptiveUpdatePlan(settings, schedule, adaptiveTestBatches(3), now, signals)
	if !ready.Eligible || ready.Target != 2 || ready.AllowanceLimit != 3 {
		t.Fatalf("ready plan=%+v", ready)
	}
	buffered := buildAdaptiveUpdatePlan(settings, schedule, adaptiveTestBatches(3, 3), now, signals)
	if buffered.Eligible || !strings.Contains(buffered.Reason, "buffer ready") {
		t.Fatalf("buffered plan=%+v", buffered)
	}

	signals.GenerationAttempts = []time.Time{now.Add(-20 * time.Minute), now.Add(-10 * time.Minute), now.Add(-5 * time.Minute)}
	bounded := buildAdaptiveUpdatePlan(settings, schedule, nil, now, signals)
	if bounded.Eligible || bounded.AllowanceUsed != 3 || !bounded.NextCheckAt.Equal(now.Add(10*time.Minute)) || bounded.Reason != "Bounded generation allowance reached" {
		t.Fatalf("bounded plan=%+v", bounded)
	}

	signals.SupplyBackoffUntil = now.Add(15 * time.Minute)
	cooled := buildAdaptiveUpdatePlan(settings, schedule, nil, now, signals)
	if cooled.Eligible || !cooled.NextCheckAt.Equal(signals.SupplyBackoffUntil) || cooled.Reason != "Fresh-content supply is cooling down after an empty update" {
		t.Fatalf("cooled plan=%+v", cooled)
	}

	signals.SupplyBackoffUntil = time.Time{}
	signals.TechnicalBackoffUntil = now.Add(5 * time.Minute)
	technical := buildAdaptiveUpdatePlan(settings, schedule, nil, now, signals)
	if technical.Eligible || !technical.NextCheckAt.Equal(signals.TechnicalBackoffUntil) || technical.Reason != "Previous update failed technically; waiting before retry" {
		t.Fatalf("technical plan=%+v", technical)
	}

	signals.TechnicalBackoffUntil = time.Time{}
	signals.GenerationAttempts = nil
	standby := buildAdaptiveUpdatePlan(settings, store.AutoUpdateScheduleState{}, nil, now, signals)
	if !standby.Eligible || standby.RecentDemand || !standby.StandbyFloor || standby.Target != 1 || !standby.NextCheckAt.Equal(now) {
		t.Fatalf("standby plan=%+v", standby)
	}

	signals.ReplenishmentPressure = 50
	signals.LastOutcome = store.AutoUpdateAdaptiveOutcome{CompletedAt: now.Add(-2 * time.Minute), Kind: "productive", ItemCount: 2}
	pressureBuffered := buildAdaptiveUpdatePlan(settings, schedule, adaptiveTestBatches(3), now, signals)
	if pressureBuffered.Eligible || pressureBuffered.BaseTarget != 2 || pressureBuffered.Target != 1 || !strings.Contains(pressureBuffered.Reason, "buffer ready") {
		t.Fatalf("pressure-buffered plan=%+v", pressureBuffered)
	}
	pressureSpaced := buildAdaptiveUpdatePlan(settings, schedule, nil, now, signals)
	if pressureSpaced.Eligible || pressureSpaced.PressureTier != "high" || !pressureSpaced.NextCheckAt.Equal(now.Add(8*time.Minute)) || pressureSpaced.Reason != "Replenishment pressure is spacing the next refill" {
		t.Fatalf("pressure-spaced plan=%+v", pressureSpaced)
	}
}
