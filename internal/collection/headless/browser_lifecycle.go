package headless

import (
	"context"
	"encoding/json"
)

// BrowserLifecycle describes the owned browser that handled a capture RPC.
// An empty State means the worker did not supply attributable evidence.
type BrowserLifecycle struct {
	State      string `json:"state"`
	ID         string `json:"id"`
	PreviousID string `json:"previousId"`
}

type browserLifecycleKey struct{}

// ObserveBrowserLifecycle opts one capture command into optional RPC evidence.
// The caller supplies a fresh destination and reads it after Capture returns.
func ObserveBrowserLifecycle(ctx context.Context, evidence *BrowserLifecycle) context.Context {
	return context.WithValue(ctx, browserLifecycleKey{}, evidence)
}

func browserLifecycleFromContext(ctx context.Context) *BrowserLifecycle {
	evidence, _ := ctx.Value(browserLifecycleKey{}).(*BrowserLifecycle)
	return evidence
}

func parseBrowserLifecycle(raw json.RawMessage) BrowserLifecycle {
	var evidence BrowserLifecycle
	if len(raw) > 256 || json.Unmarshal(raw, &evidence) != nil || !browserLifecycleIDPattern.MatchString(evidence.ID) {
		return BrowserLifecycle{}
	}
	switch evidence.State {
	case "warm_reuse":
		if evidence.PreviousID == "" {
			return evidence
		}
	case "cold_resume":
		if evidence.PreviousID != evidence.ID && browserLifecycleIDPattern.MatchString(evidence.PreviousID) {
			return evidence
		}
	}
	return BrowserLifecycle{}
}
