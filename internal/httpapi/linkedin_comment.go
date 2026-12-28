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

func commentBusy() error {
	return apiError{Status: 409, Code: "comment_busy", Message: "Wait for the Browser capture owner to be idle."}
}

// Stop observation if the reader left or a collection action needs the host.
func (t *splitCaptureTransport) commentActive(w http.ResponseWriter, r *http.Request, id string) error {
	if !t.authorized(r) {
		return notFound("Comment request")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.closed && len(t.actions) == 1 && t.key == r.Header.Get("X-Aku-Capture-Instance") {
		e := t.actions[0]
		if e.action.ID == id && e.action.Type == "linkedin_comment" && e.claimed && !e.completed && !e.detached {
			w.WriteHeader(http.StatusNoContent)
			return nil
		}
	}
	return commentBusy()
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
		return commentBusy()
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

type commentResponse struct {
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
		out = commentResponse{Status: out.Status}
	default:
		return invalid
	}
	out.PostURL = ""
	raw, _ := json.Marshal(out)
	return splitActionResult{OK: true, Result: raw}
}
