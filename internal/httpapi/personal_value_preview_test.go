package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
)

func TestValuePreviewRetiredEvenWithPilot(t *testing.T) {
	s, db := openHTTPFixtureWithStore(t, store.OpenWithPersonalValuePilot)
	s.config.Dev = true
	for _, choice := range []string{domain.RecommendationPersonalValue, domain.RecommendationNew} {
		if err := s.engine.SetNextRecommendation(t.Context(), choice); err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct{ method, body string }{
			{"GET", ""}, {"POST", `{"consent":"compare-one-new-evaluation"}`},
			{"POST", `{"consent":"compare-30-new-evaluations-24h"}`}, {"DELETE", ""},
		} {
			r := httptest.NewRequest(tc.method, "/api/diagnostics/personal-value-preview", strings.NewReader(tc.body))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			s.api().ServeHTTP(w, r)
			if w.Code != http.StatusNotFound {
				t.Fatal(tc.method, w.Code)
			}
		}
		if next, err := db.NextRecommendation(t.Context()); err != nil || next != choice {
			t.Fatal(next, err)
		}
		if session, err := s.engine.ActiveSession(t.Context()); err != nil || session != nil {
			t.Fatal("started collection", err)
		}
	}
}
