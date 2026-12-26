package personalvalue

import (
	"encoding/json"
	"testing"
	"time"
)

func TestMinimized(t *testing.T) {
	p := Fresh(now.Add(-time.Hour))
	a := Access{}
	e := Event{ID: "a", Item: "secret", Kind: "feedback", Dimension: "interest:ai", Value: "valuable", At: now, Origin: "personal-value"}
	p.Record(e, a, now)
	d := Disclosure{Grant: Grant{Kind: e.Kind}, Task: "discover", Destination: "local", Dimension: e.Dimension}
	allow := map[Disclosure]bool{d: true}
	for _, m := range []map[string]bool{nil, {}, {"a": true}} {
		if _, ok := p.Summary(a, d, allow, m, now); ok {
			t.Fatal("sensitive")
		}
	}
	m := map[string]bool{"a": false}
	ctx, ok := p.Summary(a, d, allow, m, now)
	b, _ := json.Marshal(ctx)
	if !ok || string(b) != `{"Support":1,"Oppose":0}` {
		t.Fatal(string(b))
	}
	d.Destination = "cloud"
	if _, ok := p.Summary(a, d, allow, m, now); ok || len(p.Authorized(a, now)) != 1 {
		t.Fatal("fallback")
	}
}
