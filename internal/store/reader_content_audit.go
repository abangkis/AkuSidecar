package store

import "slices"

// ReaderContentAudit holds only bounded classifications. Collection measures
// lease activity before the reader borrows a lease, not the entire batch. -1 is
// unmeasured, distinct from a post recognized on the first probe.
type ReaderContentAudit struct {
	Source, Route, Collection  string
	Mode, State, Reason, Retry string
	WaitMS                     int
	// Zero samples means no recorded observation, including older builds.
	FirstHiddenMS, HiddenSamples int
	Recovered                    bool
}

func (r ReaderContentAudit) valid() bool {
	return slices.Contains([]string{"x", "linkedin", "instagram", "facebook"}, r.Source) &&
		slices.Contains([]string{"bridge", "direct"}, r.Route) &&
		slices.Contains([]string{"active", "idle", "unknown"}, r.Collection) &&
		slices.Contains([]string{"window", "tab", "reuse", "unknown"}, r.Mode) &&
		slices.Contains([]string{"ready", "blank", "unverified", "unobserved", "hidden", "left", "other", "restricted"}, r.State) &&
		slices.Contains([]string{"ready", "blank", "hidden", "minimized", "left", "other", "restricted", "navigation", "loading", "card_only", "unmatched_text", "probe_failed", "tab_unavailable", "url_unavailable", "unknown", "manual_required", "direct", "rejected", "missing", "invalid"}, r.Reason) &&
		slices.Contains([]string{"issued", "none", "unknown", "skipped"}, r.Retry) &&
		r.WaitMS >= -1 && r.WaitMS <= 60000
}
