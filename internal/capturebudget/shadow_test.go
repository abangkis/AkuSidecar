package capturebudget

import (
	"testing"
	"time"
)

func sample() Batch {
	t := time.Unix(9000, 0)
	return Batch{Start: t, End: t.Add(90 * time.Second), Sources: []string{"ig", "li", "x"}, DailyLeft: 140000, AutomaticLeft: 110000}
}
func (b Batch) cmd(source string, a, z int, keys ...string) Command {
	return Command{Source: source, Claimed: b.Start.Add(time.Duration(a) * time.Second), End: b.Start.Add(time.Duration(z) * time.Second), Keys: keys}
}
func project(t *testing.T, b Batch) Receipt {
	t.Helper()
	r, err := Project(b)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestShadowOrderAndSettlement(t *testing.T) {
	b := sample()
	b.Commands = []Command{b.cmd("x", 32, 40, "a", "a", "b"), b.cmd("ig", 2, 12, "a"), b.cmd("li", 13, 31, "l"), b.cmd("x", 45, 50, "b", "c")}
	r := project(t, b)
	if r.Keys != 5 || r.Browser != 41000 || r.Elapsed != 90000 || r.TimeExceeded {
		t.Fatal(r)
	}
	d := r.Profiles[0].Decisions
	if d[0].GrantMS != 21000 || d[0].ReturnedMS != 11000 || d[1].PoolMS != 6000 || d[1].GrantMS != 23000 || d[2].GrantMS != 17000 || d[3].GrantMS != 9000 || d[3].UsedKeys != 1 || d[3].GrantKeys != 8 {
		t.Fatal(d)
	}
	if r.Profiles[1].Decisions[0].GrantMS != 25000 {
		t.Fatal(r)
	}
	b.Commands[1].End = b.Start.Add(11 * time.Second)
	if project(t, b).Profiles[0].Decisions[0].GrantMS != d[0].GrantMS {
		t.Fatal("grant used future cost")
	}
}

func TestShadowHoldsAndExhaustion(t *testing.T) {
	b := sample()
	b.Commands = []Command{b.cmd("ig", 1, 16), b.cmd("li", 2, 14), b.cmd("x", 3, 21), b.cmd("li", 22, 24)}
	r := project(t, b)
	d := r.Profiles[0].Decisions
	if d[0].GrantMS+d[1].GrantMS+d[2].GrantMS != BrowserMS || d[2].Reason != "partial" || d[3].Reason != "browser_limit" || r.Browser != 47000 {
		t.Fatal(d)
	}
	b.Sources = []string{"ig"}
	b.Commands = []Command{b.cmd("ig", 1, 2, "0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"), b.cmd("ig", 3, 4)}
	if project(t, b).Profiles[0].Decisions[1].Reason != "key_limit" {
		t.Fatal("exceeded key cap")
	}
}
func TestShadowAuthorityAndDeadline(t *testing.T) {
	b := sample()
	for _, guard := range []string{"permission_revoked", "capture_spacing", "capture_runtime_changed", "capture_paused"} {
		b.Commands = []Command{{Source: "x", Guard: guard}}
		d := project(t, b).Profiles[0].Decisions[0]
		if d.GrantMS != 0 || d.GrantKeys != 0 || d.Reason != guard {
			t.Fatal(d)
		}
	}
	b.End = b.Start.Add(112 * time.Second)
	b.Commands = []Command{b.cmd("x", 91, 96), b.cmd("x", 97, 111)}
	r := project(t, b)
	if !r.TimeExceeded || r.Profiles[0].Decisions[0].GrantMS != 4000 || r.Profiles[0].Decisions[1].Reason != "deadline" {
		t.Fatal(r)
	}
	b.Commands[0].End = b.Start
	if _, err := Project(b); err == nil {
		t.Fatal("negative interval")
	}
}
func TestShadowQuota(t *testing.T) {
	for _, v := range []struct {
		daily, automatic, reasoning, shared, limit int64
		want                                       string
	}{
		{150000, 120000, 75000, 25000, 100000, "fits"},
		{150000, 120000, 71000, 29000, 100000, "fits"},
		{150000, 120000, 71000, 29001, 100000, "shared_limit"},
		{90000, 110000, 65001, 0, 90000, "source_limit"},
		{140000, 60000, 35001, 0, 60000, "source_limit"},
		{140000, 0, 0, 0, 0, "quota"},
	} {
		b := sample()
		b.Commands = []Command{b.cmd("x", 1, 5)}
		b.DailyLeft, b.AutomaticLeft, b.Reasoning, b.Shared = v.daily, v.automatic, v.reasoning, v.shared
		r := project(t, b)
		if r.TokenLimit != v.limit || r.Intelligence != v.want || v.limit == 0 && r.Profiles[0].Decisions[0].GrantMS != 0 {
			t.Fatal(r)
		}
	}
	b := sample()
	b.MissingUsage = true
	if project(t, b).Intelligence != "unknown" {
		t.Fatal("missing token costs treated as zero")
	}
}
