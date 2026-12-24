package sharedevidence

import (
	"errors"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/recommendation/experimental"
	"github.com/abangkis/AkuSidecar/internal/selection"
	"time"
)

// Signals is a local projection. Only the authoritative store can grant
// collection ownership. Topic judgments are scoped to one topic.
type Signals struct {
	Preference                   string
	Known, Saved, Kept, Excluded bool
	Topics                       map[string]string
}

func (s *Signals) Apply(action, topic string) error {
	switch action {
	case "more", "less":
		s.Preference = action
	case "clear_preference":
		s.Preference = ""
	case "read_later":
		s.Saved = true
	case "keep":
		if !s.Saved && !s.Kept {
			return errors.New("requires saved item")
		}
		s.Kept = true
		s.Saved = false
	case "done":
		s.Saved = false
	case "release":
		s.Kept = false
	case "known":
		s.Known = true
	case "unknown":
		s.Known = false
	case "exclude":
		s.Excluded = true
	case "restore":
		s.Excluded = false
	case "topic_include", "topic_exclude", "topic_clear":
		if topic == "" {
			return errors.New("missing topic")
		}
		if s.Topics == nil {
			s.Topics = map[string]string{}
		}
		if action == "topic_clear" {
			delete(s.Topics, topic)
		} else {
			s.Topics[topic] = action
		}
	default:
		return errors.New("unknown action")
	}
	return nil
}
func (s Signals) AllowsTopic(id string) bool {
	return id != "" && !s.Excluded && s.Topics[id] != "topic_exclude"
}

// Use New's existing learned profile and authoritative lock semantics. Never
// manufacture preference training events from ownership or topic judgments.
func Rank(model experimental.Model, source domain.Source, items []domain.CandidateAssessment, options selection.Options, rules domain.ReaderRules, signals map[Key]Signals, at time.Time) ([]recommendation.Proposal, error) {
	if err := rules.Validate(); err != nil {
		return nil, err
	}
	blocked := map[string]bool{}
	for k, v := range options.ExcludedEvidence {
		blocked[k] = v
	}
	for _, item := range items {
		if signals[Key{source, item.EvidenceKey}].Excluded {
			blocked[item.EvidenceKey] = true
		}
	}
	options.ExcludedEvidence = blocked
	return model.AssessLocal(items, options, rules.ForRanking(source, at)), nil
}
