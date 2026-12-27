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

// Only a fresh, host-issued first delivery can be retired before publication.
// A clock jump cannot make a spent deadline usable. All other offers still
// go through normal claim-time checks, including restored JSON envelopes.
func expiredInitialOffer(run domain.Run, payload map[string]any, now time.Time) bool {
	grant, ok := payload["adapterGrant"].(capturebudget.Grant)
	if !ok || grant.ID == "" || grant.Deadline > now.UnixMilli() || !domain.SupportsAdapterDelivery(run.Source) {
		return false
	}
	delivery, ok := payload["adapterDelivery"].(capturebudget.Delivery)
	if !ok || delivery != (capturebudget.Delivery{Seq: 1}) {
		return false
	}
	collector, err := CaptureCollector(payload)
	if err != nil || collector != "bridge" || run.Status != "queued" {
		return false
	}
	// All source rows carry the batch creation timestamp.
	start, err := time.Parse(time.RFC3339Nano, run.CreatedAt)
	return err == nil && grant == capturebudget.Offer(grant.ID, string(run.Source), start)
}

// The unclaimed command and the reason stay visible in the same audit trail
// whether the offer expired before queue publication or while waiting.
func (s *Store) stopAdapter(ctx context.Context, tx *sql.Tx, command domain.BridgeCommand, reason, now string) (bool, error) {
	if _, err := tx.ExecContext(ctx, `UPDATE runs SET coverage_json=json_set(coverage_json,'$.adapterAdmissionStop',?) WHERE id=?`, reason, command.RunID); err != nil {
		return false, err
	}
	failure := domain.Failure{Code: "capture_budget_exhausted", Stage: "capture", Message: "Adapter admission declined: " + reason}
	return s.finishCaptureFailure(ctx, tx, command.ID, command.RunID, failure, "queued", now)
}

// Recompute at actual claim, after pacing and the single-claim fence. The
// queued envelope is an upper bound, never authority to spend stale capacity.
func admitAdapter(ctx context.Context, tx *sql.Tx, cmd *domain.BridgeCommand, source domain.Source, now time.Time) (string, error) {
	b, err := adapterBudget(ctx, tx, cmd.RunID)
	if err != nil {
		return "", err
	}
	req := capturebudget.ClaimRequest{Source: string(source)}
	limits, _ := cmd.Payload["adapterGrant"].(map[string]any)
	transport, _ := cmd.Payload["adapterDelivery"].(map[string]any)
	if source == domain.SourceX && cmd.Payload["adapterGrant"] == nil {
		req.TimeoutMS = int64(integerValue(cmd.Payload["captureTimeoutMs"]))
		req.MinimumMS = minimumFollowUpMS(source, cmd.Payload)
	} else {
		if limits == nil || transport == nil {
			return "", errors.New("invalid queued adapter envelope")
		}
		req, err = adapterRequest(source, cmd.Payload)
		if err != nil {
			return "", err
		}
	}
	decision, err := b.Claim(req, now)
	if err != nil {
		return "", err
	}
	if decision.Reason != "fits" {
		return decision.Reason, nil
	}
	if req.Grant == nil {
		cmd.Payload["captureTimeoutMs"] = decision.GrantMS
	} else {
		// Keep the wire limits cumulative and preserve the cursor and identities.
		limits["browserMs"] = req.Delivery.UsedMS + decision.GrantMS
		limits["maxKeys"] = req.Delivery.UsedKeys + decision.GrantKeys
		transport["expiresAtMs"] = now.UnixMilli() + decision.GrantMS
		transport["remainingKeys"] = decision.GrantKeys
	}
	return "", persistAdmission(ctx, tx, cmd)
}

// Planning carries a typed grant. At dispatch the same grant has been decoded
// from the durable JSON envelope. Apply the same limits in both places.
func adapterRequest(source domain.Source, payload map[string]any) (capturebudget.ClaimRequest, error) {
	req := capturebudget.ClaimRequest{Source: string(source), Grant: &capturebudget.Grant{}}
	if !domain.SupportsAdapterDelivery(source) || !capturebudget.Decode(payload["adapterGrant"], req.Grant) ||
		!capturebudget.Decode(payload["adapterDelivery"], &req.Delivery) {
		return req, errors.New("invalid queued adapter envelope")
	}
	if req.Delivery.Seq > 1 {
		req.MinimumMS = minimumFollowUpMS(source, payload)
	}
	return req, nil
}

func persistAdmission(ctx context.Context, tx *sql.Tx, cmd *domain.BridgeCommand) error {
	raw, err := json.Marshal(cmd.Payload)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE bridge_commands SET payload_json=? WHERE id=? AND status='queued'", string(raw), cmd.ID)
	return err
}
