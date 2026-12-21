package experimental_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/recommendation"
)

type worker func(context.Context, sample, []recommendation.Proposal) ([]delta, error)
type observation struct {
	changes []delta
	err     error
}

// Clone the populated mutable fields of this synthetic fixture only.
func (f sample) snapshot() sample {
	f.signals = slices.Clone(f.signals)
	for i, s := range f.signals {
		f.signals[i].Tags = slices.Clone(s.Tags)
	}
	f.candidates = slices.Clone(f.candidates)
	for i, c := range f.candidates {
		f.candidates[i].TopicTags = slices.Clone(c.TopicTags)
	}
	return f
}

func repeated(ctx context.Context, f sample, p []recommendation.Proposal) ([]delta, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return compare(f, p), nil
}

// Current is the only returned batch. The optional worker has no host handles.
// A buffered channel lets a late result exit without changing the returned output.
func observe(ctx context.Context, f sample, w worker) ([]recommendation.Proposal, observation) {
	base := current(f)
	if w == nil {
		return base, observation{}
	}
	if err := ctx.Err(); err != nil {
		return base, observation{err: err}
	}
	done := make(chan observation, 1)
	input, prior := f.snapshot(), slices.Clone(base)
	go func() {
		changes, err := w(ctx, input, prior)
		done <- observation{changes, err}
	}()
	select {
	case r := <-done:
		if err := ctx.Err(); err != nil {
			return base, observation{err: err}
		}
		if r.err != nil {
			return base, observation{err: r.err}
		}
		return base, r
	case <-ctx.Done():
		return base, observation{err: ctx.Err()}
	}
}

func TestIsolation(t *testing.T) {
	failed := errors.New("synthetic failure")
	for _, tc := range []struct {
		name string
		want error
	}{
		{"success", nil}, {"failure", failed}, {"timeout", context.DeadlineExceeded}, {"cancel", context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture(2, 2)
			want := current(f)
			budget := time.Second
			if tc.name == "timeout" {
				budget = 20 * time.Millisecond
			}
			ctx, cancel := context.WithTimeout(context.Background(), budget)
			defer cancel()
			exited := make(chan struct{})
			release := make(chan struct{})
			got, r := observe(ctx, f, func(ctx context.Context, input sample, p []recommendation.Proposal) ([]delta, error) {
				defer close(exited)
				if tc.want == nil {
					return repeated(ctx, input, p)
				}
				input.signals[0].Tags[0] = "mutated"
				input.candidates[0].TopicTags[0] = "mutated"
				p[0].Decision.Selected = false
				if tc.name == "failure" {
					return []delta{{Key: "partial"}}, failed
				}
				if tc.name == "cancel" {
					cancel()
				}
				// Simulate a worker that finishes after the caller stops waiting.
				<-release
				return []delta{{Key: "late"}}, nil
			})
			close(release)
			select {
			case <-exited:
			case <-time.After(time.Second):
				t.Fatal("worker did not exit")
			}
			if !reflect.DeepEqual(want, got) || !reflect.DeepEqual(f, fixture(2, 2)) {
				t.Fatal("Current or input changed")
			}
			if !errors.Is(r.err, tc.want) || (tc.want != nil && r.changes != nil) || (tc.want == nil && len(r.changes) != 1) {
				t.Fatalf("unexpected observation: %+v", r)
			}
		})
	}
}

func BenchmarkPassive(b *testing.B) {
	f := fixture(2, 2)
	for _, tc := range []struct {
		name string
		w    worker
	}{{"Current", nil}, {"WithNew", repeated}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				base, r := observe(context.Background(), f, tc.w)
				if len(base) != 2 || r.err != nil || (tc.w != nil && len(r.changes) != 1) {
					b.Fatal("missing result")
				}
			}
		})
	}
}
