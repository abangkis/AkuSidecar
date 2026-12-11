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
	"github.com/abangkis/AkuSidecar/internal/diagnostics/resourcelifecycle"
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

// Diagnostics is shared across worker replacements. Each launcher has its own
// queue and output budget, so a noisy worker cannot consume the other launcher's slots.
type Diagnostics struct {
	headless chan workerEvent
	quiet    chan workerEvent
}

func New(ctx context.Context, logger *log.Logger) *Diagnostics {
	sink := &Diagnostics{
		headless: make(chan workerEvent, workerEventLimit),
		quiet:    make(chan workerEvent, workerEventLimit),
	}
	go forwardWorkerEvents(ctx, logger, "headless", sink.headless)
	go forwardWorkerEvents(ctx, logger, "quiet", sink.quiet)
	return sink
}

func forwardWorkerEvents(ctx context.Context, logger *log.Logger, launcher string, events <-chan workerEvent) {
	eventstream.Drain(ctx, events, workerEventLimit, time.Minute, func(e workerEvent) {
		fields := operational.Fields{"launcher": launcher, "sequence": e.Sequence}
		if e.BrowserLifecycleID != "" {
			fields["browser_lifecycle_id"] = e.BrowserLifecycleID
		}
		outcome := "failed"
		if e.Level == "info" {
			outcome = "verified"
		} else {
			fields["reason"] = e.Reason
		}
		operational.Report(logger, e.Operation, e.Phase, outcome, fields)
	})
}

func (s *Diagnostics) HeadlessStderr() io.Writer {
	if s == nil {
		return io.Discard
	}
	return workerStream(s.headless, true)
}

func (s *Diagnostics) QuietStderr() io.Writer {
	if s == nil {
		return io.Discard
	}
	return workerStream(s.quiet, false)
}

func workerStream(events chan<- workerEvent, ownedBrowser bool) io.Writer {
	return eventstream.Lines(maxDiagnosticLine, func(line []byte) {
		var e workerEvent
		if json.Unmarshal(line, &e) != nil || e.Operation != "headless_worker" || e.Sequence == 0 || e.Sequence > 1<<53-1 {
			return
		}
		switch e.Phase {
		case "request_failed", "idle_close", "shutdown_close", "interrupt_close", "fatal":
		default:
			return
		}
		if e.BrowserLifecycleID != "" && (!ownedBrowser || e.Phase != "idle_close" || !resourcelifecycle.ValidID(e.BrowserLifecycleID)) {
			return
		}
		switch e.Level {
		case "info":
			if e.BrowserLifecycleID == "" || e.Reason != "" {
				return
			}
		case "error":
			if e.Reason != "worker_error" && !collection.KnownWorkerReason(e.Reason) {
				return
			}
		default:
			return
		}
		eventstream.Offer(events, e)
	})
}
