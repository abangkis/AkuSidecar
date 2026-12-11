// Package resourcelifecycle validates evidence of reuse or resumption of an owned resource.
package resourcelifecycle

import (
	"encoding/json"
	"regexp"
)

var uuidV4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func ValidID(id string) bool { return uuidV4.MatchString(id) }

type Evidence struct {
	State      string `json:"state"`
	ID         string `json:"id"`
	PreviousID string `json:"previousId"`
}

// Parse accepts a bounded JSON observation. Its zero value means unknown.
func Parse(raw json.RawMessage) Evidence {
	var evidence Evidence
	if len(raw) > 256 || json.Unmarshal(raw, &evidence) != nil || !evidence.Valid() {
		return Evidence{}
	}
	return evidence
}

func (e Evidence) Valid() bool {
	if !ValidID(e.ID) {
		return false
	}
	switch e.State {
	case "warm_reuse":
		return e.PreviousID == ""
	case "cold_resume":
		return e.PreviousID != e.ID && ValidID(e.PreviousID)
	}
	return false
}
