package personalvalue

import (
	"testing"
	"time"
)

func TestStandingInstruction(t *testing.T) {
	k := Aspect{"interest:tools", "all"}
	c := sample("post", "x", "tools")
	for _, score := range []float64{-1, 0, 1} {
		p := Fresh(now.Add(-time.Hour))
		a := Access{}
		at := now
		apply := func(action string) bool {
			return p.Correct(Correction{Aspect: k, Action: action, Score: score, At: at}, true)
		}
		p.Record(Event{ID: "a", Item: "other", Origin: "personal-value", Kind: "feedback", Source: "x", Dimension: k.Dimension, Value: "valuable", At: at}, a, at)
		if !apply("lock") {
			t.Fatal("lock")
		}
		for _, action := range []string{"pause", "resume", "forget", "reset"} {
			at = at.Add(time.Second)
			if action == "reset" {
				p.Reset(at, true)
			} else if !apply(action) {
				t.Fatal(action)
			}
			d := Policy{Profile: p}.Evaluate([]Candidate{c}, at)[0]
			f := p.Explain(d.Trace, a, at).Factors[k]
			if f.State != "lock" || f.Score != score || len(f.Support)+len(f.Oppose) != 0 || (d.Score-d.Base)*score < 0 || score == 0 && d.Score != d.Base {
				t.Fatalf("%s: %+v %+v", action, d, f)
			}
			if score != 0 && d.Score == d.Base {
				t.Fatal("missing effect")
			}
			if action == "forget" && len(p.Events) > 0 {
				t.Fatal("learned evidence remains")
			}
		}
		if apply("correct") || apply("temporary") || p.Correct(Correction{Aspect: k, Action: "unlock", At: at}, false) {
			t.Fatal("implicit unlock")
		}
		if !apply("unlock") || len(p.Learn(a, at)) != 0 {
			t.Fatal("explicit unlock")
		}
	}
}
func TestCorrectionTraceLifetime(t *testing.T) {
	for _, action := range []string{"correct", "lock"} {
		p := Fresh(now.Add(-time.Hour))
		a := Access{}
		k := Aspect{"interest:tools", "all"}
		end := now.Add(time.Minute)
		p.Correct(Correction{Aspect: k, Action: action, Score: 1, At: now, Until: end}, true)
		d := Policy{Profile: p}.Evaluate([]Candidate{sample("post", "x", "tools")}, now)[0]
		if p.Explain(d.Trace, a, now).Factors[k].State != action || len(p.Learn(a, end)) != 0 || len(p.Explain(d.Trace, a, end).Factors) != 0 {
			t.Fatal(action)
		}
		p.Correct(Correction{Aspect: k, Action: action, Score: -1, At: now.Add(time.Second)}, true)
		if len(p.Explain(d.Trace, a, now.Add(time.Second)).Factors) != 0 {
			t.Fatal("changed correction")
		}
	}
}
