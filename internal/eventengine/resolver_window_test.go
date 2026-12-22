package eventengine

import (
	"context"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/store"
)

func TestResolverWindow(t *testing.T) {
	now := time.Unix(1700000000, 0)
	for _, tc := range []struct {
		guarded  bool
		deadline time.Time
		skip     bool
	}{
		{true, time.Time{}, false},
		{false, now.Add(time.Second), false},
		{true, now.Add(7*time.Second - time.Nanosecond), true},
		{true, now.Add(7 * time.Second), false},
		{true, now.Add(8 * time.Second), false},
	} {
		if skipResolver(tc.guarded, tc.deadline, now) != tc.skip {
			t.Fatal(tc)
		}
	}
}

func TestResolverWindowReplay(t *testing.T) {
	fixture := replayFixtureReader{sessions: []store.SemanticReplaySession{
		{InvocationStatus: "bypassed", TriggerReason: "insufficient_resolver_time"},
		{InvocationStatus: "completed", TriggerReason: "batch_ai_deadline"},
		{InvocationStatus: "failed", TriggerReason: "batch_ai_deadline", ResolverInvoked: true},
		{InvocationStatus: "completed", TriggerReason: "exact_source_replays"},
	}}
	report, err := AnalyzeSemanticReplay(context.Background(), fixture, 10)
	if err != nil {
		t.Fatal(err)
	}
	c := report.Classification
	if c.ResolverTimeSkips != 2 || c.ObservedLocalBypassSessions != 1 || c.CounterfactualReviewCandidateSessions != 0 {
		t.Fatal(c)
	}
}
