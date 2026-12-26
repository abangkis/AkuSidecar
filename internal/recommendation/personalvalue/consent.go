package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"time"
)

type Grant struct {
	Kind, Scope string
	Source      domain.Source
}
type Access struct {
	Learn  map[Grant]time.Time
	Denied map[Grant]bool
}

func (a Access) allows(e Event) bool {
	g := Grant{e.Kind, e.Scope, e.Source}
	if a.Denied[g] {
		return false
	}
	switch e.Kind {
	case "feedback":
		return true
	case "library", "topic":
		if e.Scope == "" {
			return false
		}
	case "investigate", "read-later", "open", "expand", "read", "dwell":
	default:
		return false
	}
	from, ok := a.Learn[g]
	return ok && !from.IsZero() && e.At.After(from)
}

// Recheck at read time. Never project a cached profile across permission changes.
func (p Profile) Authorized(a Access, now time.Time) []Event {
	var out []Event
	seen := map[string]bool{}
	for _, e := range p.Events {
		if !seen[e.ID] && p.accepts(e, now) && a.allows(e) && p.visible(e, now) {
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
