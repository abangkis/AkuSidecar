package captureactivity

import (
	"log"
	"time"

	d "github.com/abangkis/ai4u-diagnostics-go/pkg/diagnostics"
)

// FeedRecovery projects a received Bridge decision. The durable surface event
// remains the source of run attribution and deduplication across HTTP retries.
func FeedRecovery(logger *log.Logger, event, outcome string, detail map[string]any) {
	if logger == nil {
		return
	}
	var action, reason string
	switch {
	case event == "reused" && outcome == "hidden_feed_window_moved":
		action = "moved"
	case event == "reconciled" && outcome == "hidden_feed_window_declined":
		action = "declined"
		reason, _ = detail["reason"].(string)
		switch reason {
		case "already_attempted", "owner_mismatch", "ledger_mismatch", "journal_unavailable",
			"window_unavailable", "window_shared", "window_focused", "tab_mismatch", "tab_inactive",
			"tab_discarded", "navigation_pending", "tab_unavailable", "route_changed", "canonical_feed",
			"window_state", "document_unverified", "binding_changed":
		default:
			reason = "unknown"
		}
	default:
		return
	}
	state, _ := detail["previousWindowState"].(string)
	switch state {
	case "normal", "minimized", "maximized", "fullscreen", "locked-fullscreen":
	default:
		state = "unknown"
	}
	newTrace(logger, "surface_delivery", time.Now()).emit("feed_recovery", d.Observed[time.Duration]{},
		record{Producer: "bridge", Outcome: action, Reason: reason, PreviousWindowState: state})
}
