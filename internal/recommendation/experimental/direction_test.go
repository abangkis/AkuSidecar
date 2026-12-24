package experimental

import (
	"math"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

func TestLockedDirection(t *testing.T) {
	for _, direction := range []string{"more", "less"} {
		signals := make([]preference.Signal, 3)
		for i := range signals {
			signals[i] = preference.Signal{Direction: direction, Tags: []string{"topic"}}
		}
		m := Fit(signals).WithRepeatedVeto()
		opts := selection.Options{Mode: "guarded_live", Limit: 1}
		for _, tc := range []struct {
			rule        string
			materiality float64
			want        bool
			score       float64
		}{
			{"more", .15, true, .3375},
			{"less", .7, false, -.253125},
			{"neutral", .7, true, 0},
		} {
			if tc.rule != "neutral" && direction != tc.rule {
				continue
			}
			c := []domain.CandidateAssessment{{EvidenceKey: "item", TopicTags: []string{"topic"}, Materiality: tc.materiality, EvidenceStrength: .8, Novelty: .4}}
			before := m.Assess(c, opts)[0]
			after := m.AssessLocal(c, opts, map[string]domain.ReaderRule{"topic": {Direction: tc.rule, Locked: true}})[0]
			if tc.rule != "neutral" && before.Decision.Selected != tc.want {
				t.Fatal("invalid fixture", before)
			}
			if after.Decision.Selected != tc.want || math.Abs(after.PreferenceScore-tc.score) > 1e-9 {
				t.Errorf("learned %s, rule %s: before=%+v after=%+v", direction, tc.rule, before, after)
			}
		}
	}
}

func TestLockedOppositeDirectionAndNeutral(t *testing.T) {
	for _, tc := range []struct {
		learned, rule string
		materiality   float64
		selected      bool
		pref          float64
	}{
		{"more", "less", .15, false, -.12},
		{"less", "more", .7, true, .12},
		{"more", "neutral", .7, true, -.08},
		{"less", "neutral", .7, true, -.08},
	} {
		signals := make([]preference.Signal, 3)
		for i := range signals {
			signals[i] = preference.Signal{Direction: tc.learned, Tags: []string{"topic"}}
		}
		m := Fit(signals).WithRepeatedVeto()
		c := domain.CandidateAssessment{EvidenceKey: "post", TopicTags: []string{"topic", " Topic ", "other"}, Materiality: tc.materiality, EvidenceStrength: .8, Novelty: .4}
		rules := map[string]domain.ReaderRule{"topic": {Direction: tc.rule, Locked: true, Familiar: tc.rule == "neutral"}, "other": {Direction: "more"}}
		got := m.AssessLocal([]domain.CandidateAssessment{c}, selection.Options{Mode: "guarded_live", Limit: 1}, rules)[0]
		if got.Decision.Selected != tc.selected || got.PreferenceScore != tc.pref {
			t.Fatalf("%+v: %+v", tc, got)
		}
	}
}

func TestLockedConflictAndScoreBounds(t *testing.T) {
	signals := []preference.Signal{
		{Direction: "less", Tags: []string{"topic"}},
		{Direction: "more", Tags: []string{"unrelated"}},
		{Direction: "more", Tags: []string{"unrelated"}},
	}
	m := Fit(signals).WithRepeatedVeto()
	opts := selection.Options{Limit: 1, Mode: "guarded_live"}
	c := domain.CandidateAssessment{EvidenceKey: "item", TopicTags: []string{"topic", "other", " TOPIC "}, Materiality: .7, EvidenceStrength: .8, Novelty: .4}
	rules := map[string]domain.ReaderRule{"topic": {Direction: "less", Locked: true}}
	before := m.Assess([]domain.CandidateAssessment{c}, opts)[0]
	after := m.AssessLocal([]domain.CandidateAssessment{c}, opts, rules)[0]
	if before.PreferenceScore <= -.12 || after.PreferenceScore != -.12 {
		t.Fatal(before, after)
	}
	rules["other"] = domain.ReaderRule{Direction: "more", Locked: true}
	for _, tags := range [][]string{{"topic", "other", " TOPIC "}, {"other", "topic"}} {
		c.TopicTags = tags
		if got := m.AssessLocal([]domain.CandidateAssessment{c}, opts, rules)[0]; got.PreferenceScore != 0 || !got.Decision.Selected {
			t.Fatal(got)
		}
	}
}

func TestLocalDirectionPreservesColdStartOrder(t *testing.T) {
	m := Fit(nil).WithRepeatedVeto()
	a := domain.CandidateAssessment{EvidenceKey: "a", TopicTags: []string{"a"}, Materiality: .55, EvidenceStrength: .8, Novelty: .4}
	b := domain.CandidateAssessment{EvidenceKey: "b", TopicTags: []string{"b"}, Materiality: .8, EvidenceStrength: .8, Novelty: .8}
	for _, locked := range []bool{false, true} {
		for _, tc := range []struct{ topic, rule, want string }{
			{"a", "more", "a"}, {"b", "less", "a"}, {"b", "more", "b"}, {"a", "less", "b"}, {"a", "neutral", "a"},
		} {
			rules := map[string]domain.ReaderRule{tc.topic: {Direction: tc.rule, Locked: locked}}
			got := m.AssessLocal([]domain.CandidateAssessment{a, b}, selection.Options{Mode: "guarded_live", Limit: 1}, rules)
			if got[0].EvidenceKey != tc.want || !got[0].Decision.Selected || got[1].Decision.Selected {
				t.Fatal(tc, got)
			}
		}
	}
}

func TestLockedLessCannotCreateDiscoveryOrDemoteProtected(t *testing.T) {
	m := Fit([]preference.Signal{
		{Direction: "more", Tags: []string{"a", "b"}},
		{Direction: "more", Tags: []string{"a", "b"}},
		{Direction: "more", Tags: []string{"a", "b"}},
	}).WithRepeatedVeto()
	a := domain.CandidateAssessment{EvidenceKey: "a", TopicTags: []string{"a"}, Materiality: .75, EvidenceStrength: .8, Novelty: .4}
	b := domain.CandidateAssessment{EvidenceKey: "b", TopicTags: []string{"b"}, Materiality: .65, EvidenceStrength: .8, Novelty: .4}
	cs := []domain.CandidateAssessment{a, b}
	opts := selection.Options{Limit: 1, Mode: "guarded_live"}
	rules := map[string]domain.ReaderRule{"b": {Direction: "less", Locked: true}}
	got := m.AssessLocal(cs, opts, rules)
	if got[0].EvidenceKey != "a" || got[1].Decision.Selected {
		t.Fatal("unexpected discovery", got)
	}
	opts.ProtectedEvidence = map[string]bool{"b": true}
	got = m.AssessLocal(cs, opts, rules)
	if got[0].EvidenceKey != "b" || got[0].PreferenceScore != m.Assess(cs, opts)[0].PreferenceScore {
		t.Fatal("protected update demoted", got)
	}
	opts.ExcludedEvidence = map[string]bool{"b": true}
	rules["b"] = domain.ReaderRule{Direction: "more", Locked: true}
	got = m.AssessLocal(cs, opts, rules)
	if got[0].EvidenceKey != "a" || got[1].Decision.Selected {
		t.Fatal("exclusion bypassed", got)
	}
}
