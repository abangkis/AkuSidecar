package capturebudget

import (
	"testing"
	"time"
)

func TestXOpportunityReplay(t *testing.T) {
	start := time.Unix(100, 0)
	at := func(s int) time.Time { return start.Add(time.Duration(s) * time.Second) }
	x := func(q, c, e int, keys ...string) Command {
		return Command{Source: "x", Queued: at(q), Claimed: at(c), End: at(e), Keys: keys}
	}
	b := Batch{Start: start, Commands: []Command{
		x(1, 2, 18, "old"), {Source: "linkedin"}, x(19, 24, 32, "old", "middle"),
		x(33, 42, 55, "new"), x(56, 65, 70, "new", "last"),
	}}
	yes, no := true, false
	selected := map[string]bool{"old": true, "middle": false, "new": true, "last": false, "unknown": true}
	signals := []*bool{nil, &no, &no, &yes}
	ai := []XInterval{{at(60), at(68)}, {at(52), at(62)}}
	replay := ReplayX(b, signals, selected, ai)
	if replay == nil || replay.Unknown != 1 || replay.Negative != 2 || replay.Positive != 0 || replay.FollowUps != 3 || len(replay.Decisions) != 7 {
		t.Fatal(replay)
	}
	for _, d := range replay.Decisions {
		if d.Stage != "queue" || d.Risk == nil || d.Risk.Unmatched != 1 {
			t.Fatal(d)
		}
		if d.Policy == "negative" {
			if d.Sequence != 3 || d.Risk.Evaluated != 2 || d.Risk.Selected != 1 || d.CaptureOverlapMS != 6000 {
				t.Fatal(d)
			}
		} else if d.Sequence != 4 || d.Risk.Selected != 0 || d.Risk.Evaluated != 1 || d.WaitMS != 9000 || d.WaitOverlapMS != 9000 || d.CaptureOverlapMS != 3000 {
			t.Fatal(d)
		}
	}
	// A positive signal on the previous delivery protects the next command.
	signals[2], signals[3] = &yes, &no
	for _, d := range ReplayX(b, signals, selected, nil).Decisions {
		if d.Policy == "combined_negative" && (d.Stage != "continue" || d.Risk != nil) {
			t.Fatal(d)
		}
	}
}

func TestXOpportunityClaimAndMissingData(t *testing.T) {
	base := time.Unix(100, 0)
	at := func(s int) time.Time { return base.Add(time.Duration(s) * time.Second) }
	b := Batch{Start: base, Commands: []Command{
		{Source: "x", Queued: at(1), Claimed: at(2), End: at(30)},
		{Source: "x", Queued: at(31), Claimed: at(65), End: at(72)},
	}}
	no := false
	signals := []*bool{&no, nil}
	known := map[string]bool{}
	ai := []XInterval{{at(35), at(66)}}
	for _, d := range ReplayX(b, signals, known, ai).Decisions {
		if d.Policy != "negative" && (d.Stage != "claim" || d.WaitMS != 0 || d.WaitOverlapMS != 0 || d.CaptureOverlapMS != 1000) {
			t.Fatal(d)
		}
	}
	b.Commands[1].Claimed = time.Time{}
	r := ReplayX(b, signals, known, ai)
	if r.Unclaimed != 1 || r.Decisions[0].CaptureMS != 0 || r.Decisions[1].Stage != "continue" {
		t.Fatal(r)
	}
	if ReplayX(b, nil, known, nil) != nil || ReplayX(b, signals, nil, nil) != nil {
		t.Fatal("missing input treated as zero risk")
	}
	b.Commands[1].Queued = at(29)
	if ReplayX(b, signals, known, nil) != nil {
		t.Fatal("invalid ordering accepted")
	}
}
