package captureactivity

import (
	"encoding/json"
	"log"
	"time"

	d "github.com/abangkis/ai4u-diagnostics-go/pkg/diagnostics"
)

// BridgeReaderReuse projects worker observations on the same host clock as
// the desktop probe. HTTP result delivery can occur well after tab selection.
func BridgeReaderReuse(logger *log.Logger, action string, raw json.RawMessage) []Event {
	id := opaqueID(action, "split_")
	if logger == nil || id == "" || len(raw) == 0 || len(raw) > 3072 {
		return nil
	}
	var trace struct {
		StartedAtMS int64 `json:"startedAtMs"`
		Samples     []struct {
			Phase    d.Phase `json:"phase"`
			OffsetMS *int64  `json:"offsetMs"`
		} `json:"samples"`
	}
	if json.Unmarshal(raw, &trace) != nil || trace.StartedAtMS <= 0 || trace.StartedAtMS > 253402300799999 ||
		len(trace.Samples) == 0 || len(trace.Samples) > 24 {
		return nil
	}
	recorder := newTrace(logger, "native_reader", time.UnixMilli(trace.StartedAtMS))
	events := make([]Event, 0, len(trace.Samples))
	var previous int64
	for _, s := range trace.Samples {
		if s.OffsetMS == nil || *s.OffsetMS < previous || *s.OffsetMS > 120000 {
			return nil
		}
		switch s.Phase {
		case "marker_create_started", "marker_created", "marker_remove_started", "marker_removed",
			"post_select_started", "post_select_returned", "window_normal_returned", "window_focus_returned",
			"foreground_request_started", "foreground_request_returned", "post_activated_event", "reader_focused_event",
			"focus_window_yes_document_yes", "focus_window_yes_document_no", "focus_window_no_document_yes", "focus_window_no_document_no",
			"focus_window_unknown_document_yes", "focus_window_unknown_document_no", "document_visible", "document_hidden",
			"frame_tick", "frame_pending", "frame_unknown", "reuse_probe_failed":
		default:
			return nil
		}
		previous = *s.OffsetMS
		events = append(events, recorder.project(s.Phase,
			d.Observed[time.Duration]{Known: true, Value: time.Duration(previous) * time.Millisecond},
			record{Producer: "bridge", Scope: "reuse_transition", Action: id, ObservedAtMS: trace.StartedAtMS + previous}))
	}
	return events
}
