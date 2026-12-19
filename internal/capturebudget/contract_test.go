package capturebudget

import (
	"encoding/json"
	"testing"
	"time"
)

func TestAdapterContractAcrossSources(t *testing.T) {
	for _, source := range []string{"linkedin", "x", "instagram", "facebook"} {
		t.Run(source, func(t *testing.T) {
			b := sample()
			b.Sources = []string{source, "peer"}
			g := Offer("g", source, b.Start)
			raw, _ := json.Marshal(g)
			if string(raw) != `{"version":2,"grantId":"g","source":"`+source+`","deadlineMs":9095000,"browserMs":45000,"maxKeys":12}` {
				t.Fatalf("grant wire changed %s", raw)
			}
			ms := int64(1500)
			d := Delivery{Seq: 3, UsedMS: 1000, UsedKeys: 1}
			f := Frame{Version: 2, ID: "g", Seq: 3, Browser: &ms, Stop: "progress"}
			if err := g.ValidateFrame(source, d, f); err != nil {
				t.Fatal(err)
			}
			if g.ValidateFrame("peer", d, f) == nil {
				t.Fatal("accepted different source")
			}
			for _, stop := range []string{"no_gain", "complete", "exhausted"} {
				f.Stop = stop
				if err := g.ValidateFrame(source, d, f); err != nil {
					t.Fatal(err)
				}
			}
			dec, err := b.Claim(ClaimRequest{Source: source, Grant: &g, Delivery: Delivery{Seq: 1}}, b.Start)
			if err != nil || dec.Reason != "fits" || dec.GrantMS != 33000 || dec.GrantKeys != 10 || dec.ReturnedMS != 0 || dec.ReturnedKeys != 0 {
				t.Fatal(dec, err)
			}
		})
	}
}

// Exercise the prospective Facebook wire contract without a browser,
// source registration or an enabled capture route.
func TestFacebookAdapterStreamFixture(t *testing.T) {
	b := sample()
	b.Sources = []string{"facebook", "peer"}
	g := Offer("fb", "facebook", b.Start)
	first, err := b.Claim(ClaimRequest{Source: g.Source, Grant: &g, Delivery: Delivery{Seq: 1}}, b.Start)
	if err != nil || first.Reason != "fits" {
		t.Fatal(first, err)
	}
	g.Browser, g.Keys = first.GrantMS, first.GrantKeys
	var frame Frame
	if err := json.Unmarshal([]byte(`{"version":2,"grantId":"fb","seq":1,"stream":true,"browserMs":3000,"stop":"progress"}`), &frame); err != nil {
		t.Fatal(err)
	}
	if err := g.ValidateFrame(g.Source, Delivery{Seq: 1}, frame); err != nil {
		t.Fatal(err)
	}
	b.Commands = []Command{b.cmd(g.Source, 0, 3, "post-a", "post-a")}
	next := Delivery{Seq: 2, Stream: true, UsedMS: *frame.Browser, UsedKeys: 1}
	req := ClaimRequest{Source: g.Source, Grant: &g, Delivery: next}
	second, err := b.Claim(req, b.Start.Add(5*time.Second))
	if err != nil || second.Reason != "fits" || second.GrantKeys != g.Keys-1 || second.GrantMS != g.Browser-3000 {
		t.Fatal(second, err)
	}
	if g.ValidateFrame(g.Source, next, frame) == nil {
		t.Fatal("replay accepted")
	}
	frame.Seq, frame.Stop = 2, "no_gain"
	*frame.Browser = 4500
	if err := g.ValidateFrame(g.Source, next, frame); err != nil {
		t.Fatal(err)
	}
	req.Delivery.UsedKeys = g.Keys
	if d, err := b.Claim(req, b.Start.Add(6*time.Second)); err != nil || d.Reason != "key_limit" {
		t.Fatal(d, err)
	}
}

func TestAdapterClaimSettlement(t *testing.T) {
	b := sample()
	b.Commands = []Command{b.cmd("li", 0, 7, "a", "a"), b.cmd("x", 8, 12, "a")}
	b.Commands[0].Status = "failed"
	g := Offer("g", "li", b.Start)
	g.Browser, g.Keys = 21000, 8
	req := ClaimRequest{Source: "li", Grant: &g, Delivery: Delivery{Seq: 2, UsedMS: 6000, UsedKeys: 1, Final: true}, MinimumMS: 1000}
	check := func(sec int, reason string, ms int64, keys int) {
		t.Helper()
		now := b.Start.Add(time.Duration(sec) * time.Second)
		got, err := b.Claim(req, now)
		if err != nil || got.Reason != reason || got.GrantMS != ms || got.GrantKeys != keys {
			t.Fatalf("%d: %+v %v", sec, got, err)
		}
	}
	check(13, "fits", 14000, 7) // charge the measured 7s even on failure
	check(13, "fits", 14000, 7) // reading twice cannot refund twice
	req.Delivery.UsedMS = 8000
	check(13, "fits", 13000, 7)
	req.Delivery.UsedKeys = 8
	check(13, "key_limit", 0, 0)
	req.Delivery.UsedKeys = 1
	g.Deadline = b.Start.Add(14 * time.Second).UnixMilli()
	check(13, "fits", 1000, 7)
	g.Deadline--
	check(13, "insufficient_capture_window", 0, 0)
	check(14, "deadline", 0, 0)
	g.Deadline = b.Start.Add(95 * time.Second).UnixMilli()
	req.Delivery.UsedMS = 21000
	check(13, "browser_limit", 0, 0)
	req.Delivery.UsedMS = -1
	if _, err := b.Claim(req, b.End); err == nil {
		t.Fatal("negative counter")
	}
	req = ClaimRequest{Source: "x", MinimumMS: 5000, TimeoutMS: 35000}
	check(13, "fits", 22000, 8) // 45s less 11s actual and 12s reserved for ig
	req.TimeoutMS = 6000
	check(13, "fits", 6000, 8)
	req.TimeoutMS = 4999
	check(13, "insufficient_capture_window", 0, 0)
	req.TimeoutMS = 35000
	b.Reasoning, b.Shared = 60000, 40000
	check(13, "source_limit", 0, 0)
	b.Shared++
	check(13, "shared_limit", 0, 0)
	b.MissingUsage = true
	check(13, "unknown", 0, 0)
}

func TestAdapterClaimMatchesShadowAtEveryPrefix(t *testing.T) {
	b := sample()
	commands := []Command{b.cmd("ig", 1, 7, "a"), b.cmd("li", 9, 20, "a", "b"), b.cmd("x", 22, 29, "x"), b.cmd("li", 35, 37, "b", "c"), b.cmd("x", 40, 46, "z")}
	b.Commands = commands
	want := project(t, b).Profiles[0].Decisions
	for i, c := range commands {
		b.Commands = commands[:i]
		d, err := Admission(b, c.Source, c.Claimed)
		if err != nil || d.GrantMS != want[i].GrantMS || d.GrantKeys != want[i].GrantKeys || d.Reason != want[i].Reason {
			t.Fatalf("prefix %d: %+v %v vs %+v", i, d, err, want[i])
		}
	}
}
