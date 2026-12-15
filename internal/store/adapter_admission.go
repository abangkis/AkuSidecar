package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func adapterBudget(ctx context.Context, tx *sql.Tx, runID string) (capturebudget.Batch, error) {
	var b capturebudget.Batch
	var id, start string
	err := tx.QueryRowContext(ctx, `SELECT s.id,s.created_at,
 json_extract(s.coverage_json,'$.captureBudgetStart.dailyLeft'),
 json_extract(s.coverage_json,'$.captureBudgetStart.automaticLeft')
 FROM sessions s JOIN runs r ON r.session_id=s.id WHERE r.id=?`, runID).Scan(&id, &start, &b.DailyLeft, &b.AutomaticLeft)
	if err != nil {
		return b, err
	}
	if b.Start, err = time.Parse(time.RFC3339Nano, start); err != nil {
		return b, err
	}
	if err = budgetCommands(ctx, tx, id, &b); err != nil {
		return b, err
	}
	if err = budgetUsage(ctx, tx, id, &b); err != nil {
		return b, err
	}
	return b, nil
}

// Recompute at actual claim, after pacing and the single-claim fence. The
// queued envelope is an upper bound, never authority to spend stale capacity.
func admitAdapter(ctx context.Context, tx *sql.Tx, cmd *domain.BridgeCommand, source domain.Source, now time.Time) (string, error) {
	b, err := adapterBudget(ctx, tx, cmd.RunID)
	if err != nil {
		return "", err
	}
	decision, err := capturebudget.Admission(b, string(source), now)
	if err != nil {
		return "", err
	}
	if decision.Reason != "fits" {
		return decision.Reason, nil
	}
	if source == domain.SourceX {
		if decision.GrantMS < minimumFollowUpMS(source, cmd.Payload) {
			return "insufficient_capture_window", nil
		}
		limit := int64(integerValue(cmd.Payload["captureTimeoutMs"]))
		if limit < minimumFollowUpMS(source, cmd.Payload) {
			return "insufficient_capture_window", nil
		}
		cmd.Payload["captureTimeoutMs"] = min(decision.GrantMS, limit)
		return "", persistAdmission(ctx, tx, cmd)
	}
	grant, ok := cmd.Payload["adapterGrant"].(map[string]any)
	transport, valid := cmd.Payload["adapterDelivery"].(map[string]any)
	if !ok || !valid {
		return "", errors.New("invalid queued adapter envelope")
	}
	used, _ := transport["usedMs"].(float64)
	keys, _ := transport["usedKeys"].(float64)
	ceiling, _ := grant["browserMs"].(float64)
	slots, _ := grant["maxKeys"].(float64)
	deadline, _ := grant["deadlineMs"].(float64)
	if int64(deadline) <= now.UnixMilli() {
		return "deadline", nil
	}
	// Do not let a lower adapter-reported duration refill the original grant.
	var measured int64
	for _, c := range b.Commands {
		if c.Source == string(source) && !c.Claimed.IsZero() {
			measured += c.End.Sub(c.Claimed).Milliseconds()
		}
	}
	remaining := min(decision.GrantMS, int64(ceiling)-max(measured, int64(used)), int64(deadline)-now.UnixMilli())
	available := min(decision.GrantKeys, int(slots-keys))
	if remaining <= 0 {
		return "browser_limit", nil
	}
	if integerValue(transport["seq"]) == 2 && remaining < minimumFollowUpMS(source, cmd.Payload) {
		return "insufficient_capture_window", nil
	}
	if available <= 0 {
		return "key_limit", nil
	}
	grant["browserMs"] = int64(used) + remaining
	grant["maxKeys"] = int(keys) + available
	transport["expiresAtMs"] = now.UnixMilli() + remaining
	transport["remainingKeys"] = available
	return "", persistAdmission(ctx, tx, cmd)
}

func persistAdmission(ctx context.Context, tx *sql.Tx, cmd *domain.BridgeCommand) error {
	raw, err := json.Marshal(cmd.Payload)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE bridge_commands SET payload_json=? WHERE id=? AND status='queued'", string(raw), cmd.ID)
	return err
}
