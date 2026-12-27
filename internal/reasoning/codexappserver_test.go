package reasoning

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/livingtopics"
	"github.com/abangkis/ai4u-inference-sdk-go/inference"
	sdkcodex "github.com/abangkis/ai4u-inference-sdk-go/providers/codexappserver"
)

func isInferenceFailure(err error, code inference.FailureCode, messagePart string) bool {
	var infErr *inference.Error
	if !errors.As(err, &infErr) || infErr.Code != code {
		return false
	}
	if messagePart == "" {
		return true
	}
	for cause := error(infErr); cause != nil; cause = errors.Unwrap(cause) {
		if strings.Contains(cause.Error(), messagePart) {
			return true
		}
	}
	return false
}

func stripItemSourceKeys(raw []byte) []byte {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return raw
	}
	items, _ := doc["items"].([]any)
	for _, value := range items {
		if item, ok := value.(map[string]any); ok {
			delete(item, "source")
		}
	}
	conformed, err := json.Marshal(doc)
	if err != nil {
		return raw
	}
	return conformed
}

func TestCodexTransportPoolIsExplicitOptIn(t *testing.T) {
	cfg := sdkcodex.Config{WorkingDir: t.TempDir(), Timeout: time.Second, ClientName: "test", ClientVersion: "test", Start: func() (sdkcodex.Session, error) {
		return sdkcodex.Session{}, nil
	}}
	single, err := newCodexTransport(cfg, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := single.(*sdkcodex.Adapter); !ok {
		t.Fatalf("default transport type=%T, want single session", single)
	}
	if err := single.Close(); err != nil {
		t.Fatal(err)
	}
	pooled, err := newCodexTransport(cfg, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := pooled.(*sdkcodex.PoolAdapter); !ok {
		t.Fatalf("opt-in transport type=%T, want session pool", pooled)
	}
	if err := pooled.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCodexProfileCatalogIsBounded(t *testing.T) {
	provider := &CodexAppServer{}
	options := provider.ProfileOptions()
	if len(options) != 15 {
		t.Fatalf("options=%+v", options)
	}
	for _, option := range options {
		if model, ok := provider.ResolveProfile(option.ID); !ok || model.Model != option.Model || model.Effort != option.Effort || model.ProfileID != option.ID {
			t.Fatalf("profile %q model=%+v ok=%v", option.ID, model, ok)
		}
	}
	if model, ok := provider.ResolveProfile("gpt6_luna_max"); !ok || model.Model != "gpt-6-luna" || model.Effort != "max" {
		t.Fatalf("luna max profile=%+v ok=%v", model, ok)
	}
	for _, id := range []string{"sol_xhigh", "luna_max", "gpt61_astra_high", "gpt6_sol_high", "gpt61_sol_ultra", "gpt6_luna_none"} {
		if _, ok := provider.ResolveProfile(id); ok {
			t.Fatalf("unlisted profile %q must fail closed", id)
		}
	}
}

func TestProviderFailureFromProjectsOnlySafeTypedMetadata(t *testing.T) {
	const secret = "raw-provider-payload-must-not-escape"
	failure, ok := ProviderFailureFrom(&inference.Error{
		Code:                   inference.FailureCodeProvider,
		Category:               inference.FailureCategoryAuthentication,
		Reason:                 inference.FailureReason("unauthorized"),
		ProviderResponseStatus: "incomplete",
		PartialOutputSeen:      true,
		DiagnosticCodes:        []string{"provider_capacity"},
		Stage:                  inference.FailureStageProvider,
		Retry:                  inference.RetryNever,
		ProviderStatus:         401,
		RequestID:              "request-safe-123",
		Operation:              "initialize",
		RPCCode:                401,
		ProcessExitCode:        23,
		Message:                "Codex authentication failed",
		Cause:                  errors.New(secret),
	})
	if !ok {
		t.Fatal("typed inference error was not recognized")
	}
	if failure.Code != "provider" || failure.Category != "authentication" || failure.Reason != "unauthorized" || failure.Stage != "provider" || failure.Retry != "never" || failure.RetryTransient {
		t.Fatalf("failure taxonomy=%+v", failure)
	}
	if failure.ProviderResponseStatus != "incomplete" || !failure.PartialOutputSeen || len(failure.DiagnosticCodes) != 1 || failure.DiagnosticCodes[0] != "provider_capacity" || failure.ProviderStatus != 401 || failure.RequestID != "request-safe-123" || failure.Operation != "initialize" || failure.RPCCode != 401 || failure.ProcessExitCode != 23 || failure.Message != "Codex authentication failed" {
		t.Fatalf("failure metadata=%+v", failure)
	}
	if strings.Contains(fmt.Sprint(failure), secret) {
		t.Fatalf("provider failure projection leaked raw cause: %+v", failure)
	}
}

func TestProviderFailureFromLeavesAbsentMetadataEmpty(t *testing.T) {
	failure, ok := ProviderFailureFrom(&inference.Error{Code: inference.FailureCodeProvider, Stage: inference.FailureStageProvider, Retry: inference.RetryNever})
	if !ok {
		t.Fatal("typed inference error was not recognized")
	}
	if failure.Category != "" || failure.Reason != "" || failure.ProviderResponseStatus != "" || failure.PartialOutputSeen || len(failure.DiagnosticCodes) != 0 || failure.ProviderStatus != 0 || failure.RequestID != "" || failure.Operation != "" || failure.RPCCode != 0 || failure.ProcessExitCode != 0 {
		t.Fatalf("absent metadata gained values: %+v", failure)
	}
}

func TestAppServerTelemetryPreservesQueueWait(t *testing.T) {
	telemetry := appServerTelemetry(
		domain.Run{ID: "run-test"},
		"candidate_evaluation",
		config.ModelConfig{Model: "gpt-6-luna", Effort: "max"},
		14*time.Millisecond,
		domain.ModelUsage{
			CallerLatencyMS:        17,
			QueueWaitMS:            5,
			ProviderExecutionMS:    9,
			ResponseTotalMS:        14,
			ProviderModel:          "gpt-6-luna",
			NativeReasoning:        "max",
			ModelDescriptorVersion: "test-descriptor",
		},
		nil,
	)
	if telemetry.QueueWaitMS != 5 || telemetry.CallerLatencyMS != 17 || telemetry.ProviderExecutionMS != 9 || telemetry.ResponseTotalMS != 14 {
		t.Fatalf("telemetry timing=%+v", telemetry)
	}
	if telemetry.Provider != "codex-app-server" || telemetry.Status != "completed" {
		t.Fatalf("telemetry identity/status=%+v", telemetry)
	}
}

func TestCodexAppServerCanSwitchValidatedExecutableWithoutReplacingProvider(t *testing.T) {
	initial := filepath.Join(t.TempDir(), "initial-codex.exe")
	replacement := filepath.Join(t.TempDir(), "replacement-codex.exe")
	provider := &CodexAppServer{executable: initial, pathDirs: []string{"old"}}
	provider.UseExecutable(replacement)
	if provider.ExecutablePath() != replacement {
		t.Fatalf("executable=%q", provider.ExecutablePath())
	}
}

func TestCodexCloseInterruptsBlockedPreflight(t *testing.T) {
	adapter := newPoolTestAdapter()
	adapter.adapterID = "codex-app-server"
	pool, err := newBoundClientPool(adapter)
	if err != nil {
		t.Fatal(err)
	}
	provider := &CodexAppServer{adapter: adapter, clients: pool}
	preflightDone := make(chan error, 1)
	go func() { preflightDone <- provider.Preflight(context.Background()) }()
	select {
	case <-adapter.preflightStart:
	case <-time.After(time.Second):
		t.Fatal("preflight did not block in adapter")
	}
	closeDone := make(chan error, 1)
	go func() { closeDone <- provider.Close() }()
	select {
	case err := <-closeDone:
		if err != nil {
			t.Fatalf("close error=%v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("provider close waited behind preflight")
	}
	select {
	case err := <-preflightDone:
		if err == nil {
			t.Fatal("preflight unexpectedly succeeded after close")
		}
	case <-time.After(time.Second):
		t.Fatal("preflight did not observe adapter close")
	}
}

func TestCodexCloseInterruptsGenerateAndLeavesPositiveProfileBudgetUnenforced(t *testing.T) {
	adapter := newPoolTestAdapter()
	adapter.adapterID = "codex-app-server"
	adapter.catalog = sdkcodex.KnownModelCatalog()
	adapter.blockGenerate = true
	close(adapter.release)
	pool, err := newBoundClientPool(adapter)
	if err != nil {
		t.Fatal(err)
	}
	provider := &CodexAppServer{adapter: adapter, clients: pool}
	model := config.ModelConfig{
		ModelID: string(sdkcodex.ModelGPT6Luna), Model: "gpt-6-luna",
		MinReasoningTier: "high", ReasoningOptionID: "high", MaxOutputTokens: 4096,
	}
	invokeDone := make(chan error, 1)
	go func() {
		_, _, _, err := provider.invoke(context.Background(), ExecutionProfilePlanning, "prompt", json.RawMessage(`{"type":"object"}`), model)
		invokeDone <- err
	}()
	select {
	case <-adapter.client.adapter.generateStart:
	case <-time.After(time.Second):
		t.Fatal("generate did not reach the blocked adapter call")
	}
	if got := adapter.client.lastRequestSnapshot().MaxOutputTokens; got != 0 {
		t.Fatalf("Codex request MaxOutputTokens=%d, want 0", got)
	}
	closeDone := make(chan error, 1)
	go func() { closeDone <- provider.Close() }()
	select {
	case err := <-closeDone:
		if err != nil {
			t.Fatalf("close error=%v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("provider close waited behind active generation")
	}
	select {
	case err := <-invokeDone:
		if err == nil {
			t.Fatal("generation unexpectedly succeeded after adapter close")
		}
	case <-time.After(time.Second):
		t.Fatal("generation did not observe adapter close")
	}
}

func TestCodexCloseSerializesWithExecutableSwap(t *testing.T) {
	initial := filepath.Join(t.TempDir(), "initial-codex.exe")
	replacement := filepath.Join(t.TempDir(), "replacement-codex.exe")
	adapter := newPoolTestAdapter()
	adapter.adapterID = "codex-app-server"
	adapter.blockClose = true
	pool, err := newBoundClientPool(adapter)
	if err != nil {
		t.Fatal(err)
	}
	transportCfg := sdkcodex.Config{
		WorkingDir: t.TempDir(), Timeout: time.Second, ClientName: "test", ClientVersion: "test",
		Start: func() (sdkcodex.Session, error) { return sdkcodex.Session{}, nil },
	}
	provider := &CodexAppServer{executable: initial, adapter: adapter, clients: pool, transportCfg: transportCfg}
	start := make(chan struct{})
	useDone := make(chan struct{})
	closeDone := make(chan error, 1)
	go func() { <-start; provider.UseExecutable(replacement); close(useDone) }()
	close(start)
	select {
	case <-adapter.closeEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("executable swap did not enter retired adapter close")
	}
	go func() { closeDone <- provider.Close() }()
	select {
	case err := <-closeDone:
		t.Fatalf("provider close returned before retired adapter close finished: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	preflightDone := make(chan error, 1)
	go func() { preflightDone <- provider.Preflight(context.Background()) }()
	select {
	case err := <-preflightDone:
		if err == nil || !strings.Contains(err.Error(), "closed") {
			t.Fatalf("preflight during close=%v, want immediate closed result", err)
		}
	case <-time.After(250 * time.Millisecond):
		t.Fatal("close/swap held the lifecycle lock while retiring the old adapter")
	}
	close(adapter.closeRelease)
	select {
	case <-useDone:
	case <-time.After(2 * time.Second):
		t.Fatal("executable swap did not finish")
	}
	select {
	case err := <-closeDone:
		if err != nil {
			t.Fatalf("close error=%v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("close did not drain executable swap")
	}
	if adapter.closeCalls.Load() != 1 {
		t.Fatalf("retired adapter close calls=%d, want one", adapter.closeCalls.Load())
	}
	before := provider.ExecutablePath()
	provider.UseExecutable(filepath.Join(t.TempDir(), "after-close.exe"))
	if got := provider.ExecutablePath(); got != before {
		t.Fatalf("closed provider reopened executable from %q to %q", before, got)
	}
}

func fakeCodexAppServer() {
	scanner := bufio.NewScanner(os.Stdin)
	thread := 0
	turn := 0
	for scanner.Scan() {
		var request map[string]any
		if json.Unmarshal(scanner.Bytes(), &request) != nil {
			continue
		}
		method, _ := request["method"].(string)
		if marker := os.Getenv("AKU_FAKE_CODEX_WIRE_CAPTURE"); marker != "" && (method == "thread/start" || method == "turn/start") {
			if file, err := os.OpenFile(marker, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
				_, _ = file.Write(append(append([]byte(nil), scanner.Bytes()...), '\n'))
				_ = file.Close()
			}
		}
		id := request["id"]
		switch method {
		case "":
			if marker := os.Getenv("AKU_FAKE_CODEX_CALLBACK_MARKER"); marker != "" && request["error"] != nil {
				_ = os.WriteFile(marker, []byte("callback rejected"), 0o600)
			}
		case "initialized":
			continue
		case "initialize":
			if os.Getenv("AKU_FAKE_CODEX_CALLBACK_MARKER") != "" {
				fakeRPC(map[string]any{"id": "callback-1", "method": "item/requestToolCall", "params": map[string]any{"tool": "shell"}})
			}
			fakeRPC(map[string]any{"id": id, "result": map[string]any{"userAgent": "fake"}})
		case "thread/start":
			if marker := os.Getenv("AKU_FAKE_CODEX_SYSTEM_PROMPT_MARKER"); marker != "" {
				params, _ := request["params"].(map[string]any)
				instruction, _ := params["developerInstructions"].(string)
				_ = os.WriteFile(marker, []byte(instruction), 0o600)
			}
			if marker := os.Getenv("AKU_FAKE_CODEX_EXIT_ONCE"); marker != "" {
				if _, err := os.Stat(marker); os.IsNotExist(err) {
					_ = os.WriteFile(marker, []byte("exited once"), 0o600)
					os.Exit(23)
				}
			}
			thread++
			fakeRPC(map[string]any{"id": id, "result": map[string]any{"thread": map[string]any{"id": fmt.Sprintf("thread-%d", thread)}}})
		case "thread/unsubscribe":
			fakeRPC(map[string]any{"id": id, "result": map[string]any{}})
		case "thread/delete":
			fakeRPC(map[string]any{"id": id, "result": map[string]any{}})
		case "turn/start":
			turn++
			turnID := fmt.Sprintf("turn-%d", turn)
			params, _ := request["params"].(map[string]any)
			if marker := os.Getenv("AKU_FAKE_CODEX_TURN_MARKER"); marker != "" {
				_ = os.WriteFile(marker, []byte("turn started"), 0o600)
			}
			threadID, _ := params["threadId"].(string)
			fakeRPC(map[string]any{"id": id, "result": map[string]any{"turn": map[string]any{"id": turnID}}})
			if gate := os.Getenv("AKU_FAKE_CODEX_TURN_GATE"); gate != "" {
				if err := os.WriteFile(filepath.Join(gate, fmt.Sprint(os.Getpid())), nil, 0o600); err != nil {
					panic(err)
				}
				for deadline := time.Now().Add(15 * time.Second); ; time.Sleep(5 * time.Millisecond) {
					if _, err := os.Stat(filepath.Join(gate, "release")); err == nil {
						break
					} else if !os.IsNotExist(err) || time.Now().After(deadline) {
						panic(err)
					}
				}
			}
			if os.Getenv("AKU_FAKE_CODEX_HANG_TURN") == fmt.Sprint(turn) {
				if marker := os.Getenv("AKU_FAKE_CODEX_HANG_MARKER"); marker != "" {
					_ = os.WriteFile(marker, []byte("hung"), 0o600)
				}
				for {
					time.Sleep(time.Hour)
				}
			}
			var output any
			schema, _ := params["outputSchema"].(map[string]any)
			properties, _ := schema["properties"].(map[string]any)
			capacityMarker := os.Getenv("AKU_FAKE_CODEX_CAPACITY_ONCE")
			if _, planning := properties["decision"]; !planning && capacityMarker != "" {
				if _, err := os.Stat(capacityMarker); os.IsNotExist(err) {
					_ = os.WriteFile(capacityMarker, []byte("failed once"), 0o600)
					fakeRPC(map[string]any{"method": "turn/completed", "params": map[string]any{"threadId": threadID, "turn": map[string]any{"id": turnID, "status": "failed", "error": map[string]any{"message": "Selected model is at capacity. Please try a different model."}, "items": []any{}}}})
					continue
				}
			}
			if fixture := os.Getenv("AKU_FAKE_CODEX_RESULT_JSON"); fixture != "" {
				output = json.RawMessage(fixture)
			} else if _, planning := properties["decision"]; planning {
				output = AcquisitionPlan{Decision: "finish", Reason: "enough bounded evidence"}
			} else {
				if os.Getenv("AKU_FAKE_CODEX_EMPTY_FINAL") == "1" {
					fakeRPC(map[string]any{"method": "turn/completed", "params": map[string]any{"threadId": threadID, "turn": map[string]any{"id": turnID, "status": "completed", "items": []any{}}}})
					continue
				}
				output = domain.ReasoningResult{Summary: "fake app server", Items: []domain.ReasonedItem{{ID: "item-1", WhatChanged: "Changed", WhyItMatters: "Matters", EvidenceKey: "candidate_001", EventKey: "event-one", KnowledgeDelta: "new_event", Author: "author", Confidence: .9, EvidenceState: "primary"}}, CandidateAssessments: []domain.CandidateAssessment{{EvidenceKey: "candidate_001", TopicTags: []string{"ai"}, TopicFacets: []string{"ai_models"}, ContentType: "release", Novelty: .8, Urgency: .4, Actionability: .6, Materiality: .8, EvidenceStrength: .9, Rationale: "fixture", KnowledgeRelation: "new_information"}}, Limitations: []string{}}
			}
			raw, _ := json.Marshal(output)
			raw = stripItemSourceKeys(raw)
			if marker := os.Getenv("AKU_FAKE_CODEX_MALFORMED_ONCE"); marker != "" {
				if _, err := os.Stat(marker); os.IsNotExist(err) {
					_ = os.WriteFile(marker, []byte("malformed once"), 0o600)
					raw = []byte(`{"incomplete"`)
				}
			}
			item := map[string]any{"id": "message-1", "type": "agentMessage", "text": string(raw), "phase": "finalAnswer"}
			fakeRPC(map[string]any{"method": "thread/tokenUsage/updated", "params": map[string]any{"threadId": threadID, "turnId": turnID, "tokenUsage": map[string]any{"last": map[string]any{"inputTokens": 11, "cachedInputTokens": 3, "outputTokens": 7, "reasoningOutputTokens": 2, "totalTokens": 18}, "total": map[string]any{"inputTokens": 11, "cachedInputTokens": 3, "outputTokens": 7, "reasoningOutputTokens": 2, "totalTokens": 18}}}})
			fakeRPC(map[string]any{"method": "item/completed", "params": map[string]any{"threadId": threadID, "turnId": turnID, "completedAtMs": 1, "item": item}})
			fakeRPC(map[string]any{"method": "turn/completed", "params": map[string]any{"threadId": threadID, "turn": map[string]any{"id": turnID, "status": "completed", "items": []any{item}}}})
		}
	}
}

func TestCodexAppServerRestartsAfterUnexpectedExitOnNextInvocation(t *testing.T) {
	t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
	marker := filepath.Join(t.TempDir(), "exit-once")
	t.Setenv("AKU_FAKE_CODEX_EXIT_ONCE", marker)
	provider := newFakeCodexAppServer(t)
	defer provider.Close()
	run, observation := fakeAppServerInput()
	if _, _, err := provider.Plan(context.Background(), run, observation, nil); err == nil {
		t.Fatal("unexpected App Server exit must fail the active invocation")
	}
	if provider.transport.SessionActive() {
		t.Fatal("exited App Server process must be discarded")
	}
	plan, _, err := provider.Plan(context.Background(), run, observation, nil)
	if err != nil || plan.Decision != "finish" {
		t.Fatalf("fresh App Server did not recover the next invocation: plan=%+v err=%v", plan, err)
	}
}

func TestCodexAppServerRejectsCallbacks(t *testing.T) {
	t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
	marker := filepath.Join(t.TempDir(), "callback-rejected")
	t.Setenv("AKU_FAKE_CODEX_CALLBACK_MARKER", marker)
	provider := newFakeCodexAppServer(t)
	defer provider.Close()
	run, observation := fakeAppServerInput()
	if _, _, err := provider.Plan(context.Background(), run, observation, nil); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); {
		if _, err := os.Stat(marker); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("App Server callback was not rejected with a protocol error")
}

func TestCodexAppServerRejectsCompletedTurnWithoutFinalResponse(t *testing.T) {
	t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
	t.Setenv("AKU_FAKE_CODEX_EMPTY_FINAL", "1")
	provider := newFakeCodexAppServer(t)
	defer provider.Close()
	run, observation := fakeAppServerInput()
	if _, _, err := provider.Analyze(context.Background(), run, observation, nil); err == nil || !isInferenceFailure(err, inference.FailureCodeResponse, "") {
		t.Fatalf("empty completed turn error=%v", err)
	} else if failure, ok := ProviderFailureFrom(err); !ok || failure.Category != "response_missing" || failure.Reason != "emptyFinalResponse" || failure.Operation != "turn/completed" {
		t.Fatalf("empty completed turn metadata=%+v ok=%v", failure, ok)
	}
	if provider.transport.SessionActive() {
		t.Fatal("invalid App Server process must be discarded after a protocol failure")
	}
}

func TestCodexAppServerDeadlineDiscardsProcessAndRecovers(t *testing.T) {
	t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
	t.Setenv("AKU_FAKE_CODEX_HANG_TURN", "2")
	marker := filepath.Join(t.TempDir(), "hung-turn")
	t.Setenv("AKU_FAKE_CODEX_HANG_MARKER", marker)
	provider := newFakeCodexAppServer(t)
	defer provider.Close()
	run, observation := fakeAppServerInput()
	if _, _, err := provider.Plan(context.Background(), run, observation, nil); err != nil {
		t.Fatalf("warm invocation failed: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	if _, telemetry, err := provider.Plan(ctx, run, observation, nil); err == nil || !isInferenceFailure(err, inference.FailureCodeTimeout, "") || telemetry.Status != "failed" {
		t.Fatalf("deadline result telemetry=%+v err=%v", telemetry, err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("fake App Server never reached the hanging turn: %v", err)
	}
	if provider.transport.SessionActive() {
		t.Fatal("timed-out App Server process must be discarded")
	}
	plan, _, err := provider.Plan(context.Background(), run, observation, nil)
	if err != nil || plan.Decision != "finish" {
		t.Fatalf("fresh process did not recover after deadline: plan=%+v err=%v", plan, err)
	}
}

func TestCodexAppServerMalformedStructuredResultDoesNotPoisonTransport(t *testing.T) {
	t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
	marker := filepath.Join(t.TempDir(), "malformed-once")
	t.Setenv("AKU_FAKE_CODEX_MALFORMED_ONCE", marker)
	provider := newFakeCodexAppServer(t)
	defer provider.Close()
	run, observation := fakeAppServerInput()
	if _, _, err := provider.Analyze(context.Background(), run, observation, nil); err == nil || !isInferenceFailure(err, inference.FailureCodeValidation, "") {
		t.Fatalf("malformed structured result error=%v", err)
	}
	if !provider.transport.SessionActive() {
		t.Fatal("a model validation failure must not restart the healthy transport implicitly")
	}
	result, _, err := provider.Analyze(context.Background(), run, observation, nil)
	if err != nil || len(result.Items) != 1 {
		t.Fatalf("transport did not remain reusable after malformed result: result=%+v err=%v", result, err)
	}
}

func TestCodexConfiguredParallelEvaluations(t *testing.T) {
	gate := t.TempDir()
	t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
	t.Setenv("AKU_FAKE_CODEX_TURN_GATE", gate)
	cfg, err := config.Load(config.Options{
		ConfigPath:            filepath.Join(filepathRoot(t), "config", "sidecar.json"),
		CodexPath:             os.Args[0],
		Provider:              "codex-app-server",
		BridgeExtensionOrigin: "chrome-extension://abcdefghijklmnopabcdefghijklmnop/",
	})
	if err != nil {
		t.Fatal(err)
	}
	provider, err := NewCodexAppServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer provider.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err := provider.Preflight(ctx); err != nil {
		t.Fatal(err)
	}

	// Both sources use candidate_001 on the wire. Each response must bind
	// to its own evidence, even with both turns held open at the same time.
	done := make(chan error, 2)
	evaluate := func(source domain.Source) {
		run, observation := fakeAppServerInput()
		run.Source, observation.Source, run.ID = source, source, "run-"+string(source)
		key := string(source) + ":000000000000000000000001"
		observation.Snapshots[0].Blocks[0].EvidenceKey = key
		result, telemetry, err := provider.Analyze(ctx, run, observation, nil)
		if err == nil && (telemetry.RunID != run.ID || telemetry.Status != "completed" ||
			len(result.CandidateAssessments) != 1 || result.CandidateAssessments[0].EvidenceKey != key ||
			len(result.Items) != 1 || result.Items[0].EvidenceKey != key) {
			err = fmt.Errorf("incorrect evaluation binding for %s", source)
		}
		done <- err
	}
	go evaluate(domain.SourceX)
	go evaluate(domain.SourceLinkedIn)
	for {
		owners, err := os.ReadDir(gate)
		if err != nil {
			t.Fatal(err)
		}
		if len(owners) == 2 {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("evaluation returned before release: %v", err)
		case <-ctx.Done():
			t.Fatalf("expected two concurrent App Server processes, got %d", len(owners))
		case <-time.After(5 * time.Millisecond):
		}
	}

	queued, stop := context.WithTimeout(ctx, 150*time.Millisecond)
	defer stop()
	run, observation := fakeAppServerInput()
	_, _, err = provider.Analyze(queued, run, observation, nil)
	var failure *inference.Error
	if !errors.Is(err, context.DeadlineExceeded) || !errors.As(err, &failure) ||
		failure.Code != inference.FailureCodeTimeout || failure.Stage != inference.FailureStageQueue {
		t.Fatalf("third evaluation should expire in the queue: %v", err)
	}
	if err := os.WriteFile(filepath.Join(gate, "release"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}

func TestCodexAppServerSerializesConcurrentAdaptersOnOneTransport(t *testing.T) {
	t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
	provider := newFakeCodexAppServer(t)
	defer provider.Close()
	run, observation := fakeAppServerInput()
	const workers = 6
	errorsFound := make(chan error, workers)
	var group sync.WaitGroup
	for index := 0; index < workers; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			plan, _, err := provider.Plan(context.Background(), run, observation, nil)
			if err == nil && plan.Decision != "finish" {
				err = fmt.Errorf("unexpected plan: %+v", plan)
			}
			errorsFound <- err
		}()
	}
	group.Wait()
	close(errorsFound)
	for err := range errorsFound {
		if err != nil {
			t.Fatal(err)
		}
	}
	// v0.7.0 keeps the same serialized transport guarantee while avoiding one
	// redundant RPC during the first managed-session turn.
	if provider.transport.NextRequestID() < 2+workers*4 {
		t.Fatalf("concurrent adapters did not use bounded serialized transports: nextID=%d", provider.transport.NextRequestID())
	}
}

func TestUsageLimitErrorClassificationExcludesTransientCapacity(t *testing.T) {
	for _, message := range []string{
		"You've hit your usage limit. Try again later.",
		"rate_limit_exceeded: weekly limit reached",
		"insufficient_quota",
		"You have reached your monthly limit",
	} {
		if !IsUsageLimitError(errors.New(message)) {
			t.Fatalf("usage-limit message was not classified: %q", message)
		}
	}
	for _, err := range []error{
		context.Canceled,
		context.DeadlineExceeded,
		errors.New("Selected model is at capacity. Please try a different model."),
		errors.New("rate limit exceeded; retry after 30 seconds"),
		errors.New("temporary network timeout"),
	} {
		if IsUsageLimitError(err) {
			t.Fatalf("transient error was classified as usage limit: %v", err)
		}
	}
}

func TestCodexAppServerCloseHasBoundedProcessWait(t *testing.T) {
	t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
	provider := newFakeCodexAppServer(t)
	run, observation := fakeAppServerInput()
	if _, _, err := provider.Plan(context.Background(), run, observation, nil); err != nil {
		t.Fatal(err)
	}
	if !provider.transport.SessionActive() {
		t.Fatal("fake App Server session was not active before close")
	}
	started := time.Now()
	if err := provider.Close(); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(started); elapsed > 1500*time.Millisecond {
		t.Fatalf("App Server close exceeded shutdown budget: %s", elapsed)
	}
}

func TestCodexAppServerUnsubscribesAndRecyclesAfterBoundedThreads(t *testing.T) {
	t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
	provider := newFakeCodexAppServer(t)
	defer provider.Close()
	run, observation := fakeAppServerInput()

	for index := 0; index < appServerThreadLimit; index++ {
		if _, _, err := provider.Plan(context.Background(), run, observation, nil); err != nil {
			t.Fatalf("invocation %d failed: %v", index+1, err)
		}
	}
	if provider.transport.SessionActive() || provider.transport.ThreadsStarted() != 0 {
		t.Fatalf("bounded App Server was not recycled: threads=%d", provider.transport.ThreadsStarted())
	}
	if provider.transport.NextRequestID() != 1+appServerThreadLimit*4 {
		t.Fatalf("thread release RPC count mismatch: nextID=%d", provider.transport.NextRequestID())
	}
}

func fakeRPC(value any) {
	raw, _ := json.Marshal(value)
	fmt.Println(string(raw))
}

func TestCodexAppServerUsesOneManagedStructuredTransport(t *testing.T) {
	t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
	marker := filepath.Join(t.TempDir(), "capacity-once")
	t.Setenv("AKU_FAKE_CODEX_CAPACITY_ONCE", marker)
	root := filepathRoot(t)
	// Windows endpoint scanning can delay creation of a second copy of the Go
	// test executable. Keep the protocol fixture bounded without coupling its
	// deadline to that host-specific process-start latency.
	cfg := config.Config{Root: root, Reasoning: config.ReasoningConfig{Executable: os.Args[0], TimeoutMS: 60000, Planning: config.ModelConfig{Model: "gpt-6-luna", Effort: "high"}, Evaluation: config.ModelConfig{Model: "gpt-6-luna", Effort: "high"}}}
	provider, err := NewCodexAppServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer provider.Close()
	run := domain.Run{ID: "run-1", Source: domain.SourceX}
	observation := domain.Observation{Source: domain.SourceX, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{EvidenceKey: "x:000000000000000000000001", Text: "Changed"}}}}, Coverage: map[string]any{}}
	plan, planTelemetry, err := provider.Plan(context.Background(), run, observation, nil)
	if err != nil || plan.Decision != "finish" || planTelemetry.Provider != "codex-app-server" || planTelemetry.InputTokens == nil {
		t.Fatalf("plan=%+v telemetry=%+v err=%v", plan, planTelemetry, err)
	}
	result, telemetry, err := provider.Analyze(context.Background(), run, observation, nil)
	if err != nil || len(result.Items) != 1 || telemetry.Provider != "codex-app-server" || telemetry.OutputTokens == nil {
		t.Fatalf("result=%+v telemetry=%+v err=%v", result, telemetry, err)
	}
	if result.Items[0].EvidenceKey != "x:000000000000000000000001" || result.CandidateAssessments[0].EvidenceKey != "x:000000000000000000000001" {
		t.Fatalf("candidate aliases were not restored: %+v", result)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("capacity fixture did not execute: %v", err)
	}
	if _, _, err := provider.Analyze(context.Background(), run, observation, nil); err != nil {
		t.Fatalf("managed process was not reusable after recovery: %v", err)
	}
	if !provider.transport.SessionActive() || provider.transport.NextRequestID() < 10 {
		t.Fatalf("managed process was not reused: nextID=%d", provider.transport.NextRequestID())
	}
}

func TestCodexSystemPromptIsSentAsDeveloperInstructions(t *testing.T) {
	t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
	marker := filepath.Join(t.TempDir(), "developer-instructions")
	t.Setenv("AKU_FAKE_CODEX_SYSTEM_PROMPT_MARKER", marker)
	provider := newFakeCodexAppServer(t)
	defer provider.Close()
	run, observation := fakeAppServerInput()
	if _, _, err := provider.Plan(context.Background(), run, observation, nil); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "Return only the requested structured JSON result." {
		t.Fatalf("developerInstructions=%q", string(got))
	}
}

func TestCodexRejectsExternalSchemaBeforeStartingTurn(t *testing.T) {
	t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
	marker := filepath.Join(t.TempDir(), "turn-started")
	t.Setenv("AKU_FAKE_CODEX_TURN_MARKER", marker)
	provider := newFakeCodexAppServer(t)
	defer provider.Close()
	model := config.ModelConfig{
		ModelID: string(sdkcodex.ModelGPT6Luna), Model: "gpt-6-luna",
		MinReasoningTier: "high", ReasoningOptionID: "high",
	}
	_, _, _, err := provider.InvokeStructured(context.Background(), string(ExecutionProfilePlanning), "prompt", json.RawMessage(`{"type":"object","$ref":"https://example.invalid/schema.json"}`), model)
	if err == nil {
		t.Fatal("external schema reference unexpectedly reached provider")
	}
	if _, statErr := os.Stat(marker); !os.IsNotExist(statErr) {
		t.Fatalf("fake provider started a turn for invalid schema; marker stat=%v", statErr)
	}
}

func TestCodexLivingTopicInvestigation(t *testing.T) {
	t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
	t.Setenv("AKU_FAKE_CODEX_RESULT_JSON", `{"evaluations":[{"relevance":"direct","detail":"sparse","kind":"grant","text":"An offer is mentioned.","check":"Confirm deadline.","quote":"Startup grant","source":1},{"relevance":"irrelevant","detail":"none","kind":"other","text":"","check":"","quote":"","source":2}]}`)
	provider := newFakeCodexAppServer(t)
	defer provider.Close()
	resolver, err := livingtopics.NewStructuredResolver(filepathRoot(t), provider, provider.planning)
	if err != nil {
		t.Fatal(err)
	}
	evidence := []livingtopics.PreviewEvidence{{Title: "Startup grant for founders"}, {Title: "Engineering news"}}
	result, usage, _, err := resolver.Investigate(context.Background(), "Startup Funding Opportunities", evidence, "")
	if err != nil || usage.Input == nil || len(result.Evaluations) != 2 || !result.Evaluations[0].CitedBy(evidence) || result.Evaluations[1].CitedBy(evidence) {
		t.Fatalf("preview contract failed: %v %+v", err, result)
	}
}

func TestCodexLivingTopicSnapshotPreservesEvidenceAliasUniqueness(t *testing.T) {
	const snapshot = `{
		"status":"ready","overview":"Evidence-backed update.","coverageState":"focused",
		"claims":[{
			"key":"update","lifecycleSubject":"update","lifecycleEvidenceAlias":"","lifecycleEvidenceQuote":"",
			"materialValue":"published","text":"An update was published.","assessment":"supported",
			"centrality":"central","subtopic":"release","temporalStatus":"current","eventStatus":"unknown",
			"evidenceAliases":%s
		}],
		"deltas":[{"kind":"new","text":"An update was published.","evidenceAliases":%s}],
		"evidenceRoles":[{"evidenceAlias":"evidence_001","role":"core","subtopic":"release","sourceCluster":"release","epistemicClass":"primary"}]
	}`
	schema, err := readSchema(filepath.Join(filepathRoot(t), "schemas", "living-topic-snapshot.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	const unique = `["evidence_001"]`
	const duplicate = `["evidence_001","evidence_001"]`
	for _, tc := range []struct {
		name, claimAliases, deltaAliases string
		wantValidationFailure            bool
	}{
		{"valid", unique, unique, false},
		{"duplicate claim alias", duplicate, unique, true},
		{"duplicate delta alias", unique, duplicate, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("AKU_FAKE_CODEX_APP_SERVER", "1")
			t.Setenv("AKU_FAKE_CODEX_RESULT_JSON", fmt.Sprintf(snapshot, tc.claimAliases, tc.deltaAliases))
			provider := newFakeCodexAppServer(t)
			defer provider.Close()
			raw, usage, _, err := provider.InvokeStructured(context.Background(), livingtopics.ExecutionProfile, "prompt", schema, provider.planning)
			if usage.Input == nil {
				t.Fatalf("snapshot did not reach the fake provider: %v", err)
			}
			if tc.wantValidationFailure {
				if raw != "" || !isInferenceFailure(err, inference.FailureCodeValidation, "") {
					t.Fatalf("duplicate aliases must fail local validation: raw=%q err=%v", raw, err)
				}
			} else if err != nil || raw == "" {
				t.Fatalf("valid snapshot must pass: raw=%q err=%v", raw, err)
			}
		})
	}
}

func TestCodexNativeSchemasForSidecarWorkloads(t *testing.T) {
	root := filepathRoot(t)
	for _, name := range []string{
		"acquisition-plan", "reasoning-result", "semantic-event-resolution",
		"ai-deep-detection", "living-topic-snapshot", "living-topic-routing",
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(root, "schemas", name+".schema.json"))
			if err != nil {
				t.Fatal(err)
			}
			if name == "living-topic-snapshot" {
				raw, err = codexLivingTopicSnapshotSchema(raw)
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := inference.ValidateSchemaCompatibility(inference.SchemaCompatibilityCodexNativeV1, raw); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func newFakeCodexAppServer(t *testing.T) *CodexAppServer {
	t.Helper()
	cfg := config.Config{Root: filepathRoot(t), Reasoning: config.ReasoningConfig{Executable: os.Args[0], TimeoutMS: 60000, Planning: config.ModelConfig{Model: "gpt-6-luna", Effort: "high"}, Evaluation: config.ModelConfig{Model: "gpt-6-luna", Effort: "high"}}}
	provider, err := NewCodexAppServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return provider
}

func fakeAppServerInput() (domain.Run, domain.Observation) {
	return domain.Run{ID: "run-durability", Source: domain.SourceX}, domain.Observation{Source: domain.SourceX, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{{EvidenceKey: "x:000000000000000000000001", Text: "Changed"}}}}, Coverage: map[string]any{}}
}
