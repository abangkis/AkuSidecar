package experimental

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/selection"
	"reflect"
	"testing"
	"time"
)

func TestReaderRulesRanking(t *testing.T) {
	now := time.Now()
	end := now.Add(time.Hour)
	p := domain.ReaderRules{Rules: []domain.ReaderRule{
		{Topic: "machine learning", Source: "all", Layer: "durable", Direction: "less", Enabled: true},
		{Topic: "Machine  Learning", Source: "x", Layer: "temporary", Direction: "more", Until: &end, Enabled: true, Locked: true},
		{Topic: "basics", Source: "x", Layer: "project", Direction: "neutral", Familiar: true, Enabled: true, Until: &end},
	}}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	a := domain.CandidateAssessment{EvidenceKey: "a", TopicTags: []string{"machine learning", "Machine learning", "basics"}, Materiality: .65, EvidenceStrength: .8, Novelty: .3}
	b := a
	b.EvidenceKey = "b"
	b.TopicTags = nil
	opts := selection.Options{Limit: 1, Mode: "rank_only"}
	model := Fit(nil).WithRepeatedVeto()
	cs := []domain.CandidateAssessment{b, a}
	if !reflect.DeepEqual(model.Assess(cs, opts), model.AssessLocal(cs, opts, nil)) {
		t.Fatal("changed defaults")
	}
	for _, tc := range []struct {
		source domain.Source
		at     time.Time
		want   string
	}{{"x", now, "a"}, {"x", end, "b"}, {"linkedin", now, "b"}} {
		got := model.AssessLocal(cs, opts, p.ForRanking(tc.source, tc.at))
		if got[0].EvidenceKey != tc.want || !got[0].Decision.Selected || got[1].Decision.Selected {
			t.Fatal(got)
		}
	}
	a.TopicTags = []string{"basics"}
	ranks := localRanks([]domain.CandidateAssessment{a}, p.ForRanking("x", now), opts)
	if ranks["a"].Adjustment >= 0 {
		t.Fatal("familiarity ignored")
	}
	opts.ProtectedEvidence = map[string]bool{"a": true}
	if model.AssessLocal([]domain.CandidateAssessment{a}, opts, p.ForRanking("x", now))[0].PreferenceScore != 0 {
		t.Fatal("protected update demoted")
	}
	opts.ExcludedEvidence = map[string]bool{"a": true}
	if model.AssessLocal(cs, opts, p.ForRanking("x", now))[0].EvidenceKey != "b" {
		t.Fatal("bypassed exclusion")
	}
	p.Rules[1].Enabled = false
	if _, ok := p.ForRanking("x", now)["machine learning"]; ok || len(p.ForRanking("unknown", now)) != 0 {
		t.Fatal("permission broadened")
	}
}
