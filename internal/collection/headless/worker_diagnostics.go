package headless

import (
	"context"
	"log"

	"github.com/abangkis/AkuSidecar/internal/collection/workerdiagnostics"
)

type WorkerDiagnostics = workerdiagnostics.Diagnostics

func NewWorkerDiagnostics(ctx context.Context, logger *log.Logger) *WorkerDiagnostics {
	return workerdiagnostics.New(ctx, logger)
}
