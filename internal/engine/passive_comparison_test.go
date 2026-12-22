package engine

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/reasoning"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

func TestPassiveComparisonAdmission(t *testing.T) {
	ctx := t.Context()
	e, s := singleSourceEngine(t, reasoning.Deterministic{})
	defer e.Shutdown()
	cfg, err := s.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.AutoUpdateEnabled = true
	if err = s.SaveSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if _, err = e.StartComparison(ctx); err == nil {
		t.Fatal("available outside dev")
	}
	e.config.Dev = true
	if _, err = e.StartComparison(ctx); err == nil || !strings.Contains(err.Error(), "requires Current") {
		t.Fatal("comparison must not implicitly switch away from New", err)
	}
	if err = e.SetNextRecommendation(ctx, domain.RecommendationCurrent); err != nil {
		t.Fatal(err)
	}
	session, err := e.StartComparison(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if e.Comparison(session.ID) == nil || e.Comparison("other") != nil {
		t.Fatal("wrong trial")
	}
	const key = "x:000000000000000000000124"
	completeActiveRun(t, e, s, session.ID, domain.SourceX, key)
	done := waitSession(t, e, session.ID, func(v domain.Session) bool { return v.Status == "completed" })
	report := awaitComparison(t, e, session.ID, domain.SourceX)
	if report.Status != "compared" || report.Current != len(done.Items) || report.Candidates != 1 {
		t.Fatal(report)
	}
	raw, _ := json.Marshal(e.Comparison(session.ID))
	if strings.Contains(string(raw), key) {
		t.Fatal("private evidence in report")
	}
	if !e.DeleteComparison(session.ID) || e.Comparison(session.ID) != nil {
		t.Fatal("report survived deletion")
	}
	ordinary, err := e.StartPreparedUpdateNow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if e.Comparison(ordinary.ID) != nil {
		t.Fatal("opt-in persisted")
	}
	if err = e.CancelSession(ctx, ordinary.ID); err != nil {
		t.Fatal(err)
	}
}

func awaitComparison(t *testing.T, e *Engine, id string, source domain.Source) ComparisonResult {
	t.Helper()
	for until := time.Now().Add(time.Second); time.Now().Before(until); {
		r := e.Comparison(id)[source]
		if r.Status != "" && r.Status != "pending" {
			return r
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("no comparison result")
	return ComparisonResult{}
}

func TestPassiveComparisonHostIsolation(t *testing.T) {
	for _, mode := range []string{"off", "success", "panic", "cached"} {
		t.Run(mode, func(t *testing.T) {
			f := candidateEvaluationWithChoice(t, domain.RecommendationCurrent)
			defer f.e.Shutdown()
			calls := 0
			f.e.provider = &candidateEvaluationProvider{analyze: func(ctx context.Context, r domain.Run, o domain.Observation, k []domain.ReasonedItem) (domain.ReasoningResult, domain.ReasoningTelemetry, error) {
				calls++
				return candidateEvaluationResult(ctx, r, o, k)
			}}
			if mode == "cached" {
				if _, err := f.e.preferenceProfile(t.Context(), true); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "panic" {
				f.e.comparison.worker = func(context.Context, comparisonInput) ComparisonResult { panic("private") }
			}
			if mode != "off" {
				f.e.comparison.begin(f.session.ID)
			}
			if err := f.e.process(t.Context(), f.run.ID, false); err != nil {
				t.Fatal(err)
			}
			if mode == "off" {
				if f.e.Comparison(f.session.ID) != nil {
					t.Fatal("default enabled")
				}
			} else {
				r := awaitComparison(t, f.e, f.session.ID, f.run.Source)
				if mode == "panic" && r.Status != "failed" || mode != "panic" && (r.Status != "compared" || r.Current != 1 || r.New != 1) {
					t.Fatal(r)
				}
			}
			if calls != 1 {
				t.Fatal(calls)
			}
			for _, table := range []string{"bridge_commands", "candidate_assessments", "timeline_items", "reasoning_invocations"} {
				if n := candidateEvaluationCount(t, f, "SELECT COUNT(*) FROM "+table+" WHERE run_id=?", f.run.ID); n != 1 {
					t.Fatal(table, n)
				}
			}
			if n := candidateEvaluationCount(t, f, "SELECT COUNT(*) FROM preference_learning_ledger"); n != 0 {
				t.Fatal("unexpected feedback", n)
			}
		})
	}
}

func TestPassiveComparisonLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := &Engine{}
		p := &e.comparison
		release := make(chan struct{})
		p.worker = func(ctx context.Context, in comparisonInput) ComparisonResult {
			<-release
			return ComparisonResult{Status: "compared"}
		}
		start := func(id string, source domain.Source) {
			p.observe(domain.Run{SessionID: id, Source: source}, nil, recommendation.Batch{}, nil)
		}
		p.begin("first")
		start("first", "x")
		start("first", "instagram")
		synctest.Wait()
		time.Sleep(2 * comparisonDeadline)
		synctest.Wait()
		if e.Comparison("first")["x"].Status != "timeout" {
			t.Fatal("timeout not recorded")
		}
		p.begin("second")
		start("second", "linkedin")
		if e.Comparison("second")["linkedin"].Status != "capacity" {
			t.Fatal("released slot too early")
		}
		close(release)
		synctest.Wait()
		if len(e.Comparison("second")) != 1 || e.Comparison("first") != nil {
			t.Fatal("stale result")
		}
		start("second", "x")
		synctest.Wait()
		if e.Comparison("second")["x"].Status != "compared" {
			t.Fatal("recovery")
		}
		time.Sleep(comparisonRetention)
		synctest.Wait()
		if e.Comparison("second") != nil {
			t.Fatal("expired result")
		}
		p.begin("third")
		release = make(chan struct{})
		start("third", "x")
		synctest.Wait()
		if !e.DeleteComparison("third") {
			t.Fatal("delete")
		}
		close(release)
		synctest.Wait()
		if e.Comparison("third") != nil || p.workers != 0 {
			t.Fatal("late completion")
		}
	})
}

func TestPassiveComparisonRepeatedVeto(t *testing.T) {
	reason := "not_interested"
	less := preference.Signal{Direction: "less", Reason: &reason, Tags: []string{"topic"}}
	signals := []preference.Signal{less, less, {Direction: "more", Tags: []string{"other"}}}
	a := domain.CandidateAssessment{EvidenceKey: "a", TopicTags: []string{"topic"}, Materiality: .7, Novelty: .5, EvidenceStrength: .8}
	for _, s := range [][]preference.Signal{signals, append(signals, less)} {
		b := recommendation.Batch{Candidates: []domain.CandidateAssessment{a}, Profile: preference.Fit(s), Options: selection.Options{Limit: 1, Mode: "guarded_live"}}
		scored, err := assessBatch(t.Context(), recommendation.Current{}, b)
		if err != nil {
			t.Fatal(err)
		}
		input := snapshotComparison(s, b, scored)
		r := compareRepeated(t.Context(), input)
		if r.Current != 0 || (r.Added == 1) != (len(s) == 3) {
			t.Fatal(r)
		}
		*input.signals[0].Reason = "changed"
		input.candidates[0].TopicTags[0] = "changed"
		if reason != "not_interested" || !reflect.DeepEqual(a.TopicTags, []string{"topic"}) {
			t.Fatal("snapshot alias")
		}
	}
}

func TestPassiveComparisonReset(t *testing.T) {
	e, _ := testEngine(t)
	defer e.Shutdown()
	e.comparison.begin("a")
	e.comparison.empty(domain.Run{SessionID: "a", Source: "x"})
	if e.Comparison("a")["x"].Status != "empty" {
		t.Fatal("empty not recorded")
	}
	if err := e.ResetLearning(t.Context()); err != nil {
		t.Fatal(err)
	}
	if e.Comparison("a") != nil {
		t.Fatal("survived reset")
	}
}

func BenchmarkPassiveComparisonInput(b *testing.B) {
	signals := make([]preference.Signal, 330)
	for i := range signals {
		signals[i] = preference.Signal{Direction: "more", Tags: []string{"topic"}, Facets: []string{"facet"}}
	}
	batch := recommendation.Batch{Options: selection.Options{Mode: "guarded_live", Limit: 5}, Profile: preference.Fit(signals)}
	for i := 0; i < 128; i++ {
		batch.Candidates = append(batch.Candidates, domain.CandidateAssessment{EvidenceKey: string(rune(100 + i)), TopicTags: []string{"topic"}, EvidenceStrength: .8, Materiality: .7})
	}
	scored, err := assessBatch(b.Context(), recommendation.Current{}, batch)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("copy", func(b *testing.B) {
		for b.Loop() {
			snapshotComparison(signals, batch, scored)
		}
	})
	b.Run("copy-and-fit-and-select", func(b *testing.B) {
		for b.Loop() {
			compareRepeated(b.Context(), snapshotComparison(signals, batch, scored))
		}
	})
}
