package httpapi

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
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
	}{{"new-repeated-v1", 200, "new-repeated-v1"}, {"unknown", 400, "new-repeated-v1"}, {"current-v1", 400, "new-repeated-v1"}, {"personal-value-v1", 400, "new-repeated-v1"}} {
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

func TestRecommendationPilotRequiresHostAndDevelopment(t *testing.T) {
	for _, tc := range []struct{ host, dev bool }{{false, true}, {true, false}, {true, true}} {
		open := store.Open
		if tc.host {
			open = store.OpenWithPersonalValuePilot
		}
		s, db := openHTTPFixtureWithStore(t, open)
		s.config.Dev = tc.dev
		put := func(v string) int {
			r := httptest.NewRequest("PUT", "/api/recommendation/next", strings.NewReader(`{"version":"`+v+`"}`))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			s.api().ServeHTTP(w, r)
			return w.Code
		}
		want, choice := 400, domain.RecommendationNew
		if tc.dev && tc.host {
			want, choice = 200, domain.RecommendationPersonalValue
		}
		if status := put(domain.RecommendationPersonalValue); status != want {
			t.Fatal(tc, status)
		}
		if got, err := db.NextRecommendation(t.Context()); err != nil || got != choice {
			t.Fatal(tc, got, err)
		}
		if put(domain.RecommendationCurrent) != 400 || put(domain.RecommendationNew) != 200 {
			t.Fatal("incorrect recovery path")
		}
	}
}
