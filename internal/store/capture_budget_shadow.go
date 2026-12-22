package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// RecordCaptureBudgetShadow is best effort and runs after terminal commit.
// Store only bounded decisions and counters, never evidence or command IDs.
func (s *Store) RecordCaptureBudgetShadow(ctx context.Context, id string) error {
	var b capturebudget.Batch
	var start, end string
	err := s.db.QueryRowContext(ctx, `SELECT created_at,completed_at,
 json_extract(coverage_json,'$.captureBudgetStart.dailyLeft'),
 json_extract(coverage_json,'$.captureBudgetStart.automaticLeft')
 FROM sessions WHERE id=? AND completed_at IS NOT NULL
 AND json_extract(coverage_json,'$.delivery')='prepared'
 AND json_type(coverage_json,'$.captureBudgetShadow') IS NULL
 AND json_type(coverage_json,'$.captureBudgetStart')='object'`, id).Scan(&start, &end, &b.DailyLeft, &b.AutomaticLeft)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if b.Start, err = time.Parse(time.RFC3339Nano, start); err != nil {
		return err
	}
	if b.End, err = time.Parse(time.RFC3339Nano, end); err != nil {
		return err
	}
	if err = budgetCommands(ctx, s.db, id, &b); err != nil {
		return err
	}
	err = budgetUsage(ctx, s.db, id, &b)
	if err != nil {
		return err
	}
	receipt, err := capturebudget.Project(b)
	if err != nil {
		return err
	}
	// Never run this projection in adapterBudget or Claim. Even a missing
	// diagnostic must leave the existing budget receipt and delivery intact.
	receipt.Resolver = s.resolverShadow(ctx, id, b)
	raw, err := json.Marshal(receipt)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE sessions SET coverage_json=json_set(coverage_json,'$.captureBudgetShadow',json(?))
 WHERE id=? AND completed_at IS NOT NULL AND json_type(coverage_json,'$.captureBudgetShadow') IS NULL`, string(raw), id)
	return err
}

func (s *Store) resolverShadow(ctx context.Context, id string, b capturebudget.Batch) *capturebudget.ResolverShadow {
	rows, err := s.db.QueryContext(ctx, `SELECT r.status,c.evidence_key,c.selected
 FROM sessions s JOIN runs r ON r.session_id=s.id
 LEFT JOIN candidate_assessments c ON c.run_id=r.id
 WHERE s.id=? AND s.status IN ('completed','partial')
 AND json_extract(s.coverage_json,'$.recommendationVersion')=?
 AND r.source='x' AND json_extract(r.coverage_json,'$.acquisitionPlanning.mode')='adapter_v2'`, id, domain.RecommendationNew)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var status string
	assessments := map[string]bool{}
	for rows.Next() {
		var key sql.NullString
		var selected sql.NullBool
		if err := rows.Scan(&status, &key, &selected); err != nil {
			return nil
		}
		if key.Valid {
			assessments[key.String] = selected.Bool
		}
	}
	if rows.Err() != nil || status == "" {
		return nil
	}
	if status != "completed" {
		assessments = nil
	}
	return capturebudget.ProjectResolver(b, assessments)
}

func budgetUsage(ctx context.Context, q evidenceQueryer, id string, b *capturebudget.Batch) error {
	// Match model_usage.go's non-provider cases for missing counters.
	// Detection and resolution are shared. Do not attribute them to each run.
	return q.QueryRowContext(ctx, `WITH costs(shared,i,o,r,status,provider,model) AS (
 SELECT 0,i.input_tokens,i.output_tokens,i.reasoning_output_tokens,i.status,i.provider,i.model FROM reasoning_invocations i
 JOIN runs ru ON ru.id=i.run_id WHERE ru.session_id=? AND i.id NOT GLOB 'adbrief_*'
 UNION ALL SELECT 1,input_tokens,output_tokens,reasoning_output_tokens,status,provider,model FROM event_resolution_invocations WHERE session_id=?
 UNION ALL SELECT 1,input_tokens,output_tokens,reasoning_output_tokens,status,provider,model FROM ai_detection_jobs WHERE session_id=?)
 SELECT COALESCE(SUM((1-shared)*(COALESCE(i,0)+COALESCE(o,0)+COALESCE(r,0))),0),
 COALESCE(SUM(shared*(COALESCE(i,0)+COALESCE(o,0)+COALESCE(r,0))),0),
 COALESCE(MAX((i IS NULL OR o IS NULL) AND status!='bypassed'
 AND provider!='local-index' AND model NOT IN ('none','local-deterministic')),0) FROM costs`, id, id, id).Scan(&b.Reasoning, &b.Shared, &b.MissingUsage)
}

func budgetCommands(ctx context.Context, q evidenceQueryer, id string, b *capturebudget.Batch) error {
	rows, err := q.QueryContext(ctx, `SELECT r.source,c.id,c.created_at,c.claimed_at,c.completed_at,COALESCE(c.status,''),
 COALESCE(json_extract(c.error_json,'$.code'),''),(
 SELECT json_group_array(DISTINCT json_extract(block.value,'$.evidenceKey'))
 FROM observations o,json_each(o.observation_json,'$.snapshots') snap,json_each(snap.value,'$.blocks') block
 WHERE o.run_id=r.id AND o.command_id=c.id)
 FROM runs r LEFT JOIN bridge_commands c ON c.run_id=r.id AND c.type='collect_visible'
 WHERE r.session_id=? ORDER BY r.ordinal,c.rowid`, id)
	if err != nil {
		return err
	}
	defer rows.Close()
	sources := map[string]bool{}
	for rows.Next() {
		var c capturebudget.Command
		var command, queued, claimed, completed sql.NullString
		var code, keys string
		if err = rows.Scan(&c.Source, &command, &queued, &claimed, &completed, &c.Status, &code, &keys); err != nil {
			return err
		}
		if !sources[c.Source] {
			b.Sources = append(b.Sources, c.Source)
			sources[c.Source] = true
		}
		if !command.Valid {
			continue
		}
		if c.Queued, err = time.Parse(time.RFC3339Nano, queued.String); err != nil {
			return err
		}
		if completed.Valid {
			if c.End, err = time.Parse(time.RFC3339Nano, completed.String); err != nil {
				return err
			}
		}
		switch code {
		case "capture_runtime_changed", "permission_revoked", "capture_spacing", "capture_paused", "owner_generation_mismatch", "challenge_required":
			c.Guard = code
		}
		if claimed.Valid {
			if c.Claimed, err = time.Parse(time.RFC3339Nano, claimed.String); err != nil {
				return err
			}
			if err = json.Unmarshal([]byte(keys), &c.Keys); err != nil {
				return err
			}
		}
		b.Commands = append(b.Commands, c)
	}
	return rows.Err()
}
