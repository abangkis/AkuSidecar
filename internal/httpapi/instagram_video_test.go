package httpapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

const (
	testVideoID        = "timeline_00112233445566778899aabbccddeeff"
	testVideoAsset     = "va1_00112233445566778899aabbccddeeff"
	testVideoCandidate = "va1_ffeeddccbbaa99887766554433221100"
	testVideoRequest   = "/api/timeline/" + testVideoID + "/instagram-video?assetRef=" + testVideoAsset + "&candidateRef=" + testVideoCandidate + "&generation=2"
	testVideoHost      = "instagram.edge-1.fna.fbcdn.net"
	testVideoLocator   = "https://" + testVideoHost + "/v/t1/video.mp4?_nc_ht=" + testVideoHost + "&oh=signed_token_00001111222233334444555566667777&oe=ffffffff"
)

type instagramTransportFunc func(*http.Request) (*http.Response, error)

func (f instagramTransportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func instagramMediaRequest() *http.Request {
	r := httptest.NewRequest("GET", testVideoRequest, nil)
	r.Host = "127.0.0.1:11122"
	r.Header.Set("Sec-Fetch-Dest", "video")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	r.Header.Set("Sec-Fetch-Mode", "no-cors")
	r.Header.Set("Range", "bytes=4-")
	return r
}

func instagramMediaResponse() *http.Response {
	h := make(http.Header)
	h.Set("Content-Type", "video/mp4")
	h.Set("Content-Range", "bytes 4-7/8")
	h.Set("Cross-Origin-Resource-Policy", "cross-origin")
	h.Set("Set-Cookie", "not-for-browser")
	h.Set("X-Trace", "sensitive")
	return &http.Response{StatusCode: 206, ContentLength: 4, Header: h, Body: io.NopCloser(strings.NewReader("abcd"))}
}

func TestInstagramVideoHTTPBoundary(t *testing.T) {
	server, _ := openLibraryHTTPFixture(t)
	handler := server.security(server.api())
	if cap(server.instagramVideoGate) != 3 {
		t.Fatal("missing media gate")
	}
	for name, want := range map[string]int{"missing": 404, "unsigned": 404, "other-site": 403, "wrong-host": 403, "navigation": 404, "multiple": 416, "busy": 503, "extension": 403} {
		t.Run(name, func(t *testing.T) {
			r := instagramMediaRequest()
			switch name {
			case "unsigned":
				r.URL.RawQuery += "&playbackUrl=ignored"
			case "other-site":
				r.Header.Set("Origin", "https://example.org")
			case "wrong-host":
				r.Host = "example.org"
			case "navigation":
				r.Header.Set("Sec-Fetch-Dest", "document")
			case "multiple":
				r.Header.Set("Range", "bytes=0-2,4-5")
			case "extension":
				r.Header.Set("Origin", "chrome-extension://example")
			case "busy":
				for i := 0; i < cap(server.instagramVideoGate); i++ {
					server.instagramVideoGate <- struct{}{}
					defer func() { <-server.instagramVideoGate }()
				}
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != want || w.Header().Get("Access-Control-Allow-Origin") != "" || strings.Contains(w.Body.String(), testVideoAsset) {
				t.Fatalf("unexpected response status %d", w.Code)
			}
			if want != 403 && (!strings.Contains(w.Header().Get("Cache-Control"), "no-store") || w.Header().Get("Cross-Origin-Resource-Policy") != "same-origin") {
				t.Fatal("missing local media policy")
			}
		})
	}
}

func TestInstagramVideoRange(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{"bytes=4-", "bytes=4-8388611"}, {"bytes=4-7", "bytes=4-7"}, {"bytes=4-9999999", "bytes=4-8388611"},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			var reads, calls int
			resolve := func(ctx context.Context, id string, target domain.VideoTarget) (string, error) {
				reads++
				if id != testVideoID || target != (domain.VideoTarget{AssetRef: testVideoAsset, Generation: 2, CandidateRef: testVideoCandidate}) {
					t.Fatal("wrong binding")
				}
				return testVideoLocator, nil
			}
			transport := instagramTransportFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != "GET" || r.URL.String() != testVideoLocator || r.Header.Get("Range") != tc.want ||
					r.Header.Get("Accept-Encoding") != "identity" || r.Header.Get("User-Agent") != "AkuBrowser" ||
					r.Header.Get("Accept") != "video/mp4" || len(r.Header) != 4 {
					t.Fatal("unexpected request")
				}
				if _, ok := r.Context().Deadline(); !ok {
					t.Fatal("unbounded request")
				}
				return instagramMediaResponse(), nil
			})
			w, r := httptest.NewRecorder(), instagramMediaRequest()
			r.Header.Set("Range", tc.raw)
			for _, name := range []string{"Cookie", "Authorization", "Referer", "X-Bridge-Token"} {
				r.Header.Set(name, "secret")
			}
			gate := make(chan struct{}, 1)
			if err := serveInstagramVideo(w, r, gate, resolve, transport); err != nil {
				t.Fatal(err)
			}
			h := w.Header()
			if reads != 2 || calls != 1 || len(gate) != 0 || w.Code != 206 || w.Body.String() != "abcd" || h.Get("Content-Range") != "bytes 4-7/8" ||
				h.Get("Content-Length") != "4" || h.Get("Content-Type") != "video/mp4" || h.Get("Accept-Ranges") != "bytes" ||
				h.Get("Cache-Control") != "private, no-store" || h.Get("Cross-Origin-Resource-Policy") != "same-origin" ||
				h.Get("Set-Cookie") != "" || h.Get("X-Trace") != "" {
				t.Fatal("unexpected response or request count")
			}
		})
	}
}

func TestInstagramVideoRejectsRequest(t *testing.T) {
	cases := map[string]func(*http.Request){
		"method":               func(r *http.Request) { r.Method = "POST" },
		"body":                 func(r *http.Request) { r.ContentLength = 3 },
		"duplicate":            func(r *http.Request) { r.URL.RawQuery += "&generation=2" },
		"url":                  func(r *http.Request) { r.URL.RawQuery += "&url=secret" },
		"expired_generation":   func(r *http.Request) { r.URL.RawQuery = strings.Replace(r.URL.RawQuery, "=2", "=0", 1) },
		"unbounded_generation": func(r *http.Request) { r.URL.RawQuery += "1234567890123456" },
		"oversized":            func(r *http.Request) { r.URL.RawQuery += strings.Repeat("&", 200) },
		"invalid_ref":          func(r *http.Request) { r.URL.RawQuery = strings.Replace(r.URL.RawQuery, testVideoAsset, "unknown", 1) },
		"card":                 func(r *http.Request) { r.URL.Path = "/api/timeline/other/instagram-video" },
		"wrong-site":           func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-site") },
		"mode":                 func(r *http.Request) { r.Header.Set("Sec-Fetch-Mode", "cors") },
		"destination":          func(r *http.Request) { r.Header.Set("Sec-Fetch-Dest", "document") },
		"duplicate-header":     func(r *http.Request) { r.Header.Add("Sec-Fetch-Dest", "video") },
		"duplicate-range":      func(r *http.Request) { r.Header.Add("Range", "bytes=2-3") },
		"missing-range":        func(r *http.Request) { r.Header.Del("Range") },
		"busy":                 func(r *http.Request) {},
	}
	for _, v := range []string{"bytes=0-1,4-5", "bytes=-2", "bytes=9-2", "bytes=9999999999999999-", "bytes=0-12foo", "bytes=0-99999999999999999", "items=0-1"} {
		cases[v] = func(r *http.Request) { r.Header.Set("Range", v) }
	}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			r := instagramMediaRequest()
			edit(r)
			gate := make(chan struct{}, 1)
			if name == "busy" {
				gate <- struct{}{}
			}
			err := serveInstagramVideo(httptest.NewRecorder(), r, gate, nil, nil)
			if err == nil {
				t.Fatal("invalid request accepted")
			}
		})
	}
}

func TestInstagramVideoLocator(t *testing.T) {
	now := time.Unix(1800000000, 0)
	if !instagramVideoLocator(testVideoLocator, now) {
		t.Fatal("expected signed URL")
	}
	for _, invalid := range []string{
		"http://" + strings.TrimPrefix(testVideoLocator, "https://"), testVideoLocator + "#token", testVideoLocator + "&oe=ffffffff",
		testVideoLocator + "&oh=duplicate", testVideoLocator + "&_nc_ht=" + testVideoHost,
		strings.Replace(testVideoLocator, "ffffffff", "00000001", 1),
		strings.Replace(testVideoLocator, "/v/", "/../", 1),
		strings.Replace(testVideoLocator, "/v/", "/%2f/", 1),
		strings.Replace(testVideoLocator, ".mp4", ".html", 1),
		strings.Replace(testVideoLocator, "//", "//user:pass@", 1),
		strings.Replace(testVideoLocator, testVideoHost, testVideoHost+":443", 1),
		strings.Replace(testVideoLocator, testVideoHost, "instagram.other.fbcdn.net", 1),
		strings.ReplaceAll(testVideoLocator, testVideoHost, testVideoHost+".invalid"),
		strings.ReplaceAll(testVideoLocator, testVideoHost, "127.0.0.1"),
		strings.ReplaceAll(testVideoLocator, testVideoHost, "www.fbcdn.net"),
		strings.Replace(testVideoLocator, "oh=", "missing=", 1),
	} {
		if instagramVideoLocator(invalid, now) {
			t.Fatal("invalid media locator accepted")
		}
	}
}

func TestInstagramVideoRejectsResponse(t *testing.T) {
	for name, edit := range map[string]func(*http.Response){
		"redirect":            func(r *http.Response) { r.StatusCode = 302; r.Header.Set("Location", testVideoLocator) },
		"auth":                func(r *http.Response) { r.StatusCode = 401 },
		"whole":               func(r *http.Response) { r.StatusCode = 200 },
		"ambiguous-redirect":  func(r *http.Response) { r.Header.Set("Location", testVideoLocator) },
		"ambiguous-challenge": func(r *http.Response) { r.Header.Set("WWW-Authenticate", "Basic") },
		"ambiguous-proxy":     func(r *http.Response) { r.Header.Set("Proxy-Authenticate", "Basic") },
		"html":                func(r *http.Response) { r.Header.Set("Content-Type", "text/html") },
		"private":             func(r *http.Response) { r.Header.Set("Cross-Origin-Resource-Policy", "same-origin") },
		"no-policy":           func(r *http.Response) { r.Header.Del("Cross-Origin-Resource-Policy") },
		"duplicate-policy":    func(r *http.Response) { r.Header.Add("Cross-Origin-Resource-Policy", "same-origin") },
		"encoded":             func(r *http.Response) { r.Header.Set("Content-Encoding", "gzip") },
		"wrong-size":          func(r *http.Response) { r.ContentLength = 6 },
		"unknown-size":        func(r *http.Response) { r.ContentLength = -1 },
		"wrong-start":         func(r *http.Response) { r.Header.Set("Content-Range", "bytes 0-3/4") },
		"too-long":            func(r *http.Response) { r.Header.Set("Content-Range", "bytes 4-9/10"); r.ContentLength = 6 },
		"impossible":          func(r *http.Response) { r.Header.Set("Content-Range", "bytes 4-7/7") },
		"unknown":             func(r *http.Response) { r.Header.Set("Content-Range", "bytes 4-7/*") },
		"duplicate":           func(r *http.Response) { r.Header.Add("Content-Range", "bytes 4-7/8") },
		"removed":             nil, "replaced": nil, "network": nil, "invalid-locator": nil, "cancelled": nil,
	} {
		t.Run(name, func(t *testing.T) {
			w, r := httptest.NewRecorder(), instagramMediaRequest()
			ctx, cancel := context.WithCancel(r.Context())
			defer cancel()
			r = r.WithContext(ctx)
			r.Header.Set("Range", "bytes=4-7")
			calls, reads := 0, 0
			resolve := func(context.Context, string, domain.VideoTarget) (string, error) {
				reads++
				if name == "removed" {
					return "", errors.New(testVideoLocator)
				}
				if name == "invalid-locator" {
					return "https://127.0.0.1", nil
				}
				if name == "replaced" && reads > 1 {
					return testVideoLocator + "&new", nil
				}
				return testVideoLocator, nil
			}
			transport := instagramTransportFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if name == "network" {
					return nil, errors.New(testVideoLocator)
				}
				if name == "cancelled" {
					cancel()
				}
				resp := instagramMediaResponse()
				if edit != nil {
					edit(resp)
				}
				return resp, nil
			})
			gate := make(chan struct{}, 1)
			err := serveInstagramVideo(w, r, gate, resolve, transport)
			if err == nil || w.Body.Len() != 0 || w.Header().Get("Location") != "" || strings.Contains(err.Error(), "signed_token") || len(gate) != 0 {
				t.Fatal("unexpected media or error disclosure")
			}
			if name == "removed" || name == "invalid-locator" {
				if calls != 0 {
					t.Fatal("unexpected provider request")
				}
			} else if calls != 1 {
				t.Fatal("expected exactly one upstream request")
			}
		})
	}
}
