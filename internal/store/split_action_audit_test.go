package store

import (
	"context"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestFirstOpenTiming(t *testing.T) {
	for _, mode := range []string{"tab", "window"} {
		r := ReaderContentAudit{Route: "bridge", Mode: mode, State: "hidden", Reason: "hidden", Retry: "none", WaitMS: 900, FirstVisibleMS: -1, FirstReadyMS: -1, TimingStop: "hidden"}
		if !r.validTiming() {
			t.Fatal("missing first-open hidden measurement", mode)
		}
		r.State, r.TimingStop, r.FirstVisibleMS, r.FirstReadyMS = "ready", "ready", 300, 600
		if !r.validTiming() {
			t.Fatal("missing first-open ready measurement", mode)
		}
	}
}

func TestSplitActionAuditReaderUpgradeAndRetention(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "reader.db")
	open := func() *Store {
		s, err := Open(path, domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := open()
	row := SplitActionAudit{ActionID: "split_old", ActionType: "open_native_post", Phase: "result", Outcome: "accepted", OccurredAt: "2026-12-15T01:00:00Z"}
	if err := s.RecordSplitActionAudit(ctx, row); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("DROP TABLE reader_timing_audit; DROP TABLE reader_visibility_audit; DROP TABLE reader_content_audit"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = open()
	defer s.Close()
	r := ReaderContentAudit{Source: "instagram", Route: "bridge", Collection: "idle", Mode: "tab", State: "unverified", Reason: "card_only", Retry: "skipped", WaitMS: 10000}
	row.ActionID = "split_new"
	r.FirstHiddenMS, r.HiddenSamples, r.Recovered = 305, 2, true
	row.OccurredAt = "2026-12-15T01:00:01Z"
	row.Reader = &r
	if err := s.RecordSplitActionAudit(ctx, row); err != nil {
		t.Fatal(err)
	}
	bad := r
	bad.Reason = "PRIVATE"
	row.Reader = &bad
	row.ActionID = "split_bad"
	row.OccurredAt = "2026-12-15T01:00:02Z"
	if err := s.RecordSplitActionAudit(ctx, row); err != nil {
		t.Fatal(err)
	}
	got, err := s.ReadSplitActionAudit(ctx, "", 10)
	if err != nil || len(got) != 3 || got[0].Reader != nil || got[1].Reader == nil || *got[1].Reader != r || got[2].Reader != nil {
		t.Fatalf("readback: %+v %v", got, err)
	}
	var count int
	if err := s.db.QueryRow("SELECT count(*) FROM reader_content_audit").Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	if _, err := s.db.Exec("DELETE FROM split_action_audit WHERE action_id='split_new'"); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow("SELECT count(*) FROM reader_content_audit").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	if err := s.db.QueryRow("SELECT count(*) FROM reader_visibility_audit").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

func TestSplitActionAuditTimingValidationAndRetention(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "timing.db"), domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	base := ReaderContentAudit{Source: "x", Route: "bridge", Collection: "idle", Mode: "reuse", State: "unverified", Reason: "loading", Retry: "none", WaitMS: 10000, FirstVisibleMS: 0, FirstReadyMS: -1, TimingStop: "deadline"}
	for i, change := range []func(*ReaderContentAudit){
		func(r *ReaderContentAudit) {},
		func(r *ReaderContentAudit) { r.TimingStop = "PRIVATE" },
		func(r *ReaderContentAudit) { r.FirstVisibleMS = 10001 },
		func(r *ReaderContentAudit) { r.FirstReadyMS = 500 },
		func(r *ReaderContentAudit) {
			r.State = "ready"
			r.TimingStop = "ready"
			r.FirstVisibleMS = 1200
			r.FirstReadyMS = 600
		},
	} {
		r := base
		change(&r)
		if err := s.RecordSplitActionAudit(ctx, SplitActionAudit{ActionID: "split_timing" + strconv.Itoa(i), ActionType: "open_native_post", Phase: "result", Outcome: "accepted", Reader: &r}); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := s.ReadSplitActionAudit(ctx, "", 10)
	if err != nil || len(rows) != 5 {
		t.Fatal(err, rows)
	}
	for _, row := range rows {
		if row.Reader == nil {
			t.Fatal("optional timing discarded valid base")
		}
		if row.ActionID == "split_timing0" {
			if *row.Reader != base {
				t.Fatal(row.Reader)
			}
		} else if row.Reader.TimingStop != "" {
			t.Fatal("invalid timing persisted")
		}
	}
	if _, err := s.db.Exec("DELETE FROM split_action_audit"); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := s.db.QueryRow("SELECT count(*) FROM reader_timing_audit").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

func TestSplitActionAuditIsWhitelistedBoundedAndQueryable(t *testing.T) {
	ctx := context.Background()
	state, err := Open(filepath.Join(t.TempDir(), "split-action-audit.db"), domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = state.Close() })

	columns := []string{}
	rows, err := state.db.QueryContext(ctx, `SELECT name FROM pragma_table_info('split_action_audit') ORDER BY cid`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		columns = append(columns, name)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	wantColumns := []string{"action_id", "action_type", "phase", "outcome", "occurred_at"}
	if len(columns) != len(wantColumns) {
		t.Fatalf("audit columns=%v", columns)
	}
	for i := range columns {
		if columns[i] != wantColumns[i] {
			t.Fatalf("audit columns=%v", columns)
		}
	}

	base := time.Date(2026, 9, 23, 0, 0, 0, 0, time.UTC)
	for i := 0; i < splitActionAuditLimit+8; i++ {
		value := SplitActionAudit{
			ActionID: "split_action_" + strconv.Itoa(i), ActionType: "open_native_post",
			Phase: "claimed", Outcome: "accepted", OccurredAt: base.Add(time.Duration(i) * time.Second).Format(time.RFC3339Nano),
		}
		if err := state.RecordSplitActionAudit(ctx, value); err != nil {
			t.Fatalf("record %d: %v", i, err)
		}
	}
	var count int
	if err := state.db.QueryRowContext(ctx, `SELECT count(*) FROM split_action_audit`).Scan(&count); err != nil || count != splitActionAuditLimit {
		t.Fatalf("retained count=%d err=%v", count, err)
	}
	events, err := state.ReadSplitActionAudit(ctx, base.Add(time.Duration(splitActionAuditLimit+3)*time.Second).Format(time.RFC3339Nano), 8)
	if err != nil || len(events) != 5 {
		t.Fatalf("filtered events=%d err=%v", len(events), err)
	}
	newestAt, parseErr := time.Parse(time.RFC3339Nano, events[0].OccurredAt)
	if parseErr != nil || !newestAt.Equal(base.Add(time.Duration(splitActionAuditLimit+7)*time.Second)) {
		t.Fatalf("most recent event=%+v", events[0])
	}
	if _, err := state.ReadSplitActionAudit(ctx, "", splitActionAuditLimit+1); err == nil {
		t.Fatal("unbounded query limit accepted")
	}

	for _, invalid := range []SplitActionAudit{
		{ActionID: "split_action_secret/url", ActionType: "open_source", Phase: "queued", Outcome: "accepted"},
		{ActionID: "split_action_safe", ActionType: "unsupported", Phase: "queued", Outcome: "accepted"},
		{ActionID: "split_action_safe", ActionType: "open_source", Phase: "payload", Outcome: "accepted"},
		{ActionID: "split_action_safe", ActionType: "open_source", Phase: "queued", Outcome: "https://secret"},
		{ActionID: "split_action_safe", ActionType: "open_source", Phase: "queued", Outcome: "accepted", OccurredAt: "not-a-timestamp"},
	} {
		if err := state.RecordSplitActionAudit(ctx, invalid); err == nil {
			t.Fatalf("invalid audit row accepted: %+v", invalid)
		}
	}
}

func TestSchema28To29CreatesSplitActionAuditTable(t *testing.T) {
	ctx := context.Background()
	db := lifecycleLegacyDB(t)
	if err := migrateSchema26To27(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := migrateSchema27To28(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := migrateSchema28To29(ctx, db); err != nil {
		t.Fatal(err)
	}
	var version, table string
	if err := db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key='schema_version'`).Scan(&version); err != nil || version != "29" {
		t.Fatalf("schema version=%s err=%v", version, err)
	}
	if err := db.QueryRowContext(ctx, `SELECT name FROM sqlite_master WHERE type='table' AND name='split_action_audit'`).Scan(&table); err != nil || table != "split_action_audit" {
		t.Fatalf("audit table=%s err=%v", table, err)
	}
}
