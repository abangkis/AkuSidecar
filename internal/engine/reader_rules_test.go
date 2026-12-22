package engine

import (
	"context"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
)

func TestReaderRulesQueued(t *testing.T) {
	for _, mode := range []string{"current", "new", "revoked"} {
		t.Run(mode, func(t *testing.T) {
			f := newCandidateEvaluationFixture(t)
			if mode != "current" {
				f.exec(t, `UPDATE sessions SET coverage_json=json_set(coverage_json,'$.recommendationVersion','new-repeated-v1') WHERE id=?`, f.session.ID)
			}
			p, err := f.e.SaveReaderRules(t.Context(), domain.ReaderRules{Rules: []domain.ReaderRule{{Topic: "example", Source: "linkedin", Layer: "durable", Direction: "more", Enabled: true}}})
			if err != nil {
				t.Fatal(err)
			}
			f.e.provider = &candidateEvaluationProvider{analyze: func(ctx context.Context, run domain.Run, obs domain.Observation, k []domain.ReasonedItem) (domain.ReasoningResult, domain.ReasoningTelemetry, error) {
				if mode == "revoked" {
					p.Rules[0].Enabled = false
					if _, err := f.e.SaveReaderRules(ctx, p); err != nil {
						t.Fatal(err)
					}
				}
				r, m, err := candidateEvaluationResult(ctx, run, obs, k)
				r.CandidateAssessments[0].TopicTags = []string{"example"}
				return r, m, err
			}}
			if err := f.e.process(t.Context(), f.run.ID, false); err != nil {
				t.Fatal(err)
			}
			want := 0.0
			if mode == "new" {
				want = .12
			}
			if candidateEvaluationCount(t, f, "SELECT COUNT(*) FROM candidate_assessments WHERE run_id=? AND abs(preference_score-?)<0.00001", f.run.ID, want) != 1 {
				t.Fatal("wrong local use")
			}
		})
	}
}
