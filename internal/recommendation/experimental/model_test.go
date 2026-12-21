package experimental

import (
	"reflect"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

func TestNegativeSupport(t *testing.T) {
	reason := "not_interested"
	less := func(tags ...string) preference.Signal {
		return preference.Signal{Direction: "less", Reason: &reason, Tags: tags}
	}
	signals := []preference.Signal{less("A", "a", "b"), less("other"), less("extra")}
	a := domain.CandidateAssessment{EvidenceKey: "one", TopicTags: []string{" A ", "b", "a"}, Materiality: .7, EvidenceStrength: .8, Novelty: .5}
	sparse := Fit(signals)
	if c := sparse.Confidence(a); c.KnownTags != 2 || c.NegativeItems != 1 || c.AllowsVeto() {
		t.Fatal(c)
	}
	opts := selection.Options{Mode: "guarded_live", Limit: 1}
	one := []domain.CandidateAssessment{a}
	if !sparse.Assess(one, opts)[0].Decision.Selected {
		t.Fatal("single click veto")
	}
	corroborated := Fit(append(signals, less("b")))
	if corroborated.Assess(one, opts)[0].Decision.Reason != domain.SelectionPreferenceSuppressed {
		t.Fatal("missing supported veto")
	}
	a.TopicTags = []string{"a"}
	repeated := Fit(append(signals, less("a"), less("a")))
	if !repeated.Assess([]domain.CandidateAssessment{a}, opts)[0].Decision.Selected || repeated.WithRepeatedVeto().Assess([]domain.CandidateAssessment{a}, opts)[0].Decision.Selected {
		t.Fatal("variant isolation")
	}
	opts.ProtectedEvidence = map[string]bool{"one": true}
	if !corroborated.Assess(one, opts)[0].Decision.Selected {
		t.Fatal("protection lost")
	}
	opts.ExcludedEvidence = map[string]bool{"one": true}
	if sparse.Assess(one, opts)[0].Decision.Selected {
		t.Fatal("exclusion bypass")
	}
}

func TestPositiveAndDiscoveryParity(t *testing.T) {
	more := preference.Signal{Direction: "more", Tags: []string{"models"}}
	signals := []preference.Signal{more, more, more}
	m := Fit(signals)
	current := recommendation.Current{}
	values := []domain.CandidateAssessment{}
	for _, key := range []string{"a", "b", "c"} {
		a := domain.CandidateAssessment{EvidenceKey: key, TopicTags: []string{"models"}, Materiality: .2, EvidenceStrength: .8, Novelty: .5, Actionability: .4, Urgency: .3}
		if key == "c" {
			a.TopicTags = nil
			a.Materiality = .65
		}
		values = append(values, a)
	}
	opts := selection.Options{Mode: "guarded_live", Limit: 2}
	b := recommendation.Batch{Candidates: values, Profile: current.BuildProfile(signals), Options: opts}
	want := current.AssessBatch(b)
	if want[0].Decision.Reason != domain.SelectionPreferencePromotion || !want[1].Decision.Selected || want[1].EvidenceKey != "c" {
		t.Fatal(want)
	}
	for _, model := range []Model{m, m.WithRepeatedVeto()} {
		got := model.Assess(values, opts)
		for i := range got {
			if got[i].Decision.PolicyVersion != model.version {
				t.Fatal("wrong policy")
			}
			got[i].Decision.PolicyVersion = want[i].Decision.PolicyVersion
		}
		if !reflect.DeepEqual(want, got) {
			t.Fatal(got)
		}
	}
}
