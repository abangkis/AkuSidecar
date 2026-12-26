package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
	"time"
)

func TestProtection(t *testing.T) {
	for _, tc := range []struct {
		name                string
		change              func(*Candidate)
		protected, eligible bool
	}{
		{"urgency", func(c *Candidate) { c.Urgency = .85 }, true, true},
		{"below urgency", func(c *Candidate) { c.Urgency = .849 }, false, false},
		{"novelty", func(c *Candidate) { c.Novelty = .9 }, true, true},
		{"materiality", func(c *Candidate) { c.Materiality = .85 }, true, true},
		{"material change", func(c *Candidate) { c.MaterialChange = true }, true, true},
		{"weak", func(c *Candidate) { c.Urgency = 1; c.EvidenceStrength = .349 }, false, false},
		{"ad", func(c *Candidate) { c.Urgency = 1; c.Ad = true }, false, false},
		{"expired", func(c *Candidate) { c.Urgency = 1; c.Expires = now }, false, false},
		{"excluded", func(c *Candidate) { c.Urgency = 1; c.Unavailable = true }, false, false},
		{"ordinary", func(c *Candidate) { c.Novelty = .8; c.Materiality = .6 }, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Candidate{CandidateAssessment: domain.CandidateAssessment{EvidenceKey: "item", EvidenceStrength: .35}, Source: "x"}
			tc.change(&c)
			got := Policy{}.Evaluate([]Candidate{c}, now)[0]
			if got.Protected != tc.protected || got.Eligible != tc.eligible {
				t.Fatal(got)
			}
		})
	}
}
func TestUrgencyAtCapacity(t *testing.T) {
	c := Candidate{CandidateAssessment: domain.CandidateAssessment{EvidenceKey: "alert", TopicTags: []string{"news"}, Urgency: .95, EvidenceStrength: .5}, Source: "x"}
	pool := []Candidate{sample("other", "x", "topic"), c}
	policy := Policy{Profile: Fresh(now.Add(-time.Hour))}
	policy.Profile.Record(Event{ID: "1", Item: "previous", Kind: "feedback", Source: "x", Dimension: "interest:news", Value: "not-useful", Origin: "personal-value", At: now}, Access{}, now)
	recent := []Slot{{"1", "news", "interest"}, {"2", "news", "interest"}, {"3", "news", "interest"}}
	page := policy.Compose(pool, recent, map[string]string{"other": "wide"}, 1, 1, now)
	if len(page.Picks) != 1 || page.Picks[0].Item != "alert" || !page.Decisions[1].Protected {
		t.Fatal(page)
	}
	if first := Initial(pool, 1, Goal{}, domain.ReaderRules{}, now); len(first) != 1 || first[0].EvidenceKey != "alert" {
		t.Fatal(first)
	}
	policy.Blocks = map[Aspect]bool{{"item:alert", "x"}: true}
	if page := policy.Compose(pool, nil, nil, 1, 1, now); page.Picks[0].Item != "other" || page.Decisions[1].Reason != "blocked" {
		t.Fatal(page)
	}
}
