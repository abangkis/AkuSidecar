package sharedevidence

import (
	"fmt"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
	"time"
)

func TestWindow(t *testing.T) {
	auto := domain.LivingTopicMembership{Origin: "automatic"}
	manual := domain.LivingTopicMembership{Origin: "manual"}
	for _, full := range []bool{true, false} {
		var w Window
		for i := 0; i < 30; i++ {
			m := auto
			if full || i == 0 {
				m = manual
			}
			e := sample(fmt.Sprint(i))
			e.Observed = now.Add(time.Duration(i) * time.Second)
			w.Offer(e, m, true, e.Observed)
		}
		at := now.Add(time.Minute)
		x := sample("31")
		x.Observed = at
		got := w.Offer(x, auto, true, at)
		s, items, h := w.Snapshot(at)
		if len(items) != 30 || len(h) != 20 || !items[0].Protected || items[0].Evidence.Key.Evidence != "0" || !s.LastCheck.Equal(at) {
			t.Fatal(s)
		}
		if full {
			if got != "all_protected" || s.Protected != 30 || s.LastEvidence.Equal(at) {
				t.Fatal(s)
			}
			continue
		}
		if got != "rotated" || s.Protected != 1 || !s.LastEvidence.Equal(at) {
			t.Fatal(s)
		}
		if w.Offer(x, auto, true, at) != "unchanged" {
			t.Fatal("repeat")
		}
		x.Correction = "fixed"
		if w.Offer(x, auto, true, at) != "corrected" {
			t.Fatal("correction")
		}
		w.Offer(x, auto, false, at)
		s, _, h = w.Snapshot(at)
		if s.Active != 29 {
			t.Fatal(s)
		}
		for _, c := range h {
			if c.Key == x.Key {
				t.Fatal("history leak")
			}
		}
		w.Withdraw(x.Key, true)
		if w.Offer(x, auto, true, at) != "forgotten" {
			t.Fatal("resurrection")
		}
		s, _, h = w.Snapshot(x.Expires)
		if s.Active != 0 || len(h) != 0 {
			t.Fatal(s)
		}
		if w.Offer(sample("stale"), manual, true, x.Expires) != "stale" {
			t.Fatal("expired")
		}
	}
}
func TestRepostAndUpdate(t *testing.T) {
	var w Window
	auto := domain.LivingTopicMembership{Origin: "automatic"}
	w.Offer(sample("a"), auto, true, now)
	b := sample("b")
	b.Relation = "duplicate_report"
	if w.Offer(b, auto, true, now) != "repost" {
		t.Fatal("duplicate")
	}
	b.Delta = "material_update"
	if w.Offer(b, auto, true, now) != "added" {
		t.Fatal("new fact")
	}
}

func TestWindowLateRevocationAndShortenedRetention(t *testing.T) {
	var w Window
	a := sample("a")
	b := sample("b")
	m := domain.LivingTopicMembership{Origin: "automatic"}
	w.Offer(a, m, true, now)
	w.Offer(b, m, true, now)
	a.Expires = now.Add(time.Minute)
	w.Offer(a, m, true, now.Add(time.Second))
	w.Offer(b, m, false, now)
	s, _, h := w.Snapshot(a.Expires)
	if s.Active != 0 || len(h) != 0 {
		t.Fatal(s, h)
	}
}
