package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func (s *Store) HasActiveSession(ctx context.Context) (bool, error) {
	var active bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sessions WHERE status IN ('queued','running'))`).Scan(&active)
	return active, err
}

func (s *Store) ActiveSession(ctx context.Context) (*domain.Session, error) {
	return s.activeSession(ctx, true)
}

func (s *Store) ActiveSessionSummary(ctx context.Context) (*domain.Session, error) {
	return s.activeSession(ctx, false)
}

func (s *Store) activeSession(ctx context.Context, includeItems bool) (*domain.Session, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM sessions WHERE status IN ('queued','running') ORDER BY created_at DESC LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	session, err := s.readSession(ctx, id, includeItems)
	return &session, err
}

func (s *Store) GetSession(ctx context.Context, id string) (domain.Session, error) {
	return s.readSession(ctx, id, true)
}

// GetSessionSummary loads policy and run progress without hydrating Timeline items.
func (s *Store) GetSessionSummary(ctx context.Context, id string) (domain.Session, error) {
	return s.readSession(ctx, id, false)
}

func (s *Store) readSession(ctx context.Context, id string, includeItems bool) (domain.Session, error) {
	var session domain.Session
	var active, started, completed, coverageRaw, errorRaw sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT id,intent,status,active_source,max_items_per_source,max_items_total,created_at,started_at,completed_at,coverage_json,error_json FROM sessions WHERE id=?`, id).Scan(&session.ID, &session.Intent, &session.Status, &active, &session.MaxItemsPerSource, &session.MaxItemsTotal, &session.CreatedAt, &started, &completed, &coverageRaw, &errorRaw)
	if err != nil {
		return domain.Session{}, err
	}
	if active.Valid {
		value := domain.Source(active.String)
		session.ActiveSource = &value
	}
	if started.Valid {
		session.StartedAt = &started.String
	}
	if completed.Valid {
		session.CompletedAt = &completed.String
	}
	decodeJSON(coverageRaw.String, &session.Coverage)
	if errorRaw.Valid {
		var failure domain.Failure
		decodeJSON(errorRaw.String, &failure)
		session.Error = &failure
	}
	policy, deliveryState, err := s.SessionPolicy(ctx, id, session.Coverage)
	if err != nil {
		return domain.Session{}, err
	}
	session.Trigger = policy.Trigger
	session.Delivery = policy.Delivery
	session.BudgetAuthority = policy.BudgetAuthority
	session.DeliveryState = deliveryState
	runs, err := s.listRuns(ctx, id)
	if err != nil {
		return domain.Session{}, err
	}
	session.Runs = runs
	session.ActiveSource = nil
	for _, run := range runs {
		if run.Status == "waiting_for_bridge" && run.BridgeCommandStatus == "claimed" {
			value := run.Source
			session.ActiveSource = &value
			break
		}
	}
	if session.ActiveSource == nil {
		for _, run := range runs {
			if run.Status == "reasoning" {
				value := run.Source
				session.ActiveSource = &value
				break
			}
		}
	}
	if session.ActiveSource == nil {
		for _, run := range runs {
			if run.Status == "waiting_for_bridge" || run.Status == "queued" {
				value := run.Source
				session.ActiveSource = &value
				break
			}
		}
	}
	if !includeItems {
		return session, nil
	}
	items, err := s.ListSessionItems(ctx, id)
	if err != nil {
		return domain.Session{}, err
	}
	session.Items = items
	return session, nil
}

func (s *Store) listRuns(ctx context.Context, sessionID string) ([]domain.Run, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT runs.id,runs.session_id,runs.source,runs.ordinal,runs.status,runs.stage,runs.created_at,runs.started_at,runs.completed_at,runs.summary,runs.coverage_json,runs.error_json,(SELECT bridge_commands.status FROM bridge_commands WHERE bridge_commands.run_id=runs.id ORDER BY bridge_commands.created_at DESC LIMIT 1),(SELECT payload_json FROM bridge_commands WHERE bridge_commands.run_id=runs.id ORDER BY created_at,rowid LIMIT 1),sessions.coverage_json FROM runs JOIN sessions ON sessions.id=runs.session_id WHERE runs.session_id=? ORDER BY runs.ordinal`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var runs []domain.Run
	for rows.Next() {
		var run domain.Run
		var started, completed, coverageRaw, errorRaw, commandStatus, commandPayload, plan sql.NullString
		if err := rows.Scan(&run.ID, &run.SessionID, &run.Source, &run.Ordinal, &run.Status, &run.Stage, &run.CreatedAt, &started, &completed, &run.Summary, &coverageRaw, &errorRaw, &commandStatus, &commandPayload, &plan); err != nil {
			return nil, err
		}
		if started.Valid {
			run.StartedAt = &started.String
		}
		if completed.Valid {
			run.CompletedAt = &completed.String
		}
		if commandStatus.Valid {
			run.BridgeCommandStatus = commandStatus.String
		}
		decodeJSON(coverageRaw.String, &run.Coverage)
		run.CaptureCollector = projectedRunCollector(run, commandPayload, plan)
		if errorRaw.Valid {
			var failure domain.Failure
			decodeJSON(errorRaw.String, &failure)
			run.Error = &failure
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func (s *Store) GetRun(ctx context.Context, id string) (domain.Run, error) {
	var run domain.Run
	var started, completed, coverageRaw, errorRaw, commandStatus, commandPayload, plan sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT runs.id,runs.session_id,runs.source,runs.ordinal,runs.status,runs.stage,runs.created_at,runs.started_at,runs.completed_at,runs.summary,runs.coverage_json,runs.error_json,(SELECT bridge_commands.status FROM bridge_commands WHERE bridge_commands.run_id=runs.id ORDER BY bridge_commands.created_at DESC LIMIT 1),(SELECT payload_json FROM bridge_commands WHERE bridge_commands.run_id=runs.id ORDER BY created_at,rowid LIMIT 1),sessions.coverage_json FROM runs JOIN sessions ON sessions.id=runs.session_id WHERE runs.id=?`, id).Scan(&run.ID, &run.SessionID, &run.Source, &run.Ordinal, &run.Status, &run.Stage, &run.CreatedAt, &started, &completed, &run.Summary, &coverageRaw, &errorRaw, &commandStatus, &commandPayload, &plan)
	if err != nil {
		return domain.Run{}, err
	}
	if started.Valid {
		run.StartedAt = &started.String
	}
	if completed.Valid {
		run.CompletedAt = &completed.String
	}
	if commandStatus.Valid {
		run.BridgeCommandStatus = commandStatus.String
	}
	decodeJSON(coverageRaw.String, &run.Coverage)
	run.CaptureCollector = projectedRunCollector(run, commandPayload, plan)
	if errorRaw.Valid {
		var failure domain.Failure
		decodeJSON(errorRaw.String, &failure)
		run.Error = &failure
	}
	return run, nil
}

// A native run can fail before its first command. The UI must never close an
// unrelated Browser surface in response to that run.
func projectedRunCollector(run domain.Run, command, plan sql.NullString) string {
	if command.Valid {
		return projectedCaptureCollector(command)
	}
	if supportedDailySource(run.Source) {
		var coverage map[string]any
		decodeJSON(plan.String, &coverage)
		policy, _ := coverage["collectionPolicy"].(string)
		drivers, _ := coverage["collectionSourceDrivers"].(map[string]any)
		if (policy == domain.SessionCollectionPolicyNativeDailyV1 || policy == domain.SessionCollectionPolicyNativePilotV1) &&
			drivers[string(run.Source)] == domain.CaptureDriverNativePilot {
			return domain.CaptureDriverNativePilot
		}
	}
	if run.Coverage["captureLifecycleOwner"] == "native_daily_v1" {
		return "headless"
	}
	return ""
}

// projectedCaptureCollector is lifecycle metadata, never proof or authority.
func projectedCaptureCollector(raw sql.NullString) string {
	if !raw.Valid {
		return ""
	}
	payload, err := decodeCapturePayload(raw.String)
	if err != nil {
		return "unknown"
	}
	route, err := CaptureCollector(payload)
	if err != nil {
		return "unknown"
	}
	return route
}
