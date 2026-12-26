package personalvalue

import (
	"testing"
	"time"
)

func TestExplain(t *testing.T) {
	p := Fresh(now.Add(-time.Hour))
	a := Access{}
	for _, id := range []string{"1", "2"} {
		p.Record(Event{ID: id, Item: id, Origin: "personal-value", Kind: "feedback", Dimension: "interest:art", Value: "not-useful", At: now}, a, now)
	}
	tr := Trace{"post", "goal", now, p.Learn(a, now)}
	for _, f := range tr.Factors {
		if !f.NeedsReview(true, false) || f.NeedsReview(true, true) || f.NeedsReview(false, false) {
			t.Fatal("prompt")
		}
	}
	if len(p.Explain(tr, a, now).Factors) != 1 {
		t.Fatal("missing")
	}
	p.Events = p.Events[1:]
	if len(p.Explain(tr, a, now).Factors) != 0 {
		t.Fatal("deleted evidence")
	}
}
