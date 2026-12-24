package sharedevidence

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"sort"
	"strings"
	"sync"
	"time"
)

type Purpose string

const (
	Display  Purpose = "local"
	Ranking  Purpose = "rank"
	External Purpose = "external"
	Related  Purpose = "related"
)

type Scope struct {
	Source     domain.Source
	Collection string
	Purpose    Purpose
}

const (
	Saved   = "saved"
	Library = "library"
	Topic   = "topic"
	Feed    = "timeline"
)

type Ref struct {
	Key        Key
	Collection string
}
type record struct {
	value   Evidence
	parents []Ref
}

// Index is private to a single reader. It stores neither raw posts nor prompts.
// Rebuild from current authorities. No cached search results cross requests.
type Index struct {
	mu        sync.Mutex
	grants    map[Scope]time.Time
	rows      map[Ref]record
	forgotten map[Key]bool
}

func (idx *Index) SetGrant(s Scope, until time.Time) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	if idx.grants == nil {
		idx.grants = map[Scope]time.Time{}
	}
	idx.grants[s] = until
}
func (idx *Index) Forget(k Key) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	if idx.forgotten == nil {
		idx.forgotten = map[Key]bool{}
	}
	idx.forgotten[k] = true
	for r := range idx.rows {
		if r.Key == k {
			idx.remove(r)
		}
	}
}
func (idx *Index) remove(r Ref) {
	delete(idx.rows, r)
	for child, v := range idx.rows {
		for _, p := range v.parents {
			if p == r {
				idx.remove(child)
				break
			}
		}
	}
}
func (idx *Index) Remove(r Ref) { idx.mu.Lock(); defer idx.mu.Unlock(); idx.remove(r) }

// Refresh invalidates derived rows even when only a correction changed.
// The caller supplies membership from the authoritative topic, not a tag.
func (idx *Index) Refresh(r Ref, e Evidence, m domain.MemoryItem, member bool, at time.Time, parents ...Ref) bool {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	idx.remove(r)
	if idx.forgotten[r.Key] || r.Key != e.Key || !e.valid(at) {
		return false
	}
	switch r.Collection {
	case Library, Saved, Topic:
		if m.LifecycleState != domain.MemoryStateActive || m.Source != e.Key.Source || m.CanonicalEvidenceKey != e.Key.Evidence {
			return false
		}
		if r.Collection == Library && !m.PermanentKeep || r.Collection == Saved && !m.Saved || r.Collection == Topic && !member {
			return false
		}
	case Feed:
	default:
		return false
	}
	for _, p := range parents {
		if v, ok := idx.rows[p]; !ok || !v.value.valid(at) {
			return false
		}
	}
	if idx.rows == nil {
		idx.rows = map[Ref]record{}
	}
	idx.rows[r] = record{e.clone(), append([]Ref(nil), parents...)}
	return true
}
func (idx *Index) allowed(r Ref, p Purpose, at time.Time) bool {
	row, ok := idx.rows[r]
	if !ok || idx.forgotten[r.Key] || !row.value.valid(at) || !at.Before(idx.grants[Scope{r.Key.Source, r.Collection, p}]) {
		return false
	}
	for _, parent := range row.parents {
		if !idx.allowed(parent, p, at) {
			return false
		}
	}
	return true
}

// Authorization precedes matching, ranking, deduplication and limits.
func (idx *Index) Search(collection string, p Purpose, query string, at time.Time, limit int) []Evidence {
	switch p {
	case Display, Ranking, External, Related:
	default:
		return nil
	}
	if limit <= 0 {
		return nil
	}
	idx.mu.Lock()
	defer idx.mu.Unlock()
	var hits []Evidence
	for r, v := range idx.rows {
		if !v.value.valid(at) {
			if !at.Before(v.value.Expires) {
				idx.remove(r)
			}
			continue
		}
		if r.Collection != collection || !idx.allowed(r, p, at) {
			continue
		}
		if !strings.Contains(domain.TopicKey(strings.Join(v.value.Tags, " ")), domain.TopicKey(query)) {
			continue
		}
		hits = append(hits, v.value.clone())
	}
	sort.Slice(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if !a.Observed.Equal(b.Observed) {
			return a.Observed.After(b.Observed)
		}
		if a.Key.Source != b.Key.Source {
			return a.Key.Source < b.Key.Source
		}
		return a.Key.Evidence < b.Key.Evidence
	})
	return hits[:min(limit, len(hits))]
}

// Only explicitly permitted labels are exposed to an external request builder.
func (idx *Index) PromptTags(collection string, at time.Time) []string {
	var tags []string
	for _, v := range idx.Search(collection, External, "", at, 30) {
		tags = append(tags, v.Tags...)
	}
	return tags
}
