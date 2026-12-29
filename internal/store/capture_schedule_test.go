package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/batchbehavior"
	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/captureschedule"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestReadOnlyCaptureSchedule(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 12, 29, 3, 0, 0, 0, time.UTC)
	clock := &mutableStoreClock{now: start}
	s := openTestStoreWithClock(t, clock)
	settings, err := s.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.ActiveSources = []domain.Source{domain.SourceInstagram, domain.SourceLinkedIn, domain.SourceX}
	settings.CollectionMode = "browser"
	input := CaptureScheduleInput{
		Policy:        batchbehavior.Policy{Enabled: true, Interval: 9 * time.Second},
		BridgeAllowed: map[domain.Source]bool{"instagram": true, "linkedin": true, "x": true},
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := s.db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	at := func(sec int) string { return start.Add(time.Duration(sec) * time.Second).Format(time.RFC3339Nano) }
	// Seed previous completed batches. LinkedIn historically needs a long AI
	// evaluation and should be recommended before the configured first source.
	for i := 1; i <= captureschedule.MinSamples; i++ {
		id := fmt.Sprintf("batch_%d", i)
		offset := -i * 100
		exec(`INSERT INTO sessions(id,intent,status,max_items_per_source,max_items_total,coverage_json,created_at,completed_at)
         VALUES(?,'fixture','completed',3,5,'{"delivery":"prepared","sourceWaitMode":"progressive_wait","trigger":"scheduler"}',?,?)`, id, at(offset), at(offset+60))
		for j, src := range settings.ActiveSources {
			rid := id + string(src)
			version, _ := domain.SourceByID(src)
			exec(`INSERT INTO runs(id,session_id,source,ordinal,status,stage,created_at,completed_at,coverage_json)
              VALUES(?,?,?,?,'completed','completed',?,?,json_object('adapterVersion',?,'sourceReadinessState','feed_ready'))`, rid, id, src, j, at(offset), at(offset+55), version.AdapterVersion)
			exec(`INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at,claimed_at,completed_at)
              VALUES(?,?,'collect_visible','completed','{"captureCollector":{"version":1,"backend":"bridge"},"adapterGrant":{"version":2},"adapterDelivery":{"seq":1}}',?,?,?)`,
				rid, rid, at(offset), at(offset+10*j), at(offset+10*j+5))
			if src == domain.SourceLinkedIn {
				exec(`INSERT INTO candidate_assessments(run_id,evidence_key,source,assessment_json,base_score,preference_score,final_score,selected,created_at)
                    VALUES(?,'item','linkedin','{}',0,0,0,1,?)`, rid, at(offset+35))
				exec(`INSERT INTO reasoning_invocations(id,run_id,phase,provider,model,effort,duration_ms,status,created_at)
                    VALUES(?,?,'candidate_evaluation','fixture','fixture','high',18000,'completed',?)`, rid, rid, at(offset+35))
			}
		}
	}
	input.Profiles, err = s.CaptureProfiles(ctx, start)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := s.CreateUpdateSession(ctx, "fixture", settings, domain.UpdatePolicy{Trigger: domain.UpdateTriggerScheduler, Delivery: domain.UpdateDeliveryPrepared,
		BudgetAuthority: domain.BudgetAuthorityAutomatic, CaptureBudgetStart: &domain.CaptureBudgetStart{DailyLeft: 100000, AutomaticLeft: 100000}})
	if err != nil {
		t.Fatal(err)
	}
	check := func(src domain.Source, reason string) {
		t.Helper()
		exec("PRAGMA query_only=ON")
		d, err := s.PreviewCaptureSchedule(ctx, sess.ID, input)
		exec("PRAGMA query_only=OFF")
		if err != nil || d.Source != src || d.Reason != reason {
			t.Fatalf("want %q %q, got %+v err %v", src, reason, d, err)
		}
	}
	check("linkedin", "overlap")
	actual, err := s.AdvanceSession(ctx, sess.ID)
	if err != nil || actual.Source != "instagram" {
		t.Fatal("preview changed actual order", actual, err)
	}
	ids := map[domain.Source]string{}
	for _, r := range sess.Runs {
		ids[r.Source] = r.ID
	}
	exec(`UPDATE runs SET status='completed',completed_at=? WHERE id=?`, at(12), ids["linkedin"])
	exec(`INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at,claimed_at,completed_at)
        VALUES('li',?,'collect_visible','completed','{}',?,?,?),('x',?,'collect_visible','completed','{}',?,?,?)`,
		ids["linkedin"], at(0), at(0), at(12), ids["x"], at(12), at(12), at(21))
	clock.now = start.Add(21 * time.Second)
	cmd, err := s.StartRun(ctx, ids["x"], map[string]any{
		"captureCollector": map[string]any{"backend": "bridge", "version": 1},
		"adapterGrant":     capturebudget.Offer("x", "x", start),
		"adapterDelivery":  capturebudget.Delivery{Seq: 2, UsedMS: 9000, UsedKeys: 1}})
	if err != nil {
		t.Fatal(err)
	}
	check("instagram", "fits_gap")
	input.BridgeAllowed["instagram"] = false
	check("", "wait_for_pacing")
	clock.now = start.Add(31 * time.Second)
	check("x", "next_opportunity")
	exec(`INSERT INTO meta(key,value) VALUES(?,'{}')`, xCapturePauseKey)
	check("", "no_eligible_work")
	var state string
	if err = s.db.QueryRowContext(ctx, "SELECT status FROM bridge_commands WHERE id=?", cmd.ID).Scan(&state); err != nil || state != "queued" {
		t.Fatal(state, err)
	}
	exec(`UPDATE sessions SET coverage_json=json_set(coverage_json,'$.sourceWaitMode','full_wait') WHERE id=?`, sess.ID)
	check("", "ineligible_session")
}
