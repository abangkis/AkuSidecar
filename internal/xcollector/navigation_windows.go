package xcollector

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
)

var chromiumError = regexp.MustCompile(`^ERR_[A-Z0-9_]{1,64}$`)

func navigationCode(s string) string {
	code := strings.TrimPrefix(s, "net::")
	if chromiumError.MatchString(code) {
		return code
	}
	return ""
}

// Chrome error documents have no usable navigation timing in some builds.
// Project only their dedicated error label, never body text or a resource status.
const navigationStatusExpression = `(() => {
  if (document.documentURI.startsWith('chrome-error:')) {
    const label = document.querySelector('.error-code')?.textContent.trim() || '';
    const status = /^HTTP ERROR ([45][0-9]{2})$/.exec(label);
    const code = /^(?:net::)?ERR_[A-Z0-9_]{1,64}$/.test(label) ? label : '';
    return {kind:'error_document', status:status ? Number(status[1]) : 0, code};
  }
  const entry = performance.getEntriesByType('navigation')[0];
  return {kind:'document',status:entry?.name === document.URL ? entry.responseStatus : 0};
})()`

func homeDestination(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || raw == "" {
		return ""
	}
	if u.Scheme == "https" && u.Host == "x.com" {
		switch u.Path {
		case "/home":
			return "x_home"
		case "/i/flow/login", "/login":
			return "x_login"
		}
		return "other_x_page"
	}
	if u.Scheme == "chrome-error" {
		return "error_page"
	}
	return "other"
}

func readHomeNavigation(parent context.Context, pipe appshell.CaptureProtocol, session string, nav *HomeNavigation) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), 2*time.Second)
	defer cancel()
	raw, err := pipe.Call(ctx, "Page.getFrameTree", nil, session)
	var tree struct {
		FrameTree struct {
			Frame struct{ URL, UnreachableURL string }
		}
	}
	if err == nil && json.Unmarshal(raw, &tree) == nil {
		frame := tree.FrameTree.Frame
		dest := frame.UnreachableURL
		if dest == "" {
			dest = frame.URL
		}
		nav.Destination = homeDestination(dest)
	}
	raw, err = pipe.Call(ctx, "Runtime.evaluate", map[string]any{"expression": navigationStatusExpression, "returnByValue": true}, session)
	var reply struct {
		Result struct {
			Value struct {
				Kind, Code string
				Status     int
			}
		}
	}
	if err != nil || json.Unmarshal(raw, &reply) != nil {
		return
	}
	v := reply.Result.Value
	switch v.Kind {
	case "error_document":
		nav.Phase = "error_document"
		if nav.BrowserCode == "" {
			nav.BrowserCode = navigationCode(v.Code)
		}
		if v.Status >= 400 && v.Status <= 599 {
			nav.HTTPStatus = v.Status
			nav.StatusSource = "chrome_error_page"
		}
	case "document":
		nav.Phase = "document_observed"
		if v.Status >= 100 && v.Status <= 599 {
			nav.HTTPStatus = v.Status
			nav.StatusSource = "navigation_timing"
		}
	}
}
