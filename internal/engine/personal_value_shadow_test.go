package engine

import (
	"encoding/json"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/selection"
	"strings"
	"testing"
	"time"
)

func waitValue(t *testing.T, e *Engine) ValuePreview {
	t.Helper()
	until := time.Now().Add(2 * time.Second)
	for time.Now().Before(until) {
		r := e.ValuePreview()
		if r.Status != "comparing" {
			return r
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("worker timeout")
	return ValuePreview{}
}
func TestValuePreviewPublication(t *testing.T) {
	f := newCandidateEvaluationFixture(t)
	e := f.e
	e.config.Dev = true
	if !e.StartValuePreview() || e.StartValuePreview() {
		t.Fatal("double admission")
	}
	defer e.ClearValuePreview()
	e.provider = &candidateEvaluationProvider{analyze: candidateEvaluationResult}
	if err := e.process(t.Context(), f.run.ID, false); err != nil {
		t.Fatal(err)
	}
	r := waitValue(t, e)
	if r.Status != "ready" || r.New != 1 || r.Personal != 1 || r.Candidates != 1 {
		t.Fatal(r)
	}
	for _, table := range []string{"candidate_assessments", "timeline_items", "bridge_commands", "reasoning_invocations"} {
		if n := candidateEvaluationCount(t, f, "SELECT COUNT(*) FROM "+table+" WHERE run_id=?", f.run.ID); n != 1 {
			t.Fatal(table, n)
		}
	}
	if n := candidateEvaluationCount(t, f, "SELECT COUNT(*) FROM preference_model"); n != 0 {
		t.Fatal("profile write")
	}
	if n := candidateEvaluationCount(t, f, `SELECT COUNT(*) FROM candidate_assessments WHERE run_id=? AND json_extract(assessment_json,'$.selectionDecision.policyVersion')=?`, f.run.ID, domain.RecommendationNew); n != 1 {
		t.Fatal("policy switch")
	}
	blob, _ := json.Marshal(r)
	if strings.Contains(string(blob), "linkedin:evaluation") || strings.Contains(string(blob), "primary research") {
		t.Fatal("private data")
	}
	r.Examples[0].Position = -1
	if e.ValuePreview().Examples[0].Position == -1 {
		t.Fatal("aliased result")
	}
	e.ClearValuePreview()
	if e.ValuePreview().Status != "off" {
		t.Fatal("retained")
	}
}
func TestValuePreviewPair(t *testing.T) {
	e := &Engine{}
	if e.StartValuePreview() {
		t.Fatal("production")
	}
	e.config.Dev = true
	defer e.ClearValuePreview()
	reason := "not_interested"
	less := preference.Signal{Direction: "less", Reason: &reason, Tags: []string{"topic"}}
	signals := []preference.Signal{less, less, less, {Direction: "more", Tags: []string{"other"}}}
	a := domain.CandidateAssessment{EvidenceKey: "one", TopicTags: []string{"topic"}, Materiality: .7, Novelty: .5, EvidenceStrength: .8}
	b := a
	b.EvidenceKey = "two"
	batch := recommendation.Batch{Candidates: []domain.CandidateAssessment{a, b}, Options: selection.Options{Limit: 1, Mode: "guarded_live", ExcludedEvidence: map[string]bool{"two": true}}}
	scored, err := assessBatch(t.Context(), repeatedPolicy{signals: signals}, batch)
	if err != nil {
		t.Fatal(err)
	}
	start := func() *valueTrial {
		if !e.StartValuePreview() {
			t.Fatal("start")
		}
		return e.valueShadow.waiting(time.Now())
	}
	observe := func(tr *valueTrial, s []domain.ScoredAssessment) {
		e.valueShadow.observe(tr, domain.SourceX, time.Now(), domain.ReaderRules{}, batch, s)
	}
	old := start()
	e.ClearValuePreview()
	current := start()
	observe(old, scored)
	if e.ValuePreview().Status != "waiting" {
		t.Fatal("stale")
	}
	observe(current, scored)
	r := waitValue(t, e)
	t.Logf("paired result %+v", r)
	if r.Status != "ready" || r.New != 0 || r.Personal != 1 || r.Excluded != 1 || r.Added != 1 || r.Examples[0].BaselineReason != domain.SelectionPreferenceSuppressed {
		t.Fatal(r)
	}
	e.ClearValuePreview()
	observe(start(), scored[:1])
	if e.ValuePreview().Status != "incomplete" {
		t.Fatal("missing row")
	}
	e.ClearValuePreview()
	scored[0].Decision.PolicyVersion = domain.RecommendationCurrent
	observe(start(), scored)
	if waitValue(t, e).Status != "incomplete" {
		t.Fatal("wrong version")
	}
}
func TestValuePreviewUrgencyProtected(t *testing.T) {
	e := &Engine{}
	e.config.Dev = true
	defer e.ClearValuePreview()
	a := domain.CandidateAssessment{EvidenceKey: "a", Urgency: .95, EvidenceStrength: .5}
	batch := recommendation.Batch{Candidates: []domain.CandidateAssessment{a}, Options: selection.Options{Limit: 1, Mode: "guarded_live"}}
	scored, err := assessBatch(t.Context(), repeatedPolicy{}, batch)
	if err != nil {
		t.Fatal(err)
	}
	e.StartValuePreview()
	e.valueShadow.observe(e.valueShadow.waiting(time.Now()), domain.SourceX, time.Now(), domain.ReaderRules{}, batch, scored)
	r := waitValue(t, e)
	if r.Status != "ready" || r.New != 1 || r.Personal != 1 || r.LostProtected != 0 || r.Removed != 0 || r.Examples[0].Reason != "protected" {
		t.Fatal(r)
	}
}
