package personalvalue

import (
	"testing"
	"time"
)

func TestFeedback(t *testing.T) {
	p := Fresh(now.Add(-time.Hour))
	c := sample("post", "x", "funding")
	a := Access{}
	f := Feedback{Action: "record", Item: "post", ID: "a", Value: "not-useful"}
	if p.ApplyFeedback(f, c, a, now) != nil || p.Events[0].Dimension != "" {
		t.Fatal("inferred rejection")
	}
	f.Action = "refine"
	f.Reason = "Too promotional"
	f.Note = "Keep grants"
	if p.ApplyFeedback(f, c, a, now) != nil || len(p.Events) != 1 || p.Events[0].Dimension != "quality:promotional" {
		t.Fatal(p)
	}
	f.Action = "undo"
	if p.ApplyFeedback(f, c, a, now) != nil || len(p.Events) != 0 {
		t.Fatal("undo")
	}
}
