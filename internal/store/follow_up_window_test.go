package store

import (
	"context"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/batchbehavior"
	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestXFollowUpCumulativeLimits(t *testing.T) {
	start := time.Unix(1000, 0)
	now := start.Add(20 * time.Second)
	b := capturebudget.Batch{Start: start, Sources: []string{"x"}, DailyLeft: 100000, AutomaticLeft: 100000}
	g := capturebudget.Offer("fixture", "x", start)
	g.Browser = 15000
	check := func(used int64, keys int, want string) {
		t.Helper()
		payload := map[string]any{"adapterGrant": g, "adapterDelivery": capturebudget.Delivery{Seq: 2, Stream: true, UsedMS: used, UsedKeys: keys}}
		w, err := projectFollowUp(b, domain.SourceX, batchbehavior.Decision{NotBefore: now.Add(8 * time.Second)}, now, payload)
		if err != nil || w.Stop != want || w.WaitMS != 8000 {
			t.Fatalf("%+v %v, want %q", w, err, want)
		}
	}
	check(10000, 1, "")
	check(10001, 1, "insufficient_capture_window")
	check(10000, g.Keys, "key_limit")
	b.Commands = []capturebudget.Command{{Source: "x", Claimed: start, End: start.Add(10001 * time.Millisecond)}}
	check(9000, 1, "insufficient_capture_window")
}

func TestXPeerWindowBeforeQueue(t *testing.T) {
	ctx := context.Background()
	start := time.Now().UTC().Truncate(time.Second)
	clock := &mutableStoreClock{now: start}
	s := openTestStoreWithClock(t, clock)
	settings, err := s.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.ActiveSources = []domain.Source{domain.SourceLinkedIn, domain.SourceX}
	session, err := s.CreateUpdateSession(ctx, "fixture", settings, domain.UpdatePolicy{
		Trigger: domain.UpdateTriggerScheduler, Delivery: domain.UpdateDeliveryPrepared, BudgetAuthority: domain.BudgetAuthorityAutomatic,
		CaptureBudgetStart: &domain.CaptureBudgetStart{DailyLeft: 100000, AutomaticLeft: 100000},
	})
	if err != nil {
		t.Fatal(err)
	}
	ids := map[domain.Source]string{}
	for _, r := range session.Runs {
		ids[r.Source] = r.ID
	}
	at := func(ms int) string { return start.Add(time.Duration(ms) * time.Millisecond).Format(time.RFC3339Nano) }
	// 34 seconds spent, 11 left. A queued LinkedIn repeat can start
	// first and previously needed at least 6.4 seconds.
	add := func(id string, source domain.Source, from, to int) {
		t.Helper()
		_, err := s.db.ExecContext(ctx, `INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at,claimed_at,completed_at)
 VALUES(?,?,'collect_visible','completed','{}',?,?,?)`, id, ids[source], at(from), at(from), at(to))
		if err != nil {
			t.Fatal(err)
		}
	}
	add("l1", domain.SourceLinkedIn, 0, 7600)
	add("x1", domain.SourceX, 8000, 20000)
	add("l2", domain.SourceLinkedIn, 21000, 27400)
	add("x2", domain.SourceX, 29000, 37000)
	payload := func(source domain.Source, used int64) map[string]any {
		return map[string]any{"adapterGrant": capturebudget.Offer("g", string(source), start),
			"adapterDelivery": capturebudget.Delivery{Seq: 3, Stream: true, UsedMS: used, UsedKeys: 4}}
	}
	clock.now = start.Add(28 * time.Second)
	peer, err := s.StartRun(ctx, ids[domain.SourceLinkedIn], payload(domain.SourceLinkedIn, 14000))
	if err != nil {
		t.Fatal(err)
	}
	clock.now = start.Add(37 * time.Second)
	policy := batchbehavior.Policy{Enabled: true, Interval: 8 * time.Second}
	check := func(reason string, estimate int64) {
		t.Helper()
		w, err := s.FollowUpWindow(ctx, ids[domain.SourceX], domain.SourceX, policy, payload(domain.SourceX, 20000))
		if err != nil || w.Stop != reason || w.PeerEstimateMS != estimate {
			t.Fatalf("window=%+v err=%v want=%q", w, err, reason)
		}
	}
	check("x_peer_window_estimate", 6400)
	// The peer cannot use the estimated 6.4 s when only 6 s remain
	// under its own cumulative grant. Leave the decision to dispatch.
	if _, err = s.db.ExecContext(ctx, `UPDATE bridge_commands SET payload_json=json_set(payload_json,'$.adapterGrant.browserMs',20000) WHERE id=? AND status='queued'`, peer.ID); err != nil {
		t.Fatal(err)
	}
	check("", 0)
	if _, err = s.db.ExecContext(ctx, `UPDATE bridge_commands SET payload_json=json_set(payload_json,'$.adapterGrant.browserMs',45000) WHERE id=? AND status='queued'`, peer.ID); err != nil {
		t.Fatal(err)
	}
	// With no pacing delay X can go first. Forecasting does not reserve
	// either grant or rewrite the peer's command.
	policy.Enabled = false
	check("", 0)
	policy.Enabled = true
	// A peer that has already started must only be charged for elapsed time.
	if _, err = s.db.ExecContext(ctx, `UPDATE bridge_commands SET status='claimed',claimed_at=? WHERE id=? AND status='queued'`, at(37000), peer.ID); err != nil {
		t.Fatal(err)
	}
	clock.now = start.Add(43 * time.Second)
	check("", 0)
	clock.now = start.Add(43001 * time.Millisecond)
	check("insufficient_capture_window", 0)
	if _, err = s.db.ExecContext(ctx, `UPDATE bridge_commands SET status='completed',completed_at=? WHERE id=? AND status='claimed'`, at(44000), peer.ID); err != nil {
		t.Fatal(err)
	}
	clock.now = start.Add(44 * time.Second)
	check("insufficient_capture_window", 0)
}

func TestXPeerCostRequiresHistory(t *testing.T) {
	now := time.Unix(2000, 0)
	b := capturebudget.Batch{Commands: []capturebudget.Command{
		{Source: "linkedin", Status: "completed", Claimed: now.Add(-12 * time.Second), End: now.Add(-6 * time.Second)},
		{Source: "linkedin", Status: "queued", Queued: now.Add(-time.Second)},
	}}
	if _, left, estimate := xPeerCost(b, now); left != 39000 || estimate != 0 {
		t.Fatal(left, estimate)
	}
	b.Commands = append(b.Commands, capturebudget.Command{Source: "instagram", Status: "claimed", Claimed: now.Add(-3 * time.Second)})
	if _, left, estimate := xPeerCost(b, now); left != 36000 || estimate != 0 {
		t.Fatal(left, estimate)
	}
}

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
