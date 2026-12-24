package sharedevidence

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
	"time"
)

func TestLibraryRemovalInvalidatesDerivedContext(t *testing.T) {
	var idx Index
	a, b := sample("a"), sample("b")
	m := domain.MemoryItem{Source: a.Key.Source, CanonicalEvidenceKey: a.Key.Evidence, LifecycleState: domain.MemoryStateActive, PermanentKeep: true}
	parent, child := Ref{a.Key, Library}, Ref{b.Key, Feed}
	for _, p := range []Purpose{Ranking, Related} {
		for _, r := range []Ref{parent, child} {
			idx.SetGrant(Scope{r.Key.Source, r.Collection, p}, now.Add(time.Hour))
		}
	}
	load := func() bool {
		return idx.Refresh(parent, a, m, false, now) && idx.Refresh(child, b, domain.MemoryItem{}, false, now, parent)
	}
	check := func(want int) {
		t.Helper()
		for _, p := range []Purpose{Ranking, Related} {
			for _, r := range []Ref{parent, child} {
				if len(idx.Search(r.Collection, p, "agents", now, 2)) != want {
					t.Fatal(r, p, want)
				}
			}
		}
	}
	if !load() {
		t.Fatal("fixture")
	}
	check(1)
	idx.Remove(parent)
	check(0)
	if !load() {
		t.Fatal("explicit re-entry after Remove")
	}
	check(1)
	idx.Forget(a.Key)
	check(0)
	if load() {
		t.Fatal("stale entry after Forget")
	}
}
