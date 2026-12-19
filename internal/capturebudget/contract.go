package capturebudget

import (
	"encoding/json"
	"errors"
	"time"
)

const Version = 2

// Decode reads a typed field from an in-memory or JSON-backed command.
// Callers must still validate binding and remaining capacity.
func Decode[T Grant | Frame | Delivery](value any, target *T) bool {
	if value == nil {
		return false
	}
	raw, err := json.Marshal(value)
	return err == nil && json.Unmarshal(raw, target) == nil
}

// Grant is cumulative for one source run. The queued offer is only a ceiling.
// Only the host issues IDs and binds a grant to a command and browser lease.
type Grant struct {
	Version  int    `json:"version"`
	ID       string `json:"grantId"`
	Source   string `json:"source"`
	Deadline int64  `json:"deadlineMs"`
	Browser  int64  `json:"browserMs"`
	Keys     int    `json:"maxKeys"`
}

func Offer(id, source string, start time.Time) Grant {
	return Grant{Version: Version, ID: id, Source: source, Deadline: start.UnixMilli() + DeadlineMS, Browser: BrowserMS, Keys: MaxKeys}
}

// Delivery carries host-owned counters. Identity and navigation evidence
// stays in the existing command and observation, outside budget accounting.
type Delivery struct {
	Seq      int   `json:"seq"`
	UsedMS   int64 `json:"usedMs"`
	UsedKeys int   `json:"usedKeys"`
	Final    bool  `json:"final"`
	Stream   bool  `json:"stream,omitempty"`
}

type Frame struct {
	Version int    `json:"version"`
	ID      string `json:"grantId"`
	Seq     int    `json:"seq"`
	Browser *int64 `json:"browserMs"`
	Stop    string `json:"stop"`
	Stream  bool   `json:"stream,omitempty"`
}

func (g Grant) validFor(source string) bool {
	return g.Version == Version && g.ID != "" && source != "" && g.Source == source && g.Deadline > 0 && g.Browser > 0 && g.Browser <= BrowserMS && g.Keys > 0 && g.Keys <= MaxKeys
}

// ValidateFrame binds a result to the expected delivery. Overruns are charged
// at settlement. A frame never authorizes another command by itself.
func (g Grant) ValidateFrame(source string, d Delivery, f Frame) error {
	if !g.validFor(source) || f.Version != Version || f.ID != g.ID || d.Seq < 1 || f.Seq != d.Seq ||
		(d.Seq > 1 && d.Stream != f.Stream) || d.UsedMS < 0 || d.UsedKeys < 0 || f.Browser == nil || *f.Browser < d.UsedMS {
		return errors.New("invalid adapter delivery binding")
	}
	switch f.Stop {
	case "progress":
		if d.Final {
			return errors.New("progress after final delivery")
		}
	case "complete", "no_gain", "exhausted":
	default:
		return errors.New("invalid adapter delivery stop")
	}
	return nil
}
