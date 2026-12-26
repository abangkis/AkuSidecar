package personalvalue

import "time"

type Disclosure struct {
	Grant
	Task, Destination, Dimension string
}

// ModelContext returns counts for one pre-authorized dimension. It cannot
// serialize evidence text, identities, or send a request.
type ModelContext struct{ Support, Oppose int }

func (p Profile) Summary(a Access, d Disclosure, allow map[Disclosure]bool, sensitive map[string]bool, now time.Time) (ModelContext, bool) {
	var out ModelContext
	if !allow[d] || d.Dimension == "" || sensitive == nil || d.Task != "explain" && d.Task != "discover" || d.Destination != "local" && d.Destination != "cloud" {
		return out, false
	}
	seen := map[string]bool{}
	for _, e := range p.Authorized(a, now) {
		private, classified := sensitive[e.ID]
		if !classified || private || e.Dimension != d.Dimension || d.Grant != (Grant{e.Kind, e.Scope, e.Source}) || seen[e.Item] {
			continue
		}
		switch e.Value {
		case "valuable", "discovery":
			out.Support++
		case "not-useful":
			out.Oppose++
		default:
			continue
		}
		seen[e.Item] = true
	}
	return out, out.Support+out.Oppose > 0
}
