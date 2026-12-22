package store

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestResolverShadowTerminalReceipt(t *testing.T) {
	for _, mode := range []string{"new", "current", "partial", "visible", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			ctx := t.Context()
			s := openTestStore(t)
			settings, err := s.GetSettings(ctx)
			if err != nil {
				t.Fatal(err)
			}
			settings.ActiveSources = []domain.Source{domain.SourceX}
			if mode == "current" {
				if err = s.SetNextRecommendation(ctx, domain.RecommendationCurrent); err != nil {
					t.Fatal(err)
				}
			}
			policy := domain.UpdatePolicy{
				Trigger: domain.UpdateTriggerScheduler, Delivery: domain.UpdateDeliveryPrepared, BudgetAuthority: domain.BudgetAuthorityAutomatic,
				CaptureBudgetStart: &domain.CaptureBudgetStart{DailyLeft: 90000, AutomaticLeft: 60000},
			}
			if mode == "visible" {
				policy = domain.UpdatePolicy{Trigger: domain.UpdateTriggerUser, Delivery: domain.UpdateDeliveryVisible, BudgetAuthority: domain.BudgetAuthorityUser}
			}
			session, err := s.CreateUpdateSession(ctx, "shadow fixture", settings, policy)
			if err != nil {
				t.Fatal(err)
			}
			runs, err := s.listRuns(ctx, session.ID)
			if err != nil || len(runs) != 1 {
				t.Fatalf("runs %d err %v", len(runs), err)
			}
			run := runs[0].ID
			// Switch the next admission. The existing batch retains its pinned version.
			if err = s.SetNextRecommendation(ctx, domain.RecommendationCurrent); err != nil {
				t.Fatal(err)
			}
			start, err := time.Parse(time.RFC3339Nano, session.CreatedAt)
			if err != nil {
				t.Fatal(err)
			}
			at := func(sec int) string { return start.Add(time.Duration(sec) * time.Second).Format(time.RFC3339Nano) }
			exec := func(q string, args ...any) {
				t.Helper()
				if _, err := s.db.ExecContext(ctx, q, args...); err != nil {
					t.Fatal(err)
				}
			}
			for _, c := range []struct {
				id                string
				queue, claim, end int
				key               string
			}{
				{"one", 10, 15, 55, "secret-a"}, {"two", 56, 66, 70, "secret-b"},
			} {
				exec(`INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at,claimed_at,completed_at)
    VALUES(?,?,'collect_visible','completed','{}',?,?,?)`, c.id, run, at(c.queue), at(c.claim), at(c.end))
				exec(`INSERT INTO observations(id,run_id,command_id,source,observation_json,captured_at,created_at)
    VALUES(?,?,?,'x',json_object('snapshots',json_array(json_object('blocks',json_array(json_object('evidenceKey',?))))),?,?)`, c.id, run, c.id, c.key, at(c.end), at(c.end))
			}
			status, runStatus, adapter := "completed", "completed", "adapter_v2"
			if mode == "partial" {
				status, runStatus = "partial", "failed"
			}
			if mode == "legacy" {
				adapter = "model"
			}
			exec(`UPDATE runs SET status=?,coverage_json=json_object('acquisitionPlanning',json_object('mode',?)) WHERE id=?`, runStatus, adapter, run)
			exec(`UPDATE sessions SET status=?,completed_at=? WHERE id=?`, status, at(90), session.ID)
			if mode != "partial" {
				exec(`INSERT INTO candidate_assessments(run_id,evidence_key,source,assessment_json,base_score,preference_score,final_score,selected,created_at)
    VALUES(?,'secret-b','x','{}',0,0,0,1,?)`, run, at(80))
			}
			for range 2 {
				if err = s.RecordCaptureBudgetShadow(ctx, session.ID); err != nil {
					t.Fatal(err)
				}
			}
			after, err := s.GetSessionSummary(ctx, session.ID)
			if err != nil || after.Status != status {
				t.Fatal(err, after.Status)
			}
			raw, err := json.Marshal(after.Coverage["captureBudgetShadow"])
			if err != nil || strings.Contains(string(raw), "secret-") {
				t.Fatal("unexpected receipt", err)
			}
			var receipt capturebudget.Receipt
			if err = json.Unmarshal(raw, &receipt); err != nil {
				t.Fatal(err)
			}
			if mode == "visible" || mode == "current" || mode == "legacy" {
				if receipt.Resolver != nil {
					t.Fatal("policy scope escaped")
				}
				return
			}
			if receipt.Resolver == nil || len(receipt.Resolver.Decisions) != 7 {
				t.Fatalf("missing forecast %s", raw)
			}
			for _, decision := range receipt.Resolver.Decisions {
				if decision.Policy != "combined" {
					continue
				}
				if decision.Stage != "queue" || decision.Sequence != 2 {
					t.Fatal(decision)
				}
				if mode == "partial" {
					if decision.Risk != nil {
						t.Fatal("failed run reported known risk")
					}
				} else if decision.Risk == nil || decision.Risk.Selected != 1 || decision.Risk.Evaluated != 1 {
					t.Fatal(decision)
				}
			}
		})
	}
}

// Optional read-only replay. Count outcomes without logging source identifiers.
func TestResolverShadowReplayHistory(t *testing.T) {
	path := os.Getenv("AKU_RESOLVER_SHADOW_REPLAY_DB")
	if path == "" {
		t.Skip("requires an explicit read-only database")
	}
	s, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := t.Context()
	rows, err := s.db.QueryContext(ctx, `SELECT s.id,s.created_at,coalesce(d.trigger_reason,''),coalesce(d.resolver_invoked,0)
 FROM sessions s JOIN runs r ON r.session_id=s.id
 LEFT JOIN event_resolution_diagnostics d ON d.session_id=s.id
 WHERE s.status IN ('completed','partial') AND r.source='x'
 AND json_extract(s.coverage_json,'$.delivery')='prepared'
 AND json_extract(s.coverage_json,'$.recommendationVersion')=?
 AND json_extract(r.coverage_json,'$.acquisitionPlanning.mode')='adapter_v2'
 ORDER BY s.created_at`, domain.RecommendationNew)
	if err != nil {
		t.Fatal(err)
	}
	type item struct {
		id, start, trigger string
		invoked            bool
	}
	var batches []item
	for rows.Next() {
		var x item
		if err = rows.Scan(&x.id, &x.start, &x.trigger, &x.invoked); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		batches = append(batches, x)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	type counts struct{ Queue, Claim, TimedOut, ExpiredBeforeCall, Evaluated, Selected, Unknown int }
	stats := map[string]*counts{}
	var missing, followUps int
	for _, x := range batches {
		start, err := time.Parse(time.RFC3339Nano, x.start)
		if err != nil {
			t.Fatal(err)
		}
		b := capturebudget.Batch{Start: start}
		if err = budgetCommands(ctx, s.db, x.id, &b); err != nil {
			t.Fatal(err)
		}
		shadow := s.resolverShadow(ctx, x.id, b)
		if shadow == nil {
			missing++
			continue
		}
		followUps += shadow.FollowUps
		for _, d := range shadow.Decisions {
			k := fmt.Sprintf("%s/%d", d.Policy, d.ReserveMS)
			if stats[k] == nil {
				stats[k] = &counts{}
			}
			c := stats[k]
			switch d.Stage {
			case "continue":
				continue
			case "queue":
				c.Queue++
			case "claim":
				c.Claim++
			default:
				t.Fatal("unknown stage")
			}
			if x.trigger == "batch_ai_deadline" {
				if x.invoked {
					c.TimedOut++
				} else {
					c.ExpiredBeforeCall++
				}
			}
			if d.Risk == nil || d.Risk.Unmatched > 0 {
				c.Unknown++
				continue
			}
			c.Evaluated += d.Risk.Evaluated
			c.Selected += d.Risk.Selected
		}
	}
	t.Logf("batches=%d missing=%d followUps=%d", len(batches), missing, followUps)
	for k, v := range stats {
		t.Logf("%s %+v", k, *v)
	}
	if missing > 0 || followUps == 0 {
		t.Fatal("incomplete replay")
	}
}
