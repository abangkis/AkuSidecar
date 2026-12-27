package httpapi

import (
	"encoding/json"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReaderRulesAPI(t *testing.T) {
	s, db := openLibraryHTTPFixture(t)
	request := func(method, body string, want int) domain.ReaderRules {
		t.Helper()
		req := httptest.NewRequest(method, "/api/recommendation/rules", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.api().ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
		var result domain.ReaderRules
		if want == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
		} else if strings.Contains(w.Body.String(), "secret-topic") {
			t.Fatal("private input leaked")
		}
		return result
	}
	const rule = `{"topic":"secret-topic","source":"linkedin","direction":"more","layer":"project","until":"2030-01-01T00:00:00Z","enabled":true,"locked":true}`
	body := `{"rules":[` + rule + `]}`
	if len(request("GET", "", 200).Rules) != 0 {
		t.Fatal("nonempty defaults")
	}
	for _, invalid := range []string{strings.Replace(body, "project", "unknown", 1), strings.Replace(body, "linkedin", "si", 1), strings.Replace(body, "true", "true,\"destination\":\"provider\"", 1), strings.Replace(body, `"2030-01-01T00:00:00Z"`, "null", 1), `{"rules":[` + rule + "," + rule + `]}`, "{}"} {
		request("PUT", invalid, 400)
	}
	first := request("PUT", body, 200)
	request("PUT", body, 409)
	for _, v := range []string{domain.RecommendationNew, domain.RecommendationCurrent} {
		if err := s.engine.SetNextRecommendation(t.Context(), v); (err != nil) != (v == domain.RecommendationCurrent) {
			t.Fatal(err)
		}
		if got := request("GET", "", 200); len(got.Rules) != 1 || got.Revision != first.Revision || !got.Rules[0].Locked {
			t.Fatal("lost rules on switch")
		}
	}
	clear := `{"rules":[],"revision":"` + first.Revision + `"}`
	empty := request("PUT", clear, 200)
	request("PUT", clear, 409)
	restored := request("PUT", strings.Replace(body, "{", `{"revision":"`+empty.Revision+`",`, 1), 200)
	if err := db.ResetLearning(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(request("GET", "", 200).Rules) != 0 {
		t.Fatal("stale after reset")
	}
	request("PUT", strings.Replace(body, "{", `{"revision":"`+restored.Revision+`",`, 1), 409)
}
