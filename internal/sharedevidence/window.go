package sharedevidence

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"sort"
	"time"
)

const MaxActive = 30
const MaxHistory = 20

type Member struct {
	Evidence  Evidence
	Protected bool
}
type Change struct {
	Key                     Key
	Revision, Delta, Reason string
	At, Until               time.Time
}
type Status struct {
	Active, Protected       int
	LastEvidence, LastCheck time.Time
	Reason                  string
}
type Window struct {
	active    map[Key]Member
	history   []Change
	forgotten map[Key]bool
	last      time.Time
	reason    string
}

func (w *Window) prune(at time.Time) {
	for k, m := range w.active {
		if !m.Evidence.valid(at) {
			delete(w.active, k)
		}
	}
	h := w.history[:0]
	for _, c := range w.history {
		if at.Before(c.Until) {
			h = append(h, c)
		}
	}
	clear(w.history[len(h):])
	w.history = h
}
func (w *Window) remember(e Evidence, why string, at time.Time) {
	until := at.Add(30 * 24 * time.Hour)
	if e.Expires.Before(until) {
		until = e.Expires
	}
	if len(w.history) >= MaxHistory {
		copy(w.history, w.history[1:])
		w.history = w.history[:MaxHistory-1]
	}
	w.history = append(w.history, Change{e.Key, e.Revision, e.Delta, why, at, until})
}
func (w *Window) Withdraw(k Key, permanent bool) {
	delete(w.active, k)
	h := w.history[:0]
	for _, c := range w.history {
		if c.Key != k {
			h = append(h, c)
		}
	}
	clear(w.history[len(h):])
	w.history = h
	if permanent {
		if w.forgotten == nil {
			w.forgotten = map[Key]bool{}
		}
		w.forgotten[k] = true
	}
	w.reason = "withdrawn"
}

// A window belongs to one topic and one serial owner. No Library mutations.
// The caller must refresh permissions before every read or insertion.
func (w *Window) Offer(e Evidence, m domain.LivingTopicMembership, allowed bool, at time.Time) string {
	// A late revocation still overrides a more recent observation.
	if !allowed {
		w.Withdraw(e.Key, false)
		w.reason = "permission_denied"
		return w.reason
	}
	if at.Before(w.last) {
		return "out_of_order"
	}
	w.last = at
	w.prune(at)
	if w.active == nil {
		w.active = map[Key]Member{}
	}
	switch {
	case w.forgotten[e.Key]:
		w.reason = "forgotten"
		return w.reason
	case !e.valid(at):
		if !at.Before(e.Expires) {
			if v, ok := w.active[e.Key]; ok && v.Evidence.Revision == e.Revision {
				w.Withdraw(e.Key, false)
			}
		}
		w.reason = "stale"
		return w.reason
	}
	protect := m.Origin != "automatic"
	if prior, ok := w.active[e.Key]; ok {
		if prior.Evidence.Observed.After(e.Observed) {
			w.reason = "older_revision"
			return w.reason
		}
		protect = protect || prior.Protected
		if Relationship(prior.Evidence, e) == "same_revision" {
			prior.Protected = protect
			if e.Expires.Before(prior.Evidence.Expires) {
				prior.Evidence.Expires = e.Expires
				for i, c := range w.history {
					if c.Key == e.Key && c.Until.After(e.Expires) {
						w.history[i].Until = e.Expires
					}
				}
			}
			w.active[e.Key] = prior
			w.reason = "unchanged"
			return w.reason
		}
		w.Withdraw(e.Key, false)
		w.reason = "corrected"
	} else {
		if !protect {
			for _, v := range w.active {
				if Relationship(v.Evidence, e) == "repost" {
					w.reason = "repost"
					return w.reason
				}
			}
		}
		w.reason = "added"
		if len(w.active) >= MaxActive {
			var oldest *Evidence
			for _, v := range w.active {
				if !v.Protected && (oldest == nil || earlier(v.Evidence, *oldest)) {
					copy := v.Evidence
					oldest = &copy
				}
			}
			if oldest == nil {
				w.reason = "all_protected"
				return w.reason
			}
			if !protect && !e.Observed.After(oldest.Observed) {
				w.reason = "older_than_window"
				return w.reason
			}
			delete(w.active, oldest.Key)
			w.remember(*oldest, "rotated", at)
			w.reason = "rotated"
		}
	}
	w.active[e.Key] = Member{e.clone(), protect}
	w.remember(e, w.reason, at)
	return w.reason
}
func earlier(a, b Evidence) bool {
	if !a.Observed.Equal(b.Observed) {
		return a.Observed.Before(b.Observed)
	}
	if a.Key.Source != b.Key.Source {
		return a.Key.Source < b.Key.Source
	}
	return a.Key.Evidence < b.Key.Evidence
}
func (w *Window) Snapshot(at time.Time) (Status, []Member, []Change) {
	w.prune(at)
	s := Status{Active: len(w.active), LastCheck: w.last, Reason: w.reason}
	var out []Member
	for _, m := range w.active {
		if m.Protected {
			s.Protected++
		}
		if m.Evidence.Observed.After(s.LastEvidence) {
			s.LastEvidence = m.Evidence.Observed
		}
		m.Evidence = m.Evidence.clone()
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return earlier(out[i].Evidence, out[j].Evidence) })
	return s, out, append([]Change(nil), w.history...)
}
