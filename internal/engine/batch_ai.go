package engine

import (
	"context"
	"errors"
	"time"

	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Keep the parent alive for selection, composition and durable completion.
const timelineReserve = 5 * time.Second

var errBatchAITime = errors.New("prepared batch AI time exhausted")

// Use the persisted start even after a restart. The store clock can differ
// from the process clock, so translate only the remaining interval.
func (e *Engine) batchAIDeadline(session domain.Session) time.Time {
	if session.Delivery != domain.UpdateDeliveryPrepared {
		return time.Time{}
	}
	now := time.Now()
	start, err := time.Parse(time.RFC3339Nano, session.CreatedAt)
	if err != nil {
		return now
	}
	window := time.Duration(capturebudget.DeadlineMS)*time.Millisecond - timelineReserve
	return now.Add(min(window, start.Add(window).Sub(e.store.Now())))
}

func (e *Engine) batchAIContext(ctx context.Context, session domain.Session) (context.Context, context.CancelFunc) {
	deadline := e.batchAIDeadline(session)
	if deadline.IsZero() {
		return ctx, func() {}
	}
	return context.WithDeadlineCause(ctx, deadline, errBatchAITime)
}
