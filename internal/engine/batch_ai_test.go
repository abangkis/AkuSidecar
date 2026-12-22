package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/eventengine"
)

func timedBatch(t *testing.T) (*Engine, *deliveryProbe, *deliveryClock, domain.Session, *domain.BridgeCommand) {
	t.Helper()
	clock := &deliveryClock{}
	e, p, s, cmd := sourceDeliveryFixture(t, domain.SourceLinkedIn, true, false, config.CaptureBehaviorConfig{}, clock)
	return e, p, clock, s, cmd
}

func TestBatchAIContext(t *testing.T) {
	e, _, clock, s, _ := timedBatch(t)
	clock.offset.Store(int64(60 * time.Second))
	parent, stop := context.WithCancel(context.Background())
	ctx, cancel := e.batchAIContext(parent, s)
	defer cancel()
	d, ok := ctx.Deadline()
	if !ok || time.Until(d) > 30*time.Second || time.Until(d) < 27*time.Second {
		t.Fatalf("remaining %v", time.Until(d))
	}
	stop()
	if !errors.Is(context.Cause(ctx), context.Canceled) {
		t.Fatal(context.Cause(ctx))
	}
	clock.offset.Store(int64(91 * time.Second))
	expired, release := e.batchAIContext(context.Background(), s)
	defer release()
	if !errors.Is(context.Cause(expired), errBatchAITime) {
		t.Fatal("restart renewed budget")
	}
	s.Delivery = domain.UpdateDeliveryVisible
	if !e.batchAIDeadline(s).IsZero() {
		t.Fatal("visible capture was limited")
	}
}

func TestBatchAIDeltaTimeoutKeepsPrefix(t *testing.T) {
	ctx := context.Background()
	e, _, clock, s, cmd := timedBatch(t)
	const first = "7000000000000000001"
	f := sameLaunchFixtures()[0]
	f.source, f.evidenceKey = domain.SourceLinkedIn, "linkedin:"+first
	provider := semanticAcceptanceProvider{fixtures: map[string]semanticAcceptanceFixture{f.evidenceKey: f}}
	e.provider = &candidateEvaluationProvider{analyze: func(ctx context.Context, r domain.Run, o domain.Observation, k []domain.ReasonedItem) (domain.ReasoningResult, domain.ReasoningTelemetry, error) {
		result, telemetry, err := provider.Analyze(ctx, r, o, k)
		// A missing usage counter would block the next browser claim.
		telemetry.InputTokens, telemetry.OutputTokens = new(int64), new(int64)
		return result, telemetry, err
	}}
	if _, err := e.AcceptObservation(ctx, cmd.ID, cmd.RunID, streamFrame(cmd, 1, "progress", first)); err != nil {
		t.Fatal(err)
	}
	if !e.WaitForIdle(3 * time.Second) {
		t.Fatal("prefix not saved")
	}
	next, err := e.ClaimCommand(ctx, cmd.RunID, "bridge-test")
	if err != nil || next == nil {
		t.Fatal("missing continuation", err)
	}
	clock.offset.Store(int64(91 * time.Second))
	if _, err = e.AcceptObservation(ctx, next.ID, cmd.RunID, streamFrame(next, 2, "complete", first, "7000000000000000002")); err != nil {
		t.Fatal(err)
	}
	done := waitSession(t, e, s.ID, func(s domain.Session) bool { return s.Status != "running" })
	receipt, _ := done.Runs[0].Coverage["progressiveDelivery"].(map[string]any)
	if done.Runs[0].Status != "completed" || len(done.Items) != 1 || done.Items[0].EvidenceKey != f.evidenceKey || receipt["deferredKeys"] != float64(1) || receipt["reason"] != "batch_ai_deadline" {
		t.Fatalf("run=%s error=%v receipt=%v items=%d", done.Runs[0].Status, done.Runs[0].Error, receipt, len(done.Items))
	}
}

func TestBatchAIQueueTimeoutReleasesWorker(t *testing.T) {
	ctx := context.Background()
	e, p, clock, s, cmd := timedBatch(t)
	// The probe waits for an unavailable provider slot until ctx.Done().
	clock.offset.Store(int64(89 * time.Second))
	if _, err := e.AcceptObservation(ctx, cmd.ID, cmd.RunID, streamFrame(cmd, 1, "complete", "7000000000000000001")); err != nil {
		t.Fatal(err)
	}
	if !e.WaitForIdle(3 * time.Second) {
		t.Fatal("queue did not drain")
	}
	run, err := e.store.GetRun(ctx, s.Runs[0].ID)
	if err != nil || len(p.calls) != 1 || run.Error == nil || run.Error.Code != "batch_ai_deadline" {
		t.Fatalf("error=%v failure=%v calls=%d", err, run.Error, len(p.calls))
	}
	close(p.release)
	next, err := e.StartPreparedUpdateNow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	command, err := e.ClaimCommand(ctx, next.Runs[0].ID, "bridge-test")
	if err != nil || command == nil {
		t.Fatal("next batch blocked", err)
	}
	if _, err = e.AcceptObservation(ctx, command.ID, command.RunID, streamFrame(command, 1, "complete", "7000000000000000002")); err != nil {
		t.Fatal(err)
	}
	done := waitSession(t, e, next.ID, func(s domain.Session) bool { return s.Status != "running" })
	if done.Status != "completed" || len(p.calls) != 2 {
		t.Fatal(done.Status, len(p.calls))
	}
}

type slowBatchResolver struct{ semanticAcceptanceResolver }

func (r *slowBatchResolver) Resolve(ctx context.Context, _ []domain.SemanticCandidate, _ []domain.SemanticEvent) (domain.SemanticResolution, domain.ModelUsage, time.Duration, error) {
	r.mu.Lock()
	r.calls++
	r.mu.Unlock()
	start := time.Now()
	select {
	case <-ctx.Done():
		return domain.SemanticResolution{}, domain.ModelUsage{}, time.Since(start), ctx.Err()
	case <-time.After(10 * time.Second):
		return domain.SemanticResolution{}, domain.ModelUsage{}, time.Since(start), errors.New("missing context deadline")
	}
}

func TestBatchAISemanticTimeoutStillComposes(t *testing.T) {
	t.Run("slow", func(t *testing.T) { checkSemanticDeadline(t, 82*time.Second, "batch_ai_deadline", true) })
	t.Run("short window", func(t *testing.T) { checkSemanticDeadline(t, 89*time.Second, "insufficient_resolver_time", false) })
	t.Run("already expired", func(t *testing.T) { checkSemanticDeadline(t, 91*time.Second, "batch_ai_deadline", false) })
}

func checkSemanticDeadline(t *testing.T, offset time.Duration, reason string, invoked bool) {
	ctx := context.Background()
	e, _, clock, s, cmd := timedBatch(t)
	resolver := &slowBatchResolver{}
	e.events = eventengine.New(e.store, resolver)
	obs := streamFrame(cmd, 1, "complete", "7000000000000000001", "7000000000000000002")
	fixtures := map[string]semanticAcceptanceFixture{}
	for i, f := range sameLaunchFixtures() {
		b := &obs.Snapshots[0].Blocks[i]
		f.source, f.evidenceKey = obs.Source, b.EvidenceKey
		b.Author, b.Text = f.author, f.text
		fixtures[f.evidenceKey] = f
	}
	provider := semanticAcceptanceProvider{fixtures: fixtures}
	e.provider = &candidateEvaluationProvider{analyze: func(ctx context.Context, r domain.Run, o domain.Observation, k []domain.ReasonedItem) (domain.ReasoningResult, domain.ReasoningTelemetry, error) {
		clock.offset.Store(int64(offset))
		return provider.Analyze(ctx, r, o, k)
	}}
	if _, err := e.AcceptObservation(ctx, cmd.ID, cmd.RunID, obs); err != nil {
		t.Fatal(err)
	}
	if !e.WaitForIdle(9500 * time.Millisecond) {
		t.Fatal("resolver exceeded batch deadline")
	}
	summary, err := e.store.EventResolutionSummary(ctx, s.ID)
	if err != nil || summary == nil || summary.DurationMS > 8500 || summary.TriggerReason != reason || summary.ResolverInvoked != invoked {
		t.Fatalf("resolver=%+v err=%v", summary, err)
	}
	resolver.mu.Lock()
	calls := resolver.calls
	resolver.mu.Unlock()
	if invoked {
		if calls != 1 || summary.Status != "failed" || summary.Error == nil {
			t.Fatalf("calls=%d summary=%+v", calls, summary)
		}
	} else if calls != 0 || summary.Status != "bypassed" || summary.DurationMS != 0 || summary.Error != nil || summary.Provider != "local-index" {
		t.Fatalf("calls=%d summary=%+v", calls, summary)
	}
	usage, err := e.store.SessionModelUsage(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, category := range usage.Categories {
		if category.ID == "semantic_event_resolution" {
			found = true
			if category.InvocationCount != calls || (!invoked && category.Status != "not_invoked") {
				t.Fatalf("calls=%d usage=%+v", calls, category)
			}
		}
	}
	if !found {
		t.Fatal("missing semantic resolution usage")
	}
	done, err := e.store.GetSession(ctx, s.ID)
	if err != nil || done.Status != "completed" || len(done.Items) != 2 {
		t.Fatalf("status=%s items=%d err=%v", done.Status, len(done.Items), err)
	}
	for _, item := range done.Items {
		if item.SemanticEvent == nil || !item.SemanticEvent.Unresolved || item.SemanticEvent.Confidence != 0 {
			t.Fatalf("missing unresolved overlap marker: %+v", item.SemanticEvent)
		}
	}
}
