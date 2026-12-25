package engine

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/livingtopics"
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
	Quote      string `json:"quote"`
	Check      string `json:"check"`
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
	validate := func() ([]livingtopics.PreviewEvidence, error) {
		hits, err := e.Discover(ctx, in.Query)
		if err != nil {
			return nil, err
		}
		var items []livingtopics.PreviewEvidence
		seen := make(map[int]bool)
		for j, review := range in.Reviewed {
			i := positions[j] - 1
			if i < 0 || i >= len(hits) || seen[i] || hits[i].Ref != review.Ref || hits[i].Title != review.Title || hits[i].Source != review.Source {
				return nil, errors.New("evidence changed")
			}
			seen[i] = true
			items = append(items, livingtopics.PreviewEvidence{Title: hits[i].Title, Platform: hits[i].Source})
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
	resolver, ok := e.topics.(livingtopics.Investigator)
	if !ok {
		return nil, errors.New("investigation unavailable")
	}
	answer, usage, duration, err := resolver.Investigate(ctx, in.Question, items, settings.ReasoningEvaluationProfile)
	report := func(outcome string, findings int) {
		operational.Report(e.logger, "living_topic_discovery", "analysis", outcome, operational.Fields{
			"reviewed": len(items), "claims": len(answer.Findings),
			"validated": findings, "findings": findings,
		})
	}
	e.recordLivingTopicModelInvocation("living_topic_understanding", "preview", settings.ReasoningEvaluationProfile, usage, duration, err)
	if err != nil {
		switch {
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
	for _, lead := range answer.Findings {
		if !lead.CitedBy(items) {
			continue
		}
		out = append(out, DiscoveryFinding{Text: lead.Text, Quote: lead.Quote, Check: lead.Check, Assessment: "Tentative", References: []int{positions[lead.Source-1]}})
	}
	report(discoveryOutcome(len(answer.Findings), len(out)), len(out))
	return out, nil
}

func discoveryOutcome(claims, findings int) string {
	switch {
	case findings > 0 && findings < claims:
		return "partial_citations"
	case findings > 0:
		return "findings_ready"
	case claims > 0:
		return "invalid_citation"
	default:
		return "insufficient_evidence"
	}
}
