package httpapi

import (
	"github.com/abangkis/AkuSidecar/internal/engine"
	"github.com/abangkis/AkuSidecar/internal/reasoning"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValuePreviewEndpoint(t *testing.T) {
	s, _ := openLibraryHTTPFixture(t)
	const path = "/api/diagnostics/personal-value-preview"
	call := func(method, body string, code int, want string) {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.api().ServeHTTP(w, r)
		if w.Code != code || !strings.Contains(w.Body.String(), want) {
			t.Fatalf("%s %d %s", method, w.Code, w.Body)
		}
		if code == 200 && !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
			t.Fatal("cache")
		}
	}
	const opt = `{"consent":"compare-one-new-evaluation"}`
	call("POST", opt, 404, "")
	s.config.Dev = true
	s.engine = engine.New(s.store, reasoning.Deterministic{}, s.config, s.logger)
	defer s.engine.Shutdown()
	call("GET", "", 200, `"Status":"off"`)
	call("POST", "{}", 400, "")
	call("POST", opt, 200, `"Status":"waiting"`)
	call("POST", opt, 409, "")
	call("GET", "", 200, `"Status":"waiting"`)
	call("DELETE", "", 200, `"Status":"off"`)
	call("POST", `{"consent":"compare-30-new-evaluations-24h"}`, 200, `"Target":30`)
	call("GET", "", 200, `"Pairs":0`)
	call("POST", opt, 409, "")
	call("DELETE", "", 200, `"Status":"off"`)
	if session, err := s.engine.ActiveSession(t.Context()); err != nil || session != nil {
		t.Fatal("started collection", err)
	}
}
