package personalvalue

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func topicVote(t *testing.T, p *Policy, id, topic, value string) {
	t.Helper()
	c := sample(id, "x", topic)
	f := Feedback{Action: "record", ID: id, Item: id, Value: value}
	if err := p.Profile.ApplyFeedback(f, c, p.Access, now); err != nil {
		t.Fatal(err)
	}
	if topic != "" {
		f.Action, f.Topic = "refine", topic
		if err := p.Profile.ApplyFeedback(f, c, p.Access, now); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRelatedComparison(t *testing.T) {
	p := Policy{Profile: Fresh(now.Add(-time.Hour))}
	topicVote(t, &p, "rated", "Startup funding", "discovery")
	pool := []Candidate{
		sample("exact", "x", "startup funding", "angel investing"),
		sample("near", "x", "  SEED funding ", "seed funding", "angel investing"),
		sample("wrong platform", "linkedin", "seed funding"),
		sample("broad", "x", "startup", "founders", "funding", "startup product validation"),
		sample("chain", "x", "angel investors"),
		sample("partial", "x", "non-seed funding"),
	}
	result := p.CompareTopics(pool, 2, now)
	if !reflect.DeepEqual(result.Exact, p.Compose(pool, nil, nil, 2, 2, now)) {
		t.Fatal("changed baseline")
	}
	link := result.Links["near"]
	if len(result.Links) != 1 || link.From != "startup funding" || link.To != "angel investing" || link.Source != "x" || link.Gain <= 0 {
		t.Fatal(result.Links)
	}
	exact := result.Exact.Decisions[0]
	if math.Abs(link.Gain*2-(exact.Score-exact.Base)) > 1e-9 || result.Extended.Decisions[1].Score != result.Exact.Decisions[1].Score+link.Gain {
		t.Fatal("unexpected weight")
	}
	for i, d := range result.Exact.Decisions {
		if i != 1 && !reflect.DeepEqual(d, result.Extended.Decisions[i]) {
			t.Fatal("unexpected transfer", d.Item)
		}
	}
	topicVote(t, &p, "another", "startup funding", "valuable")
	if got := p.CompareTopics(pool, 2, now).Links["near"]; got != link {
		t.Fatal("stacked credits", got)
	}
}

func TestRelatedBoundaries(t *testing.T) {
	for _, tc := range []string{"item only", "not useful", "direct", "permission", "undo", "expiry", "dormant", "origin pause", "target pause", "origin block", "target block", "reader rule", "profile lock", "protected", "weak", "ad", "unavailable"} {
		t.Run(tc, func(t *testing.T) {
			p := Policy{Profile: Fresh(now.Add(-time.Hour))}
			c := sample("candidate", "x", "seed funding")
			at := now
			switch tc {
			case "item only":
				topicVote(t, &p, "rated", "", "valuable")
			case "not useful":
				topicVote(t, &p, "rated", "", "not-useful")
			default:
				topicVote(t, &p, "rated", "startup funding", "valuable")
			}
			switch tc {
			case "direct":
				topicVote(t, &p, c.EvidenceKey, "", "not-useful")
			case "permission":
				p.Access.SetLearning(Grant{"feedback", "", "x"}, false, now)
			case "undo":
				if err := p.Profile.ApplyFeedback(Feedback{Action: "undo", ID: "rated", Item: "rated"}, sample("rated", "x"), p.Access, now); err != nil {
					t.Fatal(err)
				}
			case "expiry":
				at = now.Add(120 * 24 * time.Hour)
			case "dormant":
				at = now.Add(90 * 24 * time.Hour)
			case "origin pause":
				p.Profile.Correct(Correction{Action: "pause", Aspect: Aspect{"interest:startup funding", "all"}, At: now}, true)
			case "target pause":
				p.Profile.Correct(Correction{Action: "pause", Aspect: Aspect{"utility:seed funding", "x"}, At: now}, true)
			case "origin block":
				p.Blocks = map[Aspect]bool{{"interest:startup funding", "all"}: true}
			case "target block":
				p.Blocks = map[Aspect]bool{{"interest:seed funding", "all"}: true}
			case "reader rule":
				p.Rules.Rules = []domain.ReaderRule{{Topic: "seed funding", Source: "all", Enabled: true, Locked: true, Direction: "neutral"}}
			case "profile lock":
				p.Profile.Correct(Correction{Action: "lock", Aspect: Aspect{"interest:seed funding", "all"}, At: now}, true)
			case "protected":
				c.Urgency = .9
			case "weak":
				c.EvidenceStrength = .1
			case "ad":
				c.Ad = true
			case "unavailable":
				c.Unavailable = true
			}
			got := p.CompareTopics([]Candidate{c}, 1, at)
			if len(got.Links) != 0 || !reflect.DeepEqual(got.Exact, got.Extended) {
				t.Fatal(got)
			}
		})
	}
}
