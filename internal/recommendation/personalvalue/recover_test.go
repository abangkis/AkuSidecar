package personalvalue

import (
	"testing"
	"time"
)

func TestRecovery(t *testing.T) {
	p := Policy{Blocks: map[Aspect]bool{{"item:blocked", "x"}: true}}
	var pool []Miss
	for _, id := range []string{"ok", "ok", "expired", "ad", "blocked", "weak", "dismissed", "published", "other"} {
		c := sample(id, "x", "art")
		c.Expires = now.Add(time.Hour)
		switch id {
		case "expired":
			c.Expires = now
		case "ad":
			c.Ad = true
		case "weak":
			c.Materiality = 0
		}
		pool = append(pool, Miss{c, "capacity"})
	}
	a, b := map[string]bool{"dismissed": true}, map[string]bool{"published": true}
	if r := p.Missed(pool, a, b, 10, now); len(r) != 2 || len(p.Missed(pool, a, b, 1, now)) != 1 {
		t.Fatal(r)
	}
	if !p.Reconsider("ok", pool, a, b, now) || p.Reconsider("ok", pool, a, b, now.Add(time.Hour)) {
		t.Fatal("expiry")
	}
}
