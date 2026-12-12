//go:build legacy_headless && !without_legacy_headless

package quiet

import (
	"context"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/collection/headless"
	"github.com/abangkis/AkuSidecar/internal/collection/workerassets"
	"github.com/abangkis/AkuSidecar/internal/collection/workerdiagnostics"
)

func TestWorkerDiagnosticsThroughLaunchersLegacy(t *testing.T) {
	testWorkerDiagnostics(t, "headless", func(ctx context.Context, paths workerassets.Paths, diagnostics *workerdiagnostics.Diagnostics) diagnosticWorker {
		process, err := headless.Launch(ctx, headless.Options{
			Node: paths.Node, Pin: paths.Pin, Worker: paths.Worker, BridgePath: paths.BridgePath,
			Chrome: paths.Node, Profile: t.TempDir(), ProfileDirectory: "Default", Diagnostics: diagnostics,
		})
		if process != nil {
			t.Cleanup(process.Terminate)
		}
		if err != nil {
			t.Fatal(err)
		}

		return diagnosticWorker{process.Capture, process.CloseForRetry}
	})
}
