package personalvalue

import (
	"errors"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"slices"
	"strings"
	"time"
)

type Feedback struct{ Action, ID, Item, Value, Reason, Note, Topic string }

const promotionalDimension = "quality:promotional"

// ApplyFeedback receives item identity and time from the local host.
// Free text is private and never becomes a standing instruction.
func (p *Profile) ApplyFeedback(f Feedback, c Candidate, a Access, at time.Time) error {
	invalid := errors.New("invalid feedback action")
	if f.Item != c.EvidenceKey || f.ID == "" || len(f.ID) > 128 || len(f.Note) > 2048 || len(f.Reason) > 100 || len(f.Topic) > 256 {
		return invalid
	}
	if p.Undone[f.ID] {
		if f.Action == "undo" {
			return nil
		}
		return invalid
	}
	idx := slices.IndexFunc(p.Events, func(e Event) bool { return e.ID == f.ID })
	if f.Action == "undo" {
		if idx >= 0 {
			old := p.Events[idx]
			if old.Item != f.Item || old.Kind != "feedback" || old.Source != c.Source {
				return invalid
			}
			p.Events = slices.Delete(p.Events, idx, idx+1)
		}
		if p.Undone == nil {
			p.Undone = map[string]bool{}
		}
		p.Undone[f.ID] = true
		return nil
	}
	if idx >= 0 {
		old := p.Events[idx]
		if old.Item != f.Item || old.Kind != "feedback" || old.Source != c.Source {
			return invalid
		}
		if old.Value != f.Value || !a.allows(old) {
			return invalid
		}
		if f.Action == "record" {
			return nil
		}
		if f.Action != "refine" {
			return invalid
		}
		old.Dimension = ""
		old.Note = strings.TrimSpace(f.Note)
		old.Reason = f.Reason
		if old.Value == "not-useful" && old.Reason == "Too promotional" {
			old.Dimension = promotionalDimension
		}
		// Only an explicit topic choice may extend a positive judgment to other items.
		if f.Topic != "" {
			if !slices.Contains(c.TopicTags, f.Topic) || domain.TopicKey(f.Topic) == "" || old.Value == "not-useful" {
				return invalid
			}
			prefix := "utility:"
			if old.Value == "discovery" {
				prefix = "discovery:"
			}
			old.Dimension = prefix + domain.TopicKey(f.Topic)
		}
		p.Events[idx] = old
		return nil
	}
	if f.Action != "record" || !slices.Contains([]string{"valuable", "discovery", "not-useful"}, f.Value) {
		return invalid
	}
	e := Event{ID: f.ID, Item: f.Item, Kind: "feedback", At: at, Origin: "personal-value", Source: c.Source, Value: f.Value}
	if !p.Record(e, a, at) {
		return invalid
	}
	return nil
}
