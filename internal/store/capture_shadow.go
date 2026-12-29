package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

type ObservedCapture struct {
	BrowserMS                   int64
	Keys, Commands, Assessments int
}

// CaptureOutcome is an observation, never an input to a forecast. No post,
// prompt, command payload, account information or local identifiers escape.
type CaptureOutcome struct {
	Start                        time.Time
	Status, Trigger              string
	Order                        []domain.Source
	Actual                       domain.Source
	Captures, Assessments, Items int
	ElapsedMS                    int64
	Compatible                   bool
	BySource                     map[domain.Source]ObservedCapture
	CompleteReceipt              bool
	DailyLeft, AutomaticLeft     int64 `json:"-"`
}

// RecentCaptureOutcomes returns terminal ordinary prepared batches. Check
// the route and adapter versions even when the configured order has not changed.
func (s *Store) RecentCaptureOutcomes(ctx context.Context, limit int) ([]CaptureOutcome, error) {
	rows, err := s.db.QueryContext(ctx, `WITH recent AS MATERIALIZED (
 SELECT id,status,created_at,completed_at,json_extract(coverage_json,'$.trigger') AS trigger,
 json_extract(coverage_json,'$.captureBudgetShadow.profiles[0].decisions') AS ledger,
 json_extract(coverage_json,'$.captureBudgetStart.dailyLeft') AS daily,
 json_extract(coverage_json,'$.captureBudgetStart.automaticLeft') AS automatic
 FROM sessions NOT INDEXED
 WHERE status IN ('completed','partial','failed')
 AND json_extract(coverage_json,'$.delivery')='prepared'
 AND json_extract(coverage_json,'$.sourceWaitMode')='progressive_wait'
 AND json_extract(coverage_json,'$.trigger') IN ('scheduler','user')
 AND json_extract(coverage_json,'$.captureTarget') IS NULL
 AND json_extract(coverage_json,'$.collectionPolicy') IS NULL
 AND json_type(coverage_json,'$.captureBudgetStart')='object'
 ORDER BY rowid DESC LIMIT ?
 ) SELECT s.id,s.status,s.created_at,s.completed_at,s.trigger,s.daily,s.automatic,r.source,COALESCE(s.ledger,'[]'),
 COALESCE(json_extract(r.coverage_json,'$.adapterVersion'),''),
 (SELECT count(*) FROM candidate_assessments a WHERE a.run_id=r.id),
 (SELECT count(*) FROM timeline_items i WHERE i.run_id=r.id),
 (SELECT count(*) FROM bridge_commands c WHERE c.run_id=r.id AND c.type='collect_visible' AND c.claimed_at IS NOT NULL),
 (SELECT min(c.claimed_at) FROM bridge_commands c WHERE c.run_id=r.id AND c.type='collect_visible' AND c.claimed_at IS NOT NULL
 AND json_extract(c.payload_json,'$.captureCollector.version')=1
 AND json_extract(c.payload_json,'$.captureCollector.backend')='bridge'
 AND json_extract(c.payload_json,'$.adapterGrant.version')=2
 AND json_extract(c.payload_json,'$.adapterDelivery.seq')=1)
 FROM recent s CROSS JOIN runs r ON r.session_id=s.id
 ORDER BY s.created_at DESC,s.id,r.ordinal`, max(1, min(30, limit)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CaptureOutcome
	var previous string
	var earliest time.Time
	for rows.Next() {
		var id, start, done, version, ledger string
		var claim *string
		var src domain.Source
		var candidates, items, commands int
		var x CaptureOutcome
		if err = rows.Scan(&id, &x.Status, &start, &done, &x.Trigger, &x.DailyLeft, &x.AutomaticLeft, &src, &ledger, &version, &candidates, &items, &commands, &claim); err != nil {
			return nil, err
		}
		if id != previous {
			x.Start, err = time.Parse(time.RFC3339Nano, start)
			if err != nil {
				return nil, err
			}
			end, err := time.Parse(time.RFC3339Nano, done)
			if err != nil {
				return nil, err
			}
			x.ElapsedMS = end.Sub(x.Start).Milliseconds()
			x.Compatible = x.Status == "completed" && x.ElapsedMS > 0
			x.BySource = map[domain.Source]ObservedCapture{}
			var decisions []capturebudget.Decision
			x.CompleteReceipt = json.Unmarshal([]byte(ledger), &decisions) == nil && len(decisions) > 0
			for _, d := range decisions {
				k := domain.Source(d.Source)
				if d.Status != "completed" || !domain.SupportsAdapterDelivery(k) || d.UsedMS < 0 || d.UsedKeys < 0 {
					x.CompleteReceipt = false
					continue
				}
				v := x.BySource[k]
				v.BrowserMS += d.UsedMS
				v.Keys += d.UsedKeys
				v.Commands++
				x.BySource[k] = v
			}
			out = append(out, x)
			previous = id
			earliest = time.Time{}
		}
		b := &out[len(out)-1]
		b.Order = append(b.Order, src)
		b.Captures += commands
		b.Assessments += candidates
		b.Items += items
		v := b.BySource[src]
		if v.Commands != commands {
			b.CompleteReceipt = false
		}
		v.Assessments = candidates
		b.BySource[src] = v
		descriptor, known := domain.SourceByID(src)
		if !known || descriptor.AdapterVersion != version || claim == nil || !domain.SupportsAdapterDelivery(src) {
			b.Compatible = false
			continue
		}
		t, err := time.Parse(time.RFC3339Nano, *claim)
		if err != nil {
			return nil, err
		}
		if earliest.IsZero() || t.Before(earliest) {
			b.Actual = src
			earliest = t
		}
	}
	return out, rows.Err()
}
