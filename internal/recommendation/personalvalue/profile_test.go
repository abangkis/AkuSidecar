package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 26, 1, 0, 0, 0, time.UTC)

func TestFresh(t *testing.T) {
	p := Fresh(now.Add(-time.Hour))
	e := Event{ID: "x", Item: "i", Origin: "personal-value", At: now}
	if !p.accepts(e, now) || Fresh(now).accepts(e, now) {
		t.Fatal("boundary")
	}
	for _, origin := range []string{"legacy", "library", "more", "less", "topic", ""} {
		e.Origin = origin
		if p.accepts(e, now) {
			t.Fatal(origin)
		}
	}
	e.Origin = "personal-value"
	e.At = now.Add(-2 * time.Hour)
	if p.accepts(e, now) {
		t.Fatal("delayed")
	}
	rules := domain.ReaderRules{Rules: []domain.ReaderRule{{Topic: "AI", Source: "all", Enabled: true, Direction: "neutral", Locked: true}}}
	if d, l := instructions(rules, domain.SourceX, []string{"ai"}, now); !l || d != 0 {
		t.Fatal("lock")
	}
}
