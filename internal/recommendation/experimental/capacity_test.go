package experimental_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/abangkis/AkuSidecar/internal/recommendation"
)

func batchOf(n int) sample {
	f := fixture(2, 2)
	for i := 2; i < n; i++ {
		c := f.candidates[1]
		c.EvidenceKey = fmt.Sprintf("synthetic-%d", i)
		f.candidates = append(f.candidates, c)
	}
	return f
}

var failedNew = errors.New("New failed")

func failNew(context.Context, sample, []recommendation.Proposal) ([]delta, error) {
	return []delta{{Key: "partial"}}, failedNew
}

func TestCapacityMatrix(t *testing.T) {
	for _, n := range []int{2, 128} {
		for _, timeout := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/timeout=%t", n, timeout), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					f := batchOf(n)
					want := current(f)
					pool := make(comparisonPool, 2)
					peak, skipped := 0, 0
					check := func(got []recommendation.Proposal, r observation, err error) {
						t.Helper()
						if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(f, batchOf(n)) || r.err != err ||
							(err != nil && r.changes != nil) || (err == nil && !reflect.DeepEqual(r.changes, compare(f, want))) {
							t.Fatal("isolation mismatch", r.err, err)
						}
					}
					for range 8 {
						got, r := pool.observe(t.Context(), f, failNew)
						check(got, r, failedNew)
						release := make(chan struct{})
						func() {
							defer close(release)
							for range 2 {
								ctx, cancel := context.WithTimeout(t.Context(), 5*time.Millisecond)
								got, r = pool.observe(ctx, f, func(ctx context.Context, _ sample, _ []recommendation.Proposal) ([]delta, error) {
									if !timeout {
										cancel()
									}
									<-release
									return []delta{{Key: "late"}}, nil
								})
								cancel()
								synctest.Wait()
								peak = max(peak, len(pool))
								if timeout {
									check(got, r, context.DeadlineExceeded)
								} else {
									check(got, r, context.Canceled)
								}
							}
							for range 16 {
								before := time.Now()
								got, r = pool.observe(t.Context(), f, repeated)
								check(got, r, errFull)
								if time.Since(before) != 0 {
									t.Fatal("waited for New")
								}
								skipped++
							}
						}()
						synctest.Wait()
						if len(pool) != 0 {
							t.Fatal("leak")
						}
						got, r = pool.observe(t.Context(), f, repeated)
						check(got, r, nil)
					}
					if peak != 2 || skipped != 128 {
						t.Fatal(peak, skipped)
					}
					t.Logf("peak=%d skipped=%d recoveries=8", peak, skipped)
				})
			})
		}
	}
}

func BenchmarkCapacity(b *testing.B) {
	for _, n := range []int{2, 128} {
		f := batchOf(n)
		for _, kind := range []string{"Current", "Normal", "Full", "Failure", "Timeout", "Cancel"} {
			b.Run(fmt.Sprintf("%d/%s", n, kind), func(b *testing.B) {
				pool := make(comparisonPool, 2)
				w := worker(repeated)
				var want error
				switch kind {
				case "Current":
					w = nil
				case "Full":
					// Model occupied slots without timing the setup of parked workers.
					pool <- struct{}{}
					pool <- struct{}{}
					want = errFull
				case "Failure":
					w = failNew
					want = failedNew
				case "Timeout":
					want = context.DeadlineExceeded
				case "Cancel":
					want = context.Canceled
				}
				b.ReportAllocs()
				for b.Loop() {
					ctx := b.Context()
					var cancel context.CancelFunc
					if kind == "Timeout" || kind == "Cancel" {
						if kind == "Timeout" {
							ctx, cancel = context.WithTimeout(ctx, 5*time.Millisecond)
						} else {
							ctx, cancel = context.WithCancel(ctx)
						}
						w = func(ctx context.Context, _ sample, _ []recommendation.Proposal) ([]delta, error) {
							if kind == "Cancel" {
								cancel()
							}
							<-ctx.Done()
							return nil, ctx.Err()
						}
					}
					got, r := pool.observe(ctx, f, w)
					if cancel != nil {
						cancel()
						// Include cleanup so each timed iteration starts with both slots free.
						pool <- struct{}{}
						pool <- struct{}{}
						<-pool
						<-pool
					}
					if len(got) != n || r.err != want {
						b.Fatal(len(got), r.err)
					}
				}
			})
		}
	}
}
