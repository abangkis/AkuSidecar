package store

import (
	"context"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestShadowReadsActualClaimOrderAndVersionedReceipts(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := s.db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Date(2026, 12, 29, 3, 0, 0, 0, time.UTC)
	at := func(sec int) string { return start.Add(time.Duration(sec) * time.Second).Format(time.RFC3339Nano) }
	const coverage = `{"delivery":"prepared","sourceWaitMode":"progressive_wait","trigger":"scheduler",
 "captureBudgetStart":{"dailyLeft":100000,"automaticLeft":100000},
 "captureBudgetShadow":{"profiles":[{"decisions":[{"source":"x","commandStatus":"completed","usedMs":5000,"usedKeys":3},{"source":"instagram","commandStatus":"completed","usedMs":4000,"usedKeys":1}]}]}}`
	exec(`INSERT INTO sessions(id,intent,status,max_items_per_source,max_items_total,coverage_json,created_at,completed_at)
 VALUES('f','fixture','completed',3,5,?,?,?)`, coverage, at(0), at(30))
	for i, src := range []domain.Source{"instagram", "x"} {
		desc, _ := domain.SourceByID(src)
		exec(`INSERT INTO runs(id,session_id,source,ordinal,status,stage,created_at,completed_at,coverage_json)
 VALUES(?,'f',?,?,'completed','completed',?,?,json_object('adapterVersion',?,'sourceReadinessState','feed_ready'))`, src, src, i, at(0), at(24), desc.AdapterVersion)
		exec(`INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at,claimed_at,completed_at)
 VALUES(?,?,'collect_visible','completed','{"captureCollector":{"version":1,"backend":"bridge"},"adapterGrant":{"version":2},"adapterDelivery":{"seq":1}}',?,?,?)`, src, src, at(0), at(10-9*i), at(14-8*i))
	}
	exec("PRAGMA query_only=ON")
	rows, err := s.RecentCaptureOutcomes(ctx, 8)
	if err != nil || len(rows) != 1 {
		t.Fatal(rows, err)
	}
	b := rows[0]
	if !b.Compatible || !b.CompleteReceipt || b.Actual != "x" || b.Order[0] != "instagram" || b.Captures != 2 || b.BySource["x"].Keys != 3 || b.ElapsedMS != 30000 {
		t.Fatal(b)
	}
	p, err := s.CaptureProfiles(ctx, start.Add(time.Minute))
	if err != nil || p["x"].PeakKeys != 3 || p["instagram"].PeakKeys != 1 {
		t.Fatal(p, err)
	}
	exec("PRAGMA query_only=OFF")
	exec(`UPDATE runs SET coverage_json=json_set(coverage_json,'$.adapterVersion','legacy') WHERE source='x'`)
	rows, err = s.RecentCaptureOutcomes(ctx, 1)
	if err != nil || len(rows) != 1 || rows[0].Compatible {
		t.Fatal(rows, err)
	}
}
