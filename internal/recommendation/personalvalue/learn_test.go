package personalvalue

import (
	"testing"
	"time"
)

func TestLearn(t *testing.T) {
	p := Fresh(now.Add(-24 * time.Hour))
	e := Event{Kind: "open", ID: "1", Item: "same", Source: "x", Dimension: "quality:video", Origin: "personal-value", At: now}
	a := Access{}
	a.SetLearning(Grant{"open", "", "x"}, true, p.Start)
	for _, id := range []string{"1", "2", "3"} {
		e.ID = id
		p.Record(e, a, now)
	}
	e.Kind = "skip"
	e.ID = "4"
	if p.Record(e, a, now) {
		t.Fatal("skip")
	}
	m := p.Learn(a, now)
	f := m[Aspect{"quality:video", "x"}]
	if len(m) != 1 || len(f.Support) != 1 || f.State != "curiosity" {
		t.Fatal(m)
	}
	if len(p.Learn(a, now.Add(500*24*time.Hour))) != 0 {
		t.Fatal("expiry")
	}
	e.Kind = "feedback"
	e.Value = "valuable"
	e.Dimension = "interest:funding"
	for _, id := range []string{"a", "b", "c"} {
		e.ID = id
		e.Item = id
		p.Record(e, a, now)
	}
	if p.Learn(a, now)[Aspect{"interest:funding", "all"}].State != "established" {
		t.Fatal("independent")
	}
}
