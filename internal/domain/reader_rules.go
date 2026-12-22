package domain

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ReaderRules are private, explicit instructions for local New ranking only.
// They are never part of Settings, provider inputs, feedback or capture grants.
type ReaderRules struct {
	Revision string       `json:"revision"`
	Rules    []ReaderRule `json:"rules"`
}

type ReaderRule struct {
	Topic     string     `json:"topic"`
	Source    Source     `json:"source"`
	Layer     string     `json:"layer"`
	Direction string     `json:"direction"`
	Familiar  bool       `json:"familiar"`
	Locked    bool       `json:"locked"`
	Enabled   bool       `json:"enabled"`
	Until     *time.Time `json:"until"`
}

func TopicKey(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

func (p ReaderRules) Validate() error {
	invalid := errors.New("check topic, source, scope and expiration of local rules")
	if p.Rules == nil || len(p.Rules) > 64 {
		return invalid
	}
	seen := map[string]bool{}
	for _, r := range p.Rules {
		topic := TopicKey(r.Topic)
		key := string(r.Source) + "\x00" + topic
		if topic == "" || utf8.RuneCountInString(r.Topic) > 80 || strings.IndexFunc(r.Topic, unicode.IsControl) >= 0 || seen[key] {
			return invalid
		}
		seen[key] = true
		switch r.Source {
		case "all", SourceLinkedIn, SourceInstagram, SourceX:
		default:
			return invalid
		}
		switch r.Layer {
		case "durable":
		case "project", "temporary":
			if r.Until == nil {
				return invalid
			}
		default:
			return invalid
		}
		switch r.Direction {
		case "more", "less", "neutral":
		default:
			return invalid
		}
	}
	return nil
}

// Only an authorized local ranking can receive the active subset. Other
// destinations and context inputs have no supported permission here.
func (p ReaderRules) ForRanking(source Source, now time.Time) map[string]ReaderRule {
	if source != SourceX && source != SourceLinkedIn && source != SourceInstagram {
		return nil
	}
	var out map[string]ReaderRule
	for _, r := range p.Rules {
		if r.Until != nil && !now.Before(*r.Until) || r.Source != "all" && r.Source != source {
			continue
		}
		if out == nil {
			out = make(map[string]ReaderRule)
		}
		k := TopicKey(r.Topic)
		if prev, ok := out[k]; !ok || prev.Source == "all" {
			out[k] = r
		}
	}
	// A paused source override also blocks a broader all-source grant.
	for k, r := range out {
		if !r.Enabled {
			delete(out, k)
		}
	}
	return out
}
