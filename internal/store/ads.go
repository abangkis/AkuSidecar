package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

type AdRun struct {
	ID, Version, CreatedAt string
	Source                 domain.Source
}

// Ads use the retained capture log directly, including captures made before
// separate distribution. Neither expired prepared batches nor ordinary
// selection decisions erase a confirmed disclosure.
func (s *Store) RecentAdRuns(ctx context.Context, since time.Time) ([]AdRun, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.id, r.source, max(o.created_at), group_concat(o.id, ',' ORDER BY o.id)
 FROM runs r JOIN observations o ON o.run_id=r.id AND o.source=r.source
 WHERE r.status IN ('completed','failed') AND r.source IN ('linkedin','x') AND r.created_at>=?
 GROUP BY r.id ORDER BY max(o.created_at) DESC,r.id DESC`, since.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var runs []AdRun
	for rows.Next() {
		var r AdRun
		if err = rows.Scan(&r.ID, &r.Source, &r.CreatedAt, &r.Version); err != nil {
			return nil, err
		}
		runs = append(runs, r)
	}
	return runs, rows.Err()
}

// Check uncached IDs in one query. A string match is only a hint to load
// the original snapshots; the engine validates source, label and ownership.
func (s *Store) PossibleAdRuns(ctx context.Context, ids []string) (map[string]bool, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	raw, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT run_id FROM observations
 WHERE run_id IN (SELECT value FROM json_each(?)) AND instr(observation_json,'"adEvidence"')>0`, string(raw))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	found := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		found[id] = true
	}
	return found, rows.Err()
}
