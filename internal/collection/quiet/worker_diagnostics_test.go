package quiet

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/collection/workerassets"
	"github.com/abangkis/AkuSidecar/internal/collection/workerdiagnostics"
	"github.com/abangkis/AkuSidecar/internal/collection/workerprotocol"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Holding the Sidecar sink lets the test exercise real RPC and retirement under log backpressure.
type delayedWorkerLog struct {
	rows    chan string
	release chan struct{}
}

func (l *delayedWorkerLog) Write(data []byte) (int, error) {
	l.rows <- string(data)
	<-l.release
	return len(data), nil
}

type diagnosticWorker struct {
	capture func(context.Context, domain.Source, map[string]any) (domain.Observation, error)
	retire  func(context.Context) error
}

func TestWorkerDiagnosticsThroughLaunchers(t *testing.T) {
	testWorkerDiagnostics(t, "quiet", func(ctx context.Context, paths workerassets.Paths, diagnostics *workerdiagnostics.Diagnostics) diagnosticWorker {
		// The capture fixture never creates or borrows a browser target.
		w := NewWorker(&Targets{version: json.RawMessage(`{"product":"Fixture"}`), closed: true}, Options{Paths: paths, Stderr: diagnostics.QuietStderr()})
		t.Cleanup(func() {
			if w.owner != nil {
				w.owner.Terminate()
			}
		})

		return diagnosticWorker{w.Capture, w.Retire}
	})
}

func testWorkerDiagnostics(t *testing.T, launcher string, launch func(ctx context.Context, paths workerassets.Paths, diagnostics *workerdiagnostics.Diagnostics) diagnosticWorker) {
	t.Helper()
	root := os.Getenv("AKU_WORKER_DIAGNOSTICS_SMOKE_RUNTIME")
	if root == "" {
		t.Skip("set AKU_WORKER_DIAGNOSTICS_SMOKE_RUNTIME to the packaged Windows Node runtime")
	}
	fixture, err := filepath.Abs("testdata/worker-diagnostics.mjs")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	logSink := &delayedWorkerLog{rows: make(chan string, 32), release: make(chan struct{})}
	release := sync.OnceFunc(func() { close(logSink.release) })
	defer release()
	node := filepath.Join(root, "node.exe")
	paths := workerassets.Paths{Node: node, Pin: filepath.Join(root, "node.pin.json"), Worker: fixture, BridgePath: filepath.Dir(fixture)}
	diagnostics := workerdiagnostics.New(ctx, log.New(logSink, "", 0))

	worker := launch(ctx, paths, diagnostics)
	_, err = worker.capture(ctx, domain.SourceX, map[string]any{})
	var failure *workerprotocol.CaptureError
	if !errors.As(err, &failure) || failure.Code != "login_required" || failure.Message != "private fixture detail" {
		t.Fatalf("unexpected RPC error: %v", err)
	}
	var line string
	select {
	case line = <-logSink.rows:
	case <-ctx.Done():
		t.Fatal("missing Sidecar worker diagnostic")
	}
	raw, found := bytes.CutPrefix([]byte(line), []byte("sidecar_activity "))
	var event struct {
		Operation, Phase, Outcome string
		Detail                    struct {
			Launcher, Reason string
			Sequence         int
		}
	}
	if !found || json.Unmarshal(raw, &event) != nil || bytes.Contains(raw, []byte("private")) ||
		event.Operation != "headless_worker" || event.Phase != "request_failed" || event.Outcome != "failed" ||
		event.Detail.Launcher != launcher || event.Detail.Reason != "login_required" || event.Detail.Sequence != 1 {
		t.Fatalf("unexpected diagnostic: %s", line)
	}
	observation, err := worker.capture(ctx, domain.SourceX, map[string]any{"burst": true})
	if err != nil || observation.Source != domain.SourceX {
		t.Fatalf("RPC stalled or corrupted during stderr burst: %v", err)
	}
	if err := worker.retire(ctx); err != nil {
		t.Fatalf("worker retirement: %v", err)
	}
	// The stalled sink queued the burst behind the controlled error. Its
	// first forwarded row must be the burst, not a duplicate request error.
	release()
	select {
	case next := <-logSink.rows:
		if strings.Contains(next, "private") || !strings.Contains(next, `"phase":"fatal"`) {
			t.Fatalf("unexpected next event: %s", next)
		}
	case <-ctx.Done():
		t.Fatal("no diagnostic after releasing the sink")
	}
}
