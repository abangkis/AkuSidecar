package captureschedule

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/batchbehavior"
	"github.com/abangkis/AkuSidecar/internal/capturebudget"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func scenario() (Snapshot, map[domain.Source]Profile) {
	now := time.Date(2026, 12, 29, 3, 0, 0, 0, time.UTC)
	b := capturebudget.Batch{Start: now, DailyLeft: 100000, AutomaticLeft: 100000, Sources: []string{"instagram", "linkedin", "x"}}
	s := Snapshot{Now: now, Budget: b, ExpectedSpacing: 9 * time.Second}
	profiles := map[domain.Source]Profile{}
	for i, k := range b.Sources {
		src := domain.Source(k)
		descriptor, _ := domain.SourceByID(src)
		grant := capturebudget.Offer(k, k, now)
		s.Offers = append(s.Offers, Offer{Permitted: true, Pacing: batchbehavior.Decision{Allowed: true},
			Request: capturebudget.ClaimRequest{Source: k, Grant: &grant, Delivery: capturebudget.Delivery{Seq: 1}}})
		var obs []Observation
		for j := 1; j <= 10; j++ {
			sample := Observation{Completed: now.Add(-time.Duration(j) * time.Minute), Version: descriptor.AdapterVersion, Ready: true, FirstMS: []int64{5000, 12000, 9000}[i]}
			if src == domain.SourceLinkedIn {
				sample.Candidates = 1
				sample.EvaluationMS = 18000
			}
			if src == domain.SourceX {
				sample.FollowUpMS = []int64{4000}
			}
			obs = append(obs, sample)
		}
		profiles[src] = Summarize(src, descriptor.AdapterVersion, now, obs)
	}
	return s, profiles
}

func record(s *Snapshot, src string, elapsed time.Duration) {
	start := s.Now
	s.Now = start.Add(elapsed)
	s.Budget.Commands = append(s.Budget.Commands, capturebudget.Command{Source: src, Queued: start, Claimed: start, End: s.Now, Status: "completed"})
}

func TestNextPlansOverlapAndReconsidersAfterCapture(t *testing.T) {
	s, p := scenario()
	before, _ := json.Marshal([]any{s, p})
	d := Next(s, p)
	if d.Source != "linkedin" || d.Reason != "overlap" {
		t.Fatal(d)
	}
	if !reflect.DeepEqual(d, Next(s, p)) {
		t.Fatal("unstable decision")
	}
	after, _ := json.Marshal([]any{s, p})
	if string(before) != string(after) {
		t.Fatal("snapshot mutated")
	}
	record(&s, "linkedin", 12*time.Second)
	s.Offers = slices.Delete(s.Offers, 1, 2)
	if d = Next(s, p); d.Source != "x" {
		t.Fatal(d)
	}
	record(&s, "x", 9*time.Second)
	x := &s.Offers[1]
	x.Request.Delivery.Seq = 2
	x.Request.MinimumMS = 5000
	x.Pacing = batchbehavior.Decision{Reason: "capture_spacing", NotBefore: s.Now.Add(10 * time.Second)}
	if d = Next(s, p); d.Source != "instagram" || d.Reason != "fits_gap" {
		t.Fatal(d)
	}
	record(&s, "instagram", 5*time.Second)
	s.Offers = s.Offers[1:]
	if d = Next(s, p); d.Source != "" || d.Reason != "wait_for_pacing" || !d.RecheckAt.Equal(x.Pacing.NotBefore) {
		t.Fatal(d)
	}
	s.Now = d.RecheckAt
	if d = Next(s, p); d.Source != "" {
		t.Fatal("time alone is not permission", d)
	}
	x.Pacing = batchbehavior.Decision{Allowed: true}
	if d = Next(s, p); d.Source != "x" || d.Assessments[0].FollowUpWorkMS != 0 {
		t.Fatal(d)
	}
	s.Offers = nil
	if d = Next(s, p); d.Source != "" {
		t.Fatal("predicted a command that was never offered", d)
	}
}

func TestNextUsesLiveInputsAndConfiguredOrder(t *testing.T) {
	s, p := scenario()
	s.Offers = s.Offers[:2]
	if d := Next(s, p); d.Source != "linkedin" {
		t.Fatal(d)
	}
	s.AIAvailableAt = s.Now.Add(30 * time.Second)
	if d := Next(s, p); d.Source != "instagram" || d.Reason != "configured_order" {
		t.Fatal(d)
	}
	s.AIAvailableAt = time.Time{}
	slices.Reverse(s.Offers)
	for _, tt := range []struct {
		name   string
		change func(*Profile)
	}{
		{"missing", func(p *Profile) { *p = Profile{} }},
		{"new adapter", func(p *Profile) { p.Version = "other" }},
		{"cold", func(p *Profile) { p.Completed = 1 }},
		{"future", func(p *Profile) { p.AsOf = s.Now.Add(time.Nanosecond) }},
		{"stale", func(p *Profile) { p.LastSuccess = s.Now.Add(-FreshFor - time.Second) }},
		{"failed", func(p *Profile) { p.LastFailure = s.Now.Add(-time.Second) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			original := p["instagram"]
			changed := original
			tt.change(&changed)
			p["instagram"] = changed
			if d := Next(s, p); d.Source != "instagram" || d.Reason != "history_fallback" {
				t.Fatal(d)
			}
			p["instagram"] = original
		})
	}
}

func TestNextGuardsAndBudget(t *testing.T) {
	cases := []struct {
		name   string
		edit   func(*Snapshot)
		reason string
	}{
		{"denied", func(s *Snapshot) { s.Offers[0].Permitted = false }, "not_permitted"},
		{"not ready", func(s *Snapshot) { s.Offers[0].Pacing = batchbehavior.Decision{Reason: "challenge_required"} }, "not_ready"},
		{"out of sequence", func(s *Snapshot) { s.Offers[0].Request.Delivery.Seq = 2 }, "invalid_offer"},
		{"closed", func(s *Snapshot) { s.Offers[0].Request.Delivery.Final = true }, "invalid_offer"},
		{"mismatched", func(s *Snapshot) { s.Offers[0].Request.Grant.Source = "x" }, "invalid_budget"},
		{"expired", func(s *Snapshot) { s.Offers[0].Request.Grant.Deadline = s.Now.UnixMilli() }, "deadline"},
		{"quota", func(s *Snapshot) { s.Budget.DailyLeft = 0 }, "quota"},
		{"missing usage", func(s *Snapshot) { s.Budget.MissingUsage = true }, "unknown"},
		{"keys", func(s *Snapshot) { s.Offers[0].Request.Delivery.UsedKeys = capturebudget.MaxKeys }, "key_limit"},
		{"reserved", func(s *Snapshot) { s.Offers[0].Request.MinimumMS = 21001 }, "insufficient_capture_window"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			s, p := scenario()
			s.Offers = s.Offers[:1]
			tt.edit(&s)
			d := Next(s, p)
			if d.Source != "" || len(d.Assessments) != 1 || d.Assessments[0].State != tt.reason {
				t.Fatal(d)
			}
		})
	}
}

func TestNextProtectsFirstTurnsAndActiveClaims(t *testing.T) {
	s, p := scenario()
	record(&s, "x", 9*time.Second)
	s.Offers[2].Request.Delivery.Seq = 2
	s.Offers[1].Permitted = false
	if d := Next(s, p); d.Source != "instagram" {
		t.Fatal(d)
	}
	s.Offers[0].Pacing = batchbehavior.Decision{Reason: "temporary_backoff", NotBefore: s.Now.Add(time.Second)}
	if d := Next(s, p); d.Source != "" || d.Reason != "protect_first_opportunity" {
		t.Fatal(d)
	}
	s.Offers[0].Pacing.NotBefore = s.Now.Add(10 * time.Second)
	if d := Next(s, p); d.Source != "x" || d.Reason != "fits_gap" {
		t.Fatal(d)
	}
	s.Budget.Commands[0].End = time.Time{}
	if d := Next(s, p); d.Source != "" || d.Reason != "capture_active" {
		t.Fatal(d)
	}
}

func TestNextRejectsExpiredHintsAndIncompleteSnapshots(t *testing.T) {
	s, p := scenario()
	s.Offers = s.Offers[:1]
	s.Offers[0].Pacing = batchbehavior.Decision{Reason: "temporary_backoff", NotBefore: s.Now.Add(2 * time.Minute)}
	if d := Next(s, p); d.Source != "" || !d.RecheckAt.IsZero() || d.Assessments[0].State != "deadline" {
		t.Fatal(d)
	}
	s.Offers = append(s.Offers, s.Offers[0])
	if d := Next(s, p); d.Reason != "invalid_offers" || d.Source != "" {
		t.Fatal(d)
	}
	s.Now = s.Budget.Start.Add(95 * time.Second)
	if d := Next(s, p); d.Reason != "deadline" {
		t.Fatal(d)
	}
	s.Now = s.Budget.Start.Add(-time.Second)
	if d := Next(s, p); d.Reason != "invalid_snapshot" {
		t.Fatal(d)
	}
	s.Now = s.Budget.Start
	s.Budget.Commands = []capturebudget.Command{{Source: "x", Claimed: s.Now, End: s.Now.Add(time.Second)}}
	if d := Next(s, p); d.Reason != "invalid_snapshot" {
		t.Fatal(d)
	}
}

func TestNextFitsShortWorkWithoutSkippingAnUnknownFirstTurn(t *testing.T) {
	s, p := scenario()
	s.Budget.Sources = []string{"linkedin", "instagram", "x"}
	s.Offers[2].Pacing = batchbehavior.Decision{Reason: "capture_spacing", NotBefore: s.Now.Add(8 * time.Second)}
	if d := Next(s, p); d.Source != "instagram" || d.Reason != "fits_gap" {
		t.Fatal(d)
	}
	delete(p, "linkedin")
	if d := Next(s, p); d.Source != "linkedin" || d.Reason != "history_fallback" {
		t.Fatal(d)
	}
}

func TestNextAdjustsToChangedSupply(t *testing.T) {
	s, p := scenario()
	if d := Next(s, p); d.Source != "linkedin" {
		t.Fatal(d)
	}
	// Keep source order and permissions fixed but change the historical
	// provider workload. The source with the long tail should go first.
	ig := p["instagram"]
	ig.WithCandidates = ig.Completed
	ig.Evaluation = Timing{Count: ig.Completed, MedianMS: 35000, P90MS: 40000}
	p["instagram"] = ig
	if d := Next(s, p); d.Source != "instagram" {
		t.Fatal(d)
	}
}
