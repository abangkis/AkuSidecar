package captureschedule

import (
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/batchbehavior"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestShadowGuardsOnlyPromotions(t *testing.T) {
	for _, tc := range []struct {
		name                string
		first, follow, peak int64
		keys                int
		want                string
	}{
		{"exact fit", 15000, 6000, 21000, 8, "overlap"},
		{"long chain", 11000, 4100, 22000, 5, "protect_cumulative_grant"},
		{"different long runs", 16460, 5882, 19350, 5, "protect_cumulative_grant"},
		{"key shortage", 10000, 5000, 17000, 9, "protect_cumulative_grant"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, p := scenario()
			li := p[domain.SourceLinkedIn]
			li.PeakFirstMS, li.PeakFollowUpMS, li.PeakBrowserMS, li.PeakKeys = tc.first, tc.follow, tc.peak, tc.keys
			p[domain.SourceLinkedIn] = li
			a := Compare(s, p)
			if a.Reason != tc.want || a.GrantMS != 21000 || a.GrantKeys != 8 || a.Proposed != "linkedin" || a.Configured != "instagram" {
				t.Fatal(a)
			}
			if (a.Recommended == "linkedin") != (tc.want == "overlap") || a.Recommended == "" {
				t.Fatal(a)
			}
			if Next(s, p).Source != "linkedin" || len(s.Budget.Commands) > 0 {
				t.Fatal("mutated D2 or ledger")
			}
		})
	}
}
func TestShadowInstagramSignalUsesCompatibleReadyHistoryOnly(t *testing.T) {
	s, p := scenario()
	src := domain.SourceInstagram
	now := s.Now
	base := p[src]
	var samples []Observation
	for i := 1; i <= 10; i++ {
		samples = append(samples, Observation{Completed: now.Add(-time.Duration(i) * time.Minute), Ready: true, FirstMS: 4000, Version: base.Version})
	}
	samples[0].Candidates = 1
	samples[0].Keys = 3
	samples[0].FollowUpMS = []int64{4500, 5100}
	samples[1].Ready = false
	samples[2].Failed = true
	samples = append(samples, Observation{Completed: now, FirstMS: 99999, Keys: 99, Candidates: 1, Ready: true, Version: base.Version})
	p[src] = Summarize(src, base.Version, now, samples)
	a := Compare(s, p)
	if a.Instagram != "recovering" || a.Recommended != "instagram" || a.Proposed != "linkedin" || a.Reason != "protect_instagram_recovery" {
		t.Fatal(a)
	}
	if q := p[src]; q.PeakBrowserMS != 13600 || q.PeakFollowUpMS != 5100 || q.PeakKeys != 3 || q.Ready != 8 {
		t.Fatal(q)
	}
	// An older adapter cannot supply the four required dry runs.
	samples[4].Version = "old"
	p[src] = Summarize(src, base.Version, now, samples)
	if Compare(s, p).Reason != "history_fallback" {
		t.Fatal(p[src])
	}
}
func TestInstagramRecoveryReleasesAfterDryRuns(t *testing.T) {
	for input, want := range map[string]string{
		"1000": "unknown", "10000": "recovering", "0010000": "recovering", "00010000": "dry",
		"11010000": "recovering", "11111111": "productive", "00000": "dry",
	} {
		p := Profile{Ready: len(input)}
		for i, v := range input {
			p.InstagramProductive[i] = v == '1'
		}
		if got := instagramChange(p); got != want {
			t.Errorf("%s: %s", input, got)
		}
	}
}
func TestShadowCannotReviveBlockedSource(t *testing.T) {
	s, p := scenario()
	ig := p[domain.SourceInstagram]
	ig.InstagramProductive[0] = true
	p[domain.SourceInstagram] = ig
	s.Offers[0].Permitted = false
	if d := Compare(s, p); d.Recommended != "linkedin" || d.Instagram != "unknown" {
		t.Fatal(d)
	}
	s.Offers[1].Permitted = false
	s.Offers[2].Pacing = batchbehavior.Decision{Reason: "capture_spacing", NotBefore: s.Now.Add(time.Second)}
	if d := Compare(s, p); d.Recommended != "" || d.Reason != "wait_for_pacing" {
		t.Fatal(d)
	}
	s.Budget.AutomaticLeft = 0
	if d := Compare(s, p); d.Recommended != "" {
		t.Fatal(d)
	}
}
