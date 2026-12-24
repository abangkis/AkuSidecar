package sharedevidence

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"strings"
	"unicode"
)

type Route string

const (
	Match  Route = "match"
	Skip   Route = "skip"
	Review Route = "review"
)

type Criteria struct {
	Names, Context, Adjacent []string
	// Set only from authorized, time-valid resolver links to current members.
	Events map[string]bool
}

func tokens(s string) string {
	return " " + strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ") + " "
}
func contains(text string, values []string) bool {
	for _, v := range values {
		if key := tokens(v); key != "  " && strings.Contains(text, key) {
			return true
		}
	}
	return false
}

// Simulate is an offline proposal only. Review means reuse the recorded
// outcome in replay, never dispatch an external request.
func (c Criteria) Simulate(e Evidence, i domain.ReasonedItem, conservative bool) Route {
	if i.EvidenceKey != "" && e.Key.Evidence != i.EvidenceKey || i.Source != "" && e.Key.Source != i.Source {
		return Review
	}
	if !e.Uncertain && e.EventID != "" && c.Events[e.EventID] {
		switch e.Relation {
		case "duplicate_report":
			return Skip
		case "material_update", "new_consequence":
			return Match
		}
	}
	if !(e.Strength >= .35) || len(e.Tags) == 0 || strings.TrimSpace(i.WhatChanged) == "" || len(c.Names) == 0 {
		return Review
	}
	text := tokens(strings.Join(e.Tags, " ") + " " + i.WhatChanged + " " + i.WhyItMatters)
	name := contains(text, c.Names)
	context := contains(text, c.Context)
	if name && context && e.Strength >= .6 {
		return Match
	}
	if name || context || contains(text, c.Adjacent) || conservative {
		return Review
	}
	return Skip
}
