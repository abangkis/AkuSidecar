package engine

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	pv "github.com/abangkis/AkuSidecar/internal/recommendation/personalvalue"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

func TestPersonalValuePinnedProfile(t *testing.T) {
	ctx := t.Context()
	f := candidateEvaluationWithChoice(t, domain.RecommendationPersonalValue)
	path := f.state.Path() + ".value-preview.db"
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("switch created C3 database", err)
	}
	// Rollback before evaluation must not re-label the admitted session.
	if err := f.e.SetNextRecommendation(ctx, domain.RecommendationNew); err != nil {
		t.Fatal(err)
	}
	f.e.provider = &candidateEvaluationProvider{analyze: func(ctx context.Context, run domain.Run, obs domain.Observation, k []domain.ReasonedItem) (domain.ReasoningResult, domain.ReasoningTelemetry, error) {
		r, m, err := candidateEvaluationResult(ctx, run, obs, k)
		a := &r.CandidateAssessments[0]
		a.Materiality, a.Novelty, a.Urgency, a.Actionability = .6, .5, .3, .4
		at := time.Now().Add(-time.Minute)
		p := pv.Fresh(at.Add(-time.Minute))
		if err := p.ApplyFeedback(pv.Feedback{Action: "record", ID: "one", Item: a.EvidenceKey, Value: "valuable"}, pv.Candidate{CandidateAssessment: *a, Source: run.Source}, pv.Access{}, at); err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		if _, err = db.Exec("CREATE TABLE value_trial(id INTEGER PRIMARY KEY,profile BLOB NOT NULL)"); err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec("INSERT INTO value_trial VALUES(1,?)", raw); err != nil {
			t.Fatal(err)
		}
		return r, m, nil
	}}
	if err := f.e.process(ctx, f.run.ID, false); err != nil {
		t.Fatal(err)
	}
	if n := candidateEvaluationCount(t, f, `SELECT count(*) FROM candidate_assessments WHERE run_id=? AND selected=1 AND preference_score>0 AND json_extract(assessment_json,'$.selectionDecision.policyVersion')=?`, f.run.ID, domain.RecommendationPersonalValue); n != 1 {
		t.Fatal("missing C3 influence or version")
	}
	if n := candidateEvaluationCount(t, f, "SELECT count(*) FROM timeline_items WHERE run_id=?", f.run.ID); n != 1 {
		t.Fatal("wrong publication count", n)
	}
	if n := candidateEvaluationCount(t, f, "SELECT count(*) FROM preference_model"); n != 0 {
		t.Fatal("used More/Less model")
	}
	if got, err := f.state.NextRecommendation(ctx); err != nil || got != domain.RecommendationNew {
		t.Fatal(got, err)
	}
}

func TestPersonalValueAdmissionGuards(t *testing.T) {
	now := time.Now()
	p := pv.Fresh(now.Add(-time.Hour))
	usual := domain.CandidateAssessment{EvidenceKey: "usual", Materiality: .8, Urgency: .6, Actionability: 1, Novelty: .7, EvidenceStrength: 1}
	urgent := domain.CandidateAssessment{EvidenceKey: "urgent", Urgency: .95, EvidenceStrength: .6}
	excluded := usual
	excluded.EvidenceKey = "delivered"
	excluded.Materiality = 1
	b := recommendation.Batch{Candidates: []domain.CandidateAssessment{usual, excluded, urgent}, Options: selection.Options{Limit: 1, ExcludedEvidence: map[string]bool{"delivered": true}}}
	if err := p.ApplyFeedback(pv.Feedback{Action: "record", ID: "neg", Item: "urgent", Value: "not-useful"}, pv.Candidate{CandidateAssessment: urgent, Source: domain.SourceX}, pv.Access{}, now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	got, err := assessBatch(t.Context(), personalValuePolicy{source: domain.SourceX, at: now, profile: p}, b)
	if err != nil || len(got) != 3 || !got[0].Selected || got[0].Assessment.EvidenceKey != "urgent" || got[0].Decision.Reason != domain.SelectionProtected || got[1].Selected || got[2].Decision.Reason != domain.SelectionPreviouslyDelivered {
		t.Fatal(got, err)
	}
}

func TestPersonalValueDisabledOrDamaged(t *testing.T) {
	ctx := t.Context()
	f := newCandidateEvaluationFixture(t)
	f.e.config.Dev = true
	if err := f.e.SetNextRecommendation(ctx, domain.RecommendationPersonalValue); err == nil {
		t.Fatal("dev alone unlocked pilot")
	}
	f.exec(t, `UPDATE sessions SET coverage_json=json_set(coverage_json,'$.recommendationVersion',?) WHERE id=?`, domain.RecommendationPersonalValue, f.session.ID)
	if err := f.e.process(ctx, f.run.ID, false); err == nil {
		t.Fatal("published unavailable policy")
	}
	if n := candidateEvaluationCount(t, f, "SELECT count(*) FROM candidate_assessments"); n != 0 {
		t.Fatal("fallback selection")
	}
	g := candidateEvaluationWithChoice(t, domain.RecommendationPersonalValue)
	if err := os.WriteFile(g.state.Path()+".value-preview.db", []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := g.e.SetNextRecommendation(ctx, domain.RecommendationNew); err != nil {
		t.Fatal(err)
	}
	if err := g.e.SetNextRecommendation(ctx, domain.RecommendationPersonalValue); err == nil {
		t.Fatal("accepted corrupt profile")
	}
	if got, err := g.state.NextRecommendation(ctx); err != nil || got != domain.RecommendationNew {
		t.Fatal(got, err)
	}
}
