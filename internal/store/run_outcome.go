package store

import (
	"context"
	"database/sql"
)

// XDailyAccountCheck describes the startup comparison for this run only.
type XDailyAccountCheck struct {
	ReaderSource string `json:"readerSource"`
	Outcome      string `json:"outcome"`
}

func (s *Store) RecordXDailyAccountCheck(ctx context.Context, runID string, check XDailyAccountCheck) error {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO x_daily_account_checks(run_id,reader_source,outcome)
		SELECT id,?,? FROM runs WHERE id=? AND source='x'
		ON CONFLICT(run_id) DO UPDATE SET reader_source=excluded.reader_source,outcome=excluded.outcome`,
		check.ReaderSource, check.Outcome, runID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

// RunOutcome summarizes retained receipts. A missing receipt cannot establish
// that the corresponding operation never ran.
type RunOutcome struct {
	XDailyAccountCheck *XDailyAccountCheck `json:"xDailyAccountCheck,omitempty"`
	RunID              string              `json:"runId"`
	Status             string              `json:"status"`
	Capture            string              `json:"capture"`
	StoredObservations int                 `json:"storedObservations"`
	SkippedUnchanged   int                 `json:"skippedUnchanged"`
	Evaluation         string              `json:"evaluation"`
	AssessedCandidates int                 `json:"assessedCandidates"`
	SelectedCandidates int                 `json:"selectedCandidates"`
	Timeline           string              `json:"timeline"`
	DeliveredItems     int                 `json:"deliveredItems"`
	FurthestObserved   string              `json:"furthestObserved"`
	FirstFailure       string              `json:"firstFailure"`
}

// Use one SQLite snapshot for the entire readback, including during capture
// retries, selection, batch reveal, or retention cleanup.
const runOutcomeSQL = `
WITH failures AS (
	SELECT completed_at AS at, 'capture' AS boundary, 1 AS priority
	FROM bridge_commands WHERE run_id=?1 AND type='collect_visible' AND status='failed'
	UNION ALL
	SELECT created_at, phase, 2 FROM reasoning_invocations WHERE run_id=?1 AND id NOT GLOB 'adbrief_*' AND status='failed'
	UNION ALL
	SELECT completed_at, CASE WHEN stage IN ('capture','acquisition_planning','candidate_evaluation','reasoning')
		THEN stage ELSE 'run' END, 3 FROM runs WHERE id=?1 AND status='failed'
), timeline AS (
	SELECT t.presented_at, COALESCE(b.state,NULLIF(t.batch_state,''),'unknown') AS visibility
	FROM timeline_items t LEFT JOIN auto_update_batches b ON b.session_id=t.session_id
	WHERE t.run_id=?1 AND NOT EXISTS (
		SELECT 1 FROM semantic_event_reports e WHERE e.timeline_id=t.id AND e.relation='duplicate_report')
)
SELECT r.id, r.status,
	CASE WHEN json_valid(r.error_json) THEN json_extract(r.error_json,'$.code') END,
	CASE WHEN json_valid(r.error_json) THEN json_extract(r.error_json,'$.details.xFeedResult.outcome') END,
	(SELECT COUNT(*) FROM observations WHERE run_id=r.id),
	EXISTS(SELECT 1 FROM reasoning_invocations WHERE run_id=r.id AND phase='acquisition_planning'),
	(SELECT COUNT(*) FROM content_continuity_occurrences c WHERE c.run_id=r.id
		AND c.status='resurfaced_unchanged' AND c.action='fail_fast' AND NOT EXISTS (
			SELECT 1 FROM candidate_assessments a WHERE a.run_id=c.run_id AND a.evidence_key=c.evidence_key)),
	COALESCE((SELECT status FROM reasoning_invocations WHERE run_id=r.id AND id NOT GLOB 'adbrief_*' AND phase='candidate_evaluation'
		ORDER BY rtrim(created_at,'Z') DESC,rowid DESC LIMIT 1),'not_observed'),
	(SELECT COUNT(*) FROM candidate_assessments WHERE run_id=r.id),
	(SELECT COUNT(*) FROM candidate_assessments WHERE run_id=r.id AND selected=1),
	(SELECT COUNT(*) FROM timeline),
	(SELECT COUNT(*) FROM timeline WHERE visibility='visible' AND NULLIF(presented_at,'') IS NOT NULL),
	COALESCE((SELECT boundary FROM failures ORDER BY at IS NULL,rtrim(at,'Z'),priority LIMIT 1),'not_observed'),
	ac.reader_source, ac.outcome,
	r.source='x' AND ((CASE WHEN json_valid(r.coverage_json) THEN json_extract(r.coverage_json,'$.captureLifecycleOwner') END) IS 'native_daily_v1'
		OR EXISTS (SELECT 1 FROM meta m WHERE m.key='manual_pilot_session_v1:'||r.session_id
			AND json_extract(m.value,'$.runScoped')=1 AND json_extract(m.value,'$.runId')=r.id))
FROM runs r LEFT JOIN x_daily_account_checks ac ON ac.run_id=r.id WHERE r.id=?1`

func (s *Store) RunOutcome(ctx context.Context, runID string) (RunOutcome, error) {
	var result RunOutcome
	var code, captureOutcome *string
	var readerSource, accountOutcome *string
	var dailyX bool
	var timelineRows int
	var planningObserved bool
	err := s.db.QueryRowContext(ctx, runOutcomeSQL, runID).Scan(&result.RunID, &result.Status,
		&code, &captureOutcome, &result.StoredObservations, &planningObserved, &result.SkippedUnchanged, &result.Evaluation,
		&result.AssessedCandidates, &result.SelectedCandidates, &timelineRows, &result.DeliveredItems, &result.FirstFailure,
		&readerSource, &accountOutcome, &dailyX)
	if err != nil {
		return RunOutcome{}, err
	}
	if accountOutcome != nil {
		result.XDailyAccountCheck = &XDailyAccountCheck{ReaderSource: *readerSource, Outcome: *accountOutcome}
	} else if dailyX {
		result.XDailyAccountCheck = &XDailyAccountCheck{ReaderSource: "unknown", Outcome: "unverified"}
	}
	result.Capture = "not_observed"
	if result.StoredObservations > 0 {
		result.Capture = "observations_stored"
	}
	if code != nil {
		switch *code {
		case "headless_navigation_failed":
			result.Capture = "navigation_failed"
		case "headless_empty_unverified", "headless_empty_verified":
			result.Capture = "unverified"
			if captureOutcome != nil {
				switch *captureOutcome {
				case "candidates_rejected", "document_not_ready":
					result.Capture = *captureOutcome
				case "verified_empty":
					if *code == "headless_empty_verified" {
						result.Capture = "verified_empty"
					}
				}
			}
		}
	}
	if result.Evaluation == "not_observed" && result.AssessedCandidates > 0 {
		result.Evaluation = "assessments_stored"
	}
	switch {
	case result.DeliveredItems > 0:
		result.Timeline = "delivered"
	case timelineRows > 0:
		result.Timeline = "stored_without_delivery_receipt"
	default:
		result.Timeline = "not_observed"
	}
	// Pipeline position is independent of time: a failed attempt can precede
	// successful delivery by a retry on the same run.
	switch {
	case result.DeliveredItems > 0:
		result.FurthestObserved = "timeline_delivered"
	case timelineRows > 0:
		result.FurthestObserved = "timeline_stored"
	case result.AssessedCandidates > 0:
		result.FurthestObserved = "assessments_stored"
	case result.Evaluation != "not_observed":
		result.FurthestObserved = "candidate_evaluation"
	case result.SkippedUnchanged > 0:
		result.FurthestObserved = "continuity_skip"
	case planningObserved || result.FirstFailure == "acquisition_planning":
		result.FurthestObserved = "acquisition_planning"
	case result.StoredObservations > 0:
		result.FurthestObserved = "observations_stored"
	case result.Capture != "not_observed" || result.FirstFailure == "capture":
		result.FurthestObserved = "capture"
	default:
		result.FurthestObserved = "not_observed"
	}
	return result, nil
}
