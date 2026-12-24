package sharedevidence

import (
	"errors"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"strings"
	"time"
)

// Key identifies the post. EventID only describes a relationship, never ownership.
type Key struct {
	Source   domain.Source
	Evidence string
}
type Evidence struct {
	Key                                                      Key
	Revision, OriginID, EventID, Relation, Delta, Correction string
	Tags                                                     []string
	Novelty, Strength, Confidence                            float64
	Observed, Expires                                        time.Time
	Uncertain                                                bool
}

func (e Evidence) valid(at time.Time) bool {
	return e.Key.Evidence != "" && e.Key.Source != "" && e.Revision != "" && !e.Observed.IsZero() && !at.Before(e.Observed) && at.Before(e.Expires)
}
func (e Evidence) clone() Evidence { e.Tags = append([]string(nil), e.Tags...); return e }

// revision is the authoritative content/evaluation version from the caller.
// Do not fall back to a URL, title, or inferred event when no key is available.
func Timeline(i domain.TimelineItem, revision string, observed, expires time.Time) (Evidence, error) {
	a := i.Assessment
	e := Evidence{Key: Key{i.Source, strings.TrimSpace(i.EvidenceKey)}, Revision: strings.TrimSpace(revision), OriginID: i.ID, Observed: observed, Expires: expires, Tags: a.TopicTags, Novelty: a.Novelty, Strength: a.EvidenceStrength, Delta: i.Item.KnowledgeDelta, Uncertain: true}
	if !e.valid(observed) || i.ID == "" || a.EvidenceKey != e.Key.Evidence || i.Item.Source != "" && i.Item.Source != i.Source || i.Item.EvidenceKey != "" && i.Item.EvidenceKey != e.Key.Evidence || i.Evidence != nil && domain.TimelineAd(i.Source, *i.Evidence) {
		return Evidence{}, errors.New("ineligible or inconsistent evidence")
	}
	if r := i.SemanticEvent; r != nil {
		e.EventID, e.Relation, e.Confidence, e.Correction = r.EventID, r.Relation, r.Confidence, r.CorrectionID
		e.Uncertain = r.Unresolved || r.EventID == "" || !(r.Confidence >= .8 && r.Confidence <= 1)
	}
	return e.clone(), nil
}
func Relationship(a, b Evidence) string {
	if a.Key == b.Key && a.Revision == b.Revision && a.Correction == b.Correction && a.Delta == b.Delta && a.EventID == b.EventID && a.Relation == b.Relation {
		return "same_revision"
	}
	if a.Uncertain || b.Uncertain || a.EventID == "" || a.EventID != b.EventID {
		return "independent"
	}
	if b.Relation == "material_update" || b.Relation == "new_consequence" || b.Delta == "material_update" || b.Delta == "contradiction" {
		return "development"
	}
	if b.Relation == "duplicate_report" {
		return "repost"
	}
	return "related"
}
