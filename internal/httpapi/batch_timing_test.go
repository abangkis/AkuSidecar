package httpapi

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBatchTiming(t *testing.T) {
	s, _ := openLibraryHTTPFixture(t)
	var output bytes.Buffer
	s.logger = log.New(&output, "", 0)
	send := func(payload string) int {
		r := httptest.NewRequest("POST", "/api/diagnostics/batch-timing", strings.NewReader(payload))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.api().ServeHTTP(w, r)
		return w.Code
	}
	valid := `{"outcome":"rendered","placement":"prepend","statusMs":30,"revealMs":20,"timelineMs":70,"renderMs":10,"frameMs":40,"totalMs":170}`
	if got := send(valid); got != http.StatusNotFound {
		t.Fatal(got)
	}
	s.config.Deployment.Mode = "development"
	for _, bad := range []string{strings.Replace(valid, "rendered", "private", 1), strings.Replace(valid, "170", "-1", 1), strings.Replace(valid, "170", "1", 1), strings.Replace(valid, "{", `{"title":"private",`, 1)} {
		if got := send(bad); got != http.StatusBadRequest {
			t.Fatal(got)
		}
	}
	if got := send(valid); got != 204 || strings.Contains(output.String(), "private") || !strings.Contains(output.String(), `"totalMs":170`) {
		t.Fatal(got, output.String())
	}
}
