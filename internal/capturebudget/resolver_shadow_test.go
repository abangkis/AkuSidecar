package capturebudget

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestResolverShadowReplay(t *testing.T) {
	start := time.Unix(1700000000, 0)
	at := func(ms int) time.Time { return start.Add(time.Duration(ms) * time.Millisecond) }
	// Actual H2 timing. The queue estimate must not depend on the later 19s wait.
	b := Batch{Start: start, Commands: []Command{
		{Source: "linkedin", Queued: at(5500), Keys: []string{"private-new"}},
		{Source: "x", Queued: at(5657), Claimed: at(17988), End: at(27773), Keys: []string{"private-prefix"}},
		{Source: "x", Queued: at(27858), Claimed: at(38478), End: at(42828)},
		{Source: "x", Queued: at(45528), Claimed: at(51426), End: at(55737)},
		{Source: "x", Queued: at(55854), Claimed: at(75120), End: at(79382), Keys: []string{"private-prefix", "private-new", "private-new"}},
	}}
	before, _ := json.Marshal(b)
	got := ProjectResolver(b, map[string]bool{"private-prefix": true, "private-new": true, "private-unknown": false})
	after, _ := json.Marshal(b)
	if string(before) != string(after) || got == nil || got.FollowUps != 3 || len(got.Decisions) != 7 {
		t.Fatalf("projection: %+v", got)
	}
	for _, d := range got.Decisions {
		if d.Sequence != 4 || d.Risk == nil || *d.Risk != (ResolverRisk{Evaluated: 1, Selected: 1, Unmatched: 1}) {
			t.Fatal(d)
		}
		if d.Policy == "combined" {
			if d.Stage != "queue" || d.WaitMS != 9740 || d.RemainingMS != 8101 {
				t.Fatal(d)
			}
		} else if d.Stage != "claim" {
			t.Fatal(d)
		}
	}
	raw, _ := json.Marshal(got)
	if strings.Contains(string(raw), "private-") {
		t.Fatal("keys escaped projection")
	}
	b.Commands[4].Claimed = at(66000)
	for i, d := range ProjectResolver(b, map[string]bool{"private-new": true}).Decisions {
		if d.Policy == "combined" {
			if d.ElapsedMS != got.Decisions[i].ElapsedMS || d.RemainingMS != got.Decisions[i].RemainingMS || d.Stage != "queue" {
				t.Fatal(d)
			}
		} else if d.Stage != "continue" {
			t.Fatal(d)
		}
	}
}

// First passive batch after calibration: X evaluation reached the AI deadline.
// This is a timing replay only. The lost-item risk is unknown.
func TestResolverShadowFailedEvaluation(t *testing.T) {
	start := time.Unix(1700000000, 0)
	at := func(ms int) time.Time { return start.Add(time.Duration(ms) * time.Millisecond) }
	b := Batch{Start: start, Commands: []Command{
		{Source: "x", Queued: at(17168), Claimed: at(18508), End: at(24845)},
		{Source: "x", Queued: at(24949), Claimed: at(34711), End: at(39086)},
		{Source: "x", Queued: at(39220), Claimed: at(49384), End: at(53665)},
		{Source: "x", Queued: at(53783), Claimed: at(64763), End: at(69035)},
	}}
	for _, d := range ProjectResolver(b, nil).Decisions {
		if d.Risk != nil {
			t.Fatal("unknown outcome", d)
		}
		if d.Policy == "combined" {
			if d.Stage != "queue" || d.Sequence != 4 || d.RemainingMS != 10173 {
				t.Fatal(d)
			}
		} else if d.Stage != "continue" {
			t.Fatal(d)
		}
	}
}

func TestResolverShadowBoundary(t *testing.T) {
	start := time.Unix(1700000000, 0)
	// Enough elapsed spacing, exactly 14s left after browser and evaluation.
	b := Batch{Start: start, Commands: []Command{
		{Source: "x", End: start.Add(40 * time.Second)},
		{Source: "x", Queued: start.Add(59695 * time.Millisecond)},
	}}
	var rejected []int64
	for _, d := range ProjectResolver(b, nil).Decisions {
		if d.Risk != nil || d.WaitMS != 0 || d.Stage == "claim" {
			t.Fatal(d)
		}
		if d.Stage == "queue" {
			rejected = append(rejected, d.ReserveMS)
		}
	}
	if !reflect.DeepEqual(rejected, []int64{15000}) {
		t.Fatal(rejected)
	}
	b.Commands[1].Queued = start.Add(39 * time.Second)
	if ProjectResolver(b, nil) != nil {
		t.Fatal("invalid order")
	}
	b.Commands = b.Commands[:1]
	if len(ProjectResolver(b, nil).Decisions) != 0 {
		t.Fatal("initial capture affected")
	}
	b.Commands[0].Source = "instagram"
	if ProjectResolver(b, nil) != nil {
		t.Fatal("non-X receipt")
	}
}
