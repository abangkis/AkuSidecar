package httpapi

import (
	"context"
	"encoding/json"

	"github.com/abangkis/AkuSidecar/internal/store"
)

func (s *Server) auditReaderResult(ctx context.Context, entry *pendingSplitAction, result splitActionResult) {
	outcome := "rejected"
	if result.OK {
		outcome = "accepted"
	}
	if record, ok := s.splitActionAuditRecord(entry.action, "result", outcome); ok {
		record.Reader = projectReaderContent(entry, result)
		s.persistSplitActionAudit(ctx, record)
	}
}

// Use the admitted action for identity. Never persist the raw reply or page data.
func projectReaderContent(entry *pendingSplitAction, result splitActionResult) *store.ReaderContentAudit {
	r := &store.ReaderContentAudit{Source: entry.action.Source, Collection: entry.readerCollection, Route: "bridge",
		Mode: "unknown", State: "unobserved", Reason: "missing", Retry: "unknown", WaitMS: -1}
	if r.Collection == "" {
		r.Collection = "unknown"
	}
	if entry.directReader {
		r.Route = "direct"
	}
	if !result.OK {
		r.Reason = "rejected"
		return r
	}
	if entry.readerManualForegroundRequired {
		r.Reason = "manual_required"
		return r
	}
	if entry.directReader {
		r.Reason = "direct"
		return r
	}
	var reply struct {
		ReaderContent *struct {
			State, ReaderMode, Reason, Retry string
			WaitMS                           *int
			Visibility                       json.RawMessage
			Timing                           json.RawMessage
		}
	}
	if len(result.Result) == 0 {
		return r
	}
	if len(result.Result) > 16384 || json.Unmarshal(result.Result, &reply) != nil {
		r.Reason = "invalid"
		return r
	}
	c := reply.ReaderContent
	if c == nil {
		return r
	}
	if c.WaitMS == nil || *c.WaitMS < 0 || c.State == "" || c.ReaderMode == "" {
		r.Reason = "invalid"
		return r
	}
	r.Mode, r.State, r.WaitMS = c.ReaderMode, c.State, *c.WaitMS
	// Legacy 'attempted' described entering the retry branch, not a confirmed reload.
	r.Reason = c.Reason
	if r.Reason == "" {
		r.Reason = "unknown"
	}
	if c.Retry != "" {
		r.Retry = c.Retry
	}
	// Ignore missing/malformed optional evidence without losing the base result.
	var timing struct {
		FirstVisibleMS, FirstReadyMS *int
		Stop                         string
	}
	measured := (entry.readerObservationOnly && r.Mode == "reuse") ||
		(entry.readerFirstOpen && !entry.readerSelectionPending && (r.Mode == "tab" || r.Mode == "window"))
	if measured && json.Unmarshal(c.Timing, &timing) == nil && timing.FirstVisibleMS != nil && timing.FirstReadyMS != nil {
		r.FirstVisibleMS, r.FirstReadyMS, r.TimingStop = *timing.FirstVisibleMS, *timing.FirstReadyMS, timing.Stop
	}
	var v struct {
		FirstHiddenMS, HiddenSamples *int
		Recovered                    *bool
	}
	if json.Unmarshal(c.Visibility, &v) == nil && v.FirstHiddenMS != nil && v.HiddenSamples != nil && v.Recovered != nil {
		r.FirstHiddenMS, r.HiddenSamples, r.Recovered = *v.FirstHiddenMS, *v.HiddenSamples, *v.Recovered
	}
	return r
}
