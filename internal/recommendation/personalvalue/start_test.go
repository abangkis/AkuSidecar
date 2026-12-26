package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
	"time"
)

func sample(id string, source domain.Source, tags ...string) Candidate {
	return Candidate{CandidateAssessment: domain.CandidateAssessment{EvidenceKey: id, TopicTags: tags, EvidenceStrength: .8, Materiality: .8, Novelty: .6}, Source: source}
}
func TestInitial(t *testing.T) {
	a, b, c := sample("1", "x", "ai"), sample("2", "x", "ai"), sample("3", "linkedin", "grants")
	bad := a
	bad.EvidenceKey = "bad"
	bad.Ad = true
	pool := []Candidate{bad, a, b, c}
	if r := Initial(pool, 2, Goal{}, domain.ReaderRules{}, now); len(r) != 2 || r[1].EvidenceKey != "3" {
		t.Fatal(r)
	}
	if r := Initial(pool, 1, Goal{"Find grants", "grants", now.Add(time.Hour)}, domain.ReaderRules{}, now); r[0].EvidenceKey != "3" {
		t.Fatal(r)
	}
	if len(Initial([]Candidate{bad}, 3, Goal{}, domain.ReaderRules{}, now)) != 0 {
		t.Fatal("forced fill")
	}
}
