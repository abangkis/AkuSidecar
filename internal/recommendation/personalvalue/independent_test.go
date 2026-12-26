package personalvalue

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func replayPost(id, topic string, age time.Duration) ReplayRow {
	at := now.Add(age)
	return ReplayRow{Candidate: sample(id, "x", topic), Fingerprint: "text-" + id, Observed: at, FirstSeen: at}
}

func TestIndependentIsolation(t *testing.T) {
	p := Policy{Profile: Fresh(now.Add(-time.Hour))}
	topicVote(t, &p, "rated", "startup funding", "valuable")
	topicVote(t, &p, "absent", "speech recognition", "discovery")
	rated := replayPost("rated", "startup funding", -time.Minute)
	rated.EventID = "event"
	second := replayPost("second", "seed funding", time.Minute)
	second.EventID = rated.EventID
	third := replayPost("third", "seed funding", 2*time.Minute)
	third.Fingerprint = second.Fingerprint
	old := replayPost("old", "seed funding", 0)
	repeat := replayPost("old", "seed funding", time.Minute)
	repeat.Fingerprint = "changed"
	stale := replayPost("stale", "asr benchmark", time.Minute)
	stale.FirstSeen = now.Add(-time.Hour)
	unknown := replayPost("unknown", "angel investing", time.Minute)
	unknown.Fingerprint = ""
	later := replayPost("fresh", "startup funding", time.Minute)
	rows := []ReplayRow{third, second, rated, repeat, old, stale, unknown, later}
	got := p.CompareIndependent(rows, now.Add(time.Hour))
	if got.Rated != 1 || got.Duplicates != 3 || got.Unverified != 1 || got.UnmatchedFeedback != 1 ||
		got.Historical.Candidates != 2 || got.Historical.AdditionalLinks != 1 ||
		got.Later.Candidates != 1 || got.Later.ExactEffects != 1 || got.Later.Competitive != 0 || got.Later.TotalChanges.Added != 0 {
		t.Fatalf("unexpected split %+v", got)
	}
	if len(p.Profile.Events) != 2 || rows[0].EvidenceKey != "third" {
		t.Fatal("mutated replay input")
	}
}

func TestIndependentMatchedWindows(t *testing.T) {
	p := Policy{Profile: Fresh(now.Add(-time.Hour))}
	topicVote(t, &p, "rated", "startup funding", "valuable")
	rows := []ReplayRow{replayPost("rated", "startup funding", -time.Minute)}
	for i, tag := range []string{"urgent", "other", "other2", "seed funding", "startup funding"} {
		r := replayPost(fmt.Sprint(i), tag, time.Minute)
		if i == 0 {
			r.Urgency = .99
		}
		rows = append(rows, r)
	}
	got := p.CompareIndependent(rows, now.Add(time.Hour)).Later
	if got.Candidates != 5 || got.Competitive != 1 || got.ExactEffects != 1 || got.AdditionalLinks != 1 ||
		got.ExactChanges.Added != 1 || got.ExtraChanges.Added != 1 || got.TotalChanges.Removed != 2 || got.TotalChanges.LostProtected != 0 {
		t.Fatal(got)
	}
	for _, s := range []SelectionCounts{got.Baseline, got.Exact, got.Extended} {
		if s.Picks != 3 || s.Topics != 3 || s.Sources != 1 || s.Protected != 1 {
			t.Fatal(s)
		}
	}
	// A rejected post cannot be rescued by any arm.
	rows[4].Ad = true
	rows[5].EvidenceStrength = .1
	limited := p.CompareIndependent(rows, now.Add(time.Hour)).Later
	if limited.Eligible != 3 || limited.Competitive != 0 || limited.AdditionalLinks != 0 || limited.ExactEffects != 0 {
		t.Fatal(limited)
	}
}

func TestIndependentWindowsAndPrivacy(t *testing.T) {
	p := Policy{Profile: Fresh(now.Add(-time.Hour))}
	topicVote(t, &p, "rated", "startup funding", "valuable")
	rows := []ReplayRow{replayPost("rated", "startup funding", -time.Minute)}
	for i := range 25 {
		rows = append(rows, replayPost(fmt.Sprint(i), "seed funding", -time.Minute))
	}
	r := p.CompareIndependent(rows, now)
	if r.Historical.Windows != 3 || r.Historical.Extended.Picks != 7 || r.Historical.AdditionalLinks != 25 || len(r.HistoricalOffsets) != 11 {
		t.Fatal(r)
	}
	for i, c := range r.HistoricalOffsets {
		if c.FirstWindow != i+1 || c.LostProtected != 0 || c.ExtraReplacements != 0 || c.Picks != min(i+1, 3)+3+min(12-i, 3) {
			t.Fatal(c)
		}
	}
	p.Access.SetLearning(Grant{"feedback", "", "x"}, false, now)
	denied := p.CompareIndependent(rows, now)
	if !reflect.DeepEqual(denied, (Policy{}).CompareIndependent(rows, now)) {
		t.Fatal("revoked profile influenced report")
	}
	if got := (Policy{}).CompareIndependent(nil, now); got.Later.Windows != 0 || got.Historical.Windows != 0 {
		t.Fatal(got)
	}
}

func TestIndependentSelectionLossUsesIdentity(t *testing.T) {
	var changes SelectionChanges
	changes.add(map[string]bool{"a": true, "b": false}, map[string]bool{"b": false, "c": true})
	if changes.LostProtected != 1 || changes.Removed != 1 || changes.Added != 1 {
		t.Fatal(changes)
	}
}
