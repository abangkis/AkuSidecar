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

type DiscoveryResult struct {
	Findings           []DiscoveryFinding `json:"findings"`
	OtherOpportunities []DiscoveryFinding `json:"otherOpportunities,omitempty"`
	Evaluated          int                `json:"evaluated"`
}

// No durable topic, model input history or full Memory text is needed for a preview.
func (e *Engine) AnalyzeDiscovery(ctx context.Context, in DiscoveryAnalysis) (*DiscoveryResult, error) {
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
	if err == nil && !answer.Complete(len(items)) {
		err = livingtopics.ErrEvaluationCoverage
	}
	var selected discoverySelection
	report := func(outcome string) {
		operational.Report(e.logger, "living_topic_discovery", "analysis", outcome, operational.Fields{
			"reviewed": len(items), "evaluated": len(answer.Evaluations), "claims": selected.claims,
			"validated": selected.validated, "findings": len(selected.findings), "kinds": selected.kinds,
		})
	}
	e.recordLivingTopicModelInvocation("living_topic_understanding", "preview", settings.ReasoningEvaluationProfile, usage, duration, err)
	if err != nil {
		switch {
		case errors.Is(err, livingtopics.ErrEvaluationCoverage):
			report("invalid_coverage")
		case errors.Is(err, context.DeadlineExceeded):
			report("timeout")
		case errors.Is(err, context.Canceled):
			report("cancelled")
		default:
			report("resolver_error")
		}
		return nil, err
	}
	if _, err = validate(); err != nil {
		report("revalidation_failed")
		return nil, err
	}
	selected = selectDiscovery(answer.Evaluations, items, positions, in.Reviewed)
	report(discoveryOutcome(selected.claims, selected.validated))
	result := &DiscoveryResult{Findings: selected.findings, Evaluated: len(answer.Evaluations)}
	if in.Query.StartupFunding {
		result.OtherOpportunities = selected.other
	}
	return result, nil
}

func discoveryOutcome(claims, validated int) string {
	switch {
	case validated > 0 && validated < claims:
		return "partial_citations"
	case validated > 0:
		return "findings_ready"
	case claims > 0:
		return "invalid_citation"
	default:
		return "insufficient_evidence"
	}
}
