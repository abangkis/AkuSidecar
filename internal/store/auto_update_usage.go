package store

import (
	"context"
	"strconv"
	"time"
)

type AutoUpdateBudgetUsage struct {
	ActualTotal       int64
	ActualAutomatic   int64
	QuotaTotal        int64
	QuotaAutomatic    int64
	LastManualResetAt string
}

func (s *Store) DailyTokenUsage(ctx context.Context) (total, automatic int64, err error) {
	now := s.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UTC().Format(time.RFC3339Nano)
	query := `
		WITH usage AS (
		  SELECT CASE WHEN i.id GLOB 'adbrief_*' THEN NULL ELSE r.session_id END AS session_id,COALESCE(i.input_tokens,0)+COALESCE(i.output_tokens,0)+COALESCE(i.reasoning_output_tokens,0) AS tokens,i.created_at AS created_at
		  FROM reasoning_invocations i JOIN runs r ON r.id=i.run_id
		  UNION ALL
		  SELECT session_id,COALESCE(input_tokens,0)+COALESCE(output_tokens,0)+COALESCE(reasoning_output_tokens,0),created_at FROM event_resolution_invocations
		  UNION ALL
		  SELECT session_id,COALESCE(input_tokens,0)+COALESCE(output_tokens,0)+COALESCE(reasoning_output_tokens,0),created_at FROM ai_detection_jobs
		)
		SELECT COALESCE(SUM(tokens),0),COALESCE(SUM(CASE WHEN
		  COALESCE(
		    (SELECT json_extract(s.coverage_json,'$.budgetAuthority') FROM sessions s WHERE s.id=usage.session_id),
		    CASE WHEN EXISTS (SELECT 1 FROM auto_update_batches b WHERE b.session_id=usage.session_id) THEN 'automatic' ELSE 'user' END
		  )='automatic'
		  THEN tokens ELSE 0 END),0)
		FROM usage WHERE created_at>=?`
	err = s.db.QueryRowContext(ctx, query, dayStart).Scan(&total, &automatic)
	return
}

func (s *Store) AutoUpdateBudgetUsage(ctx context.Context) (AutoUpdateBudgetUsage, error) {
	total, automatic, err := s.DailyTokenUsage(ctx)
	if err != nil {
		return AutoUpdateBudgetUsage{}, err
	}
	var resetDay, totalBaseline, automaticBaseline, resetAt string
	err = s.db.QueryRowContext(ctx, `
		SELECT
		  COALESCE((SELECT value FROM meta WHERE key='auto_update_budget_reset_day'),''),
		  COALESCE((SELECT value FROM meta WHERE key='auto_update_budget_reset_total'),'0'),
		  COALESCE((SELECT value FROM meta WHERE key='auto_update_budget_reset_automatic'),'0'),
		  COALESCE((SELECT value FROM meta WHERE key='auto_update_budget_reset_at'),'')`).Scan(&resetDay, &totalBaseline, &automaticBaseline, &resetAt)
	if err != nil {
		return AutoUpdateBudgetUsage{}, err
	}
	result := AutoUpdateBudgetUsage{ActualTotal: total, ActualAutomatic: automatic}
	if resetDay == s.Now().Format("2006-01-02") {
		baselineTotal, _ := strconv.ParseInt(totalBaseline, 10, 64)
		baselineAutomatic, _ := strconv.ParseInt(automaticBaseline, 10, 64)
		result.QuotaTotal = maxInt64(total-baselineTotal, 0)
		result.QuotaAutomatic = maxInt64(automatic-baselineAutomatic, 0)
		result.LastManualResetAt = resetAt
	} else {
		result.QuotaTotal = total
		result.QuotaAutomatic = automatic
	}
	return result, nil
}

func (s *Store) ResetAutoUpdateDailyQuota(ctx context.Context) (AutoUpdateBudgetUsage, error) {
	if err := s.requireIdle(ctx); err != nil {
		return AutoUpdateBudgetUsage{}, err
	}
	total, automatic, err := s.DailyTokenUsage(ctx)
	if err != nil {
		return AutoUpdateBudgetUsage{}, err
	}
	now := s.Now()
	values := map[string]string{
		"auto_update_budget_reset_day":       now.Format("2006-01-02"),
		"auto_update_budget_reset_total":     strconv.FormatInt(total, 10),
		"auto_update_budget_reset_automatic": strconv.FormatInt(automatic, 10),
		"auto_update_budget_reset_at":        now.Format(time.RFC3339Nano),
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return AutoUpdateBudgetUsage{}, err
	}
	defer tx.Rollback()
	for key, value := range values {
		if _, err := tx.ExecContext(ctx, `INSERT INTO meta(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value); err != nil {
			return AutoUpdateBudgetUsage{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return AutoUpdateBudgetUsage{}, err
	}
	return AutoUpdateBudgetUsage{ActualTotal: total, ActualAutomatic: automatic, LastManualResetAt: values["auto_update_budget_reset_at"]}, nil
}

func maxInt64(value, minimum int64) int64 {
	if value < minimum {
		return minimum
	}
	return value
}

func (s *Store) EstimatedSessionTokens(ctx context.Context) (int64, error) {
	query := `
		WITH recent AS MATERIALIZED (
		  SELECT id FROM sessions WHERE status IN ('completed','partial')
		  ORDER BY completed_at DESC,id LIMIT 5
		)
		SELECT COALESCE(AVG(
		  COALESCE((SELECT SUM(COALESCE(input_tokens,0)+COALESCE(output_tokens,0)+COALESCE(reasoning_output_tokens,0))
		            FROM reasoning_invocations i JOIN runs r ON r.id=i.run_id WHERE r.session_id=s.id AND i.id NOT GLOB 'adbrief_*'),0)
		  + COALESCE((SELECT SUM(COALESCE(input_tokens,0)+COALESCE(output_tokens,0)+COALESCE(reasoning_output_tokens,0))
		              FROM event_resolution_invocations WHERE session_id=s.id),0)
		  + COALESCE((SELECT SUM(COALESCE(input_tokens,0)+COALESCE(output_tokens,0)+COALESCE(reasoning_output_tokens,0))
		              FROM ai_detection_jobs WHERE session_id=s.id),0)
		),0) FROM recent s`
	var estimate float64
	if err := s.db.QueryRowContext(ctx, query).Scan(&estimate); err != nil {
		return 0, err
	}
	return int64(estimate), nil
}
