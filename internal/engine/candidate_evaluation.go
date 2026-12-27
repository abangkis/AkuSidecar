package engine

import (
	"context"
	"errors"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	"github.com/abangkis/AkuSidecar/internal/reasoning"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

// evaluateCandidatesAndCompleteRun persists one evaluated run. Session advancement
// and its schedule lock remain with the caller.
func (e *Engine) evaluateCandidatesAndCompleteRun(ctx context.Context, runID string, run domain.Run, merged domain.Observation, settings domain.Settings, continuity map[string]domain.ContentContinuityDecision, promoted map[string]string) error {
	if err := e.store.SetRunPipelineStage(ctx, runID, "candidate_evaluation"); err != nil {
		return err
	}
	version, mode, err := e.store.SessionRecommendation(ctx, run.SessionID)
	if err != nil {
		return err
	}
	if version == domain.RecommendationPersonalValue && !e.store.PersonalValueAvailable() {
		return errors.New("Personal Value pilot unavailable for this batch")
	}
	result, err := e.evaluateDelivery(ctx, run, merged, settings, promoted)
	if err != nil {
		return err
	}
	if mode != "" {
		settings.PreferenceEligibilityMode = mode
	}
	var profile preference.Profile
	var inputs []preference.Signal
	var signals *[]preference.Signal
	switch version {
	case domain.RecommendationNew:
		canonical, err := e.store.PreferenceSignals(ctx)
		if err != nil {
			return err
		}
		inputs = preferenceInputs(canonical)
	case domain.RecommendationPersonalValue: // Never import the More/Less ledger.
	case domain.RecommendationCurrent:
		if e.comparison.enabled(run.SessionID) {
			signals = &inputs
		}
		profile, err = e.profileWithSignals(ctx, true, signals)
		if err != nil {
			return err
		}
	default:
		return errors.New("unknown recommendation policy")
	}
	evidenceKeys := make([]string, 0, len(result.CandidateAssessments))
	for _, assessment := range result.CandidateAssessments {
		evidenceKeys = append(evidenceKeys, assessment.EvidenceKey)
	}
	excluded, err := e.store.PreviouslyDeliveredEvidence(ctx, run.Source, evidenceKeys)
	if err != nil {
		return err
	}
	for evidenceKey, decision := range continuity {
		if decision.Action == "evaluate" && (decision.Status == "resurfaced_changed" || decision.Status == "resurfaced_after_cooldown" || decision.EvaluationPending) {
			delete(excluded, evidenceKey)
		}
	}
	protected := map[string]bool{}
	// Evaluation event keys are model labels. Cross-run identity comes from
	// source evidence here and the Semantic Event resolver during finalization.
	for _, item := range result.Items {
		if excluded[item.EvidenceKey] {
			continue
		}
		if item.KnowledgeDelta == "material_update" || item.KnowledgeDelta == "contradiction" {
			protected[item.EvidenceKey] = true
		}
	}
	selectionStarted := time.Now()
	batch := recommendation.Batch{
		Candidates: result.CandidateAssessments, Profile: profile,
		Options: selection.Options{
			Limit: settings.MaxItemsPerSource, Mode: settings.PreferenceEligibilityMode,
			ExcludedEvidence: excluded, ProtectedEvidence: protected,
		},
	}
	var scored []domain.ScoredAssessment
	var shadow *valueTrial
	var rules domain.ReaderRules
	var asOf time.Time
	if domain.ModernRecommendation(version) {
		// Resolve permissions after provider work, including for queued runs.
		// Serialize edits only with local selection and its durable receipt.
		e.readerRulesMu.RLock()
		defer e.readerRulesMu.RUnlock()
		p, readErr := e.store.ReaderRules(ctx)
		if readErr != nil {
			return readErr
		}
		rules = p
		if version == domain.RecommendationPersonalValue {
			valueProfile, readErr := e.personalValueProfile(ctx)
			if readErr != nil {
				return readErr
			}
			asOf = time.Now()
			scored, err = e.assessBounded(ctx, personalValuePolicy{source: run.Source, at: asOf, profile: valueProfile, rules: p}, batch)
		} else {
			asOf = time.Now()
			shadow = e.valueShadow.waiting(asOf)
			scored, err = e.assessBounded(ctx, repeatedPolicy{signals: inputs, rules: p.ForRanking(run.Source, asOf)}, batch)
		}
	} else if version == domain.RecommendationCurrent {
		scored, err = assessBatch(ctx, e.legacySessionPolicy(), batch)
	} else {
		return errors.New("unknown recommendation policy")
	}
	if err != nil {
		return err
	}
	_ = e.store.SaveRunStageTiming(context.Background(), runID, "selected", time.Since(selectionStarted))
	items := selectedItems(run, result, scored, merged.Coverage)
	addedStarted := time.Now()
	if err = e.store.CompleteEvaluatedRun(ctx, run, result, scored, items, merged.Coverage); err != nil {
		return err
	}
	_ = e.store.SaveRunStageTiming(context.Background(), runID, "added", time.Since(addedStarted))
	if shadow != nil && ctx.Err() == nil {
		e.valueShadow.observe(shadow, run.Source, asOf, rules, batch, scored)
	}
	if signals != nil && ctx.Err() == nil {
		e.comparison.observe(run, *signals, batch, scored)
	}
	return nil
}

func (e *Engine) analyzeCandidates(ctx context.Context, run domain.Run, merged domain.Observation, settings domain.Settings) (domain.ReasoningResult, error) {
	runID := run.ID
	knowledge, err := e.store.Knowledge(ctx, run.Source, 200)
	if err != nil {
		return domain.ReasoningResult{}, err
	}
	session, err := e.store.GetSessionSummary(ctx, run.SessionID)
	if err != nil {
		return domain.ReasoningResult{}, err
	}
	aiCtx, cancel := e.batchAIContext(ctx, session)
	defer cancel()
	if cause := context.Cause(aiCtx); cause != nil {
		return domain.ReasoningResult{}, cause
	}
	result, telemetry, err := e.analyzeWithProfile(aiCtx, run, merged, knowledge, settings.ReasoningEvaluationProfile)
	cause := context.Cause(aiCtx)
	_ = e.store.SaveTelemetry(context.Background(), telemetry)
	_ = e.store.SaveRunStageTiming(context.Background(), runID, "evaluated", time.Duration(telemetry.DurationMS)*time.Millisecond)
	if cause == errBatchAITime && !reasoning.IsUsageLimitError(err) {
		return domain.ReasoningResult{}, errBatchAITime
	}
	if err != nil {
		return domain.ReasoningResult{}, err
	}
	bindReasoningSourceURLs(merged, &result)
	if err = validateReasoning(merged, result); err != nil {
		return domain.ReasoningResult{}, err
	}

	return result, nil
}

// Reconciliation preserves snapshot and block positions. Use only its exact
// identity promotions, before continuity filtering changes those positions.
func deliveryPromotions(previous []domain.Observation, merged domain.Observation) map[string]string {
	promoted := map[string]string{}
	for i, snapshot := range mergeObservations(previous).Snapshots {
		for j, block := range snapshot.Blocks {
			key := merged.Snapshots[i].Blocks[j].EvidenceKey
			if prev, ok := promoted[block.EvidenceKey]; ok && prev != key {
				key = block.EvidenceKey
			}
			promoted[block.EvidenceKey] = key
		}
	}
	return promoted
}

func (e *Engine) evaluateDelivery(ctx context.Context, run domain.Run, merged domain.Observation, settings domain.Settings, promoted map[string]string) (domain.ReasoningResult, error) {
	if !domain.SupportsAdapterDelivery(run.Source) {
		return e.analyzeCandidates(ctx, run, merged, settings)
	}
	result, found, err := e.store.ProgressiveEvaluation(ctx, run.ID)
	if err != nil {
		return result, err
	}
	if !found {
		return e.analyzeCandidates(ctx, run, merged, settings)
	}
	return e.extendDelivery(ctx, run, merged, settings, promoted, result, true)
}

func (e *Engine) extendDelivery(ctx context.Context, run domain.Run, merged domain.Observation, settings domain.Settings, promoted map[string]string, result domain.ReasoningResult, final bool) (domain.ReasoningResult, error) {
	eligible := map[string]bool{}
	for _, snapshot := range merged.Snapshots {
		for _, block := range snapshot.Blocks {
			eligible[block.EvidenceKey] = true
		}
	}
	seen := map[string]bool{}
	assessments := result.CandidateAssessments[:0]
	for _, a := range result.CandidateAssessments {
		if key := promoted[a.EvidenceKey]; key != "" {
			a.EvidenceKey = key
		}
		if eligible[a.EvidenceKey] && !seen[a.EvidenceKey] {
			seen[a.EvidenceKey] = true
			assessments = append(assessments, a)
		}
	}
	result.CandidateAssessments = assessments
	items := result.Items[:0]
	for _, item := range result.Items {
		if key := promoted[item.EvidenceKey]; key != "" {
			item.EvidenceKey = key
		}
		if seen[item.EvidenceKey] {
			items = append(items, item)
		}
	}
	result.Items = items
	delta := deliveryDelta(merged, seen)
	if len(delta.Snapshots) > 0 {
		extra, err := e.analyzeCandidates(ctx, run, delta, settings)
		if errors.Is(err, errBatchAITime) && ctx.Err() == nil && len(seen) > 0 {
			// Validate only the saved prefix. Unassessed keys stay eligible
			// for a later batch and must not acquire synthetic assessments.
			deferred := make(map[string]bool)
			for key := range eligible {
				if !seen[key] {
					deferred[key] = true
				}
			}
			prefix := deliveryDelta(merged, deferred)
			// Only the terminal pass knows the full set of deferred keys.
			if final {
				result.DeferredByBudget += len(deferred)
			}
			merged.Coverage["progressiveDelivery"] = map[string]any{"initialKeys": len(seen), "additionalKeys": 0, "deferredKeys": len(deferred), "reason": "batch_ai_deadline"}
			bindReasoningSourceURLs(prefix, &result)
			return result, validateReasoning(prefix, result)
		}
		if err != nil {
			return result, err
		}
		result.Items = append(result.Items, extra.Items...)
		result.CandidateAssessments = append(result.CandidateAssessments, extra.CandidateAssessments...)
		result.RepeatedClaimsCollapsed += extra.RepeatedClaimsCollapsed
		result.DeferredByBudget += extra.DeferredByBudget
		result.Limitations = append(result.Limitations, extra.Limitations...)
		if extra.Summary != "" {
			result.Summary += "\n" + extra.Summary
		}
	}
	merged.Coverage["progressiveDelivery"] = map[string]any{"initialKeys": len(seen), "additionalKeys": len(result.CandidateAssessments) - len(seen)}
	bindReasoningSourceURLs(merged, &result)
	return result, validateReasoning(merged, result)
}

// Keep the first occurrence of each reconciled key in provider input, just
// like the prompt builder. Preserve all snapshots for final URL binding.
func deliveryDelta(merged domain.Observation, assessed map[string]bool) domain.Observation {
	seen := map[string]bool{}
	delta := merged
	delta.Snapshots = nil
	for _, snapshot := range merged.Snapshots {
		blocks := snapshot.Blocks
		snapshot.Blocks = nil
		for _, block := range blocks {
			if !assessed[block.EvidenceKey] && !seen[block.EvidenceKey] {
				seen[block.EvidenceKey] = true
				snapshot.Blocks = append(snapshot.Blocks, block)
			}
		}
		if len(snapshot.Blocks) > 0 {
			delta.Snapshots = append(delta.Snapshots, snapshot)
		}
	}
	return delta
}
