package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/abangkis/AkuSidecar/internal/adaptiveupdate"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

const maxAutoUpdateSchedulerReceipts = 32
const autoUpdateUsageLimitPauseKey = "auto_update_usage_limit_pause"

type AutoUpdateScheduleState = adaptiveupdate.ScheduleState

func (s *Store) PauseAutoUpdateForUsageLimit(ctx context.Context, pause domain.AutoUpdateUsageLimitPause) error {
	if pause.PausedAt == "" {
		pause.PausedAt = s.Now().UTC().Format(time.RFC3339Nano)
	}
	raw, err := json.Marshal(pause)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO meta(key,value) VALUES(?,?)
		ON CONFLICT(key) DO NOTHING`, autoUpdateUsageLimitPauseKey, string(raw))
	return err
}

func (s *Store) AutoUpdateUsageLimitPause(ctx context.Context) (*domain.AutoUpdateUsageLimitPause, error) {
	var raw string
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key=?`, autoUpdateUsageLimitPauseKey).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	var pause domain.AutoUpdateUsageLimitPause
	if err := json.Unmarshal([]byte(raw), &pause); err != nil {
		return nil, fmt.Errorf("decode Auto Update usage-limit pause: %w", err)
	}
	return &pause, nil
}

func (s *Store) ConfirmAutoUpdateUsageRestored(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM meta WHERE key=?`, autoUpdateUsageLimitPauseKey); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE auto_update_state SET last_error='' WHERE id=1`); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) RecordAutoUpdateUIAccess(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `UPDATE auto_update_state SET last_ui_access_at=? WHERE id=1`, s.Now().UTC().Format(time.RFC3339Nano))
	return err
}

func (s *Store) RecordAutoUpdateAttempt(ctx context.Context, message string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE auto_update_state SET last_attempt_at=?,last_error=? WHERE id=1`, s.Now().UTC().Format(time.RFC3339Nano), message)
	return err
}

func (s *Store) RecordAutoUpdateSchedulerTick(ctx context.Context, receipt domain.AutoUpdateTickReceipt) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	receipts, err := autoUpdateSchedulerReceiptsTx(ctx, tx)
	if err != nil {
		return err
	}
	receipts = append([]domain.AutoUpdateTickReceipt{receipt}, receipts...)
	if len(receipts) > maxAutoUpdateSchedulerReceipts {
		receipts = receipts[:maxAutoUpdateSchedulerReceipts]
	}
	if err := writeAutoUpdateSchedulerReceiptsTx(ctx, tx, receipts); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO meta(key,value) VALUES('auto_update_scheduler_tick_at',?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, receipt.TickAt); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) CompleteAutoUpdateSchedulerTick(ctx context.Context, receipt domain.AutoUpdateTickReceipt) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	receipts, err := autoUpdateSchedulerReceiptsTx(ctx, tx)
	if err != nil {
		return err
	}
	found := false
	for index := range receipts {
		if receipts[index].ID == receipt.ID {
			receipts[index] = receipt
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("Auto Update scheduler receipt %s was not found", receipt.ID)
	}
	if err := writeAutoUpdateSchedulerReceiptsTx(ctx, tx, receipts); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) AutoUpdateSchedulerReceipts(ctx context.Context, limit int) ([]domain.AutoUpdateTickReceipt, error) {
	var raw sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key='auto_update_scheduler_receipts'`).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return []domain.AutoUpdateTickReceipt{}, nil
		}
		return nil, err
	}
	var receipts []domain.AutoUpdateTickReceipt
	if err := json.Unmarshal([]byte(raw.String), &receipts); err != nil {
		return nil, fmt.Errorf("decode Auto Update scheduler receipts: %w", err)
	}
	if limit > 0 && len(receipts) > limit {
		receipts = receipts[:limit]
	}
	return receipts, nil
}

func autoUpdateSchedulerReceiptsTx(ctx context.Context, tx *sql.Tx) ([]domain.AutoUpdateTickReceipt, error) {
	var raw sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT value FROM meta WHERE key='auto_update_scheduler_receipts'`).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return []domain.AutoUpdateTickReceipt{}, nil
		}
		return nil, err
	}
	var receipts []domain.AutoUpdateTickReceipt
	if err := json.Unmarshal([]byte(raw.String), &receipts); err != nil {
		return nil, fmt.Errorf("decode Auto Update scheduler receipts: %w", err)
	}
	return receipts, nil
}

func writeAutoUpdateSchedulerReceiptsTx(ctx context.Context, tx *sql.Tx, receipts []domain.AutoUpdateTickReceipt) error {
	raw, err := json.Marshal(receipts)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO meta(key,value) VALUES('auto_update_scheduler_receipts',?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, string(raw))
	return err
}

func (s *Store) RecordAutoUpdateSuccess(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `UPDATE auto_update_state SET last_success_at=?,last_error='' WHERE id=1`, s.Now().UTC().Format(time.RFC3339Nano))
	return err
}

func (s *Store) AutoUpdateScheduleState(ctx context.Context) (AutoUpdateScheduleState, error) {
	var value AutoUpdateScheduleState
	var access, attempt, success, vacancy, schedulerTick sql.NullString
	if err := s.db.QueryRowContext(ctx, `
		SELECT last_ui_access_at,last_attempt_at,last_success_at,
		  (SELECT value FROM meta WHERE key='auto_update_queue_vacancy_at'),
		  (SELECT value FROM meta WHERE key='auto_update_scheduler_tick_at')
		FROM auto_update_state WHERE id=1`).Scan(&access, &attempt, &success, &vacancy, &schedulerTick); err != nil {
		return value, err
	}
	value.LastUIAccessAt, value.LastAttemptAt, value.LastSuccessAt = access.String, attempt.String, success.String
	value.LastQueueVacancyAt = vacancy.String
	value.LastSchedulerTickAt = schedulerTick.String
	return value, nil
}

func (s *Store) SessionPolicy(ctx context.Context, sessionID string, coverage map[string]any) (domain.UpdatePolicy, string, error) {
	var state string
	err := s.db.QueryRowContext(ctx, `SELECT state FROM auto_update_batches WHERE session_id=?`, sessionID).Scan(&state)
	hasPreparedDelivery := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return domain.UpdatePolicy{}, "", err
	}
	policy := domain.UpdatePolicy{
		Trigger:         domain.UpdateTriggerUser,
		Delivery:        domain.UpdateDeliveryVisible,
		BudgetAuthority: domain.BudgetAuthorityUser,
	}
	if hasPreparedDelivery {
		policy.Trigger = domain.UpdateTriggerScheduler
		policy.Delivery = domain.UpdateDeliveryPrepared
		policy.BudgetAuthority = domain.BudgetAuthorityAutomatic
	}
	if value, ok := coverage["trigger"].(string); ok && value != "" {
		policy.Trigger = domain.UpdateTrigger(value)
	}
	if value, ok := coverage["delivery"].(string); ok && value != "" {
		policy.Delivery = domain.UpdateDelivery(value)
	}
	if value, ok := coverage["budgetAuthority"].(string); ok && value != "" {
		policy.BudgetAuthority = domain.BudgetAuthority(value)
	}
	if err := policy.Validate(); err != nil {
		return domain.UpdatePolicy{}, "", err
	}
	return policy, state, nil
}
