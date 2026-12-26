package personalvalue

import (
	"testing"
	"time"
)

func TestConsent(t *testing.T) {
	p := Fresh(now.Add(-time.Hour))
	g := Grant{"library", "work", "x"}
	a := Access{map[Grant]time.Time{g: p.Start}, map[Grant]bool{}}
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
	a.Denied[g] = true
	if len(p.Authorized(a, now)) != 0 {
		t.Fatal("excluded")
	}
	delete(a.Learn, g)
	delete(a.Denied, g)
	if len(p.Authorized(a, now)) != 0 {
		t.Fatal("revocation")
	}
	a.Learn[g] = now
	if len(p.Authorized(a, now)) != 0 {
		t.Fatal("backfill")
	}
}
