package engine

import (
	"context"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
)

func TestRecommendationNewSinglePublication(t *testing.T) {
	f := newCandidateEvaluationFixture(t)
	f.exec(t, `UPDATE sessions SET coverage_json=json_set(coverage_json,'$.recommendationVersion','new-repeated-v1') WHERE id=?`, f.session.ID)
	if err := f.e.SetNextRecommendation(t.Context(), domain.RecommendationCurrent); err != nil {
		t.Fatal(err)
	}
	f.e.provider = &candidateEvaluationProvider{analyze: candidateEvaluationResult}
	if err := f.e.process(t.Context(), f.run.ID, false); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"candidate_assessments", "timeline_items", "bridge_commands", "reasoning_invocations"} {
		if n := candidateEvaluationCount(t, f, "SELECT COUNT(*) FROM "+table+" WHERE run_id=?", f.run.ID); n != 1 {
			t.Fatal(table, n)
		}
	}
	if n := candidateEvaluationCount(t, f, `SELECT COUNT(*) FROM candidate_assessments WHERE run_id=? AND json_extract(assessment_json,'$.selectionDecision.policyVersion')=?`, f.run.ID, domain.RecommendationNew); n != 1 {
		t.Fatal("missing New receipt")
	}
	if n := candidateEvaluationCount(t, f, "SELECT COUNT(*) FROM preference_model"); n != 0 {
		t.Fatal("wrote Current cache")
	}
}

func TestRecommendationCapacityNeverReplays(t *testing.T) {
	f := newCandidateEvaluationFixture(t)
	ctx := t.Context()
	if err := f.e.SetNextRecommendation(ctx, domain.RecommendationNew); err != nil {
		t.Fatal(err)
	}
	f.exec(t, `UPDATE sessions SET coverage_json=json_set(coverage_json,'$.recommendationVersion','new-repeated-v1') WHERE id=?`, f.session.ID)
	f.e.provider = &candidateEvaluationProvider{analyze: candidateEvaluationResult}
	f.e.comparison.mu.Lock()
	f.e.comparison.workers = 2
	f.e.comparison.mu.Unlock()
	if err := f.e.process(ctx, f.run.ID, false); err == nil {
		t.Fatal("worker limit ignored")
	}
	for table, want := range map[string]int{"timeline_items": 0, "candidate_assessments": 0, "reasoning_invocations": 1, "bridge_commands": 1} {
		if n := candidateEvaluationCount(t, f, "SELECT COUNT(*) FROM "+table+" WHERE run_id=?", f.run.ID); n != want {
			t.Fatal(table, n)
		}
	}
	if version, err := f.state.NextRecommendation(ctx); err != nil || version != domain.RecommendationNew {
		t.Fatal("silent fallback", err)
	}
	if err := f.e.SetNextRecommendation(ctx, domain.RecommendationCurrent); err != nil {
		t.Fatal(err)
	}
}

func TestRecommendationNewFailure(t *testing.T) {
	e := &Engine{}
	blocked := make(chan struct{})
	defer close(blocked)
	for _, fn := range []func(){func() { panic("bad model") }, func() { <-blocked }} {
		_, err := e.assessNew(t.Context(), policyProbe{assess: func(recommendation.Batch) []recommendation.Proposal { fn(); return nil }}, recommendation.Batch{})
		if err == nil {
			t.Fatal("expected failure")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := e.assessNew(ctx, repeatedPolicy{}, recommendation.Batch{}); err == nil {
		t.Fatal("cancelled")
	}
	if _, err := assessBatch(t.Context(), recommendation.Current{}, recommendation.Batch{}); err != nil {
		t.Fatal(err)
	}
}
