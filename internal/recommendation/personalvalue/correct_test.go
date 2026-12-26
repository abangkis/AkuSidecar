package personalvalue

import (
	"encoding/json"
	"testing"
	"time"
)

func TestRebuild(t *testing.T) {
	p := Fresh(now.Add(-time.Hour))
	a := Access{}
	e := Event{ID: "1", Item: "a", Origin: "personal-value", Kind: "feedback", Value: "valuable", Dimension: "interest:art", Source: "x", At: now}
	p.Record(e, a, now)
	c := Correction{Aspect: aspectOf(e), At: now, Action: "temporary", Until: now.Add(time.Hour)}
	if p.Correct(c, false) || !p.Correct(c, true) || len(p.Learn(a, c.Until)) > 0 {
		t.Fatal("temporary")
	}
	c.Action = "pause"
	p.Correct(c, true)
	if len(p.Learn(a, now)) != 0 {
		t.Fatal("pause")
	}
	c.Action = "resume"
	p.Correct(c, true)
	if len(p.Learn(a, now)) != 1 {
		t.Fatal("resume")
	}
	c.Action = "forget"
	p.Correct(c, true)
	b, _ := json.Marshal(p)
	var q Profile
	if json.Unmarshal(b, &q) != nil {
		t.Fatal("restore")
	}
	q.Record(e, a, now)
	if len(q.Learn(a, now)) != 0 {
		t.Fatal("replay")
	}
	e.At = now.Add(time.Minute)
	e.ID = "2"
	q.Record(e, a, e.At)
	if len(q.Learn(a, e.At)) != 1 {
		t.Fatal("new evidence")
	}
	c.Action = "lock"
	c.Score = -1
	q.Correct(c, true)
	q.Reset(e.At, true)
	if len(q.Events) > 0 || q.Learn(a, e.At)[c.Aspect].Score != -1 {
		t.Fatal("reset")
	}
}
