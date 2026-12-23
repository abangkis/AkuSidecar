package store

import (
	"database/sql"
	"fmt"
	"maps"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Run explicitly against a local ledger. No identifiers or content in output.
func TestXOpportunityReplayHistory(t *testing.T) {
	path := os.Getenv("AKU_X_REPLAY_DB")
	if path == "" {
		t.Skip("set AKU_X_REPLAY_DB for read-only replay")
	}
	since := os.Getenv("AKU_X_REPLAY_SINCE")
	if since != "" {
		stamp, err := time.Parse(time.RFC3339Nano, since)
		if err != nil {
			t.Fatal(err)
		}
		since = stamp.UTC().Format(time.RFC3339Nano)
	}
	s, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	tx, err := s.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	type sample struct{ session, run, start string }
	var samples []sample
	scanX(t, tx, `SELECT s.id,r.id,s.created_at FROM sessions s JOIN runs r ON r.session_id=s.id
 WHERE s.status IN ('completed','partial') AND r.source='x' AND r.status='completed'
 AND json_extract(s.coverage_json,'$.delivery')='prepared'
 AND json_extract(s.coverage_json,'$.recommendationVersion')=?
 AND json_extract(r.coverage_json,'$.acquisitionPlanning.mode')='adapter_v2'
 AND s.created_at>=? ORDER BY s.created_at`, func(rows *sql.Rows) error {
		var v sample
		if err := rows.Scan(&v.session, &v.run, &v.start); err != nil {
			return err
		}
		samples = append(samples, v)
		return nil
	}, domain.RecommendationNew, since)
	type totals struct {
		Queue, Claim, Evaluated, Selected, Unmatched       int
		WaitMS, CaptureMS, WaitOverlapMS, CaptureOverlapMS int64
	}
	stats := map[string]*totals{}
	var valid, follow, yes, no, unknown, unclaimed int
	for _, v := range samples {
		start, err := time.Parse(time.RFC3339Nano, v.start)
		if err != nil {
			t.Fatal(err)
		}
		b := capturebudget.Batch{Start: start}
		if err := budgetCommands(t.Context(), tx, v.session, &b); err != nil {
			t.Fatal(err)
		}
		var signals []*bool
		scanX(t, tx, `SELECT json_type(o.observation_json,'$.coverage.frontier.unseenAhead')
 FROM bridge_commands c LEFT JOIN observations o ON o.command_id=c.id AND o.run_id=c.run_id
 WHERE c.run_id=? AND c.type='collect_visible' ORDER BY c.rowid`, func(rows *sql.Rows) error {
			var kind sql.NullString
			if err := rows.Scan(&kind); err != nil {
				return err
			}
			var signal *bool
			if kind.String == "true" || kind.String == "false" {
				v := kind.String == "true"
				signal = &v
			}
			signals = append(signals, signal)
			return nil
		}, v.run)
		selected := map[string]bool{}
		scanX(t, tx, "SELECT evidence_key,selected FROM candidate_assessments WHERE run_id=?", func(rows *sql.Rows) error {
			var key string
			var chosen bool
			if err := rows.Scan(&key, &chosen); err != nil {
				return err
			}
			selected[key] = chosen
			return nil
		}, v.run)
		var ai []capturebudget.XInterval
		scanX(t, tx, `SELECT created_at,duration_ms FROM reasoning_invocations
 WHERE run_id=? AND phase='candidate_evaluation' AND id NOT GLOB 'adbrief_*'`, func(rows *sql.Rows) error {
			var stamp string
			var ms int64
			if err := rows.Scan(&stamp, &ms); err != nil {
				return err
			}
			end, err := time.Parse(time.RFC3339Nano, stamp)
			if err != nil {
				return err
			}
			ai = append(ai, capturebudget.XInterval{Start: end.Add(-time.Duration(ms) * time.Millisecond), End: end})
			return nil
		}, v.run)
		r := capturebudget.ReplayX(b, signals, selected, ai)
		if r == nil {
			continue
		}
		valid++
		follow += r.FollowUps
		yes += r.Positive
		no += r.Negative
		unknown += r.Unknown
		unclaimed += r.Unclaimed
		for _, d := range r.Decisions {
			key := fmt.Sprintf("%s/%d", d.Policy, d.ReserveMS)
			if stats[key] == nil {
				stats[key] = &totals{}
			}
			c := stats[key]
			if d.Stage == "continue" {
				continue
			}
			if d.Stage == "queue" {
				c.Queue++
			} else {
				c.Claim++
			}
			c.Evaluated += d.Risk.Evaluated
			c.Selected += d.Risk.Selected
			c.Unmatched += d.Risk.Unmatched
			c.WaitMS += d.WaitMS
			c.CaptureMS += d.CaptureMS
			c.WaitOverlapMS += d.WaitOverlapMS
			c.CaptureOverlapMS += d.CaptureOverlapMS
		}
	}
	t.Logf("valid=%d excluded=%d followUps=%d unclaimed=%d positive=%d negative=%d unknown=%d", valid, len(samples)-valid, follow, unclaimed, yes, no, unknown)
	if valid == 0 {
		t.Fatal("no usable batches")
	}
	for _, name := range slices.Sorted(maps.Keys(stats)) {
		t.Logf("%s %+v", name, *stats[name])
	}
}

func scanX(t *testing.T, tx *sql.Tx, query string, visit func(*sql.Rows) error, args ...any) {
	t.Helper()
	rows, err := tx.QueryContext(t.Context(), query, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		if err := visit(rows); err != nil {
			t.Fatal(err)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}
