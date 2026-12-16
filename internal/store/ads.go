package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

type AdRun struct {
	ID, SessionID, Version, CreatedAt string
	Source                            domain.Source
}

// Ads use the retained capture log directly, including captures made before
// separate distribution. Neither expired prepared batches nor ordinary
// selection decisions erase a confirmed disclosure.
func (s *Store) RecentAdRuns(ctx context.Context, since time.Time) ([]AdRun, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.id, r.session_id, r.source, max(o.created_at), group_concat(o.id, ',' ORDER BY o.id)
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
		if err = rows.Scan(&r.ID, &r.SessionID, &r.Source, &r.CreatedAt, &r.Version); err != nil {
			return nil, err
		}
		runs = append(runs, r)
	}
	return runs, rows.Err()
}

// AdPage separates the most recent parsed session (possibly empty) from
// explicit history requests. Only hydrate historical cards for the chosen page.
type AdPage struct {
	SessionID string
	At        string
	HasOlder  bool
	Retained  []domain.TimelineItem
}

func (s *Store) AdPage(ctx context.Context, capturedRuns []string, before string) (AdPage, error) {
	page := AdPage{Retained: []domain.TimelineItem{}}
	retained, err := s.timelineAdIDs(ctx)
	if err != nil {
		return page, err
	}
	raw, err := json.Marshal(capturedRuns)
	if err != nil {
		return page, err
	}
	// Include the requested boundary even if it was an empty latest batch
	// when the panel opened and another session has since completed.
	rows, err := s.db.QueryContext(ctx, `
 WITH parsed AS (
  SELECT s.id,COALESCE(s.completed_at,s.created_at) AS at,
    EXISTS(SELECT 1 FROM runs r WHERE r.session_id=s.id AND r.id IN (SELECT value FROM json_each(?))) AS has_ads
  FROM sessions s WHERE s.status IN ('completed','partial','failed')
    AND EXISTS(SELECT 1 FROM runs r JOIN observations o ON o.run_id=r.id WHERE r.session_id=s.id)
 ), history AS (
  SELECT session_id AS id,MAX(created_at) AS at FROM timeline_items
  WHERE `+visibleTimelineSQL+` AND id IN (SELECT value FROM json_each(?)) GROUP BY session_id
 ), batches AS (
  SELECT id,at,has_ads FROM parsed
  UNION ALL SELECT id,at,1 FROM history
 )
 SELECT id,MAX(at) AS captured,MAX(has_ads) FROM batches
 GROUP BY id ORDER BY captured DESC,id DESC`, string(raw), retained)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	reached := before == ""
	for rows.Next() {
		var id, at string
		var hasAds bool
		if err := rows.Scan(&id, &at, &hasAds); err != nil {
			return page, err
		}
		if !reached {
			reached = id == before
			continue
		}
		if !hasAds && (before != "" || page.SessionID != "") {
			continue
		}
		if page.SessionID != "" {
			page.HasOlder = true
			break
		}
		page.SessionID = id
		page.At = at
	}
	if err := rows.Err(); err != nil {
		return page, err
	}
	if err := rows.Close(); err != nil {
		return page, err
	}
	if page.SessionID != "" && retained != "[]" {
		page.Retained, err = s.listItems(ctx, "WHERE "+visibleTimelineSQL+" AND session_id=? AND id IN (SELECT value FROM json_each(?)) ORDER BY rank,id", page.SessionID, retained)
		if page.Retained == nil {
			page.Retained = []domain.TimelineItem{}
		}
	}
	return page, err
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
