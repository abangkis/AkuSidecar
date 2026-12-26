package store

import (
	"net/url"
	"regexp"
	"strings"
)

var (
	linkedInImagePath    = regexp.MustCompile(`^/dms/image/v[0-9]+/([^/]+)/`)
	linkedInPlaylistPath = regexp.MustCompile(`^/playlist/(?:vid/v[0-9]+/)?([^/]+)/(?:thumbnail(?:-|/)|mp4-[0-9]{2,4}p(?:-|/))`)
)

// A CDN path is a consistency check, not a durable native video identity.
// Keep the post and single-player checks even when every path agrees.
func linkedInVideoHint(m map[string]any) (string, bool) {
	hint := ""
	for _, field := range []string{"posterUrl", "url", "playbackUrl"} {
		raw := stringValue(m, field)
		if raw == "" {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
			continue
		}
		var parts []string
		switch strings.ToLower(u.Hostname()) {
		case "media.licdn.com":
			parts = linkedInImagePath.FindStringSubmatch(u.EscapedPath())
		case "dms.licdn.com":
			parts = linkedInPlaylistPath.FindStringSubmatch(u.EscapedPath())
		}
		if parts == nil {
			if field == "playbackUrl" && hint != "" {
				return "", false
			}
			continue
		}
		if hint != "" && hint != parts[1] {
			return "", false
		}
		hint = parts[1]
	}
	return hint, true
}
