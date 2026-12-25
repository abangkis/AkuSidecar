package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

type DiscoveryAnalysis struct {
	Query         domain.DiscoveryQuery `json:"query"`
	Question      string                `json:"question"`
	Provider      string                `json:"provider"`
	AllowAnalysis bool                  `json:"allowAnalysis"`
	Reviewed      []domain.TopicHit     `json:"reviewed"`
	Positions     []int                 `json:"positions,omitempty"`
}

type DiscoveryFinding struct {
	Text       string `json:"text"`
	Assessment string `json:"assessment"`
	References []int  `json:"references"`
}

// No durable topic, model input history or full Memory text is needed for a preview.
func (e *Engine) AnalyzeDiscovery(ctx context.Context, in DiscoveryAnalysis) ([]DiscoveryFinding, error) {
	if !in.AllowAnalysis || e.topics == nil || e.provider == nil || in.Provider == "" || in.Provider != e.ProviderName() ||
		len(in.Reviewed) == 0 || len(in.Reviewed) > 12 || len(in.Question) > 3000 || strings.TrimSpace(in.Question) == "" {
		return nil, errors.New("review local sources and provider first")
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	positions := in.Positions
	if positions == nil {
		// Older clients always reviewed the leading rows in order.
		for i := range in.Reviewed {
			positions = append(positions, i+1)
		}
	}
	if len(positions) != len(in.Reviewed) {
		return nil, errors.New("review evidence positions")
	}
	validate := func() ([]domain.MemoryItem, error) {
		hits, err := e.Discover(ctx, in.Query)
		if err != nil {
			return nil, err
		}
		var items []domain.MemoryItem
		seen := make(map[int]bool)
		for j, review := range in.Reviewed {
			i := positions[j] - 1
			if i < 0 || i >= len(hits) || seen[i] || hits[i].Ref != review.Ref || hits[i].Title != review.Title || hits[i].Source != review.Source {
				return nil, errors.New("evidence changed")
			}
			seen[i] = true
			items = append(items, domain.MemoryItem{ID: fmt.Sprint(i + 1), Title: hits[i].Title, Source: hits[i].Source})
		}
		return items, nil
	}
	items, err := validate()
	if err != nil {
		return nil, err
	}
	settings, err := e.store.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	scope := domain.LivingTopic{Name: "Temporary investigation", Description: in.Question}
	answer, usage, duration, err := e.topics.ResolveWithProfile(ctx, scope, items, nil, settings.ReasoningEvaluationProfile)
	report := func(outcome string, findings int) {
		operational.Report(e.logger, "living_topic_discovery", "analysis", outcome, operational.Fields{
			"reviewed": len(items), "claims": max(answer.SubmittedClaims, len(answer.Claims)),
			"validated": len(answer.Claims), "findings": findings,
		})
	}
	e.recordLivingTopicModelInvocation("living_topic_understanding", "preview", settings.ReasoningEvaluationProfile, usage, duration, err)
	if err != nil {
		switch {
		case answer.InvalidCitation:
			report("invalid_citation", 0)
		case answer.UnsupportedCentral:
			report("unsupported_central_claim", 0)
		case errors.Is(err, context.DeadlineExceeded):
			report("timeout", 0)
		case errors.Is(err, context.Canceled):
			report("cancelled", 0)
		default:
			report("resolver_error", 0)
		}
		return nil, err
	}
	if _, err = validate(); err != nil {
		report("revalidation_failed", 0)
		return nil, err
	}
	out := []DiscoveryFinding{}
	for _, claim := range answer.Claims {
		finding := DiscoveryFinding{Text: claim.Text, Assessment: claim.Assessment}
		for i, item := range items {
			for _, id := range claim.EvidenceIDs {
				if id == item.ID {
					finding.References = append(finding.References, positions[i])
					break
				}
			}
		}
		if len(finding.References) > 0 && len(finding.References) == len(claim.EvidenceIDs) {
			out = append(out, finding)
		}
	}
	report(discoveryOutcome(answer, len(out)), len(out))
	return out, nil
}

func discoveryOutcome(answer domain.LivingTopicSnapshotResult, findings int) string {
	switch {
	case findings > 0 && findings < len(answer.Claims):
		return "partial_citations"
	case findings > 0:
		return "findings_ready"
	case len(answer.Claims) > 0:
		return "invalid_citation"
	case answer.UnsupportedCentral:
		return "unsupported_central_claim"
	case answer.Status == "insufficient_evidence":
		return "insufficient_evidence"
	default:
		return "no_claims"
	}
}
