package engine

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
)

var xAdFooter = regexp.MustCompile("(?i)^Ad from [a-z0-9-]+([.][a-z0-9-]+)+$")

// Keep the accepted disclosure vocabulary in sync with both capture adapters.
// Never infer a paid placement from post text, a partnership or the legacy flag.
func confirmedAd(source domain.Source, b domain.Block) bool {
	evidence, ok := b.Presentation["adEvidence"].(map[string]any)
	if !ok || evidence["kind"] != "platform_ad_label" || evidence["source"] != string(source) {
		return false
	}
	label, _ := evidence["label"].(string)
	label = strings.TrimSpace(label)
	switch source {
	case domain.SourceLinkedIn:
		return strings.EqualFold(label, "Promoted") || strings.EqualFold(label, "Sponsored") || strings.EqualFold(label, "Dipromosikan")
	case domain.SourceX:
		return strings.EqualFold(label, "Ad") || strings.EqualFold(label, "Promoted") || strings.EqualFold(label, "Iklan") || xAdFooter.MatchString(label)
	}
	return false
}

// Reconciliation may promote a fallback key or prefer a richer copy without
// the disclosure. Use the original label and the reconciled identity together.
func confirmedBlocks(raw []domain.Observation, merged domain.Observation) map[string]domain.Block {
	ads := map[string]domain.Block{}
	i := 0
	for _, obs := range raw {
		for _, snap := range obs.Snapshots {
			for j, b := range snap.Blocks {
				if obs.Source != merged.Source || !confirmedAd(obs.Source, b) {
					continue
				}
				key := merged.Snapshots[i].Blocks[j].EvidenceKey
				if strings.TrimSpace(key) == "" {
					continue
				}
				b.EvidenceKey = key
				ads[key] = b
			}
			i++
		}
	}
	return ads
}

func organicDelivery(raw []domain.Observation, merged domain.Observation) domain.Observation {
	ads := confirmedBlocks(raw, merged)
	if len(ads) == 0 {
		return merged
	}
	merged.Coverage["confirmedAdCount"] = len(ads)
	for i, snap := range merged.Snapshots {
		blocks := make([]domain.Block, 0, len(snap.Blocks))
		for _, b := range snap.Blocks {
			if _, ad := ads[b.EvidenceKey]; !ad {
				blocks = append(blocks, b)
			}
		}
		merged.Snapshots[i].Blocks = blocks
	}
	return merged
}

// CapturedAd is an observation-backed card. Its ID is never a Timeline row ID.
type CapturedAd struct {
	ID          string        `json:"id"`
	Source      domain.Source `json:"source"`
	EvidenceKey string        `json:"evidenceKey"`
	Evidence    domain.Block  `json:"evidence"`
	CreatedAt   string        `json:"createdAt"`
	RunID       string        `json:"runId"`
}

const (
	maxCapturedAds  = 50
	adHistoryWindow = 7 * 24 * time.Hour
)

func cardsForAdRun(r store.AdRun, raw []domain.Observation) []CapturedAd {
	if len(raw) == 0 {
		return nil
	}
	merged := mergeObservations(raw)
	if r.Source != merged.Source {
		return nil
	}
	ads := confirmedBlocks(raw, merged)
	var cards []CapturedAd
	for _, snap := range merged.Snapshots {
		for _, block := range snap.Blocks {
			ad, ok := ads[block.EvidenceKey]
			if !ok {
				continue
			}
			cards = append(cards, CapturedAd{
				ID: "ad:" + r.ID + ":" + ad.EvidenceKey, Source: r.Source, EvidenceKey: ad.EvidenceKey,
				Evidence: ad, CreatedAt: r.CreatedAt, RunID: r.ID,
			})
			delete(ads, block.EvidenceKey)
		}
	}
	return cards
}

type adIndex struct {
	sync.Mutex
	byRun      map[string][]CapturedAd
	evaluating sync.Mutex
}

// Terminal runs are immutable. Cache only their ad projection, checking the
// live observation IDs on each read so retention/reset immediately evicts cards.
func (e *Engine) Ads(ctx context.Context) ([]CapturedAd, error) {
	e.ads.Lock()
	defer e.ads.Unlock()
	runs, err := e.store.RecentAdRuns(ctx, e.store.Now().Add(-adHistoryWindow))
	if err != nil {
		return nil, err
	}
	var missing []string
	for _, r := range runs {
		if _, hit := e.ads.byRun[r.Version]; !hit {
			missing = append(missing, r.ID)
		}
	}
	possible, err := e.store.PossibleAdRuns(ctx, missing)
	if err != nil {
		return nil, err
	}
	next := make(map[string][]CapturedAd)
	seen := map[string]bool{}
	items := []CapturedAd{}
	for _, r := range runs {
		cards, hit := e.ads.byRun[r.Version]
		if !hit && possible[r.ID] {
			raw, err := e.store.Observations(ctx, r.ID)
			if err != nil {
				return nil, err
			}
			cards = cardsForAdRun(r, raw)
		}
		next[r.Version] = cards
		for _, card := range cards {
			key := string(card.Source) + ":" + card.EvidenceKey
			if !seen[key] && len(items) < maxCapturedAds {
				items = append(items, card)
				seen[key] = true
			}
		}
		if len(items) == maxCapturedAds {
			break
		}
	}
	e.ads.byRun = next
	return items, nil
}

var ErrAdUnavailable = errors.New("ad is no longer available")
var ErrAdBusy = errors.New("wait for the current evaluation or capture to finish")

// An explicit request evaluates exactly one retained block. No selection,
// feedback, continuity, knowledge or Timeline writes are performed.
func (e *Engine) EvaluateAd(ctx context.Context, id string) (domain.ReasonedItem, error) {
	var empty domain.ReasonedItem
	if !e.ads.evaluating.TryLock() {
		return empty, ErrAdBusy
	}
	defer e.ads.evaluating.Unlock()
	active, err := e.store.HasActiveSession(ctx)
	if err != nil {
		return empty, err
	}
	if active {
		return empty, ErrAdBusy
	}
	ads, err := e.Ads(ctx)
	if err != nil {
		return empty, err
	}
	for _, ad := range ads {
		if ad.ID != id {
			continue
		}
		run, err := e.store.GetRun(ctx, ad.RunID)
		if err != nil {
			return empty, err
		}
		settings, err := e.store.GetSettings(ctx)
		if err != nil {
			return empty, err
		}
		obs := domain.Observation{Source: ad.Source, CapturedAt: ad.CreatedAt, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{ad.Evidence}}}}
		result, telemetry, err := e.analyzeWithProfile(ctx, run, obs, nil, settings.ReasoningEvaluationProfile)
		// This is a manual candidate evaluation. Keep its cost in actual usage
		// without charging automatic budget or changing the origin run outcome.
		telemetry.ID = domain.NewID("adbrief")
		telemetry.RunID = ad.RunID
		telemetry.Phase = "candidate_evaluation"
		if saveErr := e.store.SaveTelemetry(context.Background(), telemetry); saveErr != nil && err == nil {
			return empty, saveErr
		}
		if err != nil {
			return empty, err
		}
		bindReasoningSourceURLs(obs, &result)
		if err = validateReasoning(obs, result); err != nil {
			return empty, err
		}
		for _, item := range result.Items {
			if item.EvidenceKey == ad.EvidenceKey {
				return item, nil
			}
		}
		return empty, errors.New("provider returned no ad brief")
	}
	return empty, ErrAdUnavailable
}
