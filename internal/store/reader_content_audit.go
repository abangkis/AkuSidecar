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
	// An empty TimingStop is legacy/unmeasured. With a timing record, -1
	// denotes an unobserved milestone and zero is a valid first sample.
	FirstVisibleMS, FirstReadyMS int
	TimingStop                   string
}

func (r ReaderContentAudit) validTiming() bool {
	if !slices.Contains([]string{"reuse", "window", "tab"}, r.Mode) || r.Route != "bridge" || r.WaitMS < 0 || r.FirstVisibleMS < -1 || r.FirstVisibleMS > r.WaitMS ||
		r.FirstReadyMS < -1 || r.FirstReadyMS > r.WaitMS || r.Retry != "none" {
		return false
	}
	if r.State == "ready" {
		return r.TimingStop == "ready" && r.FirstVisibleMS >= 0 && r.FirstReadyMS >= r.FirstVisibleMS
	}
	if r.FirstReadyMS != -1 {
		return false
	}
	switch r.TimingStop {
	case "document_changed", "superseded", "left":
		return r.State == "left"
	case "deadline":
		return r.State == "hidden" || r.State == "unverified" || r.State == "blank"
	case "hidden":
		return r.Mode != "reuse" && r.State == "hidden" && r.Reason == "hidden"
	case "minimized":
		return r.State == "hidden" && r.Reason == "minimized"
	case "restricted", "other", "unverified":
		return r.State == r.TimingStop
	}
	return false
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
