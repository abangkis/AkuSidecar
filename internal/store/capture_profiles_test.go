package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestCaptureProfilesSnapshot(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	source, _ := domain.SourceByID(domain.SourceX)
	cutoff := time.Date(2026, 12, 29, 3, 0, 0, 1200, time.UTC)
	at := func(d time.Duration) string { return cutoff.Add(d).Format(time.RFC3339Nano) }
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := s.db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	const coverage = `{"delivery":"prepared","sourceWaitMode":"progressive_wait","trigger":"scheduler"}`
	payload := func(seq int, backend string) string {
		return fmt.Sprintf(`{"captureCollector":{"backend":%q,"version":1},"adapterGrant":{"version":2},"adapterDelivery":{"seq":%d}}`, backend, seq)
	}
	seed := func(id, status, adapter, route string, done string) {
		t.Helper()
		exec(`INSERT INTO sessions(id,intent,status,max_items_per_source,max_items_total,coverage_json,created_at,completed_at)
         VALUES(?,'fixture',?,3,5,?,?,?)`, id, status, coverage, at(-time.Minute), done)
		exec(`INSERT INTO runs(id,session_id,source,ordinal,status,stage,created_at,completed_at,coverage_json)
         VALUES(?,?,'x',0,'completed','completed',?,?,json_object('adapterVersion',?,'sourceReadinessState','feed_ready'))`, id, id, at(-time.Minute), at(-3*time.Second), adapter)
		exec(`INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at,claimed_at,completed_at)
         VALUES(?,?,'collect_visible','completed',?,?,?,?)`, id, id, payload(1, route), at(-time.Minute), at(-48*time.Second), at(-40*time.Second))
	}
	seed("good", "completed", source.AdapterVersion, "bridge", at(-time.Nanosecond))
	seed("partial", "partial", source.AdapterVersion, "bridge", at(-time.Second))
	seed("failure", "failed", "", "bridge", at(-time.Second))
	exec(`UPDATE runs SET status='failed',coverage_json='{}',error_json='{"code":"source_readiness_failed"}' WHERE id='failure'`)
	exec(`UPDATE bridge_commands SET status='failed' WHERE id='failure'`)
	seed("old", "completed", "legacy", "bridge", at(-2*time.Second))
	seed("other", "completed", source.AdapterVersion, "headless", at(-time.Second))
	seed("running", "running", source.AdapterVersion, "bridge", at(-time.Second))
	seed("boundary", "completed", source.AdapterVersion, "bridge", at(0))
	seed("future", "completed", source.AdapterVersion, "bridge", at(time.Nanosecond))
	seed("targeted", "completed", source.AdapterVersion, "bridge", at(-time.Second))
	exec(`UPDATE sessions SET coverage_json=json_set(coverage_json,'$.captureTarget','post') WHERE id='targeted'`)
	exec(`INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at,claimed_at,completed_at)
         VALUES('second','good','collect_visible','completed',?,?,?,?)`, payload(2, "bridge"), at(-40*time.Second), at(-30*time.Second), at(-26*time.Second))
	exec(`INSERT INTO candidate_assessments(run_id,evidence_key,source,assessment_json,base_score,preference_score,final_score,selected,created_at)
         VALUES('good','item','x','{}',0,0,0,0,?)`, at(-3*time.Second))
	for i, phase := range []string{"candidate_evaluation", "candidate_evaluation", "acquisition_planning"} {
		exec(`INSERT INTO reasoning_invocations(id,run_id,phase,provider,model,effort,duration_ms,status,created_at)
          VALUES(?,'good',?,'fixture','fixture','high',?,'completed',?)`, fmt.Sprint(i), phase, 5000*(i+1), at(-4*time.Second))
	}
	// Keep actual provider execution distinct from queue wait and wrapper
	// overhead, including on older rows missing provider execution timing.
	exec("UPDATE reasoning_invocations SET queue_wait_ms=1000 WHERE id='0'")
	exec("UPDATE reasoning_invocations SET provider_execution_ms=8000 WHERE id='1'")
	exec("PRAGMA query_only=ON")
	profiles, err := s.CaptureProfiles(ctx, cutoff)
	if err != nil {
		t.Fatal(err)
	}
	p := profiles[domain.SourceX]
	if p.Completed != 2 || p.WithCandidates != 1 || p.Ready != 2 || p.ReadinessFailed != 1 || p.Failed != 1 ||
		p.WithFollowUp != 1 || p.First.MedianMS != 8000 || p.FollowUp.MedianMS != 4000 ||
		p.Evaluation.Count != 1 || p.Evaluation.MedianMS != 12000 || profiles[domain.SourceInstagram].Status(cutoff) != "empty" {
		t.Fatalf("unexpected profile %+v", p)
	}
	if _, err = s.CaptureProfiles(ctx, time.Time{}); err == nil {
		t.Fatal("missing cutoff accepted")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = s.CaptureProfiles(cancelled, cutoff); err == nil {
		t.Fatal("cancelled query succeeded")
	}
}
