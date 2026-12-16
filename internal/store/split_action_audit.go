package store

import (
	"context"
	"errors"
	"strings"
	"time"
)

const splitActionAuditLimit = 512
const splitActionAuditTimeLayout = "2006-01-02T15:04:05.000000000Z07:00"

const splitActionAuditSQL = `
CREATE TABLE IF NOT EXISTS split_action_audit (
  action_id TEXT NOT NULL,
  action_type TEXT NOT NULL CHECK (action_type IN ('open_source','open_native_post')),
  phase TEXT NOT NULL CHECK (phase IN ('queued','claimed','reader_broker_attached','reader_prepare','reader_foreground','result')),
  outcome TEXT NOT NULL CHECK (outcome IN ('pending','accepted','rejected')),
  occurred_at TEXT NOT NULL,
  PRIMARY KEY (action_id, phase, outcome, occurred_at)
);
CREATE INDEX IF NOT EXISTS split_action_audit_occurred ON split_action_audit(occurred_at DESC, action_id);
CREATE TABLE IF NOT EXISTS reader_content_audit (
  action_id TEXT NOT NULL, phase TEXT NOT NULL CHECK(phase='result'),
  outcome TEXT NOT NULL, occurred_at TEXT NOT NULL,
  source TEXT NOT NULL, route TEXT NOT NULL, collection TEXT NOT NULL,
  reader_mode TEXT NOT NULL, content_state TEXT NOT NULL, reason TEXT NOT NULL,
  retry TEXT NOT NULL, wait_ms INTEGER NOT NULL,
  PRIMARY KEY(action_id,phase,outcome,occurred_at),
  FOREIGN KEY(action_id,phase,outcome,occurred_at)
    REFERENCES split_action_audit(action_id,phase,outcome,occurred_at) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS reader_timing_audit (
  action_id TEXT NOT NULL, phase TEXT NOT NULL, outcome TEXT NOT NULL, occurred_at TEXT NOT NULL,
  first_visible_ms INTEGER NOT NULL, first_ready_ms INTEGER NOT NULL, stop_reason TEXT NOT NULL,
  PRIMARY KEY(action_id,phase,outcome,occurred_at),
  FOREIGN KEY(action_id,phase,outcome,occurred_at)
    REFERENCES reader_content_audit(action_id,phase,outcome,occurred_at) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS reader_visibility_audit (
  action_id TEXT NOT NULL, phase TEXT NOT NULL, outcome TEXT NOT NULL, occurred_at TEXT NOT NULL,
  first_hidden_ms INTEGER NOT NULL, hidden_samples INTEGER NOT NULL, recovered INTEGER NOT NULL,
  PRIMARY KEY(action_id,phase,outcome,occurred_at),
  FOREIGN KEY(action_id,phase,outcome,occurred_at)
    REFERENCES reader_content_audit(action_id,phase,outcome,occurred_at) ON DELETE CASCADE
);
`

type SplitActionAudit struct {
	ActionID   string
	ActionType string
	Phase      string
	Outcome    string
	OccurredAt string
	Reader     *ReaderContentAudit
}

func (s *Store) RecordSplitActionAudit(ctx context.Context, value SplitActionAudit) error {
	if !validSplitActionAuditID(value.ActionID) || !validSplitActionAuditType(value.ActionType) ||
		!validSplitActionAuditPhase(value.Phase) || !validSplitActionAuditOutcome(value.Outcome) {
		return errors.New("split action audit metadata is invalid")
	}
	if value.Outcome == "" {
		value.Outcome = "pending"
	}
	if value.OccurredAt == "" {
		value.OccurredAt = time.Now().UTC().Format(splitActionAuditTimeLayout)
	} else {
		parsed, err := time.Parse(time.RFC3339Nano, value.OccurredAt)
		if err != nil {
			return errors.New("split action audit timestamp is invalid")
		}
		value.OccurredAt = parsed.UTC().Format(splitActionAuditTimeLayout)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	insert, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO split_action_audit(action_id,action_type,phase,outcome,occurred_at) VALUES(?,?,?,?,?)`,
		value.ActionID, value.ActionType, value.Phase, value.Outcome, value.OccurredAt)
	if err != nil {
		return err
	}
	if n, _ := insert.RowsAffected(); n == 1 && value.ActionType == "open_native_post" && value.Phase == "result" && value.Reader != nil && value.Reader.valid() {
		r := value.Reader
		if _, err = tx.ExecContext(ctx, `INSERT INTO reader_content_audit
		  (action_id,phase,outcome,occurred_at,source,route,collection,reader_mode,content_state,reason,retry,wait_ms)
		  VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, value.ActionID, value.Phase, value.Outcome, value.OccurredAt,
			r.Source, r.Route, r.Collection, r.Mode, r.State, r.Reason, r.Retry, r.WaitMS); err != nil {
			return err
		}
		if r.validTiming() {
			if _, err = tx.ExecContext(ctx, `INSERT INTO reader_timing_audit
			  (action_id,phase,outcome,occurred_at,first_visible_ms,first_ready_ms,stop_reason)
			  VALUES(?,?,?,?,?,?,?)`, value.ActionID, value.Phase, value.Outcome, value.OccurredAt,
				r.FirstVisibleMS, r.FirstReadyMS, r.TimingStop); err != nil {
				return err
			}
		}
		if r.HiddenSamples > 0 && r.HiddenSamples <= 40 && r.FirstHiddenMS >= 0 && r.FirstHiddenMS <= r.WaitMS {
			if _, err = tx.ExecContext(ctx, `INSERT INTO reader_visibility_audit
			  (action_id,phase,outcome,occurred_at,first_hidden_ms,hidden_samples,recovered)
			  VALUES(?,?,?,?,?,?,?)`, value.ActionID, value.Phase, value.Outcome, value.OccurredAt,
				r.FirstHiddenMS, r.HiddenSamples, r.Recovered); err != nil {
				return err
			}
		}
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM split_action_audit WHERE (action_id,phase,outcome,occurred_at) IN (
		SELECT action_id,phase,outcome,occurred_at FROM split_action_audit
		ORDER BY occurred_at DESC,action_id DESC,phase DESC,outcome DESC LIMIT -1 OFFSET ?
	)`, splitActionAuditLimit); err != nil {
		return err
	}
	return tx.Commit()
}

// ReadSplitActionAudit returns a bounded recent projection with no payload
// fields. since may be empty; a supplied value must be RFC3339Nano.
func (s *Store) ReadSplitActionAudit(ctx context.Context, since string, limit int) ([]SplitActionAudit, error) {
	if limit < 1 || limit > splitActionAuditLimit {
		return nil, errors.New("split action audit limit is out of range")
	}
	if strings.TrimSpace(since) != "" {
		parsed, err := time.Parse(time.RFC3339Nano, since)
		if err != nil {
			return nil, errors.New("split action audit timestamp is invalid")
		}
		since = parsed.UTC().Format(splitActionAuditTimeLayout)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT action_id,action_type,phase,outcome,occurred_at,
		coalesce(source,''),coalesce(route,''),coalesce(collection,''),coalesce(reader_mode,''),
		coalesce(content_state,''),coalesce(reason,''),coalesce(retry,''),coalesce(wait_ms,-1),
		coalesce(first_hidden_ms,0),coalesce(hidden_samples,0),coalesce(recovered,0),
		coalesce(first_visible_ms,0),coalesce(first_ready_ms,0),coalesce(stop_reason,'')
		FROM split_action_audit LEFT JOIN reader_content_audit USING(action_id,phase,outcome,occurred_at)
		LEFT JOIN reader_visibility_audit USING(action_id,phase,outcome,occurred_at)
		LEFT JOIN reader_timing_audit USING(action_id,phase,outcome,occurred_at)
		WHERE occurred_at>=? ORDER BY occurred_at DESC,action_id DESC,phase DESC,outcome DESC LIMIT ?`, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]SplitActionAudit, 0, limit)
	for rows.Next() {
		var value SplitActionAudit
		var r ReaderContentAudit
		if err := rows.Scan(&value.ActionID, &value.ActionType, &value.Phase, &value.Outcome, &value.OccurredAt,
			&r.Source, &r.Route, &r.Collection, &r.Mode, &r.State, &r.Reason, &r.Retry, &r.WaitMS,
			&r.FirstHiddenMS, &r.HiddenSamples, &r.Recovered, &r.FirstVisibleMS, &r.FirstReadyMS, &r.TimingStop); err != nil {
			return nil, err
		}
		if r.valid() {
			value.Reader = &r
		}
		result = append(result, value)
	}
	return result, rows.Err()
}

func validSplitActionAuditID(value string) bool {
	if len(value) < 1 || len(value) > 200 {
		return false
	}
	for _, char := range value {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '_' || char == '-' {
			continue
		}
		return false
	}
	return true
}

func validSplitActionAuditType(value string) bool {
	return value == "open_source" || value == "open_native_post"
}

func validSplitActionAuditPhase(value string) bool {
	switch value {
	case "queued", "claimed", "reader_broker_attached", "reader_prepare", "reader_foreground", "result":
		return true
	default:
		return false
	}
}

func validSplitActionAuditOutcome(value string) bool {
	return value == "" || value == "pending" || value == "accepted" || value == "rejected"
}
