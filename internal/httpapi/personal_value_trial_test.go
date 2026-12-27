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

func TestTimelineValueCard(t *testing.T) {
	f := newHTTPTimelineFixture(t)
	f.s.config.Database.Path = f.s.store.Path()
	f.visible(t, 16)
	f.exec(t, `UPDATE timeline_items SET assessment_json=json_object('evidenceKey',evidence_key,'topicTags',json_array('tools'),'materiality',0.65,'evidenceStrength',0.8,'novelty',0.6)`)
	f.exec(t, `UPDATE timeline_items SET batch_state='prepared' WHERE id='item-14'`)
	f.exec(t, `UPDATE timeline_items SET evidence_snapshot_json='{"presentation":{"adEvidence":{"kind":"platform_ad_label","source":"linkedin","label":"Sponsored"}}}' WHERE id='item-13'`)
	call := func(id string, code int, event *pv.Feedback) string {
		t.Helper()
		path := "http://127.0.0.1/api/diagnostics/personal-value-trial"
		if id != "" {
			path += "?timelineId=" + id
		}
		method, body := "GET", ""
		if event != nil {
			raw, _ := json.Marshal(event)
			method, body = "POST", string(raw)
		}
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := f.serve(req)
		if w.Code != code || strings.Contains(w.Body.String(), "private note") {
			t.Fatalf("card %s: expected %d, got %d or leaked note", id, code, w.Code)
		}
		return w.Body.String()
	}
	call("item-15", 404, nil)
	f.s.config.Dev = true
	for _, id := range []string{"ad:123", "item-13", "item-14", "missing"} {
		call(id, 404, nil)
		call(id, 404, &pv.Feedback{ID: "blocked", Item: "linkedin:http-timeline-15", Action: "record", Value: "valuable"})
	}
	check := func(id, last string) string {
		t.Helper()
		var result trialResult
		raw := call(id, 200, nil)
		if json.Unmarshal([]byte(raw), &result) != nil || result.Item == "" || result.LastID != last || len(result.Topics) != 1 || strings.Contains(raw, "Score") {
			t.Fatal("incorrect scoped response", raw)
		}
		return result.Item
	}
	event := pv.Feedback{ID: "card-rating", Item: check("item-15", ""), Action: "record", Value: "valuable"}
	if strings.Contains(call("", 200, nil), event.Item) {
		t.Fatal("fixture must be outside the recent preview")
	}
	if _, err := os.Stat(f.s.store.Path() + ".value-preview.db"); !os.IsNotExist(err) {
		t.Fatal("read or rejected target created a profile")
	}
	call("item-00", 400, &event)
	call("item-15", 200, &event)
	call("item-15", 200, &event)
	check("item-15", event.ID)
	event.Action, event.Topic, event.Note = "refine", "tools", "private note"
	call("item-15", 200, &event)
	if !strings.Contains(call("", 200, nil), `"RelatedFeedback":true`) {
		t.Fatal("Settings did not see card refinement")
	}
	event.Action = "undo"
	call("item-15", 200, &event)
	check("item-15", "")
	if strings.Contains(call("", 200, nil), `"RelatedFeedback":true`) {
		t.Fatal("duplicate vote survived undo")
	}
	event = pv.Feedback{ID: "settings-rating", Item: check("item-00", ""), Action: "record", Value: "discovery"}
	call("", 200, &event)
	check("item-00", event.ID)
	event.Action = "undo"
	call("item-00", 200, &event)
	for _, id := range []string{"item-00", "item-15"} {
		row, err := f.s.store.TimelineItem(t.Context(), id)
		if err != nil || row.Feedback != nil {
			t.Fatal("live feedback changed", err)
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
