package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// ExpirePreparedBatches advances the queue during scheduling, never during status reads.
func (s *Store) ExpirePreparedBatches(ctx context.Context) error {
	now := s.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	expired, err := tx.ExecContext(ctx, `UPDATE auto_update_batches SET state='expired' WHERE state='prepared' AND expires_at<=?`, now)
	if err != nil {
		return err
	}
	if changed, err := expired.RowsAffected(); err != nil {
		return err
	} else if changed > 0 {
		if err := recordAutoUpdateQueueVacancy(ctx, tx, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) PreparedBatchCount(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM auto_update_batches WHERE state='prepared' AND (expires_at IS NULL OR expires_at>?)`, s.Now().UTC().Format(time.RFC3339Nano)).Scan(&count)
	return count, err
}

func (s *Store) PreparedBatches(ctx context.Context) ([]domain.PreparedBatch, error) {
	now := s.Now().UTC().Format(time.RFC3339Nano)
	rows, err := s.db.QueryContext(ctx, `
		SELECT b.session_id,b.state,b.prepared_at,b.expires_at,COUNT(t.id),COALESCE(MAX(CAST(json_extract(t.assessment_json,'$.urgency') AS REAL)),0) AS urgency
		,COALESCE(json_extract(s.coverage_json,'$.recommendationVersion'),'current-v1')
        FROM auto_update_batches b JOIN sessions s ON s.id=b.session_id LEFT JOIN timeline_items t ON t.session_id=b.session_id
		WHERE b.state='prepared' AND (b.expires_at IS NULL OR b.expires_at>?)
		GROUP BY b.session_id,b.state,b.prepared_at,b.expires_at
		ORDER BY b.prepared_at,b.created_at`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.PreparedBatch{}
	for rows.Next() {
		var batch domain.PreparedBatch
		if err := rows.Scan(&batch.SessionID, &batch.Status, &batch.PreparedAt, &batch.ExpiresAt, &batch.ItemCount, &batch.Urgency, &batch.RecommendationVersion); err != nil {
			return nil, err
		}
		result = append(result, batch)
	}
	return result, rows.Err()
}

func (s *Store) RevealPreparedBatch(ctx context.Context, sessionID, presentation string) (domain.PreparedBatch, error) {
	if presentation != "prepend" && presentation != "append" {
		return domain.PreparedBatch{}, errors.New("prepared batch presentation must be prepend or append")
	}
	now := s.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.PreparedBatch{}, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE auto_update_batches SET state='visible',revealed_at=? WHERE session_id=? AND state='prepared' AND (expires_at IS NULL OR expires_at>?)`, now, sessionID, now)
	if err != nil {
		return domain.PreparedBatch{}, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return domain.PreparedBatch{}, err
	}
	if changed != 1 {
		return domain.PreparedBatch{}, errors.New("prepared batch is no longer available")
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE sessions
		SET coverage_json=json_set(CASE WHEN json_valid(coverage_json) THEN coverage_json ELSE '{}' END,'$.timelinePresentation',?)
		WHERE id=?`, presentation, sessionID); err != nil {
		return domain.PreparedBatch{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE timeline_items
		SET origin_status=COALESCE((SELECT status FROM sessions WHERE id=?),origin_status),
		    presentation=?,presented_at=?,batch_state='visible'
		WHERE session_id=?`, sessionID, presentation, now, sessionID); err != nil {
		return domain.PreparedBatch{}, err
	}
	if err := recordAutoUpdateQueueVacancy(ctx, tx, now); err != nil {
		return domain.PreparedBatch{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.PreparedBatch{}, err
	}
	var batch domain.PreparedBatch
	if err := s.db.QueryRowContext(ctx, `SELECT b.session_id,b.state,COALESCE(b.prepared_at,''),COALESCE(b.expires_at,''),COUNT(t.id),COALESCE(MAX(CAST(json_extract(t.assessment_json,'$.urgency') AS REAL)),0),COALESCE(json_extract(s.coverage_json,'$.recommendationVersion'),'current-v1') FROM auto_update_batches b JOIN sessions s ON s.id=b.session_id LEFT JOIN timeline_items t ON t.session_id=b.session_id WHERE b.session_id=? GROUP BY b.session_id,b.state,b.prepared_at,b.expires_at`, sessionID).Scan(&batch.SessionID, &batch.Status, &batch.PreparedAt, &batch.ExpiresAt, &batch.ItemCount, &batch.Urgency, &batch.RecommendationVersion); err != nil {
		return domain.PreparedBatch{}, err
	}
	return batch, nil
}

func recordAutoUpdateQueueVacancy(ctx context.Context, tx *sql.Tx, at string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO meta(key,value) VALUES('auto_update_queue_vacancy_at',?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, at)
	return err
}
