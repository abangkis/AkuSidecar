package sharedevidence

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"testing"
	"time"
)

func TestSeparation(t *testing.T) {
	var idx Index
	a := sample("a")
	b := sample("b")
	b.Key.Source = domain.SourceInstagram
	m := domain.MemoryItem{Source: a.Key.Source, CanonicalEvidenceKey: "a", LifecycleState: domain.MemoryStateActive, Saved: true}
	r := Ref{a.Key, Topic}
	child := Ref{b.Key, Feed}
	if idx.Refresh(Ref{a.Key, Library}, a, m, true, now) || !idx.Refresh(r, a, m, true, now) || !idx.Refresh(child, b, domain.MemoryItem{}, false, now, r) {
		t.Fatal("ownership")
	}
	grant := func(r Ref, p Purpose) { idx.SetGrant(Scope{r.Key.Source, r.Collection, p}, now.Add(time.Hour)) }
	check := func(r Ref, p Purpose, want int) {
		t.Helper()
		if len(idx.Search(r.Collection, p, "agents", now, 2)) != want {
			t.Fatal(p, want)
		}
	}
	check(r, Display, 0)
	grant(r, Display)
	check(r, Display, 1)
	check(r, Ranking, 0)
	check(r, Related, 0)
	grant(Ref{a.Key, Library}, Display)
	check(Ref{a.Key, Library}, Display, 0)
	grant(child, External)
	if len(idx.PromptTags(Feed, now)) != 0 {
		t.Fatal("private derivative leaked")
	}
	grant(r, External)
	check(child, External, 1)
	grant(r, Ranking)
	grant(r, Related)
	check(r, Ranking, 1)
	check(r, Related, 1)
	idx.SetGrant(Scope{a.Key.Source, Topic, External}, now)
	check(child, External, 0)
	check(r, Display, 1)
	idx.Refresh(r, a, m, true, now)
	grant(r, External)
	check(child, External, 0)
	idx.Forget(a.Key)
	check(r, Display, 0)
	check(r, Ranking, 0)
	check(r, Related, 0)
	if idx.Refresh(r, a, m, true, now) {
		t.Fatal("forgotten")
	}
}
func TestExpiryAndDedup(t *testing.T) {
	var idx Index
	a := sample("a")
	r := Ref{a.Key, Feed}
	idx.SetGrant(Scope{a.Key.Source, Feed, Ranking}, now.Add(2*time.Hour))
	for i := 0; i < 2; i++ {
		idx.Refresh(r, a, domain.MemoryItem{}, false, now)
	}
	if len(idx.Search(Feed, Ranking, "", now, 10)) != 1 || len(idx.Search(Feed, Ranking, "", a.Expires, 10)) != 0 {
		t.Fatal("stale")
	}
}
