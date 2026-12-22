package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecommendationNext(t *testing.T) {
	s, _ := openLibraryHTTPFixture(t)
	for _, tc := range []struct {
		version string
		code    int
		want    string
	}{{"new-repeated-v1", 200, "new-repeated-v1"}, {"unknown", 400, "new-repeated-v1"}, {"current-v1", 200, "current-v1"}} {
		req := httptest.NewRequest("PUT", "/api/recommendation/next", strings.NewReader(`{"version":"`+tc.version+`"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.api().ServeHTTP(w, req)
		if w.Code != tc.code {
			t.Fatal(w.Code, w.Body.String())
		}
		if got, err := s.store.NextRecommendation(t.Context()); err != nil || got != tc.want {
			t.Fatal(got, err)
		}
	}
}
