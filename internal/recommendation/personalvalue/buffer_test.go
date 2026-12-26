package personalvalue

import (
	"slices"
	"sync"
	"testing"
	"time"
)

func TestConcurrentReveal(t *testing.T) {
	scores := map[string]float64{"a": 1, "b": 2, "c": 3}
	original := []string{"a", "b", "c"}
	for range 100 {
		b := Prepared("one", "personal-value", original)
		if !b.Reorder(scores, 1) || b.Reorder(scores, 1) {
			t.Fatal("revision")
		}
		var wg sync.WaitGroup
		out := make(chan Delivery, 2)
		wg.Go(func() { b.Reorder(scores, 2) })
		for range 2 {
			wg.Go(func() {
				if v, ok := b.Reveal(map[string]bool{"b": true}); ok {
					out <- v
				}
			})
		}
		wg.Wait()
		if len(out) != 1 {
			t.Fatal("duplicate")
		}
		v := <-out
		if !slices.Equal(v.Items, []string{"c", "a"}) || v.ID != "one" || b.Reorder(scores, 3) || original[0] != "a" {
			t.Fatal(v)
		}
		refill := Prepared("two", "new", original)
		if refill.Reorder(scores, 1) {
			t.Fatal("wrong policy")
		}
	}
}
func TestCachedReveal(t *testing.T) {
	var items []string
	for range 50 {
		items = append(items, "item")
	}
	start := time.Now()
	for range 1000 {
		b := Prepared("a", "personal-value", items)
		b.Reveal(nil)
	}
	elapsed := time.Since(start)
	t.Log("cached reveal average", elapsed/1000)
	if elapsed/1000 >= time.Millisecond {
		t.Fatal("exceeded local fixture budget")
	}
}
