package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// The single settings row is the next admission's choice. While a session
// exists its immutable coverage takes precedence, including after restart.
func (s *Store) NextRecommendation(ctx context.Context) (string, error) {
	var version string
	err := s.db.QueryRowContext(ctx, `SELECT json_extract(value_json,'$') FROM settings WHERE key='recommendation.next.v1'`).Scan(&version)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RecommendationNew, nil
	}
	if err != nil {
		return "", err
	}
	if !domain.ValidRecommendation(version) {
		return "", errors.New("unknown recommendation version, select Current or New again")
	}
	return version, nil
}

func (s *Store) SetNextRecommendation(ctx context.Context, version string) error {
	if !domain.ValidRecommendation(version) {
		return errors.New("unsupported recommendation version")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO settings(key,value_json,updated_at) VALUES('recommendation.next.v1',json_quote(?),?)
 ON CONFLICT(key) DO UPDATE SET value_json=excluded.value_json,updated_at=excluded.updated_at`, version, domain.Now())
	return err
}

// Sessions predating version selection always used Current, regardless of today's default.
func (s *Store) SessionRecommendation(ctx context.Context, id string) (string, string, error) {
	var version, mode string
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(json_extract(coverage_json,'$.recommendationVersion'),'current-v1'),
 COALESCE(json_extract(coverage_json,'$.recommendationMode'),'') FROM sessions WHERE id=?`, id).Scan(&version, &mode)
	if err == nil && !domain.ValidRecommendation(version) {
		err = errors.New("unknown recommendation version pinned to this batch")
	}
	return version, mode, err
}
