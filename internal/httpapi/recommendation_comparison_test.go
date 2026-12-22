package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestRecommendationComparisonOptIn(t *testing.T) {
	s, _ := openLibraryHTTPFixture(t)
	const path = "/api/diagnostics/recommendation-comparison"
	for _, tc := range []struct {
		dev             bool
		method, version string
		want            int
	}{
		{false, "POST", "new-repeated-v1", 404},
		{true, "POST", "", 400},
		{true, "POST", "new-sparse-v1", 400},
		{true, "GET", "new-repeated-v1", 404},
		{true, "DELETE", "new-repeated-v1", 404},
	} {
		s.config.Dev = tc.dev
		req := httptest.NewRequest(tc.method, path, nil)
		req.Header.Set("X-Aku-Compare", tc.version)
		recorder := httptest.NewRecorder()
		s.api().ServeHTTP(recorder, req)
		if recorder.Code != tc.want {
			t.Fatalf("%v: %d", tc, recorder.Code)
		}
	}
	if active, err := s.engine.ActiveSession(t.Context()); err != nil || active != nil {
		t.Fatal("unexpected session", err)
	}

}
