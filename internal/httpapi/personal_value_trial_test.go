package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	pv "github.com/abangkis/AkuSidecar/internal/recommendation/personalvalue"
)

func trialFixture(t *testing.T, path string) (*Server, *sql.DB) {
	t.Helper()
	s, _ := openLibraryHTTPFixture(t)
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	pool := []pv.Candidate{}
	for _, id := range []string{"post", "related", "other", "foreign"} {
		c := pv.Candidate{Source: "x", CandidateAssessment: domain.CandidateAssessment{EvidenceKey: id, TopicTags: []string{"tools"}, TopicFacets: []string{"promotional"}, EvidenceStrength: .8, Materiality: .65, Novelty: .6}}
		if id == "other" {
			c.TopicTags = nil
			c.TopicFacets = nil
			c.Materiality = .77
		}
		if id == "foreign" {
			c.Source = "linkedin"
		}
		pool = append(pool, c)
	}
	if s.AttachValueTrial(db, pool, domain.ReaderRules{}, 1) == nil {
		t.Fatal("non-dev")
	}
	s.config.Dev = true
	if err = s.AttachValueTrial(db, pool, domain.ReaderRules{}, 1); err != nil {
		t.Fatal(err)
	}
	s.valueTrial.now = func() time.Time { return time.Now().Add(time.Second) }
	return s, db
}

func TestValueTrialReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trial.db")
	s, db := trialFixture(t, path)
	call := func(body string, code int) []trialResult {
		t.Helper()
		method := "POST"
		if body == "" {
			method = "GET"
		}
		req := httptest.NewRequest(method, "/api/diagnostics/personal-value-trial", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.api().ServeHTTP(w, req)
		if w.Code != code || strings.Contains(w.Body.String(), "private") {
			t.Fatal(w.Code, w.Body.String())
		}
		var rows []trialResult
		if code == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &rows); err != nil {
				t.Fatal(err)
			}
		}
		return rows
	}
	const record = `{"action":"record","id":"A","item":"post","value":"valuable"}`
	const undo = `{"action":"undo","id":"A","item":"post"}`
	if !call("", 200)[2].Selected {
		t.Fatal("baseline")
	}
	call(record, 200)
	call(record, 200)
	call(`{"action":"refine","id":"A","item":"post","value":"valuable","topic":"untrusted"}`, 400)
	call(`{"action":"refine","id":"A","item":"post","value":"valuable","topic":"tools","note":"private"}`, 200)
	db.Close()
	s, db = trialFixture(t, path)
	rows := call("", 200)
	if !rows[0].Selected || rows[1].Score <= rows[1].Base || rows[3].Score != rows[3].Base || len(rows[0].Factors) != 1 {
		t.Fatal(rows)
	}
	call(undo, 200)
	call(undo, 200)
	db.Close()
	s, _ = trialFixture(t, path)
	call(record, 400)
	if !call("", 200)[2].Selected {
		t.Fatal("late retry resurrected feedback")
	}
}

func TestValueTrialControls(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable")
	}
	s, _ := trialFixture(t, filepath.Join(t.TempDir(), "trial.db"))
	ts := httptest.NewServer(s.api())
	defer ts.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "../../test/fixtures/personal-value-trial.mjs", ts.URL)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}
