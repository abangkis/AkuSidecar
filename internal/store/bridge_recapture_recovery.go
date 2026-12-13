package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Allow the UI's 70s relay deadline plus a grace period. This deadline
// covers missing dispatch/claim only, never the duration of a live capture.
const bridgeClaimDeadline = 90 * time.Second

// RetirePreviousBridgeRecapture runs before startup adopts durable leases.
// It is the only recovery path allowed to retire an old claimed job.
func (s *Store) RetirePreviousBridgeRecapture(ctx context.Context, job domain.MediaRecapture, epoch string) (bool, error) {
	return s.reconcileBridgeRecapture(ctx, job, epoch, true)
}

// ExpireQueuedBridgeRecapture never revokes a claim or another runtime's job.
func (s *Store) ExpireQueuedBridgeRecapture(ctx context.Context, job domain.MediaRecapture, epoch string) (bool, error) {
	return s.reconcileBridgeRecapture(ctx, job, epoch, false)
}

func (s *Store) reconcileBridgeRecapture(ctx context.Context, job domain.MediaRecapture, epoch string, startup bool) (bool, error) {
	if epoch == "" || (job.Status != "queued" && job.Status != "claimed") {
		return false, nil
	}
	if _, marked := job.Payload["captureAdmission"]; marked || job.Payload["captureCollector"] == nil {
		return false, nil
	}
	backend, err := CaptureCollector(job.Payload)
	stamp, _ := job.Payload["captureRuntime"].(map[string]any)
	owner, _ := stamp["epoch"].(string)
	if err != nil || backend != "bridge" || stamp["driver"] != "browser" || owner == "" {
		return false, nil
	}
	now := s.Now().UTC()
	failure := domain.Failure{Stage: "media_recapture", Retryable: true}
	if startup {
		if owner == epoch {
			return false, nil
		}
		// The previous process cannot submit a result under this epoch.
		failure.Code = "capture_runtime_changed"
		failure.Message = "The previous Browser runtime ended before media recovery completed."
	} else {
		if owner != epoch || job.Status != "queued" || job.ClaimedAt != nil {
			return false, nil
		}
		created, err := time.Parse(time.RFC3339Nano, job.CreatedAt)
		if err != nil || now.Before(created.Add(bridgeClaimDeadline)) {
			return false, nil
		}
		failure.Code = "media_claim_timeout"
		failure.Message = "The Browser did not claim media recovery before the queue deadline."
	}
	raw, err := json.Marshal(failure)
	if err != nil {
		return false, err
	}
	// Compare against the observed row. A concurrent claim or completion wins
	// over a stale queue snapshot. Leave the Timeline and its override intact.
	result, err := s.db.ExecContext(ctx, `UPDATE media_recaptures
		SET status='failed',error_json=?,completed_at=?
		WHERE id=? AND status=? AND created_at=? AND (status!='queued' OR claimed_at IS NULL)
		AND json_extract(payload_json,'$.captureRuntime.epoch')=?
		AND json_extract(payload_json,'$.captureRuntime.driver')='browser'
		AND json_extract(payload_json,'$.captureCollector.version')=1
		AND json_extract(payload_json,'$.captureCollector.backend')='bridge'
		AND json_type(payload_json,'$.captureAdmission') IS NULL`,
		string(raw), now.Format(time.RFC3339Nano), job.ID, job.Status, job.CreatedAt, owner)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}
