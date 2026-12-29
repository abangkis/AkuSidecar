package main

import (
	"context"
	"encoding/json"
	"io"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/batchbehavior"
	"github.com/abangkis/AkuSidecar/internal/captureschedule"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
)

func TestCompareOnlySubsequentMatchingOutcomes(t *testing.T) {
	now := time.Now()
	r := record{Mode: "prospective", AsOf: now, Shadow: captureschedule.Shadow{Recommended: "x", Proposed: "x", GrantMS: 21000, GrantKeys: 8}}
	order := []domain.Source{"instagram", "linkedin", "x"}
	x := store.CaptureOutcome{Order: order, Compatible: true, Actual: "instagram", DailyLeft: 100000, AutomaticLeft: 100000, Start: now.Add(10 * time.Second), CompleteReceipt: true, BySource: map[domain.Source]store.ObservedCapture{"x": {Commands: 2, BrowserMS: 20000, Keys: 8}}}
	if a := match(r, order, x); a.Comparison != "different" || a.ProposedGrantCheck != "fits_observed_work" {
		t.Fatal(a)
	}
	x.BySource["x"] = store.ObservedCapture{Commands: 2, BrowserMS: 22000, Keys: 7}
	if a := match(r, order, x); a.ProposedGrantCheck != "observed_work_exceeds_grant" || a.Shadow != r.Shadow {
		t.Fatal(a)
	}
	x.CompleteReceipt = false
	x.Actual = "x"
	if a := match(r, order, x); a.ProposedGrantCheck != "unknown" || a.Comparison != "same" {
		t.Fatal(a)
	}
	for _, change := range []func(*store.CaptureOutcome){
		func(x *store.CaptureOutcome) { x.Start = now },
		func(x *store.CaptureOutcome) { x.Start = now.Add(31 * time.Minute) },
		func(x *store.CaptureOutcome) { x.Compatible = false },
		func(x *store.CaptureOutcome) { x.Order = order[:2] },
		func(x *store.CaptureOutcome) { x.AutomaticLeft = 100 },
	} {
		y := x
		change(&y)
		if a := match(r, order, y); a.Comparison != "not_comparable" || a.ProposedGrantCheck != "" {
			t.Fatal(a)
		}
	}
}

func TestBoundedObserver(t *testing.T) {
	for _, sample := range []struct {
		n    int
		wait time.Duration
	}{{-1, 0}, {31, 0}, {0, 31 * time.Minute}, {0, -time.Second}} {
		if err := run(context.Background(), "unused", batchbehavior.Policy{}, sample.n, sample.wait, json.NewEncoder(io.Discard)); err == nil || err.Error() != "require -db, 0..30 recent samples and 0..30m wait" {
			t.Fatal(err)
		}
	}
}
