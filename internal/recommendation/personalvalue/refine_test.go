package personalvalue

import (
	"slices"
	"testing"
	"time"
)

func TestRefinedJudgmentScope(t *testing.T) {
	for _, reason := range []string{"", "Not relevant", "Too superficial", "Already knew this", "Wrong timing", "Too promotional"} {
		t.Run(reason, func(t *testing.T) {
			policy := Policy{Profile: Fresh(now.Add(-time.Hour))}
			post := sample("rated", "x", "funding")
			other := sample("other", "x", "funding")
			tagged := sample("tagged", "x", "funding")
			tagged.TopicFacets = []string{"promotional", "promotional"}
			foreign := tagged
			foreign.Source, foreign.EvidenceKey = "linkedin", "rated"
			pool := []Candidate{post, other, tagged, foreign}
			f := Feedback{Action: "record", Value: "not-useful", Item: "rated", ID: "vote"}
			apply := func() {
				t.Helper()
				if err := policy.Profile.ApplyFeedback(f, post, policy.Access, now); err != nil {
					t.Fatal(err)
				}
			}
			apply()
			original := policy.Evaluate(pool, now)[0]
			f.Action, f.Reason, f.Note = "refine", reason, "private"
			apply()
			apply()
			decisions := policy.Evaluate(pool, now)
			d := decisions[0]
			if len(policy.Profile.Events) != 1 || d.Score >= d.Base || d.Score != original.Score || !d.Eligible ||
				len(policy.Profile.Explain(d.Trace, policy.Access, now).Factors) != 1 {
				t.Fatal(d)
			}
			for i, r := range decisions[1:] {
				if (r.Score != r.Base) != (reason == "Too promotional" && i == 1) {
					t.Fatal(i, r)
				}
			}
			post.TopicFacets = tagged.TopicFacets
			applied := policy.Evaluate([]Candidate{post}, now)[0]
			if applied.Score != original.Score || len(applied.Factors) != 1 {
				t.Fatal("duplicate effect", applied)
			}
			f.Action = "undo"
			apply()
			if len(policy.Profile.Explain(d.Trace, policy.Access, now).Factors) != 0 {
				t.Fatal("stale explanation")
			}
			for _, r := range policy.Evaluate(pool, now) {
				if r.Score != r.Base {
					t.Fatal("undo", r)
				}
			}
		})
	}
}

func TestRefinedJudgmentBoundaries(t *testing.T) {
	c := sample("rated", "x", "funding")
	c.Novelty = .96
	p := Policy{Profile: Fresh(now.Add(-time.Hour))}
	for _, id := range []string{"rated", "unrelated"} {
		e := Event{Kind: "feedback", ID: id, Item: id, Source: "x", Origin: "personal-value", At: now, Dimension: "quality:promotional", Value: "not-useful", Reason: "Too promotional"}
		if !p.Profile.Record(e, p.Access, now) {
			t.Fatal("setup")
		}
	}
	decide := func(c Candidate, at time.Time) Decision { return p.Evaluate([]Candidate{c}, at)[0] }
	d := decide(c, now)
	f := d.Factors[Aspect{"quality:promotional", "x"}]
	if d.Score >= d.Base || !d.NoveltyOverridden || f.Score != -1 || !slices.Equal(f.Oppose, []string{"rated"}) {
		t.Fatal(d)
	}
	unchanged := func(r Decision) {
		t.Helper()
		if !r.Protected || r.NoveltyOverridden || r.Score != r.Base || len(r.Factors) != 0 {
			t.Fatal(r)
		}
	}
	urgent := c
	urgent.Urgency = .9
	unchanged(decide(urgent, now))
	unchanged(decide(c, now.Add(90*24*time.Hour)))
	unchanged(decide(c, now.Add(120*24*time.Hour)))
	for _, dim := range []string{"item:rated", "quality:promotional"} {
		if !p.Profile.Correct(Correction{Aspect: Aspect{dim, "x"}, Action: "pause", At: now, Until: now.Add(time.Hour)}, true) {
			t.Fatal("pause")
		}
		unchanged(decide(c, now))
		if len(p.Profile.Explain(d.Trace, p.Access, now).Factors) != 0 {
			t.Fatal("paused evidence", dim)
		}
		if !p.Profile.Correct(Correction{Aspect: Aspect{dim, "x"}, Action: "resume", At: now}, true) {
			t.Fatal("resume")
		}
	}
	p.Access.SetLearning(Grant{"feedback", "", "x"}, false, now)
	unchanged(decide(c, now))
	if len(p.Profile.Explain(d.Trace, p.Access, now).Factors) != 0 {
		t.Fatal("revoked evidence")
	}
}
