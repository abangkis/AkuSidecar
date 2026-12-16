package store

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

const visibleTimelineSQL = "COALESCE((SELECT state FROM auto_update_batches b WHERE b.session_id=timeline_items.session_id),batch_state) IN ('','visible')"
const organicTimelineSQL = visibleTimelineSQL + " AND id NOT IN (SELECT value FROM json_each(?))"

// Observations and retention snapshots are immutable. Recapture replaces its
// override. Cache only the classification, invalidated by evidence lineage.
type timelineAdIndex struct {
	sync.Mutex
	byID map[string]timelineAdState
}
type timelineAdState struct {
	observations, override string
	snapshot               bool
	ad                     bool
}

// Return a JSON array for use as one SQLite parameter, including for histories
// larger than the host parameter limit. Visibility is checked at page selection.
func (s *Store) timelineAdIDs(ctx context.Context) (string, error) {
	index := &s.timelineAds
	index.Lock()
	defer index.Unlock()
	rows, err := s.db.QueryContext(ctx, `
 SELECT t.id,COALESCE((SELECT group_concat(o.id,',' ORDER BY o.id) FROM observations o WHERE o.run_id=t.run_id),''),
 COALESCE(v.recapture_id||':'||v.updated_at,''),t.evidence_snapshot_json IS NOT NULL
 FROM timeline_items t LEFT JOIN timeline_evidence_overrides v ON v.timeline_id=t.id
 WHERE t.source IN ('linkedin','x')`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	next := make(map[string]timelineAdState)
	var missing []string
	for rows.Next() {
		var id string
		var state timelineAdState
		if err := rows.Scan(&id, &state.observations, &state.override, &state.snapshot); err != nil {
			return "", err
		}
		prev, ok := index.byID[id]
		if ok && prev.observations == state.observations && prev.override == state.override && prev.snapshot == state.snapshot {
			state.ad = prev.ad
		} else if state.observations != "" || state.override != "" || state.snapshot {
			missing = append(missing, id)
		}
		next[id] = state
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if err := rows.Close(); err != nil {
		return "", err
	}
	if len(missing) > 0 {
		if err := s.classifyTimelineAds(ctx, missing, next); err != nil {
			return "", err
		}
	}
	index.byID = next
	ids := []string{}
	for id, state := range next {
		if state.ad {
			ids = append(ids, id)
		}
	}
	raw, err := json.Marshal(ids)
	return string(raw), err
}

// Mirror listItems precedence without hydrating feedback, media, memory or
// semantic projections for off-page entries. The marker check only skips
// observations that cannot contain a disclosure. A match still requires
// the exact evidence key and structured policy; it is never proof by itself.
func (s *Store) classifyTimelineAds(ctx context.Context, ids []string, index map[string]timelineAdState) error {
	raw, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	rows, err := s.db.QueryContext(ctx, `
 SELECT t.id,t.source,COALESCE(v.evidence_json,(
   SELECT b.value FROM observations o,
     json_each(CASE WHEN json_valid(o.observation_json) THEN o.observation_json END,'$.snapshots') sn,
     json_each(sn.value,'$.blocks') b
   WHERE o.run_id=t.run_id AND json_extract(b.value,'$.evidenceKey')=t.evidence_key
   ORDER BY o.created_at,sn.key,b.key LIMIT 1
 ),t.evidence_snapshot_json,'')
 FROM timeline_items t LEFT JOIN timeline_evidence_overrides v ON v.timeline_id=t.id
 WHERE t.id IN (SELECT value FROM json_each(?))
 AND (v.evidence_json IS NOT NULL OR t.evidence_snapshot_json IS NOT NULL OR EXISTS (
   SELECT 1 FROM observations candidate WHERE candidate.run_id=t.run_id
   AND (instr(candidate.observation_json,'"adEvidence"')>0
     OR (t.source='linkedin' AND candidate.observation_json LIKE '%"Promoted"%'))
 ))`, string(raw))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var source domain.Source
		var evidence []byte
		if err := rows.Scan(&id, &source, &evidence); err != nil {
			return err
		}
		var b domain.Block
		if json.Unmarshal(evidence, &b) == nil && domain.TimelineAd(source, b) {
			state := index[id]
			state.ad = true
			index[id] = state
		}
	}
	return rows.Err()
}

// Historical ads keep their original Timeline IDs and supported actions.
func (s *Store) RetainedTimelineAds(ctx context.Context) ([]domain.TimelineItem, error) {
	ids, err := s.timelineAdIDs(ctx)
	if err != nil {
		return nil, err
	}
	if ids == "[]" {
		return []domain.TimelineItem{}, nil
	}
	return s.listItems(ctx, "WHERE "+visibleTimelineSQL+" AND id IN (SELECT value FROM json_each(?))"+timelinePresentationOrderSQL, ids)
}
