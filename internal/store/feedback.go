package store

import (
	"context"

	"fmt"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// FeedbackTiming records the stages of one routine Timeline feedback request.
// Pool wait deltas describe the whole DB pool during this request, including
// other concurrent work; they are not attributed solely to this request.
type FeedbackTiming struct {
	Lookup                time.Duration
	Hydration             time.Duration
	BeginTx               time.Duration
	Transaction           time.Duration
	Commit                time.Duration
	Total                 time.Duration
	PoolWaitCountDelta    int64
	PoolWaitDurationDelta time.Duration
}

type feedbackTimingKey struct{}

func WithFeedbackTiming(ctx context.Context, timing *FeedbackTiming) context.Context {
	return context.WithValue(ctx, feedbackTimingKey{}, timing)
}

func (s *Store) AddFeedback(ctx context.Context, timelineID string, input domain.Feedback) (domain.Feedback, error) {
	timing, _ := ctx.Value(feedbackTimingKey{}).(*FeedbackTiming)
	if timing != nil {
		started := time.Now()
		before := s.db.Stats()
		defer func() {
			after := s.db.Stats()
			timing.Total = time.Since(started)
			timing.PoolWaitCountDelta = after.WaitCount - before.WaitCount
			timing.PoolWaitDurationDelta = after.WaitDuration - before.WaitDuration
		}()
	}
	var sessionID, runID, evidenceKey string
	lookupStarted := time.Now()
	err := s.db.QueryRowContext(ctx, `
		SELECT t.session_id,t.run_id,t.evidence_key
		FROM timeline_items t
		WHERE t.id=?`, timelineID).Scan(&sessionID, &runID, &evidenceKey)
	if timing != nil {
		timing.Lookup = time.Since(lookupStarted)
	}
	if err != nil {
		return domain.Feedback{}, err
	}
	input.ID = domain.NewID("feedback")
	input.TimelineID = timelineID
	input.SessionID = sessionID
	input.RunID = runID
	input.EvidenceKey = evidenceKey
	input.Origin = "routine"
	input.CreatedAt = domain.Now()
	if err = input.Validate(); err != nil {
		return domain.Feedback{}, err
	}

	beginStarted := time.Now()
	tx, err := s.db.BeginTx(ctx, nil)
	if timing != nil {
		timing.BeginTx = time.Since(beginStarted)
	}
	if err != nil {
		return domain.Feedback{}, fmt.Errorf("begin feedback transaction: %w", err)
	}
	if timing != nil {
		transactionStarted := time.Now()
		defer func() { timing.Transaction = time.Since(transactionStarted) }()
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO feedback_events(id,timeline_id,session_id,run_id,evidence_key,direction,reason,created_at) VALUES(?,?,?,?,?,?,?,?)`, input.ID, input.TimelineID, input.SessionID, input.RunID, input.EvidenceKey, input.Direction, input.Reason, input.CreatedAt); err != nil {
		return domain.Feedback{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO preference_learning_ledger(event_id,source,evidence_key,direction,reason,origin,created_at,assessment_json,active) SELECT ?,source,evidence_key,?,?,'routine',?,assessment_json,1 FROM timeline_items WHERE id=?`, input.ID, input.Direction, input.Reason, input.CreatedAt, timelineID); err != nil {
		return domain.Feedback{}, fmt.Errorf("persist routine preference learning: %w", err)
	}
	commitStarted := time.Now()
	err = tx.Commit()
	if timing != nil {
		timing.Commit = time.Since(commitStarted)
	}
	if err != nil {
		return domain.Feedback{}, fmt.Errorf("commit feedback transaction: %w", err)
	}
	return input, nil
}
