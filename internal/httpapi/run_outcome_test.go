package httpapi

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/store"
)

func TestInboxRunOutcomeXDailyAccountCheck(t *testing.T) {
	f := newSessionUpdatesFixture(t)
	f.seed(t, "daily", "completed", false)
	const run = "daily-run"
	f.exec(t, `INSERT INTO runs(id,session_id,source,ordinal,status,stage,created_at,coverage_json)
		VALUES(?,'daily','x',0,'completed','completed','now','{"captureLifecycleOwner":"native_daily_v1","xDailyAccountCheck":{"readerSource":"main","outcome":"matched"}}')`, run)
	read := func(want store.XDailyAccountCheck) {
		t.Helper()
		w := f.serve(sessionUpdatesRequest("GET", "/api/inbox/runs/"+run+"/trace?view=outcome", ""), true)
		var got store.RunOutcome
		if err := json.Unmarshal(f.json(t, w, 200)["outcome"], &got); err != nil || got.XDailyAccountCheck == nil || *got.XDailyAccountCheck != want {
			t.Fatalf("check = %+v, want %+v (err %v)", got.XDailyAccountCheck, want, err)
		}
	}
	read(store.XDailyAccountCheck{ReaderSource: "unknown", Outcome: "unverified"})
	for _, check := range []store.XDailyAccountCheck{
		{ReaderSource: "main", Outcome: "matched"},
		{ReaderSource: "dedicated", Outcome: "mismatched"},
	} {
		if err := f.s.store.RecordXDailyAccountCheck(context.Background(), run, check); err != nil {
			t.Fatal(err)
		}
		read(check)
	}
	private := store.XDailyAccountCheck{ReaderSource: "main", Outcome: "PRIVATE"}
	if err := f.s.store.RecordXDailyAccountCheck(context.Background(), run, private); err == nil {
		t.Fatal("stored arbitrary diagnostic text")
	}
	read(store.XDailyAccountCheck{ReaderSource: "dedicated", Outcome: "mismatched"})
}

func TestInboxRunOutcomeReceipts(t *testing.T) {
	f := newSessionUpdatesFixture(t)
	const run = "b1-run"
	const endpoint = "/api/inbox/runs/" + run + "/trace?view=outcome"
	f.seed(t, "b1", "running", false)
	f.exec(t, `INSERT INTO runs(id,session_id,source,ordinal,status,stage,created_at)
		VALUES(?,'b1','x',0,'waiting_for_bridge','capture','2026-12-01T00:00:00Z')`, run)
	want := store.RunOutcome{RunID: run, Status: "waiting_for_bridge", Capture: "not_observed",
		Evaluation: "not_observed", Timeline: "not_observed", FurthestObserved: "not_observed", FirstFailure: "not_observed"}
	check := func() {
		t.Helper()
		w := f.serve(sessionUpdatesRequest("GET", endpoint, ""), true)
		fields := f.json(t, w, 200)
		if strings.Contains(w.Body.String(), "PRIVATE") || len(fields) != 1 {
			t.Fatalf("unexpected diagnostic payload: %s", w.Body)
		}
		var got store.RunOutcome
		if err := json.Unmarshal(fields["outcome"], &got); err != nil || got != want {
			t.Fatalf("got %+v, want %+v: %v", got, want, err)
		}
	}
	// Receipts from another run cannot fill gaps in this one.
	f.seed(t, "other", "completed", true)
	f.exec(t, "UPDATE timeline_items SET presented_at='now',batch_state='visible' WHERE run_id='other-run'")
	check()
	f.exec(t, `INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at)
		VALUES('command',?,'collect_visible','completed','{}','2026-12-01T00:01:00Z')`, run)
	f.exec(t, `INSERT INTO observations(id,run_id,command_id,source,observation_json,captured_at,created_at)
		VALUES('obs',?,'command','x','{"text":"PRIVATE post","url":"https://PRIVATE.test"}','now','now')`, run)
	want.Capture, want.StoredObservations = "observations_stored", 1
	want.FurthestObserved = "observations_stored"
	check()
	f.exec(t, `INSERT INTO content_continuity_occurrences(run_id,evidence_key,status,action,observed_at,reason)
		VALUES(?,'PRIVATE-key','resurfaced_unchanged','fail_fast','now','PRIVATE account')`, run)
	want.SkippedUnchanged = 1
	want.FurthestObserved = "continuity_skip"
	check()
	f.exec(t, `INSERT INTO reasoning_invocations(id,run_id,phase,provider,model,effort,duration_ms,status,created_at)
		VALUES('inv',?,'candidate_evaluation','PRIVATE','model','',1,'failed','2026-12-01T00:02:00Z')`, run)
	f.exec(t, `UPDATE runs SET status='failed',stage='reasoning',completed_at='2026-12-01T00:02:01Z',
		error_json='{"message":"PRIVATE error"}' WHERE id=?`, run)
	want.Status, want.Evaluation, want.FirstFailure = "failed", "failed", "candidate_evaluation"
	want.FurthestObserved = "candidate_evaluation"
	check()
	// A later successful attempt may deliver an item without erasing the first failure.
	f.exec(t, `INSERT INTO reasoning_invocations(id,run_id,phase,provider,model,effort,duration_ms,status,created_at)
		VALUES('retry',?,'candidate_evaluation','PRIVATE','model','',1,'completed','2026-12-01T00:03:00Z')`, run)
	f.exec(t, `UPDATE runs SET status='completed',stage='completed',error_json=NULL WHERE id=?`, run)
	f.exec(t, `INSERT INTO candidate_assessments(run_id,evidence_key,source,assessment_json,base_score,preference_score,final_score,selected,created_at)
		VALUES(?,'PRIVATE-key','x','{}',1,0,1,1,'now')`, run)
	f.exec(t, `INSERT INTO timeline_items(id,session_id,run_id,source,evidence_key,rank,item_json,assessment_json,batch_state,created_at)
		VALUES('item','b1',?,'x','PRIVATE-key',0,'{}','{}','prepared','now')`, run)
	want.Status, want.Evaluation, want.Timeline = "completed", "completed", "stored_without_delivery_receipt"
	want.AssessedCandidates, want.SelectedCandidates, want.SkippedUnchanged = 1, 1, 0
	want.FurthestObserved = "timeline_stored"
	check()
	f.exec(t, `UPDATE timeline_items SET presented_at='2026-12-01T00:04:00Z',batch_state='visible' WHERE id='item'`)
	want.Timeline, want.DeliveredItems = "delivered", 1
	want.FurthestObserved = "timeline_delivered"
	check()
	f.error(t, f.serve(sessionUpdatesRequest("GET", "/api/inbox/runs/missing/trace?view=outcome", ""), true),
		404, "not_found", "run")
}

func TestInboxRunOutcomeUnverifiedCapture(t *testing.T) {
	f := newSessionUpdatesFixture(t)
	f.seed(t, "empty", "failed", false)
	f.exec(t, `INSERT INTO runs(id,session_id,source,ordinal,status,stage,created_at,completed_at,error_json)
		VALUES('empty-run','empty','x',0,'failed','capture','2026-12-01T00:00:00Z','2026-12-01T00:01:00Z',
		'{"code":"headless_empty_unverified","message":"PRIVATE","details":{"xFeedResult":{"outcome":"unverified"}}}')`)
	w := f.serve(sessionUpdatesRequest("GET", "/api/inbox/runs/empty-run/trace?view=outcome", ""), true)
	var got store.RunOutcome
	if err := json.Unmarshal(f.json(t, w, 200)["outcome"], &got); err != nil {
		t.Fatal(err)
	}
	if got.Capture != "unverified" || got.Evaluation != "not_observed" || got.Timeline != "not_observed" ||
		got.FirstFailure != "capture" || got.FurthestObserved != "capture" || got.StoredObservations != 0 || strings.Contains(w.Body.String(), "PRIVATE") {
		t.Fatalf("unexpected zero-result projection: %s", w.Body)
	}
}
