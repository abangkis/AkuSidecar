package sharedevidence

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
	"time"
)

var now = time.Unix(1700000000, 0)

func sample(id string) Evidence {
	return Evidence{Key: Key{domain.SourceX, id}, Revision: "r1", OriginID: id, Observed: now, Expires: now.Add(time.Hour), EventID: "evt", Confidence: .9, Strength: .8, Tags: []string{"agents"}}
}
func TestIdentity(t *testing.T) {
	i := domain.TimelineItem{ID: "one", Source: domain.SourceX, EvidenceKey: "post", Assessment: domain.CandidateAssessment{EvidenceKey: "post", TopicTags: []string{"original"}, Novelty: .8}, SemanticEvent: &domain.TimelineSemanticEvent{EventID: "evt", Confidence: .9}}
	a, err := Timeline(i, "v1", now, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	i.Assessment.TopicTags[0] = "mutated"
	if a.Tags[0] != "original" || a.Novelty != .8 || a.OriginID != "one" || Relationship(a, a) != "same_revision" {
		t.Fatal(a)
	}
	b := a
	b.Key.Source = domain.SourceLinkedIn
	b.Relation = "duplicate_report"
	if Relationship(a, b) != "repost" || a.Key == b.Key {
		t.Fatal("cross-source conflict")
	}
	b.Delta = "material_update"
	if Relationship(a, b) != "development" {
		t.Fatal("lost fact")
	}
	b.Uncertain = true
	if Relationship(a, b) != "independent" {
		t.Fatal("ambiguous merge")
	}
	i.Assessment.EvidenceKey = "other"
	if _, err := Timeline(i, "v1", now, now.Add(time.Hour)); err == nil {
		t.Fatal("mixed IDs")
	}
}
