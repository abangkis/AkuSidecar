package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

const commentActivePath = "/api/bridge/split-capture/comment-active/"

func (s *Server) commentBusy() error {
	if s.logger != nil {
		s.logger.Print("linkedin_comment status=busy phase=admission reason=other_work cleanup=none")
	}
	return apiError{Status: 409, Code: "comment_busy", Message: "Wait for the Browser capture owner to be idle."}
}

// Caller holds t.mu. Heartbeats and passive readiness probes never need the
// comment window. All other unfinished work takes priority over observation.
func (t *splitCaptureTransport) commentContended(self *pendingSplitAction) bool {
	var accounted int
	for _, e := range t.actions {
		if e != self && !e.completed && !passiveCollectorProbe(e.action.Type) {
			return true
		}
		if e.runtimeLease != nil {
			accounted++
		}
	}
	// Collection also borrows the runtime outside the split action queue.
	return t.runtime != nil && t.runtime.Snapshot().ActiveLeases > accounted
}

// Stop observation if the reader left or a collection action needs the host.
func (t *splitCaptureTransport) commentActive(w http.ResponseWriter, r *http.Request, id string) error {
	if !t.authorized(r) {
		return notFound("Comment request")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed || t.key != r.Header.Get("X-Aku-Capture-Instance") {
		return notFound("Comment request")
	}
	for _, e := range t.actions {
		if e.action.ID == id && e.action.Type == "linkedin_comment" && e.claimed && !e.completed && !e.detached {
			if t.commentContended(e) {
				return apiError{Status: http.StatusLocked, Code: "comment_busy", Message: "Capture work takes priority."}
			}
			w.WriteHeader(http.StatusNoContent)
			return nil
		}
	}
	return apiError{Status: http.StatusConflict, Code: "comment_detached", Message: "The reader stopped waiting."}
}

var commentPostURL = regexp.MustCompile(`(?i)^https://www\.linkedin\.com/(?:feed/update/urn:li:(activity|share|ugcpost):(\d{5,30})|posts/[a-z0-9_.%-]+[-_](activity|share|ugcpost)-(\d{5,30})(?:-[a-z0-9_-]+)?)/?(?:[?#].*)?$`)

func canonicalCommentPost(value string) (url, identity string) {
	parts := commentPostURL.FindStringSubmatch(value)
	if parts == nil {
		return "", ""
	}
	kind, id := strings.ToLower(parts[1]+parts[3]), parts[2]+parts[4]
	identity = "linkedin:" + kind + ":" + id
	if kind == "ugcpost" {
		kind = "ugcPost"
	}
	return "https://www.linkedin.com/feed/update/urn:li:" + kind + ":" + id + "/", identity
}

var commentActorURL = regexp.MustCompile(`^https://www\.linkedin\.com/in/[a-zA-Z0-9_-]{1,200}/?$`)

// Bind both identities to the same organic capture. Neither is client-supplied.
func commentTarget(item domain.TimelineItem) (string, string) {
	b := item.Evidence
	if item.Source != domain.SourceLinkedIn || b == nil || domain.ValidateDirectContext(item.Source, b.DirectContext) != nil {
		return "", ""
	}
	url := b.Permalink
	if url == "" {
		url = item.Item.SourceURL
	}
	post, identity := canonicalCommentPost(url)
	if post == "" {
		return "", ""
	}
	id := identity[strings.LastIndexByte(identity, ':')+1:]
	if b.PlatformID != "" && b.PlatformID != id && strings.ToLower(b.PlatformID) != identity &&
		strings.ToLower(b.PlatformID) != "urn:li:"+strings.TrimPrefix(identity, "linkedin:") {
		return "", ""
	}
	if item.Item.SourceURL != "" && item.Item.SourceURL != url {
		if other, _ := canonicalCommentPost(item.Item.SourceURL); other != post {
			return "", ""
		}
	}
	actor := ""
	for _, v := range b.DirectContext {
		if v.Kind != "feed_comment" && v.Kind != "feed_reply" {
			continue
		}
		if v.Target.Kind != "comment" || v.Target.Availability != "reference_only" || v.Target.Text != "" || !commentActorURL.MatchString(v.ActorURL) {
			return "", ""
		}
		profile := strings.TrimSuffix(v.ActorURL, "/")
		if actor != "" && actor != profile {
			return "", ""
		}
		actor = profile
	}
	if actor == "" {
		return "", ""
	}
	return post, actor
}

func (s *Server) prepareLinkedInComment(ctx context.Context, a *splitCaptureAction) error {
	denied := apiError{Status: 409, Code: "comment_local", Message: "LinkedIn comment lookup is unavailable. Showing local evidence only."}
	prefs, err := s.store.GetSettings(ctx)
	if err != nil || !slices.Contains(prefs.ActiveSources, domain.SourceLinkedIn) ||
		!(prefs.LinkedInCommentMode == "on_open" || (prefs.LinkedInCommentMode == "manual" && a.LookupIntent == "manual")) {
		return denied
	}
	status := s.engine.BridgeStatus()
	if !status.Compatible || status.State != "healthy" || status.Actual == nil || !slices.Contains(status.Actual.SourceAccess.GrantedSources, "linkedin") || !slices.ContainsFunc(status.Actual.SourceAccess.Sources, func(v domain.BridgeSourceReadiness) bool {
		return v.Source == "linkedin" && v.Ready && v.PermissionGranted && v.ScriptRegistered
	}) {
		return denied
	}
	if active, err := s.store.HasActiveSession(ctx); err != nil || active {
		return s.commentBusy()
	}
	item, err := s.store.LinkedInCommentEvidence(ctx, a.TimelineID)
	if err != nil {
		return denied
	}
	a.URL, a.ActorURL = commentTarget(item)
	if a.URL == "" {
		return denied
	}
	return nil
}

// Never forward free-form Bridge messages or tab, post and actor identifiers
// into operational diagnostics. A previous Bridge may omit this field.
type commentDiagnostics struct {
	Phase     string `json:"phase"`
	Reason    string `json:"reason"`
	Cleanup   string `json:"cleanup"`
	ElapsedMs int    `json:"elapsedMs"`
}

func (d *commentDiagnostics) valid(status string) bool {
	if d == nil || d.ElapsedMs < 0 || d.ElapsedMs > 60000 ||
		!slices.Contains([]string{"access", "host", "window", "navigation", "document", "read", "cache"}, d.Phase) ||
		!slices.Contains([]string{"none", "closed", "gone", "preserved", "failed", "pending"}, d.Cleanup) {
		return false
	}
	switch status {
	case "found":
		return d.Reason == "matched" || d.Reason == "cached"
	case "cancelled":
		return slices.Contains([]string{"reader_left", "host_changed", "owner_changed", "window_focused", "window_restored", "tab_moved", "tab_changed", "tab_closed", "navigation_changed", "document_changed"}, d.Reason)
	case "busy":
		return d.Reason == "other_work"
	case "local":
		return d.Reason == "access_denied"
	case "unavailable":
		return slices.Contains([]string{"host_unreachable", "window_unavailable", "read_failed"}, d.Reason)
	case "verification", "not_found", "timeout":
		return d.Reason == status
	}
	return false
}

func (s *Server) logCommentResult(result splitActionResult) {
	if s.logger == nil {
		return
	}
	var out commentResponse
	if result.OK && json.Unmarshal(result.Result, &out) == nil && out.Diagnostics.valid(out.Status) {
		d := out.Diagnostics
		s.logger.Printf("linkedin_comment status=%s phase=%s reason=%s elapsed_ms=%d cleanup=%s", out.Status, d.Phase, d.Reason, d.ElapsedMs, d.Cleanup)
	} else {
		s.logger.Printf("linkedin_comment diagnostics=unavailable verified=%t", result.OK)
	}
}

type commentResponse struct {
	Diagnostics   *commentDiagnostics    `json:"diagnostics,omitempty"`
	PostURL       string                 `json:"postUrl,omitempty"`
	Status        string                 `json:"status"`
	DirectContext []domain.DirectContext `json:"directContext,omitempty"`
	Cached        bool                   `json:"cached,omitempty"`
}

func validatedCommentResult(a splitCaptureAction, r splitActionResult) splitActionResult {
	invalid := splitActionResult{OK: false, Message: "LinkedIn comment could not be verified."}
	var out commentResponse
	if !r.OK || len(r.Result) > 256*1024 || json.Unmarshal(r.Result, &out) != nil {
		return invalid
	}
	switch out.Status {
	case "found":
		if a.URL == "" || out.PostURL != a.URL || len(out.DirectContext) == 0 || domain.ValidateDirectContext(domain.SourceLinkedIn, out.DirectContext) != nil {
			return invalid
		}
		for _, v := range out.DirectContext {
			if (v.Kind != "feed_comment" && v.Kind != "feed_reply") || v.ActorURL != a.ActorURL || a.ActorURL == "" || v.MatchBasis != "actor_profile" || v.Provenance != "observed_dom" || v.CapturedAt == "" || v.Target.Kind != "comment" || strings.TrimSpace(v.Target.Text) == "" || v.Target.EvidenceOrigin != "" || v.ObservedText != "" {
				return invalid
			}
		}
	case "busy", "local", "verification", "unavailable", "not_found", "timeout", "cancelled":
		out = commentResponse{Status: out.Status, Diagnostics: out.Diagnostics}
	default:
		return invalid
	}
	if !out.Diagnostics.valid(out.Status) {
		out.Diagnostics = nil
	}
	out.PostURL = ""
	raw, _ := json.Marshal(out)
	return splitActionResult{OK: true, Result: raw}
}
