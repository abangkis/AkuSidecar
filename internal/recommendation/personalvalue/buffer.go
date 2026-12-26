package personalvalue

import (
	"cmp"
	"slices"
	"sync"
)

// Buffer is local to one prepared batch. The host checks current mandatory
// exclusions again at publication. A background sort cannot delay Reveal.
type Buffer struct {
	mu         sync.Mutex
	id, origin string
	order      []string
	revealed   bool
	revision   uint64
}

func Prepared(id, origin string, order []string) *Buffer {
	return &Buffer{id: id, origin: origin, order: slices.Clone(order)}
}
func (b *Buffer) Reorder(scores map[string]float64, revision uint64) bool {
	b.mu.Lock()
	if b.revealed || b.origin != "personal-value" || revision <= b.revision {
		b.mu.Unlock()
		return false
	}
	next := slices.Clone(b.order)
	b.mu.Unlock()
	for _, id := range next {
		if _, ok := scores[id]; !ok {
			return false
		}
	}
	slices.SortStableFunc(next, func(a, b string) int { return cmp.Compare(scores[b], scores[a]) })
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.revealed || revision <= b.revision {
		return false
	}
	b.order = next
	b.revision = revision
	return true
}

type Delivery struct {
	ID, Origin string
	Items      []string
}

func (b *Buffer) Reveal(blocked map[string]bool) (Delivery, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.revealed {
		return Delivery{}, false
	}
	b.revealed = true
	return Delivery{b.id, b.origin, Visible(b.order, blocked)}, true
}
func Visible(order []string, blocked map[string]bool) []string {
	return slices.DeleteFunc(slices.Clone(order), func(id string) bool { return blocked[id] })
}
