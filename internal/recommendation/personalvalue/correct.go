package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"math"
	"slices"
	"strings"
	"time"
)

type Correction struct {
	Aspect    Aspect
	Action    string
	Score     float64
	At, Until time.Time
}

func aspectOf(e Event) Aspect {
	if e.Kind == "feedback" && e.Dimension == "" {
		return Aspect{"item:" + e.Item, e.Source}
	}
	k := Aspect{domain.TopicKey(e.Dimension), e.Source}
	if strings.HasPrefix(k.Dimension, "interest:") {
		k.Source = "all"
	}
	return k
}
func (p Profile) visible(e Event, now time.Time) bool {
	// Refining a judgment must not bypass controls on the original post.
	k := aspectOf(e)
	item := Aspect{"item:" + e.Item, e.Source}
	for _, c := range p.Corrections {
		if now.Before(c.At) || (k != c.Aspect && !(e.Kind == "feedback" && item == c.Aspect)) {
			continue
		}
		switch c.Action {
		case "forget":
			if !e.At.After(c.At) {
				return false
			}
		case "pause", "correct", "lock":
			if c.Until.IsZero() || now.Before(c.Until) {
				return false
			}
		case "temporary":
			if !now.Before(c.Until) && !e.At.After(c.Until) {
				return false
			}
		}
	}
	return true
}

// Confirmed controls belong to the reader. Keep forget boundaries when
// changing a control so replay cannot silently restore an old inference.
func (p *Profile) Correct(c Correction, confirmed bool) bool {
	if !confirmed || c.At.Before(p.Start) || c.Aspect.Dimension == "" || math.IsNaN(c.Score) || math.Abs(c.Score) > 1 {
		return false
	}
	if !c.Until.IsZero() && !c.Until.After(c.At) {
		return false
	}
	if !slices.Contains([]string{"temporary", "pause", "resume", "forget", "correct", "lock", "unlock"}, c.Action) || c.Action == "temporary" && c.Until.IsZero() {
		return false
	}
	for _, v := range p.Corrections {
		if v.Aspect != c.Aspect {
			continue
		}
		if v.At.After(c.At) {
			return false
		}
		if v.Action == "lock" && (v.Until.IsZero() || c.At.Before(v.Until)) && (c.Action == "correct" || c.Action == "temporary") {
			return false
		}
	}
	p.Corrections = slices.DeleteFunc(p.Corrections, func(old Correction) bool {
		if old.Aspect != c.Aspect || old.Action == "forget" {
			return false
		}
		// Pause affects inference only. A standing instruction has a separate lifetime.
		if old.Action == "lock" {
			return c.Action == "unlock" || c.Action == "lock"
		}
		switch c.Action {
		case "pause", "resume":
			return old.Action == "pause"
		case "unlock":
			return false
		default:
			return old.Action != "pause"
		}
	})
	if c.Action != "resume" && c.Action != "unlock" {
		p.Corrections = append(p.Corrections, c)
	}
	if c.Action == "forget" {
		p.Events = slices.DeleteFunc(p.Events, func(e Event) bool { return aspectOf(e) == c.Aspect && !e.At.After(c.At) })
	}
	return true
}
func (p *Profile) Reset(at time.Time, confirmed bool) {
	if !confirmed || !at.After(p.Start) {
		return
	}
	keep := slices.DeleteFunc(slices.Clone(p.Corrections), func(c Correction) bool { return c.Action != "lock" })
	*p = Fresh(at)
	p.Corrections = keep
}
