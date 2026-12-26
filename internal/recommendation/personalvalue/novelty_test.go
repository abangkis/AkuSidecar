package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
	"time"
)

func TestNoveltyAtCapacity(t *testing.T) {
	update := sample("update", "x", "funding")
	update.MaterialChange = true
	update.Materiality, update.Novelty, update.Urgency = .59, .42, .57
	update.Actionability, update.EvidenceStrength = .81, .82
	novel := sample("novel", "linkedin", "career")
	novel.Novelty = .91
	novel.Materiality = .57
	novel.EvidenceStrength = .98
	novel.Urgency = .30
	novel.Actionability = .12
	other := sample("other", "linkedin", "tools")
	other.Actionability = .8
	next := sample("next", "linkedin", "infra")
	next.Actionability = .65
	pool := []Candidate{update, novel, other, next}
	policy := Policy{Profile: Fresh(now.Add(-time.Hour))}
	compose := func(at time.Time) Page { return policy.Compose(pool, nil, nil, 3, 3, at) }
	initial := compose(now)
	if len(initial.Picks) != 3 || initial.Picks[1].Item != "novel" || !initial.Decisions[1].Protected {
		t.Fatal(initial)
	}
	f := Feedback{Action: "record", Item: "novel", ID: "judgment", Value: "not-useful"}
	if err := policy.Profile.ApplyFeedback(f, novel, policy.Access, now); err != nil {
		t.Fatal(err)
	}
	f.Action = "refine"
	f.Reason = "Not relevant"
	if err := policy.Profile.ApplyFeedback(f, novel, policy.Access, now); err != nil {
		t.Fatal(err)
	}
	page := compose(now)
	d := page.Decisions[1]
	if !d.Eligible || d.Protected || !d.NoveltyOverridden || d.Score >= d.Base || d.Reason != "capacity" || len(page.Picks) != 3 ||
		page.Picks[0].Item != "update" || page.Picks[1].Item != "other" || page.Picks[2].Item != "next" {
		t.Fatal(page)
	}
	if one := policy.Compose([]Candidate{novel}, nil, nil, 1, 1, now); len(one.Picks) != 1 {
		t.Fatal("turned into a block")
	}
	for _, days := range []int{21, 28} {
		if d := compose(now.Add(time.Duration(days) * 24 * time.Hour)).Decisions[1]; !d.Protected || d.NoveltyOverridden {
			t.Fatal(days, d)
		}
	}
	f.Action = "undo"
	if err := policy.Profile.ApplyFeedback(f, novel, policy.Access, now); err != nil {
		t.Fatal(err)
	}
	if restored := compose(now); !restored.Decisions[1].Protected || restored.Picks[1].Item != "novel" {
		t.Fatal(restored)
	}
}

func TestNoveltyBoundaries(t *testing.T) {
	for _, tc := range []string{"materiality", "urgent", "material change", "different source", "other item", "positive", "denied", "reader lock", "profile lock", "block", "delivery", "weak", "novelty only"} {
		t.Run(tc, func(t *testing.T) {
			c := sample("card", "x", "tools")
			c.Novelty = .90
			c.Materiality = 0
			c.EvidenceStrength = .35
			p := Policy{Profile: Fresh(now.Add(-time.Hour))}
			e := Event{Kind: "feedback", At: now, Origin: "personal-value", Source: "x", Item: "card", ID: "a", Value: "not-useful"}
			switch tc {
			case "materiality":
				c.Materiality = .85
			case "urgent":
				c.Urgency = .85
			case "material change":
				c.MaterialChange = true
			case "different source":
				e.Source = "linkedin"
			case "other item":
				e.Item = "other"
				e.Dimension = "interest:tools"
			case "positive":
				e.Value = "discovery"
			case "reader lock":
				p.Rules.Rules = []domain.ReaderRule{{Topic: "tools", Source: "all", Direction: "neutral", Locked: true, Enabled: true}}
			case "profile lock":
				p.Profile.Correct(Correction{Action: "lock", Aspect: Aspect{"interest:tools", "all"}, At: now}, true)
			case "block":
				p.Blocks = map[Aspect]bool{{"item:card", "x"}: true}
			case "delivery":
				c.Unavailable = true
			case "weak":
				c.EvidenceStrength = .34
			}
			if !p.Profile.Record(e, p.Access, now) {
				t.Fatal("setup")
			}
			if tc == "denied" {
				p.Access.SetLearning(Grant{"feedback", "", "x"}, false, now)
			}
			d := p.Evaluate([]Candidate{c}, now)[0]
			switch tc {
			case "block", "delivery", "weak":
				if d.Eligible || d.NoveltyOverridden {
					t.Fatal(d)
				}
			case "novelty only":
				if !d.Eligible || d.Protected || !d.NoveltyOverridden || d.Score >= d.Base {
					t.Fatal(d)
				}
			default:
				if !d.Eligible || !d.Protected || d.NoveltyOverridden || d.Score != d.Base {
					t.Fatal(d)
				}
			}
		})
	}
}
