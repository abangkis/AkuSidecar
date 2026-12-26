package personalvalue

import (
	"testing"
	"time"
)

func cases() []Candidate {
	return []Candidate{
		sample("founder", "x", "coding agents", "networking"), sample("chips", "instagram", "indonesia", "export controls"),
		sample("funding", "x", "funding", "open source"), sample("qris", "linkedin", "indonesia", "payments"),
		sample("incident", "linkedin", "cybersecurity", "ai agents"), sample("enterprise", "linkedin", "enterprise ai", "ai agents"),
		sample("verification", "linkedin", "software engineering", "coding agents"), sample("camp", "linkedin", "indonesia", "education"),
	}
}
func TestEight(t *testing.T) {
	for _, c := range cases() {
		t.Run(c.EvidenceKey, func(t *testing.T) {
			c.Materiality = .5
			c.Novelty = .4 // exactly at the quality floor
			p := Policy{Profile: Fresh(now.Add(-time.Hour))}
			get := func() Decision { return p.Evaluate([]Candidate{c}, now)[0] }
			base := get()
			e := Event{Item: "other", ID: "feedback", At: now, Kind: "feedback", Value: "not-useful", Dimension: "interest:" + c.TopicTags[0], Origin: "personal-value", Source: c.Source}
			p.Profile.Record(e, p.Access, now)
			rank := get()
			if !base.Eligible || !rank.Eligible || rank.Score >= base.Score || rank.Score >= .4 {
				t.Fatal(base, rank)
			}
			k := aspectOf(e)
			p.Profile.Correct(Correction{Aspect: k, Action: "forget", At: now}, true)
			if d := get(); !d.Eligible || d.Score != base.Score {
				t.Fatal(d)
			}
			p.Blocks = map[Aspect]bool{k: true}
			if d := get(); d.Eligible || d.Reason != "blocked" {
				t.Fatal(d)
			}
			p.Blocks = nil
			c.EvidenceStrength = .2
			if d := get(); d.Eligible || d.Reason != "quality" {
				t.Fatal(d)
			}
		})
	}
}
