package personalvalue

import (
	"testing"
	"time"
)

func TestConsent(t *testing.T) {
	p := Fresh(now.Add(-time.Hour))
	g := Grant{"library", "work", "x"}
	a := Access{}
	a.SetLearning(g, true, p.Start)
	e := Event{ID: "1", Item: "a", At: now, Kind: g.Kind, Scope: g.Scope, Source: g.Source, Origin: "personal-value"}
	if !p.Record(e, a, now) || !p.Record(e, a, now) || len(p.Events) != 1 {
		t.Fatal("idempotence")
	}
	for _, key := range []Grant{{"topic", "work", "x"}, {"library", "private", "x"}, {"library", "work", "linkedin"}, {"investigate", "work", "x"}} {
		e.ID = "2"
		e.Kind = key.Kind
		e.Scope = key.Scope
		e.Source = key.Source
		if p.Record(e, a, now) {
			t.Fatal(key)
		}
	}
	a.SetLearning(g, false, now)
	if len(p.Authorized(a, now)) != 0 {
		t.Fatal("excluded")
	}
	if a.SetLearning(g, true, p.Start) || a.SetLearning(g, true, now) || len(p.Authorized(a, now)) != 0 {
		t.Fatal("revocation")
	}
	if !a.SetLearning(g, true, now.Add(time.Minute)) || len(p.Authorized(a, now.Add(time.Minute))) != 0 {
		t.Fatal("backfill")
	}
}
