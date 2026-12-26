package engine

import (
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

func TestValuePreviewPassiveBound(t *testing.T) {
	e := &Engine{}
	if e.StartPassiveValuePreview() {
		t.Fatal("release")
	}
	e.config.Dev = true
	defer e.ClearValuePreview()
	if !e.StartPassiveValuePreview() || e.StartValuePreview() {
		t.Fatal("admission")
	}
	a := domain.CandidateAssessment{EvidenceKey: "one", EvidenceStrength: .5, Urgency: .95}
	b := domain.CandidateAssessment{EvidenceKey: "two", EvidenceStrength: .35}
	batch := recommendation.Batch{Candidates: []domain.CandidateAssessment{a, b}, Options: selection.Options{Limit: 2, Mode: "guarded_live", ProtectedEvidence: map[string]bool{"two": true}}}
	scored, err := assessBatch(t.Context(), repeatedPolicy{}, batch)
	if err != nil {
		t.Fatal(err)
	}
	trial := e.valueShadow.waiting(time.Now())
	if trial == nil || e.valueShadow.waiting(time.Now().Add(24*time.Hour)) != nil {
		t.Fatal("expiry")
	}
	observe := func(s domain.Source, b recommendation.Batch, sc []domain.ScoredAssessment) ValuePreview {
		e.valueShadow.observe(trial, s, time.Now(), domain.ReaderRules{}, b, sc)
		return waitValue(t, e)
	}
	observe("x", recommendation.Batch{}, nil)
	observe("x", batch, scored[:1])
	for i := 1; i <= valueTarget; i++ {
		source := domain.SourceX
		if i%2 == 0 {
			source = domain.SourceLinkedIn
		}
		v := observe(source, batch, scored)
		if v.Passive.Pairs != i || len(v.Examples) > 0 || v.Passive.Empty != 1 || v.Passive.Incomplete != 1 {
			t.Fatal(v.Passive)
		}
		if i < valueTarget && v.Status != "waiting" {
			t.Fatal(v)
		}
	}
	v := observe("x", batch, scored)
	r := v.Passive
	if v.Status != "finished" || e.valueShadow.waiting(time.Now()) != nil || r.Pairs != 30 || r.Sources["x"].Pairs != 15 || r.Protected != 60 || r.Urgent != 30 || r.LostProtected != 0 || r.LostUrgent != 0 || r.New != 60 || r.Personal != 60 {
		t.Fatal(r)
	}
	delete(r.Sources, "x")
	if e.ValuePreview().Passive.Sources["x"].Pairs != 15 {
		t.Fatal("aliased totals")
	}
	e.ClearValuePreview()
	if e.ValuePreview().Status != "off" || e.ValuePreview().Passive != nil {
		t.Fatal("clear")
	}
}
func TestValuePreviewPassiveLoss(t *testing.T) {
	trial := &valueTrial{series: newValueAccumulator()}
	trial.finish(ValuePreview{Status: "timeout"})
	trial.finish(ValuePreview{Status: "ready", Candidates: 1, Excluded: 1})
	trial.finish(ValuePreview{Status: "ready", Source: "x", Candidates: 2, New: 1, Protected: 1, Urgent: 1, LostUrgent: 1, LostProtected: 1, ElapsedUS: 45})
	s := trial.series.snapshot()
	if s.Pairs != 1 || s.Empty != 1 || s.Timeout != 1 || s.LostUrgent != 1 || s.LostProtected != 1 || s.ElapsedP95US != 45 {
		t.Fatal(s)
	}
}
