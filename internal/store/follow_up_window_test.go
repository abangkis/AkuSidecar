package store

import (
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/batchbehavior"
	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestFollowUpWindow(t *testing.T) {
	start := time.Unix(1000, 0)
	b := capturebudget.Batch{Start: start, Sources: []string{"x"}, DailyLeft: 100000, AutomaticLeft: 100000}
	payload := map[string]any{"scrolls": 2, "scrollSettleMs": 1400, "continuation": map[string]any{"settleMs": 900}}
	policy := batchbehavior.Policy{Enabled: true, Interval: 8 * time.Second, Jitter: 3 * time.Second}
	now := start.Add(79 * time.Second)
	decision := policy.Decide(now, false, []batchbehavior.Completion{{At: now}}, func(string) float64 { return 1 })
	check := func(stop string, wait int64) {
		t.Helper()
		w, err := projectFollowUp(b, domain.SourceX, decision, now, payload)
		if err != nil || w.WaitMS != wait || w.Stop != stop || w.MinimumMS != 5000 {
			t.Fatalf("window %+v err=%v", w, err)
		}
	}
	check("", 11000)
	decision.NotBefore = decision.NotBefore.Add(time.Millisecond)
	check("insufficient_capture_window", 11001)
	decision.NotBefore = now.Add(-time.Second)
	check("", 0)
	// Forty seconds of browser work leave exactly five seconds. The queue
	// delay is not charged again against that pool.
	b.Commands = []capturebudget.Command{{Source: "x", Queued: start, Claimed: start, End: start.Add(40 * time.Second)}}
	decision.NotBefore = now.Add(8 * time.Second)
	check("", 8000)
	b.Commands[0].End = b.Commands[0].End.Add(time.Millisecond)
	check("insufficient_capture_window", 8000)
	b.Commands = nil
	b.Reasoning = 75000
	check("source_limit", 8000)
	payload["scrolls"] = 4
	if minimumFollowUpMS(domain.SourceX, payload) != 7500 {
		t.Fatal("settle costs not counted")
	}
}
