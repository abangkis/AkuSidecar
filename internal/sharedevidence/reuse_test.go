package sharedevidence

import (
	"sync"
	"testing"
	"time"
)

func TestReuse(t *testing.T) {
	var batch Batch
	count := 0
	eval := func(v Evidence) (Evidence, error) { count++; v.Strength = .9; return v, nil }
	a := sample("a")
	a.Strength = 0
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := batch.Assess(a, now, eval)
			if err != nil || v.Strength != .9 {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if count != 1 {
		t.Fatal(count)
	}
	a.Correction = "new"
	batch.Assess(a, now, eval)
	if count != 2 {
		t.Fatal(count)
	}
	batch.Invalidate(a.Key)
	batch.Assess(a, now, eval)
	if count != 3 {
		t.Fatal(count)
	}
	batch.Assess(sample("b"), now, eval)
	if _, err := batch.Assess(a, now.Add(time.Hour), eval); err == nil || count != 3 {
		t.Fatal(err, count)
	}
}
