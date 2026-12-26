package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"strings"
	"time"
)

type Grant struct {
	Kind, Scope string
	Source      domain.Source
}
type permission struct {
	enabled bool
	changed time.Time
}
type Access struct{ grants map[Grant]permission }

// SetLearning uses the host's confirmation time, never an evidence timestamp.
// A denial supersedes a simultaneous grant. Retrying a grant keeps its boundary.
func (a *Access) SetLearning(g Grant, enabled bool, at time.Time) bool {
	if at.IsZero() || g.Source == "" {
		return false
	}
	switch g.Kind {
	case "library", "topic":
		if strings.TrimSpace(g.Scope) == "" {
			return false
		}
	case "feedback", "investigate", "read-later", "open", "expand", "read", "dwell":
	default:
		return false
	}
	if old, ok := a.grants[g]; ok {
		if at.Before(old.changed) || at.Equal(old.changed) && enabled && !old.enabled {
			return false
		}
		if old.enabled == enabled && at.Equal(old.changed) {
			return true
		}
	}
	if a.grants == nil {
		a.grants = make(map[Grant]permission)
	}
	a.grants[g] = permission{enabled, at.UTC()}
	return true
}

func (a Access) allows(e Event) bool {
	g := Grant{e.Kind, e.Scope, e.Source}
	permission, ok := a.grants[g]
	if !ok {
		return e.Kind == "feedback"
	}
	return permission.enabled && e.At.After(permission.changed)
}

// Recheck at read time. Never project a cached profile across permission changes.
func (p Profile) Authorized(a Access, now time.Time) []Event {
	return p.accessible(a, now, false)
}

func (p Profile) accessible(a Access, now time.Time, includeExpired bool) []Event {
	var out []Event
	seen := map[string]bool{}
	for _, e := range p.Events {
		if !seen[e.ID] && p.accepts(e, now) && a.allows(e) && p.visible(e, now) && (includeExpired || !e.expired(now)) {
			out = append(out, e)
			seen[e.ID] = true
		}
	}
	return out
}
func (p *Profile) Record(e Event, a Access, now time.Time) bool {
	if !p.accepts(e, now) || !a.allows(e) {
		return false
	}
	for _, old := range p.Events {
		if old.ID == e.ID {
			return old == e
		}
	}
	p.Events = append(p.Events, e)
	return true
}
