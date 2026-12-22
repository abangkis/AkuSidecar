package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func (s *Store) SetSessionPipelineStage(ctx context.Context, sessionID, stage string) error {
	switch stage {
	case "semantic_event_resolution", "timeline_composition", "ai_fast_detection", "finalizing":
	default:
		return fmt.Errorf("invalid session pipeline stage %q", stage)
	}
	coverage := map[string]any{}
	var raw string
	if err := s.db.QueryRowContext(ctx, `SELECT coverage_json FROM sessions WHERE id=? AND status IN ('queued','running')`, sessionID).Scan(&raw); err != nil {
		return err
	}
	decodeJSON(raw, &coverage)
	coverage["pipelineStage"] = stage
	coverage["pipelineStageUpdatedAt"] = domain.Now()
	encoded, err := json.Marshal(coverage)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE sessions SET coverage_json=? WHERE id=? AND status IN ('queued','running')`, string(encoded), sessionID)
	return err
}

func (s *Store) SetRunPipelineStage(ctx context.Context, runID, stage string) error {
	switch stage {
	case "acquisition_planning", "candidate_evaluation":
	default:
		return fmt.Errorf("invalid run pipeline stage %q", stage)
	}
	_, err := s.db.ExecContext(ctx, `UPDATE runs SET stage=? WHERE id=? AND status='reasoning'`, stage, runID)
	return err
}

type ScoredAssessment = domain.ScoredAssessment

// Keep model fields in their existing JSON shape for readers of old and new
// rows. Only the candidate assessment record carries the selection decision.
type storedCandidateAssessment struct {
	domain.CandidateAssessment
	SelectionDecision *domain.SelectionDecision `json:"selectionDecision,omitempty"`
}

func (s *Store) CompleteRun(ctx context.Context, run domain.Run, result domain.ReasoningResult, scored []ScoredAssessment, items []domain.TimelineItem, coverage map[string]any) error {
	return s.completeRun(ctx, run, result, scored, items, coverage, false)
}

// CompleteEvaluatedRun checks the live run inside the publication transaction.
// A cancelled or already completed run cannot accept a late policy result.
func (s *Store) CompleteEvaluatedRun(ctx context.Context, run domain.Run, result domain.ReasoningResult, scored []ScoredAssessment, items []domain.TimelineItem, coverage map[string]any) error {
	return s.completeRun(ctx, run, result, scored, items, coverage, true)
}

func (s *Store) completeRun(ctx context.Context, run domain.Run, result domain.ReasoningResult, scored []ScoredAssessment, items []domain.TimelineItem, coverage map[string]any, requireEvaluation bool) error {
	now := s.Now().UTC().Format(time.RFC3339Nano)
	coverageRaw, _ := json.Marshal(coverage)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var delivery string
	query := `SELECT COALESCE(json_extract(coverage_json,'$.delivery'),'visible') FROM sessions WHERE id=?`
	args := []any{run.SessionID}
	if requireEvaluation {
		query += ` AND status='running' AND EXISTS (SELECT 1 FROM runs WHERE id=? AND session_id=sessions.id AND source=? AND status='reasoning' AND stage='candidate_evaluation')`
		args = append(args, run.ID, run.Source)
	}
	if err := tx.QueryRowContext(ctx, query, args...).Scan(&delivery); err != nil {
		return err
	}
	presentation, presentedAt, batchState := "", any(nil), "preparing"
	if delivery != string(domain.UpdateDeliveryPrepared) {
		presentation, presentedAt, batchState = "prepend", now, "visible"
	}
	byKey := map[string]ScoredAssessment{}
	itemsByKey := map[string]domain.ReasonedItem{}
	for _, item := range result.Items {
		itemsByKey[item.EvidenceKey] = item
	}
	for _, value := range scored {
		byKey[value.Assessment.EvidenceKey] = value
		raw, _ := json.Marshal(storedCandidateAssessment{CandidateAssessment: value.Assessment, SelectionDecision: value.Decision})
		itemRaw, _ := json.Marshal(itemsByKey[value.Assessment.EvidenceKey])
		selected := 0
		if value.Selected {
			selected = 1
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO candidate_assessments(run_id,evidence_key,source,assessment_json,item_json,base_score,preference_score,final_score,selected,created_at) VALUES(?,?,?,?,?,?,?,?,?,?)`, run.ID, value.Assessment.EvidenceKey, run.Source, string(raw), string(itemRaw), value.BaseScore, value.PreferenceScore, value.FinalScore, selected, now); err != nil {
			return err
		}
	}
	for index, item := range items {
		item.Rank = index
		item.CreatedAt = now
		itemRaw, _ := json.Marshal(item.Item)
		assessment := byKey[item.EvidenceKey].Assessment
		assessmentRaw, _ := json.Marshal(assessment)
		itemCoverage, _ := json.Marshal(item.Coverage)
		if _, err = tx.ExecContext(ctx, `INSERT INTO timeline_items(id,session_id,run_id,source,evidence_key,rank,item_json,assessment_json,coverage_json,origin_status,presentation,presented_at,batch_state,created_at) VALUES(?,?,?,?,?,?,?,?,?,'running',?,?,?,?)`, item.ID, item.SessionID, item.RunID, item.Source, item.EvidenceKey, item.Rank, string(itemRaw), string(assessmentRaw), string(itemCoverage), presentation, presentedAt, batchState, now); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM progressive_evaluations WHERE run_id=?", run.ID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE runs SET status='completed',stage='completed',completed_at=?,summary=?,coverage_json=? WHERE id=?`, now, result.Summary, string(coverageRaw), run.ID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) AdvanceSession(ctx context.Context, sessionID string) (*domain.Run, error) {
	runs, err := s.listRuns(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	for _, run := range runs {
		if run.Status == "queued" {
			return &run, nil
		}
	}
	return nil, nil
}

// FinalizeSession publishes a terminal session only after Timeline composition
// and knowledge continuity have committed. Until this method succeeds, a new
// update remains blocked by the still-active session.
func (s *Store) FinalizeSession(ctx context.Context, sessionID string) error {
	settings, err := s.GetSettings(ctx)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var current string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM sessions WHERE id=?`, sessionID).Scan(&current); err != nil {
		return err
	}
	if current == "cancelled" {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,status FROM runs WHERE session_id=?`, sessionID)
	if err != nil {
		return err
	}
	defer rows.Close()
	completed, failed := 0, 0
	for rows.Next() {
		var id, state string
		if err := rows.Scan(&id, &state); err != nil {
			return err
		}
		switch state {
		case "completed":
			completed++
		case "failed", "cancelled":
			failed++
		default:
			return fmt.Errorf("session %s cannot finalize while run %s is %s", sessionID, id, state)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	now := s.Now().UTC().Format(time.RFC3339Nano)
	status := "failed"
	if failed == 0 {
		status = "completed"
	} else if completed > 0 {
		status = "partial"
	}
	if _, err = tx.ExecContext(ctx, `UPDATE sessions SET status=?,active_source=NULL,completed_at=? WHERE id=?`, status, now, sessionID); err != nil {
		return err
	}
	freshHours := settings.PreparedBatchMaxAgeHours
	var highestUrgency float64
	if urgencyErr := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(CAST(json_extract(assessment_json,'$.urgency') AS REAL)),0) FROM timeline_items WHERE session_id=?`, sessionID).Scan(&highestUrgency); urgencyErr != nil {
		return urgencyErr
	}
	switch {
	case highestUrgency >= 0.85:
		freshHours = 2
	case highestUrgency >= 0.75 && freshHours > 4:
		freshHours = 4
	case highestUrgency >= 0.50 && freshHours > 12:
		freshHours = 12
	}
	expiresAt := s.Now().UTC().Add(time.Duration(freshHours) * time.Hour).Format(time.RFC3339Nano)
	if _, err = tx.ExecContext(ctx, `UPDATE auto_update_batches SET state=CASE WHEN EXISTS (SELECT 1 FROM timeline_items t WHERE t.session_id=?) THEN 'prepared' ELSE 'expired' END,prepared_at=?,expires_at=? WHERE session_id=? AND state='preparing'`, sessionID, now, expiresAt, sessionID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `
		UPDATE timeline_items
		SET origin_status=?,presentation=COALESCE(NULLIF(presentation,''),'prepend'),presented_at=COALESCE(NULLIF(presented_at,''),?),batch_state='visible'
		WHERE session_id=? AND NOT EXISTS (
		  SELECT 1 FROM auto_update_batches b WHERE b.session_id=? AND b.state IN ('preparing','prepared','expired')
		)`, status, now, sessionID, sessionID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) CancelSession(ctx context.Context, id string) error {
	for _, source := range []domain.Source{domain.SourceX, domain.SourceInstagram} {
		if value, ok := s.manualPilotClosures.Load(manualScopeID(id, source)); ok {
			value.(*ManualPilotPermit).revoked.Store(true)
		}
	}
	s.manualPilotMu.Lock()
	defer s.manualPilotMu.Unlock()
	for _, source := range []domain.Source{domain.SourceX, domain.SourceInstagram} {
		if p := s.manualPilots[manualScopeID(id, source)]; p != nil {
			p.revoked.Store(true)
		}
	}
	now := domain.Now()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, source := range []domain.Source{domain.SourceX, domain.SourceInstagram} {
		if err := revokeManualPilotSessionTx(ctx, tx, manualScopeID(id, source)); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, `UPDATE sessions SET status='cancelled',active_source=NULL,completed_at=? WHERE id=? AND status IN ('queued','running')`, now, id); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE auto_update_batches SET state='expired'
		WHERE session_id=? AND state='preparing' AND EXISTS (SELECT 1 FROM sessions WHERE id=? AND status='cancelled')`, id, id); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM progressive_evaluations WHERE run_id IN (SELECT id FROM runs WHERE session_id=?)", id); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE runs SET status='cancelled',stage='cancelled',completed_at=? WHERE session_id=? AND status IN ('queued','waiting_for_bridge','reasoning')`, now, id); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE bridge_commands SET status='cancelled',completed_at=? WHERE run_id IN (SELECT id FROM runs WHERE session_id=?) AND status IN ('queued','claimed')`, now, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) RetryFailedRun(ctx context.Context, runID string) (domain.Run, error) {
	run, err := s.GetRun(ctx, runID)
	if err != nil {
		return domain.Run{}, err
	}
	if run.Status != "failed" {
		return domain.Run{}, errors.New("only a failed run can be re-evaluated")
	}
	if expired, err := s.reviewExpired(ctx, run); err != nil {
		return domain.Run{}, err
	} else if expired {
		return domain.Run{}, errReviewExpired
	}
	var observations, evaluations, timeline int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM observations WHERE run_id=?`, runID).Scan(&observations); err != nil {
		return domain.Run{}, err
	}
	if observations == 0 {
		return domain.Run{}, errors.New("failed run has no durable captured evidence to re-evaluate")
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM candidate_assessments WHERE run_id=?`, runID).Scan(&evaluations); err != nil {
		return domain.Run{}, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM timeline_items WHERE run_id=?`, runID).Scan(&timeline); err != nil {
		return domain.Run{}, err
	}
	if evaluations != 0 || timeline != 0 {
		return domain.Run{}, errors.New("failed run already contains evaluated state and cannot be replayed safely")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Run{}, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE sessions SET status='running',active_source=?,completed_at=NULL,error_json=NULL WHERE id=?`, run.Source, run.SessionID); err != nil {
		return domain.Run{}, err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM progressive_evaluations WHERE run_id=? AND result_json IS NULL", runID); err != nil {
		return domain.Run{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE runs SET status='reasoning',stage='reasoning',completed_at=NULL,summary='',error_json=NULL WHERE id=?`, runID); err != nil {
		return domain.Run{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Run{}, err
	}
	return s.GetRun(ctx, runID)
}
