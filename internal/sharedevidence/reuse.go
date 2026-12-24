package sharedevidence

import (
	"errors"
	"slices"
	"sync"
	"time"
)

// One immutable evaluation scope per batch, reader, purpose, model and grant
// revision. Discard the scope at any policy change. No persistent AI cache.
type Batch struct {
	mu    sync.Mutex
	prior map[Key]Evidence
}

func (b *Batch) Assess(e Evidence, at time.Time, evaluate func(Evidence) (Evidence, error)) (Evidence, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !e.valid(at) {
		return Evidence{}, errors.New("stale input")
	}
	if b.prior == nil {
		b.prior = make(map[Key]Evidence)
	}
	if old, ok := b.prior[e.Key]; ok && e.Strength == 0 && old.valid(at) && Relationship(old, e) == "same_revision" && old.Uncertain == e.Uncertain && old.Confidence == e.Confidence && slices.Equal(old.Tags, e.Tags) {
		result := e.clone()
		result.Novelty, result.Strength = old.Novelty, old.Strength
		return result, nil
	}
	// Complete existing evaluations take precedence over any new provider call.
	if !(e.Strength >= 0 && e.Strength <= 1 && e.Novelty >= 0 && e.Novelty <= 1) {
		return Evidence{}, errors.New("invalid score")
	}
	if e.Strength == 0 {
		if evaluate == nil {
			return Evidence{}, errors.New("missing evaluation")
		}
		r, err := evaluate(e.clone())
		if err != nil {
			return Evidence{}, err
		}
		if r.Key != e.Key || r.Revision != e.Revision || !(r.Strength > 0 && r.Strength <= 1 && r.Novelty >= 0 && r.Novelty <= 1) {
			return Evidence{}, errors.New("invalid assessment")
		}
		e.Novelty, e.Strength = r.Novelty, r.Strength
	}
	b.prior[e.Key] = e.clone()
	return e.clone(), nil
}
func (b *Batch) Invalidate(key Key) { b.mu.Lock(); defer b.mu.Unlock(); delete(b.prior, key) }
