package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// These checkpoints are private to evaluation. They never participate in
// knowledge, delivery, or preference queries before final selection.
func (s *Store) SaveProgressiveEvaluation(ctx context.Context, id string, result domain.ReasoningResult) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, `UPDATE progressive_evaluations SET result_json=? WHERE run_id=? AND result_json IS NULL AND EXISTS (SELECT 1 FROM runs WHERE id=? AND status IN ('waiting_for_bridge','reasoning'))`, string(raw), id, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return errors.New("progressive evaluation no longer pending")
	}
	return nil
}

func (s *Store) ProgressiveEvaluation(ctx context.Context, id string) (domain.ReasoningResult, bool, error) {
	var result domain.ReasoningResult
	var raw sql.NullString
	err := s.db.QueryRowContext(ctx, "SELECT result_json FROM progressive_evaluations WHERE run_id=?", id).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return result, false, nil
	}
	if err != nil {
		return result, false, err
	}
	if !raw.Valid {
		return result, false, errors.New("initial evaluation failed or interrupted; retry captured evidence")
	}
	err = json.Unmarshal([]byte(raw.String), &result)
	return result, true, err
}
