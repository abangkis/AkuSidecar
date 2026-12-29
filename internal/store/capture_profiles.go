package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/abangkis/AkuSidecar/internal/captureschedule"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Bound the lookup before joining the command ledger. Read only metadata and
// counts, never observations, candidate text, or model responses. Walk the
// newest sessions first and join runs by session, not across all run history.
// The date filter is coarse; Go enforces the exact RFC3339Nano boundary.
const captureHistorySQL = `
WITH recent AS MATERIALIZED (
 SELECT id,completed_at,json_extract(coverage_json,'$.captureBudgetShadow.profiles[0].decisions') AS ledger FROM sessions NOT INDEXED
 WHERE status IN ('completed','partial','failed')
 AND julianday(completed_at) BETWEEN julianday(?) AND julianday(?)
 AND json_extract(coverage_json,'$.delivery')='prepared'
 AND json_extract(coverage_json,'$.sourceWaitMode')='progressive_wait'
 AND json_extract(coverage_json,'$.trigger') IN ('scheduler','user')
 AND json_extract(coverage_json,'$.captureTarget') IS NULL
 AND json_extract(coverage_json,'$.collectionPolicy') IS NULL
 ORDER BY rowid DESC LIMIT ?
)
SELECT s.completed_at,r.source,r.status,
 COALESCE(json_extract(r.coverage_json,'$.adapterVersion'),''),
 COALESCE(json_extract(r.coverage_json,'$.sourceReadinessState'),''),
 COALESCE(json_extract(r.error_json,'$.code'),''),
 (SELECT COALESCE(sum(json_extract(d.value,'$.usedKeys')),0)
  FROM json_each(s.ledger) d WHERE json_extract(d.value,'$.source')=r.source),
 (SELECT count(*) FROM candidate_assessments a WHERE a.run_id=r.id
  AND julianday(a.created_at)<=julianday(s.completed_at)),
 (SELECT COALESCE(sum(CASE WHEN provider_execution_ms>0 THEN provider_execution_ms
     ELSE max(0,duration_ms-queue_wait_ms) END),0) FROM reasoning_invocations i
  WHERE i.run_id=r.id AND phase='candidate_evaluation' AND status='completed'
  AND julianday(i.created_at)<=julianday(s.completed_at)
  AND provider!='local-index' AND model NOT IN ('none','local-deterministic')),
 (SELECT json_group_array(json_object('seq',json_extract(c.payload_json,'$.adapterDelivery.seq'),
    'claimed',c.claimed_at,'done',c.completed_at,'status',c.status))
  FROM bridge_commands c WHERE c.run_id=r.id AND c.type='collect_visible'
  AND c.claimed_at IS NOT NULL
  AND json_extract(c.payload_json,'$.captureCollector.backend')='bridge'
  AND json_extract(c.payload_json,'$.captureCollector.version')=1
  AND json_extract(c.payload_json,'$.adapterGrant.version')=2)
FROM recent s CROSS JOIN runs r ON r.session_id=s.id
WHERE r.status IN ('completed','failed') AND julianday(r.completed_at)<=julianday(s.completed_at)
ORDER BY s.completed_at DESC,s.id,r.ordinal`

type historyCapture struct {
	Seq                   int
	Claimed, Done, Status string
}

// CaptureProfiles builds a point-in-time snapshot for standard prepared
// Bridge batches. Nothing is stored in the session or in the settings.
func (s *Store) CaptureProfiles(ctx context.Context, before time.Time) (map[domain.Source]captureschedule.Profile, error) {
	if before.IsZero() {
		return nil, errors.New("capture profile cutoff is required")
	}
	before = before.UTC()
	rows, err := s.db.QueryContext(ctx, captureHistorySQL,
		before.Add(-captureschedule.MaxAge).Format(time.RFC3339Nano), before.Format(time.RFC3339Nano), 4*captureschedule.Window)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	samples := make(map[domain.Source][]captureschedule.Observation)
	for rows.Next() {
		var completed, status, readiness, code, raw string
		var source domain.Source
		var o captureschedule.Observation
		if err = rows.Scan(&completed, &source, &status, &o.Version, &readiness, &code, &o.Keys, &o.Candidates, &o.EvaluationMS, &raw); err != nil {
			return nil, err
		}
		o.Completed, err = time.Parse(time.RFC3339Nano, completed)
		if err != nil || !o.Completed.Before(before) || !domain.SupportsAdapterDelivery(source) {
			continue
		}
		o.Failed = status == "failed"
		o.ReadinessFailed = code == "source_readiness_failed"
		o.Ready = readiness == "feed_ready"
		if !readCaptureDurations(raw, &o) {
			continue
		}
		samples[source] = append(samples[source], o)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	profiles := make(map[domain.Source]captureschedule.Profile)
	for _, d := range domain.Sources() {
		if domain.SupportsAdapterDelivery(d.ID) {
			profiles[d.ID] = captureschedule.Summarize(d.ID, d.AdapterVersion, before, samples[d.ID])
		}
	}
	return profiles, nil
}

// Charge only claimed browser work. The interval from creation to claim
// contains both other sources' work and deliberate per-source pacing.
func readCaptureDurations(raw string, o *captureschedule.Observation) bool {
	var cs []historyCapture
	if json.Unmarshal([]byte(raw), &cs) != nil || len(cs) == 0 {
		return false
	}
	seen := make([]bool, len(cs))
	for _, c := range cs {
		start, err := time.Parse(time.RFC3339Nano, c.Claimed)
		if err != nil {
			return false
		}
		end, err := time.Parse(time.RFC3339Nano, c.Done)
		if err != nil || !end.After(start) || end.After(o.Completed) || c.Seq < 1 || c.Seq > len(cs) || seen[c.Seq-1] {
			return false
		}
		seen[c.Seq-1] = true
		if c.Status != "completed" && !o.Failed {
			return false
		}
		ms := end.Sub(start).Milliseconds()
		if c.Seq == 1 {
			o.FirstMS = ms
		} else {
			o.FollowUpMS = append(o.FollowUpMS, ms)
		}
	}
	return o.FirstMS > 0
}
