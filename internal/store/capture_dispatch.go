package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/abangkis/AkuSidecar/internal/batchbehavior"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// SessionCaptureCommandsDrained reports whether every command for a session
// is terminal. A bounded ordinal supports safe hybrid-driver handoff after all
// sources preceding the next run have fully drained.
func (s *Store) SessionCaptureCommandsDrained(ctx context.Context, sessionID string, beforeOrdinal *int) (bool, error) {
	query := `SELECT COUNT(*) FROM bridge_commands c JOIN runs r ON r.id=c.run_id WHERE r.session_id=? AND c.status IN ('queued','claimed')`
	args := []any{sessionID}
	if beforeOrdinal != nil {
		query += ` AND r.ordinal<?`
		args = append(args, *beforeOrdinal)
	}
	var outstanding int
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&outstanding); err != nil {
		return false, err
	}
	return outstanding == 0, nil
}

func (s *Store) StartRun(ctx context.Context, runID string, payload map[string]any) (domain.BridgeCommand, error) {
	run, err := s.GetRun(ctx, runID)
	if err != nil {
		return domain.BridgeCommand{}, err
	}
	now := s.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.BridgeCommand{}, err
	}
	defer tx.Rollback()
	if err := requireSourceCaptureAllowed(ctx, tx, run.Source); err != nil {
		return domain.BridgeCommand{}, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE sessions SET status='running',active_source=?,started_at=COALESCE(started_at,?) WHERE id=?`, run.Source, now, run.SessionID); err != nil {
		return domain.BridgeCommand{}, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE runs SET status='waiting_for_bridge',stage='capture',started_at=COALESCE(started_at,?) WHERE id=?`, now, runID); err != nil {
		return domain.BridgeCommand{}, err
	}
	command := domain.BridgeCommand{ID: domain.NewID("command"), RunID: runID, Type: "collect_visible", Status: "queued", Payload: payload, CreatedAt: now}
	raw, _ := json.Marshal(payload)
	if _, err = tx.ExecContext(ctx, `INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at) VALUES(?,?,?,'queued',?,?)`, command.ID, runID, command.Type, string(raw), now); err != nil {
		return domain.BridgeCommand{}, err
	}
	if err = tx.Commit(); err != nil {
		return domain.BridgeCommand{}, err
	}
	return command, nil
}

func (s *Store) QueueFollowUp(ctx context.Context, runID string, payload map[string]any) (domain.BridgeCommand, error) {
	return s.queueFollowUp(ctx, runID, payload, false, true)
}

func (s *Store) QueueAdapterFollowUp(ctx context.Context, runID string, payload map[string]any, evaluatePrefix bool) (domain.BridgeCommand, error) {
	return s.queueFollowUp(ctx, runID, payload, true, evaluatePrefix)
}

func (s *Store) queueFollowUp(ctx context.Context, runID string, payload map[string]any, progressive, evaluatePrefix bool) (domain.BridgeCommand, error) {
	command := domain.BridgeCommand{ID: domain.NewID("command"), RunID: runID, Type: "collect_visible", Status: "queued", Payload: payload, CreatedAt: domain.Now()}
	raw, _ := json.Marshal(payload)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.BridgeCommand{}, err
	}
	defer tx.Rollback()
	var source domain.Source
	if err := tx.QueryRowContext(ctx, `SELECT source FROM runs WHERE id=?`, runID).Scan(&source); err != nil {
		return domain.BridgeCommand{}, err
	}
	if err := requireSourceCaptureAllowed(ctx, tx, source); err != nil {
		return domain.BridgeCommand{}, err
	}
	reusePrefix := false
	if progressive && source == domain.SourceX && payload["adapterGrant"] == nil {
		route, routeErr := CaptureCollector(payload)
		if routeErr != nil || route != "bridge" || integerValue(payload["acquisitionRound"]) != 2 || payload["adapterDelivery"] != nil {
			return domain.BridgeCommand{}, errors.New("invalid progressive X follow-up")
		}
	} else if progressive {
		if route, routeErr := CaptureCollector(payload); routeErr != nil || route != "bridge" {
			return domain.BridgeCommand{}, errors.New("invalid adapter follow-up route")
		}
		delivery, _ := payload["adapterDelivery"].(map[string]any)
		seq := integerValue(delivery["seq"])
		if payload["adapterGrant"] == nil || seq < 2 || seq != integerValue(payload["acquisitionRound"]) {
			return domain.BridgeCommand{}, errors.New("invalid adapter follow-up")
		}
		// Serialize the new command with the accepted prefix. Replaying a
		// previous sequence cannot enqueue a command or reset the checkpoint.
		var accepted int
		var ready bool
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*), EXISTS(SELECT 1 FROM progressive_evaluations WHERE run_id=? AND result_json IS NOT NULL) FROM observations WHERE run_id=?`, runID, runID).Scan(&accepted, &ready); err != nil {
			return domain.BridgeCommand{}, err
		}
		reusePrefix = accepted > 1
		if seq != accepted+1 || (reusePrefix && (!ready || (evaluatePrefix && source != domain.SourceX) || delivery["stream"] != true)) {
			return domain.BridgeCommand{}, errors.New("invalid adapter sequence or prefix")
		}
	}
	updated, err := tx.ExecContext(ctx, `UPDATE runs SET status='waiting_for_bridge',stage='follow_up_capture' WHERE id=? AND status='reasoning'`, runID)
	if err == nil {
		if n, countErr := updated.RowsAffected(); countErr != nil || n != 1 {
			return domain.BridgeCommand{}, errors.New("run no longer eligible for follow-up")
		}
		if progressive && reusePrefix && evaluatePrefix {
			// Arm the next checkpoint atomically with the X command. A failed
			// queue preserves the old prefix, an interrupted evaluation fails closed.
			_, err = tx.ExecContext(ctx, "UPDATE progressive_evaluations SET result_json=NULL WHERE run_id=?", runID)
		} else if progressive && !reusePrefix {
			// NULL means interrupted or pending. An intentionally empty prefix is
			// complete at queue time, even if the process stops before the next claim.
			var result any
			if !evaluatePrefix {
				result = "{}"
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO progressive_evaluations(run_id,result_json) VALUES(?,?)", runID, result)
		}
	}
	if err != nil {
		return domain.BridgeCommand{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at) VALUES(?,?,?,'queued',?,?)`, command.ID, runID, command.Type, string(raw), command.CreatedAt); err != nil {
		return domain.BridgeCommand{}, err
	}
	if err = tx.Commit(); err != nil {
		return domain.BridgeCommand{}, err
	}
	return command, nil
}

func (s *Store) ClaimCommand(ctx context.Context, runID, bridgeID string) (*domain.BridgeCommand, error) {
	return s.claimCommand(ctx, runID, bridgeID, "")
}

// ClaimCommandForCollector fences the immutable route before changing durable
// claim state. A command belonging to another consumer remains queued.
func (s *Store) ClaimCommandForCollector(ctx context.Context, runID, bridgeID, collector string) (*domain.BridgeCommand, error) {
	return s.claimCommand(ctx, runID, bridgeID, collector)
}

func (s *Store) claimCommand(ctx context.Context, runID, bridgeID, collector string) (*domain.BridgeCommand, error) {
	return s.claimCommandWithBehavior(ctx, runID, bridgeID, collector, batchbehavior.Policy{})
}

func (s *Store) claimCommandWithBehavior(ctx context.Context, runID, bridgeID, collector string, policy batchbehavior.Policy) (*domain.BridgeCommand, error) {
	command, _, err := s.ClaimCommandWithDecision(ctx, runID, bridgeID, collector, policy)
	return command, err
}

// ClaimCommandWithDecision reports the outcome of the same transaction that
// reserves a command. Only an eligible queued command can carry a retry time.
func (s *Store) ClaimCommandWithDecision(ctx context.Context, runID, bridgeID, collector string, policy batchbehavior.Policy) (*domain.BridgeCommand, batchbehavior.Decision, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, batchbehavior.Decision{}, err
	}
	defer tx.Rollback()
	var captureSource domain.Source
	if err := tx.QueryRowContext(ctx, `SELECT source FROM runs WHERE id=?`, runID).Scan(&captureSource); err != nil {
		return nil, batchbehavior.Decision{}, err
	}
	if err := requireSourceCaptureAllowed(ctx, tx, captureSource); err != nil {
		return nil, batchbehavior.Decision{}, err
	}
	gate, err := s.captureCommandClaimGate(ctx, tx, runID)
	if err != nil || gate.paused || gate.protected && !gate.allowed {
		return nil, batchbehavior.Decision{}, err
	}
	if err := rejectManualPilotRun(ctx, tx, runID); err != nil {
		return nil, batchbehavior.Decision{}, err
	}
	var claimed, sameRun int
	if err = tx.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(MAX(CASE WHEN claimed.run_id=requested_run.id THEN 1 ELSE 0 END), 0)
		FROM bridge_commands claimed
		JOIN runs claimed_run ON claimed_run.id=claimed.run_id
		JOIN runs requested_run ON requested_run.id=?
		WHERE claimed.status='claimed' AND claimed_run.session_id=requested_run.session_id
	`, runID).Scan(&claimed, &sameRun); err != nil {
		return nil, batchbehavior.Decision{}, err
	}
	if sameRun != 0 {
		return nil, batchbehavior.Decision{Reason: "already_claimed"}, nil
	}
	var command domain.BridgeCommand
	var raw string
	err = tx.QueryRowContext(ctx, `SELECT id,run_id,type,status,payload_json,created_at FROM bridge_commands WHERE run_id=? AND status='queued' ORDER BY created_at LIMIT 1`, runID).Scan(&command.ID, &command.RunID, &command.Type, &command.Status, &raw, &command.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, batchbehavior.Decision{Reason: "empty"}, nil
	}
	if err != nil {
		return nil, batchbehavior.Decision{}, err
	}
	command.Payload, err = decodeCapturePayload(raw)
	if err != nil {
		return nil, batchbehavior.Decision{}, err
	}
	if gate.protected {
		var source string
		if err := tx.QueryRowContext(ctx, `SELECT source FROM runs WHERE id=?`, command.RunID).Scan(&source); err != nil {
			return nil, batchbehavior.Decision{}, errors.New("capture checkpoint route lookup failed")
		}
		if !accountCheckpointCommandEligible(gate.snapshot, domain.Source(source), command.Payload) {
			return nil, batchbehavior.Decision{}, nil
		}
	}
	route, err := CaptureCollector(command.Payload)
	if err != nil {
		return nil, batchbehavior.Decision{}, err
	}
	// The native owner registers its private permit after StartRun. No ordinary
	// claim (including an unfiltered one) may race that registration.
	if route == domain.CaptureDriverNativePilot || (collector != "" && route != collector) {
		return nil, batchbehavior.Decision{}, nil
	}
	if expiredQueuedBridgeCommand(command, s.Now()) {
		return nil, batchbehavior.Decision{}, nil
	}
	if claimed > 0 {
		return nil, batchbehavior.Decision{Reason: "capture_active"}, nil
	}
	decision, err := s.captureBehaviorDecision(ctx, tx, captureSource, policy)
	if err != nil || !decision.Allowed {
		return nil, decision, err
	}
	var progressiveX bool
	if command.Payload["adapterGrant"] == nil && captureSource == domain.SourceX && route == "bridge" && integerValue(command.Payload["acquisitionRound"]) == 2 {
		if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM progressive_evaluations WHERE run_id=?)", runID).Scan(&progressiveX); err != nil {
			return nil, batchbehavior.Decision{}, err
		}
	}
	if command.Payload["adapterGrant"] != nil || progressiveX {
		reason, err := admitAdapter(ctx, tx, &command, captureSource, s.Now())
		if err != nil {
			return nil, batchbehavior.Decision{}, err
		}
		if reason != "" {
			if _, err = tx.ExecContext(ctx, `UPDATE runs SET coverage_json=json_set(coverage_json,'$.adapterAdmissionStop',?) WHERE id=?`, reason, runID); err != nil {
				return nil, batchbehavior.Decision{}, err
			}
			failure := domain.Failure{Code: "capture_budget_exhausted", Stage: "capture", Message: "Adapter admission declined: " + reason}
			fallback, err := s.finishCaptureFailure(ctx, tx, command.ID, runID, failure, "queued", domain.Now())
			if err != nil {
				return nil, batchbehavior.Decision{}, err
			}
			if fallback {
				return nil, batchbehavior.Decision{Reason: "adapter_budget_fallback"}, nil
			}
			return nil, batchbehavior.Decision{Reason: "adapter_budget_stop"}, nil
		}
	}
	now := domain.Now()
	result, err := tx.ExecContext(ctx, `UPDATE bridge_commands SET status='claimed',claimed_by=?,claimed_at=? WHERE id=? AND status='queued'`, bridgeID, now, command.ID)
	if err != nil {
		return nil, batchbehavior.Decision{}, err
	}
	count, _ := result.RowsAffected()
	if count != 1 {
		return nil, batchbehavior.Decision{}, nil
	}
	if err = tx.Commit(); err != nil {
		return nil, batchbehavior.Decision{}, err
	}
	command.Status = "claimed"
	command.ClaimedAt = &now
	return &command, decision, nil
}

// CaptureCollector preserves legacy routing while rejecting unknown stamped
// contracts. The runtime driver identifies the profile owner, not its consumer.
func CaptureCollector(payload map[string]any) (string, error) {
	runtime, _ := payload["captureRuntime"].(map[string]any)
	driver, _ := runtime["driver"].(string)
	if value, exists := payload["captureCollector"]; exists {
		stamp, ok := value.(map[string]any)
		if !ok || (stamp["version"] != 1 && stamp["version"] != float64(1)) {
			return "", errors.New("unsupported capture collector stamp")
		}
		backend, _ := stamp["backend"].(string)
		if (backend == domain.CaptureDriverNativePilot) != (driver == domain.CaptureDriverNativePilot) {
			return "", errors.New("native pilot requires matching runtime and collector")
		}
		switch backend {
		case "bridge", "browser_quiet_hidden", "headless", domain.CaptureDriverNativePilot:
			return backend, nil
		default:
			return "", errors.New("unsupported capture collector backend")
		}
	}
	if driver == domain.CaptureDriverNativePilot {
		return "", errors.New("missing native pilot collector stamp")
	}
	if driver == "headless" {
		return "headless", nil
	}
	return "bridge", nil
}

func decodeCapturePayload(raw string) (map[string]any, error) {
	var payload map[string]any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return nil, errors.New("invalid capture payload JSON")
	}
	return payload, nil
}

// FirstCommandCollector pins all acquisition rounds to the first durable
// command, including queued work restored before managed runtime attachment.
func (s *Store) FirstCommandCollector(ctx context.Context, runID string) (string, bool, error) {
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT payload_json FROM bridge_commands WHERE run_id=? ORDER BY created_at,rowid LIMIT 1`, runID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	payload, err := decodeCapturePayload(raw)
	if err != nil {
		return "", true, err
	}
	route, err := CaptureCollector(payload)
	return route, true, err
}

// FirstCommandCaptureDriver reads the first command's durable runtime stamp.
// It never derives a replacement from current settings or the attached owner.
func (s *Store) FirstCommandCaptureDriver(ctx context.Context, runID string) (string, bool, error) {
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT payload_json FROM bridge_commands WHERE run_id=? ORDER BY created_at,rowid LIMIT 1`, runID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	payload, err := decodeCapturePayload(raw)
	if err != nil {
		return "", true, err
	}
	stamp, exists := payload["captureRuntime"]
	if !exists {
		return "", false, nil
	}
	identity, ok := stamp.(map[string]any)
	if !ok {
		return "", true, errors.New("invalid durable capture runtime stamp")
	}
	driver, ok := identity["driver"].(string)
	if !ok || (driver != "browser" && driver != "headless" && driver != domain.CaptureDriverNativePilot) {
		return "", true, errors.New("invalid durable capture runtime driver")
	}
	return driver, true, nil
}

func (s *Store) ExpiredBridgeCommands(ctx context.Context, now time.Time) ([]domain.BridgeCommand, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id,run_id,type,status,payload_json,created_at,claimed_at
		FROM bridge_commands
		WHERE (status='queued' OR status='claimed' AND claimed_at IS NOT NULL)
		AND NOT EXISTS (SELECT 1 FROM runs r JOIN meta m ON m.key='manual_pilot_session_v1:'||r.session_id WHERE r.id=bridge_commands.run_id)
		ORDER BY claimed_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var expired []domain.BridgeCommand
	for rows.Next() {
		var command domain.BridgeCommand
		var raw string
		var claimedAt sql.NullString
		if err := rows.Scan(&command.ID, &command.RunID, &command.Type, &command.Status, &raw, &command.CreatedAt, &claimedAt); err != nil {
			return nil, err
		}
		decodeJSON(raw, &command.Payload)
		if command.Status == "queued" {
			if expiredQueuedBridgeCommand(command, now) {
				expired = append(expired, command)
			}
			continue
		}
		claimed, err := time.Parse(time.RFC3339Nano, claimedAt.String)
		if err != nil {
			continue
		}
		decodeJSON(raw, &command.Payload)
		if now.Before(claimed.Add(bridgeCommandLease(command.Payload))) {
			continue
		}
		command.ClaimedAt = &claimedAt.String
		expired = append(expired, command)
	}
	return expired, rows.Err()
}

func bridgeCommandLease(payload map[string]any) time.Duration {
	const (
		minimum = 60 * time.Second
		maximum = 3 * time.Minute
		grace   = 30 * time.Second
	)
	milliseconds := grace.Milliseconds()
	for _, key := range []string{"sourceHydrationTimeoutMs", "captureTimeoutMs", "pendingContentTimeoutMs"} {
		milliseconds += int64(numericPayloadValue(payload[key]))
	}
	retryBudget := int64(numericPayloadValue(payload["qualityRetryBudget"]))
	if retryBudget > 0 {
		milliseconds += retryBudget * int64(numericPayloadValue(payload["qualityRetrySettleMs"]))
	}
	lease := time.Duration(milliseconds) * time.Millisecond
	if lease < minimum {
		return minimum
	}
	if lease > maximum {
		return maximum
	}
	return lease
}

func numericPayloadValue(value any) float64 {
	switch typed := value.(type) {
	case float64:
		return typed
	case float32:
		return float64(typed)
	case int:
		return float64(typed)
	case int64:
		return float64(typed)
	case json.Number:
		number, _ := typed.Float64()
		return number
	default:
		return 0
	}
}

func (s *Store) PendingBridgeRunID(ctx context.Context) (string, error) {
	var runID string
	err := s.db.QueryRowContext(ctx, `
		SELECT r.id FROM runs r
		JOIN bridge_commands c ON c.run_id=r.id
		WHERE r.status='waiting_for_bridge' AND c.status='queued'
		ORDER BY c.created_at LIMIT 1`).Scan(&runID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return runID, err
}

func (s *Store) PendingRunIDForCollector(ctx context.Context, collector string) (string, error) {
	return s.PendingRunIDForCollectorExcept(ctx, collector, "")
}

// PendingRunIDForCollectorExcept selects an ordinary route without changing
// admission policy. The Engine may reserve X for its private manual route.
func (s *Store) PendingRunIDForCollectorExcept(ctx context.Context, collector string, excluded domain.Source) (string, error) {
	return s.PendingRunIDForCollectorExceptSources(ctx, collector, []domain.Source{excluded})
}

func (s *Store) PendingRunIDForCollectorExceptSources(ctx context.Context, collector string, excluded []domain.Source) (string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.id,c.payload_json,r.source FROM runs r JOIN bridge_commands c ON c.run_id=r.id WHERE r.status='waiting_for_bridge' AND c.status='queued' ORDER BY c.created_at,c.rowid`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	for rows.Next() {
		var id, raw string
		var source domain.Source
		if err := rows.Scan(&id, &raw, &source); err != nil {
			return "", err
		}
		skip := false
		for _, v := range excluded {
			if v == source {
				skip = true
			}
		}
		if skip {
			continue
		}
		payload, err := decodeCapturePayload(raw)
		if err != nil {
			continue // Corrupt work is never admitted as a legacy Bridge route.
		}
		route, routeErr := CaptureCollector(payload)
		if routeErr == nil && route == collector {
			return id, nil
		}
	}
	return "", rows.Err()
}

// Browser dispatch has a bounded pre-claim budget independent of capture time.
// Native collectors have their own owner deadline and must not be expired here.
const bridgeDispatchWait = 2 * time.Minute

func expiredQueuedBridgeCommand(command domain.BridgeCommand, now time.Time) bool {
	if command.Status != "queued" {
		return false
	}
	route, err := CaptureCollector(command.Payload)
	if err != nil || route != "bridge" {
		return false
	}
	created, err := time.Parse(time.RFC3339Nano, command.CreatedAt)
	return err == nil && !now.Before(created.Add(bridgeDispatchWait))
}
