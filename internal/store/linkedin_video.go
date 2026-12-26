package store

import (
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/abangkis/AkuSidecar/internal/domain"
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

var linkedInCoverImage = regexp.MustCompile(`^/dms/image/v[0-9]+/[^/]+/videocover(?:-[a-zA-Z0-9]+)?/`)
var linkedInCoverThumbnail = regexp.MustCompile(`^/playlist/vid/v[0-9]+/[^/]+/thumbnail(?:-[a-zA-Z0-9]+(?:_[0-9]{1,4}_[0-9]{1,4})?)?/`)

// A cover can arrive before a <video> element exists. Only recognized LinkedIn
// cover paths on an explicitly observed video post can represent that player.
// Keep the original capture immutable and never infer a stream from an image.
func linkedInCoverMedia(b domain.Block) domain.Block {
	if videoCount(b) != 0 || (b.ContentKind != "video" && !mediaRecoveryExpects(b.MediaRecovery, "video")) {
		return b
	}
	cloned := false
	for i, m := range b.Media {
		if m["kind"] != "image" || stringValue(m, "playbackUrl") != "" {
			continue
		}
		raw := stringValue(m, "url")
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
			continue
		}
		host := strings.ToLower(u.Hostname())
		if !(host == "media.licdn.com" && linkedInCoverImage.MatchString(u.EscapedPath()) ||
			host == "dms.licdn.com" && linkedInCoverThumbnail.MatchString(u.EscapedPath())) {
			continue
		}
		if !cloned {
			b.Media = slices.Clone(b.Media)
			cloned = true
		}
		cover := maps.Clone(m)
		cover["kind"], cover["playbackMode"] = "video", "native"
		if stringValue(cover, "posterUrl") == "" {
			cover["posterUrl"] = raw
		}
		b.Media[i] = cover
	}
	return b
}
