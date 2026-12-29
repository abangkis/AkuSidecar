package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/abangkis/AkuSidecar/internal/batchbehavior"
	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/captureschedule"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// CaptureScheduleInput contains host facts the command ledger cannot supply.
// Load profiles once at the batch cutoff. Missing Bridge permission is a denial.
type CaptureScheduleInput struct {
	Profiles      map[domain.Source]captureschedule.Profile
	BridgeAllowed map[domain.Source]bool
	Policy        batchbehavior.Policy
	AIAvailableAt time.Time
}

// PreviewCaptureSchedule reads a consistent queue snapshot. It deliberately
// has no caller in the live dispatcher. No pending command, source setting,
// pacing decision, account gate or budget is changed by a recommendation.
func (s *Store) PreviewCaptureSchedule(ctx context.Context, sessionID string, in CaptureScheduleInput) (captureschedule.Decision, error) {
	var none captureschedule.Decision
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return none, err
	}
	defer tx.Rollback()
	var runID string
	err = tx.QueryRowContext(ctx, `SELECT r.id FROM sessions s JOIN runs r ON r.session_id=s.id
        WHERE s.id=? AND s.status IN ('queued','running')
        AND json_extract(s.coverage_json,'$.delivery')='prepared'
        AND json_extract(s.coverage_json,'$.trigger') IN ('scheduler','user')
        AND json_extract(s.coverage_json,'$.sourceWaitMode')='progressive_wait'
        AND json_type(s.coverage_json,'$.captureBudgetStart')='object'
        AND json_extract(s.coverage_json,'$.collectionPolicy') IS NULL
        AND json_extract(s.coverage_json,'$.captureTarget') IS NULL
        ORDER BY r.ordinal LIMIT 1`, sessionID).Scan(&runID)
	if errors.Is(err, sql.ErrNoRows) {
		return captureschedule.Decision{Reason: "ineligible_session"}, nil
	}
	if err != nil {
		return none, err
	}
	b, err := adapterBudget(ctx, tx, runID)
	if err != nil {
		return none, err
	}
	snap := captureschedule.Snapshot{Budget: b, AIAvailableAt: in.AIAvailableAt}
	if in.Policy.Enabled {
		snap.ExpectedSpacing = in.Policy.Interval + in.Policy.Jitter/2
	}
	for _, key := range b.Sources {
		source := domain.Source(key)
		if !domain.SupportsAdapterDelivery(source) {
			return captureschedule.Decision{Reason: "unsupported_source"}, nil
		}
		o, found, err := s.scheduleOffer(ctx, tx, sessionID, source, b.Start, in)
		if err != nil {
			return none, err
		}
		if found {
			snap.Offers = append(snap.Offers, o)
		}
	}
	snap.Now = s.Now()
	return captureschedule.Next(snap, in.Profiles), nil
}

func (s *Store) scheduleOffer(ctx context.Context, tx *sql.Tx, sessionID string, source domain.Source, start time.Time, in CaptureScheduleInput) (captureschedule.Offer, bool, error) {
	var o captureschedule.Offer
	var runID, status string
	var raw sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT r.id,r.status,c.payload_json FROM runs r
        LEFT JOIN bridge_commands c ON c.run_id=r.id AND c.status='queued' AND c.type='collect_visible'
        WHERE r.session_id=? AND r.source=? AND r.status IN ('queued','waiting_for_bridge')
        ORDER BY c.created_at,c.rowid LIMIT 1`, sessionID, source).Scan(&runID, &status, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return o, false, nil
	}
	if err != nil {
		return o, false, err
	}
	if status == "queued" && !raw.Valid {
		// A first turn can be projected before StartRun. Never synthesize a
		// continuation, and never return this placeholder grant to a caller.
		grant := capturebudget.Offer("preview", string(source), start)
		o.Request = capturebudget.ClaimRequest{Source: string(source), Grant: &grant, Delivery: capturebudget.Delivery{Seq: 1}}
	} else if status == "waiting_for_bridge" && raw.Valid {
		payload, err := decodeCapturePayload(raw.String)
		if err != nil {
			return o, false, err
		}
		route, err := CaptureCollector(payload)
		if err != nil {
			return o, false, err
		}
		if route != "bridge" {
			return o, false, nil
		}
		o.Request, err = adapterRequest(source, payload)
		if err != nil {
			return o, false, err
		}
	} else {
		return o, false, nil
	}

	if !in.BridgeAllowed[source] {
		return o, true, nil
	}
	if err = requireSourceCaptureAllowed(ctx, tx, source); errors.Is(err, ErrSourceCapturePaused) {
		return o, true, nil
	}
	if err != nil {
		return o, false, err
	}
	gate, err := s.captureCommandClaimGate(ctx, tx, runID)
	if err != nil {
		return o, false, err
	}
	// Protected checkpoints are headless only. This preview is Bridge only.
	if gate.paused || gate.protected {
		return o, true, nil
	}
	if err = rejectManualPilotRun(ctx, tx, runID); err != nil {
		return o, false, err
	}
	o.Permitted = true
	o.Pacing, err = s.captureBehaviorDecision(ctx, tx, source, in.Policy)
	return o, true, err
}
