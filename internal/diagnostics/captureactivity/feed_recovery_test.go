package captureactivity

import (
	"bytes"
	"log"
	"strings"
	"testing"
)

func TestFeedRecoveryUsesClosedVocabulary(t *testing.T) {
	var out bytes.Buffer
	logger := log.New(&out, "", 0)
	detail := map[string]any{"reason": "window_focused", "previousWindowState": "normal", "url": "private", "tabId": 12345}
	FeedRecovery(logger, "reconciled", "hidden_feed_window_declined", detail)
	FeedRecovery(logger, "reused", "hidden_feed_window_moved", detail)
	FeedRecovery(logger, "reconciled", "hidden_feed_window_declined", map[string]any{"reason": "private", "previousWindowState": "private"})
	FeedRecovery(logger, "reconciled", "preparation_failed", detail)
	FeedRecovery(logger, "created", "hidden_feed_window_moved", detail)
	FeedRecovery(nil, "reused", "hidden_feed_window_moved", nil)
	line := out.String()
	if strings.Count(line, "capture_activity ") != 3 || strings.Contains(line, "private") || strings.Contains(line, "12345") {
		t.Fatalf("unbounded recovery diagnostics %q", line)
	}
	for _, token := range []string{`"operation":"surface_delivery"`, `"phase":"feed_recovery"`, `"sequence":1`, `"outcome":"moved"`, `"outcome":"declined"`, `"reason":"window_focused"`, `"reason":"unknown"`, `"previous_window_state":"normal"`} {
		if !strings.Contains(line, token) {
			t.Errorf("missing %s in %s", token, line)
		}
	}
}
