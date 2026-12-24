package sharedevidence

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/recommendation/experimental"
	"github.com/abangkis/AkuSidecar/internal/selection"
	"testing"
)

func TestSignals(t *testing.T) {
	var s Signals
	for _, act := range []string{"read_later", "keep", "read_later", "done", "topic_exclude"} {
		if err := s.Apply(act, "one"); err != nil {
			t.Fatal(err)
		}
	}
	if s.Preference != "" || s.Known || s.Saved || !s.Kept || s.AllowsTopic("one") || !s.AllowsTopic("two") {
		t.Fatal(s)
	}
	s.Apply("known", "")
	s.Apply("more", "")
	s.Apply("less", "")
	if s.Preference != "less" || !s.Known || !s.Kept {
		t.Fatal(s)
	}
	s.Apply("topic_include", "one")
	s.Apply("clear_preference", "")
	if !s.AllowsTopic("one") || s.Preference != "" || !s.Known {
		t.Fatal(s)
	}
}
func TestRankLocksAndExclusions(t *testing.T) {
	a := domain.CandidateAssessment{EvidenceKey: "a", Materiality: .65, Novelty: .6, EvidenceStrength: .9, TopicTags: []string{"agents"}}
	for _, lock := range []string{"more", "less"} {
		opposite := "less"
		if lock == "less" {
			opposite = "more"
		}
		signal := preference.Signal{Direction: opposite, Tags: a.TopicTags, Origin: "routine"}
		model := experimental.Fit([]preference.Signal{signal, signal, signal}).WithRepeatedVeto()
		rules := domain.ReaderRules{Rules: []domain.ReaderRule{{Source: domain.SourceX, Layer: "durable", Topic: "agents", Direction: lock, Locked: true, Enabled: true}}}
		opts := selection.Options{Mode: "guarded_live", Limit: 1}
		for _, excluded := range []bool{false, true} {
			got, err := Rank(model, domain.SourceX, []domain.CandidateAssessment{a}, opts, rules, map[Key]Signals{{domain.SourceX, "a"}: {Excluded: excluded, Saved: true, Known: true}}, now)
			if err != nil || len(got) != 1 || excluded && got[0].Decision.Selected || !excluded && (lock == "more" && got[0].PreferenceScore <= 0 || lock == "less" && got[0].PreferenceScore >= 0) {
				t.Fatal(lock, excluded, got, err)
			}
		}
	}
}
