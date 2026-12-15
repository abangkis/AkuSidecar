package engine

import (
	"context"
	"time"

	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
)

func (e *Engine) recordCaptureBudgetShadow(ctx context.Context, id string) {
	shadow, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
	defer cancel()
	if err := e.store.RecordCaptureBudgetShadow(shadow, id); err != nil {
		operational.Problem(e.logger, "capture_budget", "shadow", "degraded", err, id)
	}
}
