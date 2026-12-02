package capturestartup

import (
	"encoding/json"
	"regexp"
)

// Only the projection is published. URLs, extension IDs and trace arguments
// are private inputs used to bind the check to one document.
type checkResult struct {
	state  string
	reason string
}

func unverified(reason string) checkResult { return checkResult{"unverified", reason} }

var extensionID = regexp.MustCompile("^[a-p]{32}$")

type chromeEvent struct {
	Name, Ph string
	Pid, Tid int
	Ts, Dur  float64
	Args     struct {
		URL      string
		PageLoad struct {
			URL string
			ID  int64 `json:"navigation_id"`
		} `json:"page_load"`
		Request struct {
			ID        int64 `json:"navigation_id"`
			FrameTree struct {
				Current struct {
					Type string `json:"frame_type"`
				} `json:"current_frame_host"`
			} `json:"frame_tree_node"`
			Host struct {
				Process renderProcess
			} `json:"render_frame_host"`
		} `json:"navigation_request"`
		Process   renderProcess `json:"render_process_host"`
		Extension struct {
			ID string `json:"extension_id"`
		} `json:"chrome_extension_id"`
	}
}

type renderProcess struct {
	ID int `json:"child_process_id"`
}

func (e chromeEvent) contains(inner chromeEvent) bool {
	return e.Ph == "X" && inner.Ph == "X" && e.Dur > 0 && inner.Dur >= 0 &&
		e.Pid == inner.Pid && e.Tid == inner.Tid && e.Ts <= inner.Ts && inner.Ts+inner.Dur <= e.Ts+e.Dur
}

// Decode just the six relevant trace event types. Chrome may report other
// events on the same renderer and may serialize events out of time order.
func classifyChromeTrace(raw []byte, hostURL, id string) checkResult {
	if !extensionID.MatchString(id) || hostURL == "" {
		return unverified("unknown_identity")
	}
	var trace struct {
		Events []json.RawMessage `json:"traceEvents"`
	}
	if err := json.Unmarshal(raw, &trace); err != nil {
		return unverified("invalid_trace")
	}
	var starts, ends, hosts, parents, scopes, checks []chromeEvent
	for _, data := range trace.Events {
		var header struct{ Name string }
		if err := json.Unmarshal(data, &header); err != nil {
			return unverified("invalid_trace")
		}
		var list *[]chromeEvent
		switch header.Name {
		case "NavigationStartToNavigationCommitSent":
			list = &starts
		case "NavigationCommitSentToParseStart":
			list = &ends
		case "RenderFrameHostImpl::CommitNavigation":
			list = &hosts
		case "NavigationRequest::CommitNavigation":
			list = &parents
		case "ScriptInjectionTracker::ReadyToCommitNavigation":
			list = &scopes
		case "ScriptInjectionTracker/DoStaticContentScriptMatch":
			list = &checks
		default:
			continue
		}
		var e chromeEvent
		if err := json.Unmarshal(data, &e); err != nil {
			return unverified("invalid_event")
		}
		*list = append(*list, e)
	}
	var start *chromeEvent
	for i := range starts {
		e := &starts[i]
		if e.Ph == "b" && e.Args.PageLoad.URL == hostURL && (start == nil || e.Ts < start.Ts) {
			start = e
		}
	}
	if start == nil || start.Args.PageLoad.ID <= 0 || start.Pid <= 0 || start.Tid <= 0 || start.Ts <= 0 {
		return unverified("missing_navigation")
	}
	end := uniqueEvent(ends, func(e chromeEvent) bool {
		return e.Ph == "b" && e.Pid == start.Pid && e.Tid == start.Tid && e.Ts >= start.Ts &&
			e.Args.PageLoad.URL == hostURL && e.Args.PageLoad.ID == start.Args.PageLoad.ID
	})
	host := uniqueEvent(hosts, func(e chromeEvent) bool {
		return e.Ph == "X" && e.Pid == start.Pid && e.Tid == start.Tid && e.Args.URL == hostURL &&
			e.Args.Request.ID == start.Args.PageLoad.ID && e.Args.Request.FrameTree.Current.Type == "PRIMARY_MAIN_FRAME"
	})
	if end == nil || host == nil || host.Ts < start.Ts || host.Ts > end.Ts || host.Args.Request.Host.Process.ID <= 0 {
		return unverified("unbound_host_commit")
	}
	parent := uniqueEvent(parents, func(e chromeEvent) bool { return e.contains(*host) })
	if parent == nil {
		return unverified("unbound_parent_commit")
	}
	renderer := host.Args.Request.Host.Process.ID
	scope := uniqueEvent(scopes, func(e chromeEvent) bool {
		return parent.contains(e) && e.Args.Process.ID == renderer && e.Ts+e.Dur <= host.Ts
	})
	if scope == nil {
		return unverified("unbound_injection_scope")
	}
	other, incomplete := false, false
	for _, check := range checks {
		if !scope.contains(check) {
			continue
		}
		if check.Args.Process.ID != renderer || !extensionID.MatchString(check.Args.Extension.ID) {
			incomplete = true
			continue
		}
		if check.Args.Extension.ID == id {
			return checkResult{"observed", "none"}
		}
		other = true
	}
	if !other || incomplete {
		return unverified("missing_static_checks")
	}
	return checkResult{"not_observed_in_scope", "none"}
}

func uniqueEvent(events []chromeEvent, matches func(chromeEvent) bool) *chromeEvent {
	var found *chromeEvent
	for i := range events {
		if matches(events[i]) {
			if found != nil {
				return nil
			}
			found = &events[i]
		}
	}
	return found
}
