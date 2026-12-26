package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"os"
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
		if id == "post" {
			c.TopicFacets = nil
		}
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

func TestValueTrialProtectionProvenance(t *testing.T) {
	for delta, want := range map[string]bool{"new_event": false, "context": false, "material_update": true, "contradiction": true, "": true} {
		row := domain.TimelineItem{SelectionReason: domain.SelectionProtected, Item: domain.ReasonedItem{KnowledgeDelta: delta}}
		if trialMaterialChange(row) != want {
			t.Fatalf("incorrect protection for %q", delta)
		}
	}
}

func TestValueTrialOnRevealedTimeline(t *testing.T) {
	f := newHTTPTimelineFixture(t)
	f.s.config.Database.Path = f.s.store.Path()
	f.visible(t, 5)
	f.exec(t, `UPDATE timeline_items SET assessment_json=json_object('evidenceKey',evidence_key,'topicTags',json_array('tools'),'materiality',0.65,'evidenceStrength',0.8,'novelty',0.6)`)
	call := func(body string, code int) []trialResult {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req := httptest.NewRequest(method, "http://127.0.0.1/api/diagnostics/personal-value-trial", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := f.serve(req)
		if w.Code != code {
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
	call("", 404)
	f.s.config.Dev = true
	initial := call("", 200)
	if len(initial) != 5 || initial[0].Title == "" || initial[0].LastID != "" {
		t.Fatal(initial)
	}
	if _, err := os.Stat(f.s.store.Path() + ".value-preview.db"); !os.IsNotExist(err) {
		t.Fatal("read created a file")
	}
	event := pv.Feedback{ID: "fixture", Item: initial[0].Item, Action: "record", Value: "valuable"}
	raw, _ := json.Marshal(event)
	call(string(raw), 200)
	reopened := call("", 200)
	if reopened[0].LastID != event.ID || reopened[0].Score <= reopened[0].Before || reopened[1].Score != reopened[1].Before {
		t.Fatal(reopened)
	}
	items, err := f.s.store.ListTimeline(t.Context(), 12, 0)
	if err != nil || len(items) != 5 || items[0].Feedback != nil {
		t.Fatal("live feedback changed", err)
	}
	event.Action = "undo"
	raw, _ = json.Marshal(event)
	if call(string(raw), 200)[0].LastID != "" {
		t.Fatal("undo")
	}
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
	const negative = `{"action":"record","id":"B","item":"post","value":"not-useful"}`
	const refine = `{"action":"refine","id":"B","item":"post","value":"not-useful","reason":"Too promotional","note":"private"}`
	call(negative, 200)
	call(refine, 200)
	call(refine, 200)
	call(negative, 200)
	rows = call("", 200)
	if !rows[0].DirectFeedback || rows[0].RelatedFeedback || rows[0].Score >= rows[0].Before ||
		rows[1].DirectFeedback || !rows[1].RelatedFeedback || rows[1].Score != rows[0].Score ||
		rows[3].RelatedFeedback || rows[3].Score != rows[3].Before {
		t.Fatal(rows)
	}
	call(`{"action":"undo","id":"B","item":"post"}`, 200)
	for _, row := range call("", 200) {
		if row.DirectFeedback || row.RelatedFeedback || len(row.Factors) != 0 || row.Score != row.Before {
			t.Fatal(row)
		}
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
