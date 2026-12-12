package workerdiagnostics

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"time"

	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/eventstream"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
	d "github.com/abangkis/ai4u-diagnostics-go/pkg/diagnostics"
)

const (
	maxDiagnosticLine = 1024
	workerEventLimit  = 16
)

type workerEvent struct {
	Operation          d.Operation `json:"operation"`
	Phase              d.Phase     `json:"phase"`
	Level              string      `json:"level"`
	Reason             string      `json:"reason"`
	Sequence           uint64      `json:"sequence"`
	BrowserLifecycleID string      `json:"browser_lifecycle_id"`
}

// Diagnostics shares a bounded event budget across Quiet worker replacements.
type Diagnostics struct {
	quiet chan workerEvent
}

func New(ctx context.Context, logger *log.Logger) *Diagnostics {
	sink := &Diagnostics{quiet: make(chan workerEvent, workerEventLimit)}
	go forwardWorkerEvents(ctx, logger, sink.quiet)
	return sink
}

func forwardWorkerEvents(ctx context.Context, logger *log.Logger, events <-chan workerEvent) {
	eventstream.Drain(ctx, events, workerEventLimit, time.Minute, func(e workerEvent) {
		operational.Report(logger, e.Operation, e.Phase, "failed", operational.Fields{
			"launcher": "quiet", "sequence": e.Sequence, "reason": e.Reason,
		})
	})
}

func (s *Diagnostics) QuietStderr() io.Writer {
	if s == nil {
		return io.Discard
	}
	return workerStream(s.quiet)
}

func workerStream(events chan<- workerEvent) io.Writer {
	return eventstream.Lines(maxDiagnosticLine, func(line []byte) {
		var e workerEvent
		if json.Unmarshal(line, &e) != nil || e.Operation != "quiet_worker" || e.Sequence == 0 || e.Sequence > 1<<53-1 {
			return
		}
		switch e.Phase {
		case "request_failed", "shutdown_close", "interrupt_close", "fatal":
		default:
			return
		}
		if e.Level != "error" || e.BrowserLifecycleID != "" {
			return
		}
		if e.Reason != "worker_error" && !collection.KnownWorkerReason(e.Reason) {
			return
		}
		eventstream.Offer(events, e)
	})
}
