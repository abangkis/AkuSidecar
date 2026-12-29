package captureschedule

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Shadow is diagnostic only. Actual captures and the D2 policy never read it.
type Shadow struct {
	Configured, Proposed, Recommended domain.Source
	Reason                            string
	GrantMS, DemandMS                 int64
	GrantKeys, DemandKeys             int
	Instagram                         string
}

// Compare retains the first eligible source if advancing another first turn
// would restrict its cumulative grant. Do not replace a pacing wait, a denial,
// or a continuation with a synthetic first turn.
func Compare(s Snapshot, profiles map[domain.Source]Profile) Shadow {
	d := Next(s, profiles)
	out := Shadow{Proposed: d.Source, Recommended: d.Source, Reason: d.Reason, Instagram: "unknown"}
	if d.Source == "" {
		return out
	}
	var selected Assessment
	for _, a := range d.Assessments {
		if a.State != "eligible" || a.Seq != 1 {
			continue
		}
		if out.Configured == "" {
			out.Configured = a.Source
		}
		if a.Source == d.Source {
			selected = a
		}
		if a.Source == domain.SourceInstagram && a.History == "ready" {
			out.Instagram = instagramChange(profiles[a.Source])
		}
	}
	if selected.Source == "" || d.Source == out.Configured {
		return out
	}
	p := profiles[d.Source]
	// The high-water mark protects rare long chains. Also cover a long
	// first frame paired with the longest continuation from another run.
	out.DemandMS = max(p.PeakBrowserMS, p.PeakFirstMS+p.PeakFollowUpMS)
	out.DemandKeys = p.PeakKeys
	for _, o := range s.Offers {
		if o.Request.Source != string(d.Source) {
			continue
		}
		claim, err := s.Budget.Claim(o.Request, s.Now)
		if err != nil || claim.Reason != "fits" {
			out.Recommended = ""
			out.Reason = "invalid_projection"
			return out
		}
		out.GrantMS = claim.GrantMS
		out.GrantKeys = claim.GrantKeys
		break
	}
	switch {
	case out.DemandMS > out.GrantMS || out.DemandKeys > out.GrantKeys:
		out.Recommended = out.Configured
		out.Reason = "protect_cumulative_grant"
	case out.Configured == domain.SourceInstagram && out.Instagram == "recovering":
		out.Recommended = out.Configured
		out.Reason = "protect_instagram_recovery"
	}
	return out
}

// A single yield after four dry ready runs protects the next three turns.
// A sustained rise (2 of 3 vs at most 1 of 5) also counts as recovery.
// These thresholds are for shadow measurement only.
func instagramChange(p Profile) string {
	v := p.InstagramProductive[:min(p.Ready, len(p.InstagramProductive))]
	if len(v) < 5 {
		return "unknown"
	}
	hits := func(seq []bool) int {
		n := 0
		for _, hit := range seq {
			if hit {
				n++
			}
		}
		return n
	}
	for i := 0; i < 3 && i+5 <= len(v); i++ {
		if v[i] && hits(v[i+1:i+5]) == 0 {
			return "recovering"
		}
	}
	if len(v) == 8 && hits(v[:3]) >= 2 && hits(v[3:]) <= 1 {
		return "recovering"
	}
	if hits(v[:3]) == 0 {
		return "dry"
	}
	return "productive"
}
