package httpapi

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

const instagramRangeSize = 8 << 20

var (
	instagramVideoPath      = regexp.MustCompile(`^/api/timeline/(timeline_[a-f0-9]{32})/instagram-video$`)
	instagramVideoRef       = regexp.MustCompile(`^va1_[a-f0-9]{32}$`)
	instagramMediaHost      = regexp.MustCompile(`^instagram\.[a-z0-9][a-z0-9-]{0,62}\.fna\.fbcdn\.net$`)
	instagramMediaPath      = regexp.MustCompile(`^/([A-Za-z0-9_~-][A-Za-z0-9_.~-]*/)+[A-Za-z0-9_~-][A-Za-z0-9_.~-]*\.mp4$`)
	instagramMediaSignature = regexp.MustCompile(`^[A-Za-z0-9_-]{32,128}$`)
	instagramRequestRange   = regexp.MustCompile(`^bytes=([0-9]{1,16})-([0-9]{1,16})?$`)
	instagramContentRange   = regexp.MustCompile(`^bytes ([0-9]{1,16})-([0-9]{1,16})/([0-9]{1,16})$`)
)

// Only native media loads from the same Timeline may request bytes. No URL,
// provider headers or credentials are accepted from the browser.
func instagramVideoTarget(r *http.Request) (string, domain.VideoTarget, bool) {
	path := instagramVideoPath.FindStringSubmatch(r.URL.EscapedPath())
	if len(r.URL.RawQuery) > 192 {
		return "", domain.VideoTarget{}, false
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if r.Method != http.MethodGet || len(path) == 0 || r.ContentLength != 0 || len(r.TransferEncoding) > 0 ||
		!singleVideoHeader(r.Header, "Sec-Fetch-Site", "same-origin") ||
		!singleVideoHeader(r.Header, "Sec-Fetch-Mode", "no-cors") ||
		!singleVideoHeader(r.Header, "Sec-Fetch-Dest", "video") ||
		err != nil || len(q) != 3 || len(q["assetRef"]) != 1 || len(q["candidateRef"]) != 1 || len(q["generation"]) != 1 {
		return "", domain.VideoTarget{}, false
	}
	// A signed 54-bit integer has 53 value bits, matching JS safe positive integers.
	gen, err := strconv.ParseInt(q.Get("generation"), 10, 54)
	target := domain.VideoTarget{AssetRef: q.Get("assetRef"), CandidateRef: q.Get("candidateRef"), Generation: gen}
	return path[1], target, err == nil && gen > 0 && strconv.FormatInt(gen, 10) == q.Get("generation") &&
		instagramVideoRef.MatchString(target.AssetRef) && instagramVideoRef.MatchString(target.CandidateRef)
}

func singleVideoHeader(h http.Header, key, value string) bool {
	return len(h.Values(key)) == 1 && h.Get(key) == value
}

// Keep the signed locator unchanged. A different edge, missing expiry or
// ambiguous signature is not a reason to try another host.
func instagramVideoLocator(raw string, now time.Time) bool {
	if len(raw) > 8192 {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || strings.Contains(raw, "#") ||
		!instagramMediaHost.MatchString(u.Host) || !instagramMediaPath.MatchString(u.EscapedPath()) {
		return false
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(q["_nc_ht"]) != 1 || q.Get("_nc_ht") != u.Host ||
		len(q["oh"]) != 1 || !instagramMediaSignature.MatchString(q.Get("oh")) ||
		len(q["oe"]) != 1 || len(q.Get("oe")) != 8 {
		return false
	}
	until, err := strconv.ParseUint(q.Get("oe"), 16, 32)
	return err == nil && int64(until) > now.Unix()
}

type instagramRange struct{ start, end int64 }

func requestedInstagramRange(h http.Header) (instagramRange, bool) {
	m := instagramRequestRange.FindStringSubmatch(h.Get("Range"))
	if len(h.Values("Range")) != 1 || len(m) == 0 {
		return instagramRange{}, false
	}
	start, err := strconv.ParseInt(m[1], 10, 54)
	if err != nil {
		return instagramRange{}, false
	}
	end := start + instagramRangeSize - 1
	if m[2] != "" {
		n, err := strconv.ParseInt(m[2], 10, 54)
		if err != nil || n < start {
			return instagramRange{}, false
		}
		end = min(end, n)
	}
	return instagramRange{start, end}, true
}

func (span instagramRange) accepts(resp *http.Response) bool {
	h := resp.Header
	media, _, err := mime.ParseMediaType(h.Get("Content-Type"))
	if resp.StatusCode != http.StatusPartialContent || resp.Uncompressed ||
		len(h.Values("Location")) != 0 || len(h.Values("WWW-Authenticate")) != 0 || len(h.Values("Proxy-Authenticate")) != 0 ||
		len(h.Values("Content-Type")) != 1 || err != nil || media != "video/mp4" ||
		!singleVideoHeader(h, "Cross-Origin-Resource-Policy", "cross-origin") ||
		(len(h.Values("Content-Encoding")) != 0 && !singleVideoHeader(h, "Content-Encoding", "identity")) ||
		len(h.Values("Content-Range")) != 1 {
		return false
	}
	m := instagramContentRange.FindStringSubmatch(h.Get("Content-Range"))
	if len(m) == 0 {
		return false
	}
	start, e1 := strconv.ParseInt(m[1], 10, 54)
	end, e2 := strconv.ParseInt(m[2], 10, 54)
	total, e3 := strconv.ParseInt(m[3], 10, 54)
	return e1 == nil && e2 == nil && e3 == nil && start == span.start &&
		end >= start && end == min(span.end, total-1) && resp.ContentLength == end-start+1
}

type instagramStreamResolver func(context.Context, string, domain.VideoTarget) (string, error)

func (s *Server) instagramVideo(w http.ResponseWriter, r *http.Request) error {
	transport := publicMediaTransport()
	transport.MaxResponseHeaderBytes = 64 << 10
	transport.TLSHandshakeTimeout = 5 * time.Second
	defer transport.CloseIdleConnections()
	return serveInstagramVideo(w, r, s.instagramVideoGate, s.store.InstagramVideoStream, transport)
}

func serveInstagramVideo(w http.ResponseWriter, r *http.Request, gate chan struct{}, resolve instagramStreamResolver, media http.RoundTripper) error {
	h := w.Header()
	h.Set("Cache-Control", "private, no-store")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	id, target, ok := instagramVideoTarget(r)
	if !ok {
		return notFound("video")
	}
	span, ok := requestedInstagramRange(r.Header)
	if !ok {
		return apiError{Status: http.StatusRequestedRangeNotSatisfiable, Code: "invalid_video_range", Message: "A single video range is required."}
	}
	select {
	case gate <- struct{}{}:
		defer func() { <-gate }()
	default:
		return apiError{Status: http.StatusServiceUnavailable, Code: "video_busy", Message: "Video playback is busy."}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	raw, err := resolve(ctx, id, target)
	if err != nil || !instagramVideoLocator(raw, time.Now()) {
		return notFound("video")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return notFound("video")
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", span.start, span.end))
	req.Header.Set("Accept", "video/mp4")
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("User-Agent", "AkuBrowser")
	// RoundTrip never follows redirects. Do not forward errors, cookies,
	// Location or the provider's signed URL to the UI or diagnostics.
	resp, err := media.RoundTrip(req)
	if err != nil {
		return apiError{Status: http.StatusBadGateway, Code: "video_unavailable", Message: "Video unavailable."}
	}
	defer resp.Body.Close()
	if !span.accepts(resp) {
		return apiError{Status: http.StatusBadGateway, Code: "video_rejected", Message: "Video response rejected."}
	}
	// Recapture may have changed the generation while the CDN was answering.
	current, err := resolve(ctx, id, target)
	if err != nil || current != raw || ctx.Err() != nil {
		return notFound("video")
	}
	h.Set("Content-Type", "video/mp4")
	h.Set("Content-Length", strconv.FormatInt(resp.ContentLength, 10))
	h.Set("Content-Range", resp.Header.Get("Content-Range"))
	h.Set("Accept-Ranges", "bytes")
	w.WriteHeader(http.StatusPartialContent)
	// A short body stays short. Never append a JSON error to a media response.
	_, _ = io.CopyN(w, resp.Body, resp.ContentLength)
	return nil
}
