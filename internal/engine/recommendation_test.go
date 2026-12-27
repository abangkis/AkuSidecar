package engine

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

func TestCurrentRecommendationParity(t *testing.T) {
	policy := (&Engine{}).legacySessionPolicy()
	if _, ok := policy.(recommendation.Current); !ok {
		t.Fatal("unexpected legacy policy")
	}
	reason := "not_interested"
	more := preference.Signal{Direction: "more", Tags: []string{"models"}}
	less := preference.Signal{Direction: "less", Tags: []string{"sports"}, Reason: &reason}
	signals := []preference.Signal{more, more, less, less}
	profile := policy.BuildProfile(signals)
	if !reflect.DeepEqual(profile, preference.Fit(signals)) || !profile.SuppressionReady || !profile.PromotionReady {
		t.Fatal(profile)
	}
	candidate := func(key, tag string, m float64) domain.CandidateAssessment {
		return domain.CandidateAssessment{EvidenceKey: key, TopicTags: []string{tag}, TopicFacets: []string{tag}, Materiality: m, Novelty: .5, Actionability: .4, Urgency: .3, EvidenceStrength: .8}
	}
	values := []domain.CandidateAssessment{candidate("x:a", "sports", .65), candidate("x:b", "other", .62), candidate("x:c", "models", .2)}
	for _, tc := range []struct {
		name string
		n    int
		opts selection.Options
	}{
		{"empty", 0, selection.Options{Limit: 2}},
		{"mixed", 3, selection.Options{Limit: 2, Mode: "guarded_live"}},
		{"partial", 1, selection.Options{Limit: 2, Mode: "guarded_live", ProtectedEvidence: map[string]bool{"x:a": true}}},
		{"repeated", 3, selection.Options{Limit: 2, ExcludedEvidence: map[string]bool{"x:b": true}}},
		{"zero capacity", 3, selection.Options{Limit: 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := selection.SelectWithOptions(values[:tc.n], profile, tc.opts)
			got, err := assessBatch(t.Context(), policy, recommendation.Batch{Candidates: values[:tc.n], Profile: profile, Options: tc.opts})
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("err=%v got=%+v want=%+v", err, got, want)
			}
			if tc.name == "mixed" && (got[0].Assessment.EvidenceKey != "x:c" || got[0].Decision.Reason != domain.SelectionPreferencePromotion || got[1].Assessment.EvidenceKey != "x:b" || got[2].Decision.Reason != domain.SelectionPreferenceSuppressed) {
				t.Fatal("feedback effects changed", got)
			}
		})
	}
}

type policyProbe struct {
	recommendation.Current
	assess func(recommendation.Batch) []recommendation.Proposal
}

func (p policyProbe) AssessBatch(b recommendation.Batch) []recommendation.Proposal {
	return p.assess(b)
}

func TestRecommendationHostRejectsInvalidProposals(t *testing.T) {
	b := recommendation.Batch{
		Candidates: []domain.CandidateAssessment{{EvidenceKey: "a", TopicTags: []string{"a"}, TopicFacets: []string{"b"}}, {EvidenceKey: "b"}, {EvidenceKey: "c"}},
		Profile:    preference.Profile{Weights: map[string]float64{"a": 1}},
		Options:    selection.Options{Limit: 1, ExcludedEvidence: map[string]bool{"c": true}, ProtectedEvidence: map[string]bool{"a": true}},
	}
	for _, kind := range []string{"foreign", "duplicate", "missing", "excess", "excluded", "cancel", "timeout", "mutate"} {
		t.Run(kind, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if kind == "timeout" {
				expired, stop := context.WithDeadline(ctx, time.Unix(1, 0))
				defer stop()
				ctx = expired
			}
			probe := policyProbe{assess: func(s recommendation.Batch) []recommendation.Proposal {
				out := recommendation.Current{}.AssessBatch(s)
				switch kind {
				case "timeout":
					t.Fatal("expired permission reached policy")
				case "cancel":
					cancel()
				case "foreign":
					out[1].EvidenceKey = "other"
				case "duplicate":
					out[1] = out[0]
				case "missing":
					return out[:1]
				case "excess":
					out[0].Decision.Selected = true
					out[1].Decision.Selected = true
				case "excluded":
					delete(s.Options.ExcludedEvidence, "c")
					out[2].Decision.Selected = true
				case "mutate":
					s.Profile.Weights["a"] = 0
					delete(s.Options.ProtectedEvidence, "a")
					s.Candidates[0].TopicTags[0] = "changed"
					s.Candidates[0].TopicFacets[0] = "changed"
					s.Candidates[0].EvidenceKey = "changed"
				}
				return out
			}}
			got, err := assessBatch(ctx, probe, b)
			if kind == "mutate" {
				if err != nil || got[0].Assessment.EvidenceKey != "a" || got[0].Assessment.TopicTags[0] != "a" || got[0].Assessment.TopicFacets[0] != "b" || b.Profile.Weights["a"] != 1 || !b.Options.ProtectedEvidence["a"] {
					t.Fatal("host data changed", err)
				}
				return
			}
			if err == nil || got != nil || (ctx.Err() != nil && !errors.Is(err, ctx.Err())) {
				t.Fatal(got, err)
			}
		})
	}
}

func TestRecommendationHostOwnsPublication(t *testing.T) {
	for _, mode := range []string{"success", "foreign", "revoked"} {
		t.Run(mode, func(t *testing.T) {
			f := candidateEvaluationWithChoice(t, domain.RecommendationCurrent)
			calls, assessments := 0, 0
			f.e.provider = &candidateEvaluationProvider{analyze: func(ctx context.Context, r domain.Run, o domain.Observation, k []domain.ReasonedItem) (domain.ReasoningResult, domain.ReasoningTelemetry, error) {
				calls++
				result, telemetry, err := candidateEvaluationResult(ctx, r, o, k)
				input, output := int64(101), int64(17)
				telemetry.InputTokens, telemetry.OutputTokens = &input, &output
				return result, telemetry, err
			}}
			f.e.policy = policyProbe{assess: func(b recommendation.Batch) []recommendation.Proposal {
				assessments++
				out := recommendation.Current{}.AssessBatch(b)
				if mode == "foreign" {
					out[0].EvidenceKey = "x:foreign"
				}
				if mode == "revoked" {
					if err := f.state.CancelSession(t.Context(), f.session.ID); err != nil {
						t.Fatal(err)
					}
				}
				return out
			}}
			err := f.e.process(t.Context(), f.run.ID, false)
			if (err == nil) != (mode == "success") || calls != 1 || assessments != 1 {
				t.Fatal(err, calls, assessments)
			}
			want := 0
			if mode == "success" {
				want = 1
			}
			for _, table := range []string{"timeline_items", "candidate_assessments"} {
				if n := candidateEvaluationCount(t, f, "SELECT COUNT(*) FROM "+table+" WHERE run_id=?", f.run.ID); n != want {
					t.Fatal(table, n)
				}
			}
			if n := candidateEvaluationCount(t, f, "SELECT COUNT(*) FROM bridge_commands WHERE run_id=?", f.run.ID); n != 1 {
				t.Fatal("capture count", n)
			}
			if n := candidateEvaluationCount(t, f, "SELECT COUNT(*) FROM reasoning_invocations WHERE run_id=? AND input_tokens=101 AND output_tokens=17", f.run.ID); n != 1 {
				t.Fatal("unexpected inference accounting", n)
			}
			run, err := f.state.GetRun(t.Context(), f.run.ID)
			if err != nil || (mode == "revoked" && run.Status != "cancelled") || (run.Status == "completed") != (want == 1) {
				t.Fatal(run.Status, err)
			}
		})
	}
}
