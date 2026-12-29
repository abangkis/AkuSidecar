package captureschedule

import (
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestProfileSeparatesYieldsTimingAndReliability(t *testing.T) {
	now := time.Date(2026, 12, 29, 3, 0, 0, 0, time.UTC)
	ago := func(minutes int) time.Time { return now.Add(-time.Duration(minutes) * time.Minute) }
	samples := []Observation{
		{Completed: ago(3), Version: "a", FirstMS: 3000, Ready: true, FollowUpMS: []int64{5000, 7000}, Candidates: 3, EvaluationMS: 21000},
		{Completed: ago(1), Version: "a", FirstMS: 4000, Ready: true},
		{Completed: ago(2), Failed: true, ReadinessFailed: true},
		{Completed: ago(4), Version: "a", Failed: true, FirstMS: 8000},
		{Completed: ago(5), Version: "old", FirstMS: 6000},
		{Completed: ago(7), Failed: true, ReadinessFailed: true},
		{Completed: ago(8), Version: "a", FirstMS: 6100},
		{Completed: ago(6), FirstMS: 1000},
		{Completed: now.Add(-MaxAge - time.Second), Version: "a", FirstMS: 6502},
		{Completed: now, Version: "a", FirstMS: 6503},
		{Completed: now.Add(time.Nanosecond), Version: "a", FirstMS: 6504},
	}
	p := Summarize(domain.SourceX, "a", now, samples)
	if p.Completed != 2 || p.Failed != 2 || p.ReadinessFailed != 1 || p.Ready != 2 || p.WithCandidates != 1 || p.WithFollowUp != 1 ||
		p.First != (Timing{2, 3500, 4000}) || p.FollowUp != (Timing{2, 6000, 7000}) || p.Evaluation != (Timing{1, 21000, 21000}) ||
		p.LastSuccess != ago(1) || p.LastFailure != ago(2) || p.Status(now) != "insufficient" {
		t.Fatalf("profile %+v", p)
	}
	if samples[0].Completed != ago(3) {
		t.Fatal("input reordered")
	}
}

func TestProfileUsesLatestCompatibleSamplesAndExpires(t *testing.T) {
	now := time.Date(2026, 12, 29, 3, 0, 0, 0, time.UTC)
	if p := Summarize(domain.SourceX, "a", now, nil); p.Status(now) != "empty" {
		t.Fatal(p)
	}
	var history []Observation
	for i := Window + 5; i >= 1; i-- {
		history = append(history, Observation{Completed: now.Add(-time.Duration(i) * time.Minute), FirstMS: int64(i) * 1000, Version: "a"})
	}
	p := Summarize(domain.SourceX, "a", now, history)
	if p.Completed != Window || p.First.P90MS != 27000 || p.First.MedianMS != 15500 || p.Status(now) != "ready" || p.Status(now.Add(FreshFor)) != "stale" || p.Status(now.Add(-time.Second)) != "invalid_cutoff" {
		t.Fatal(p)
	}
	if p.WithCandidates != 0 || p.Evaluation.Count != 0 {
		t.Fatal("empty captures invented AI work")
	}
}
