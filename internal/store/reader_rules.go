package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

var ErrRulesChanged = errors.New("local rules changed, reopen the editor")

func (s *Store) ReaderRules(ctx context.Context) (domain.ReaderRules, error) {
	var raw string
	var p domain.ReaderRules
	err := s.db.QueryRowContext(ctx, "SELECT value_json FROM settings WHERE key='recommendation.rules.v1'").Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ReaderRules{Rules: []domain.ReaderRule{}}, nil
	}
	if err != nil {
		return p, err
	}
	if json.Unmarshal([]byte(raw), &p) != nil || p.Validate() != nil || p.Revision == "" {
		return domain.ReaderRules{}, errors.New("invalid local recommendation rules")
	}
	return p, nil
}

// Conditional writes prevent a stale editor from restoring revoked permissions.
func (s *Store) SaveReaderRules(ctx context.Context, p domain.ReaderRules) (domain.ReaderRules, error) {
	if err := p.Validate(); err != nil {
		return domain.ReaderRules{}, err
	}
	old := p.Revision
	p.Revision = domain.NewID("rules")
	raw, err := json.Marshal(p)
	if err != nil {
		return domain.ReaderRules{}, err
	}
	var result sql.Result
	if old == "" {
		result, err = s.db.ExecContext(ctx, "INSERT INTO settings(key,value_json,updated_at) VALUES('recommendation.rules.v1',?,?) ON CONFLICT(key) DO NOTHING", string(raw), domain.Now())
	} else {
		result, err = s.db.ExecContext(ctx, "UPDATE settings SET value_json=?,updated_at=? WHERE key='recommendation.rules.v1' AND json_extract(value_json,'$.revision')=?", string(raw), domain.Now(), old)
	}
	if err != nil {
		return domain.ReaderRules{}, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return domain.ReaderRules{}, err
	}
	if n != 1 {
		return domain.ReaderRules{}, ErrRulesChanged
	}
	return p, nil
}
