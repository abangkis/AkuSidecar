package workerprotocol

import (
	"context"

	"github.com/abangkis/AkuSidecar/internal/diagnostics/resourcelifecycle"
)

// BrowserLifecycle describes the owned browser that handled a capture RPC.
// An empty State means the worker did not supply attributable evidence.
type BrowserLifecycle = resourcelifecycle.Evidence

type browserLifecycleKey struct{}

// ObserveBrowserLifecycle opts one capture command into optional RPC evidence.
// The caller supplies a fresh destination and reads it after Capture returns.
func ObserveBrowserLifecycle(ctx context.Context, evidence *BrowserLifecycle) context.Context {
	return context.WithValue(ctx, browserLifecycleKey{}, evidence)
}

// BrowserLifecycleFromContext returns the evidence destination for this capture, if requested.
func BrowserLifecycleFromContext(ctx context.Context) *BrowserLifecycle {
	evidence, _ := ctx.Value(browserLifecycleKey{}).(*BrowserLifecycle)
	return evidence
}
