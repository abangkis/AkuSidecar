package capturebudget

import (
	"testing"
	"time"
)

func TestAdmissionProtectsPeersAndSettlesActualUsage(t *testing.T) {
	start := time.Unix(1700000000, 0)
	at := func(ms int64) time.Time { return start.Add(time.Duration(ms) * time.Millisecond) }
	b := Batch{Start: start, Sources: []string{"instagram", "linkedin", "x"}, DailyLeft: TokenCap, AutomaticLeft: TokenCap}
	check := func(ms int64, reason string, wantMS int64, wantKeys int) {
		t.Helper()
		d, err := Admission(b, "linkedin", at(ms))
		if err != nil || d.Reason != reason || d.GrantMS != wantMS || d.GrantKeys != wantKeys {
			t.Fatalf("at %d: %+v err=%v", ms, d, err)
		}
	}
	check(0, "fits", 21000, 8)
	b.Commands = []Command{{Source: "instagram", Claimed: at(0)}}
	check(1000, "capture_active", 0, 0)
	b.Commands[0].End = at(7269)
	b.Commands[0].Keys = []string{"ig", "ig"}
	b.Commands = append(b.Commands, Command{Source: "x", Queued: at(7270)})
	check(8000, "fits", 25731, 9)
	b.Commands = append(b.Commands, Command{Source: "linkedin", Claimed: at(8000), End: at(23608), Keys: []string{"seen", "seen"}})
	check(23770, "fits", 10123, 8)
	b.Commands[1] = Command{Source: "x", Claimed: at(24000), End: at(34189), Status: "failed"}
	check(35000, "fits", 11934, 10)
	check(94000, "fits", 1000, 10)
	check(95000, "deadline", 0, 0)
	b.Commands[1].End = at(47000)
	check(48000, "browser_limit", 0, 0)
	b.Commands[1].End = at(34189)
	b.Commands[1].Keys = []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}
	check(35000, "key_limit", 0, 0)
	b.Commands[1].Keys = nil
	b.Reasoning = 75000
	check(35000, "source_limit", 0, 0)
	b.Reasoning = 0
	b.AutomaticLeft = 0
	check(35000, "quota", 0, 0)
	b.AutomaticLeft = TokenCap
	b.MissingUsage = true
	check(35000, "unknown", 0, 0)
}
