package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/capture"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func (s *Store) ListInboxSessions(ctx context.Context, limit, offset int) ([]domain.InboxSession, int, error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sessions`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM sessions ORDER BY created_at DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	sessions := make([]domain.InboxSession, 0, len(ids))
	for _, id := range ids {
		session, err := s.GetSession(ctx, id)
		if err != nil {
			return nil, 0, err
		}
		entry := domain.InboxSession{
			ID: session.ID, Intent: session.Intent, Status: session.Status,
			CreatedAt: session.CreatedAt, StartedAt: session.StartedAt, CompletedAt: session.CompletedAt,
			Error: session.Error, PreferenceDecisions: []domain.InboxPreferenceDecision{}, Runs: make([]domain.InboxRun, 0, len(session.Runs)),
			Trigger: session.Trigger, Delivery: session.Delivery, BudgetAuthority: session.BudgetAuthority, DeliveryState: session.DeliveryState,
		}
		for _, run := range session.Runs {
			diagnostic, err := s.inboxRun(ctx, run)
			if err != nil {
				return nil, 0, err
			}
			entry.CapturedCandidates += diagnostic.CapturedCandidates
			entry.SkippedResurfaces += diagnostic.SkippedResurfaces
			entry.EvaluatedCandidates += diagnostic.EvaluatedCandidates
			entry.SelectedCandidates += diagnostic.SelectedCandidates
			entry.AddedItems += diagnostic.AddedItems
			entry.Runs = append(entry.Runs, diagnostic)
		}
		entry.EventResolution, err = s.EventResolutionSummary(ctx, session.ID)
		if err != nil {
			return nil, 0, err
		}
		entry.AIDetection, err = s.AIDetectionJob(ctx, session.ID)
		if err != nil {
			return nil, 0, err
		}
		entry.AIDetectorYield, err = s.AIDetectorYield(ctx, session.ID)
		if err != nil {
			return nil, 0, err
		}
		entry.PreferenceDecisions, err = s.inboxPreferenceDecisions(ctx, session.ID)
		if err != nil {
			return nil, 0, err
		}
		if entry.EventResolution != nil {
			entry.DuplicateReports = entry.EventResolution.DuplicateReports
			entry.AddedItems = entry.EventResolution.UniqueItems
		}
		sessions = append(sessions, entry)
	}
	return sessions, total, nil
}

func (s *Store) inboxPreferenceDecisions(ctx context.Context, sessionID string) ([]domain.InboxPreferenceDecision, error) {
	rows, err := s.db.QueryContext(ctx, `
		WITH decisions AS (
		  SELECT f.id,f.timeline_id,f.evidence_key,t.source,f.direction,f.created_at,
		    'routine' AS origin,2 AS authority
		  FROM feedback_events f
		  JOIN timeline_items t ON t.id=f.timeline_id
		  UNION ALL
		  SELECT 'calibration:' || c.calibration_session_id || ':' || c.ordinal,
		    t.id,c.evidence_key,t.source,
		    CASE c.label WHEN 'more_like_this' THEN 'more' ELSE 'less' END,
		    c.labeled_at,'calibration',1
		  FROM timeline_items t
		  JOIN calibration_samples c ON c.run_id=t.run_id AND c.evidence_key=t.evidence_key
		  WHERE c.label IN ('more_like_this','less_like_this')
		), ranked AS (
		  SELECT decisions.*,
		    ROW_NUMBER() OVER (
		      PARTITION BY source,evidence_key
		      ORDER BY created_at DESC,authority DESC,id DESC
		    ) AS signal_rank
		  FROM decisions
		)
		SELECT t.id,t.evidence_key,t.source,t.item_json,r.direction,r.origin,r.created_at
		FROM timeline_items t
		JOIN ranked r ON r.timeline_id=t.id AND r.signal_rank=1
		WHERE t.session_id=?
		ORDER BY t.rank,t.created_at`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	decisions := []domain.InboxPreferenceDecision{}
	for rows.Next() {
		var decision domain.InboxPreferenceDecision
		var itemRaw string
		if err := rows.Scan(
			&decision.TimelineID,
			&decision.EvidenceKey,
			&decision.Source,
			&itemRaw,
			&decision.Direction,
			&decision.Origin,
			&decision.UpdatedAt,
		); err != nil {
			return nil, err
		}
		var item domain.ReasonedItem
		if err := json.Unmarshal([]byte(itemRaw), &item); err != nil {
			return nil, err
		}
		decision.Author = item.Author
		decision.Summary = item.WhatChanged
		decision.SourceURL = item.SourceURL
		decisions = append(decisions, decision)
	}
	return decisions, rows.Err()
}

func (s *Store) LatestTimelineCheck(ctx context.Context) (*domain.TimelineCheckSummary, error) {
	settings, err := s.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	var value domain.TimelineCheckSummary
	if settings.SemanticEventMode == "show_all" {
		err = s.db.QueryRowContext(ctx,
			"SELECT s.id,s.status,s.completed_at,COUNT(t.id),0 "+
				"FROM sessions s LEFT JOIN timeline_items t ON t.session_id=s.id "+
				"WHERE s.status IN ('completed','partial','failed') AND s.completed_at IS NOT NULL AND NOT EXISTS (SELECT 1 FROM auto_update_batches b WHERE b.session_id=s.id AND b.state<>'visible') "+
				"GROUP BY s.id,s.status,s.completed_at ORDER BY s.completed_at DESC LIMIT 1").
			Scan(&value.SessionID, &value.Status, &value.CompletedAt, &value.AddedItems, &value.DuplicateReports)
	} else {
		err = s.db.QueryRowContext(ctx,
			"SELECT s.id,s.status,s.completed_at,"+
				"SUM(CASE WHEN t.id IS NULL OR r.relation='duplicate_report' THEN 0 ELSE 1 END),"+
				"SUM(CASE WHEN t.id IS NOT NULL AND r.relation='duplicate_report' THEN 1 ELSE 0 END) "+
				"FROM sessions s LEFT JOIN timeline_items t ON t.session_id=s.id "+
				"LEFT JOIN semantic_event_reports r ON r.timeline_id=t.id "+
				"WHERE s.status IN ('completed','partial','failed') AND s.completed_at IS NOT NULL AND NOT EXISTS (SELECT 1 FROM auto_update_batches b WHERE b.session_id=s.id AND b.state<>'visible') "+
				"GROUP BY s.id,s.status,s.completed_at ORDER BY s.completed_at DESC LIMIT 1").
			Scan(&value.SessionID, &value.Status, &value.CompletedAt, &value.AddedItems, &value.DuplicateReports)
	}
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	diagnostics, err := s.timelineCheckDiagnostics(ctx, value.SessionID)
	if err != nil {
		return nil, err
	}
	value.Diagnostics = diagnostics
	value.Outcome = timelineCheckOutcome(value.AddedItems, diagnostics)
	if value.AddedItems == 0 && value.DuplicateReports > 0 && value.Outcome == "no_selected_items" {
		value.Outcome = "duplicate_reports_only"
	}
	return &value, nil
}

func (s *Store) timelineCheckDiagnostics(ctx context.Context, sessionID string) (*domain.TimelineCheckDiagnostics, error) {
	runs, err := s.listRuns(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	d := &domain.TimelineCheckDiagnostics{}
	for _, run := range runs {
		observations, err := s.Observations(ctx, run.ID)
		if err != nil {
			return nil, err
		}
		var snapshots []domain.Snapshot
		for _, observation := range observations {
			snapshots = append(snapshots, observation.Snapshots...)
		}
		keys := map[string]bool{}
		for _, snapshot := range capture.ReconcileSnapshots(run.Source, snapshots) {
			for _, block := range snapshot.Blocks {
				if block.EvidenceKey != "" {
					keys[block.EvidenceKey] = true
				}
			}
		}
		d.CapturedCandidates += len(keys)
		planning, _ := run.Coverage["acquisitionPlanning"].(map[string]any)
		planningFallback := planning["fallbackPolicy"] == "evaluate_captured_skip_follow_up"
		if planningFallback {
			d.PlanningFallbackRuns++
		}
		if run.Error != nil && run.Status == "failed" {
			if run.Error.Stage == "reasoning" {
				d.FailedReasoningRuns++
				var phase string
				err := s.db.QueryRowContext(ctx, `SELECT phase FROM reasoning_invocations WHERE run_id=? AND id NOT GLOB 'adbrief_*' AND status='failed' ORDER BY created_at DESC LIMIT 1`, run.ID).Scan(&phase)
				if err != nil && err != sql.ErrNoRows {
					return nil, err
				}
				if phase == "acquisition_planning" && !planningFallback {
					d.FailedPlanningRuns++
				}
			} else if run.Error.Stage == "capture" {
				d.FailedCaptureRuns++
			}
		}
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM candidate_assessments WHERE run_id IN (SELECT id FROM runs WHERE session_id=?)`, sessionID).Scan(&d.EvaluatedCandidates); err != nil {
		return nil, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM content_continuity_occurrences WHERE run_id IN (SELECT id FROM runs WHERE session_id=?) AND action='fail_fast'`, sessionID).Scan(&d.SkippedResurfaces); err != nil {
		return nil, err
	}
	return d, nil
}

func timelineCheckOutcome(added int, d *domain.TimelineCheckDiagnostics) string {
	switch {
	case d.FailedPlanningRuns > 0:
		return "planning_failed"
	case d.FailedReasoningRuns > 0:
		return "reasoning_failed"
	case d.FailedCaptureRuns > 0:
		return "capture_failed"
	case added > 0:
		return "added"
	case d.CapturedCandidates == 0:
		return "empty_capture"
	case d.SkippedResurfaces >= d.CapturedCandidates:
		return "unchanged"
	default:
		return "no_selected_items"
	}
}

// TimelineBatchSummaries returns the durable check metadata for sessions that
// currently contribute visible Timeline items. It intentionally excludes
// prepared/expired batches until their reveal transition makes them visible.
func (s *Store) TimelineBatchSummaries(ctx context.Context) ([]domain.TimelineBatchSummary, error) {
	return s.batchSummaries(ctx, "")
}

// PageBatchSummaries restricts the session set, not each batch's original count.
func (s *Store) PageBatchSummaries(ctx context.Context, items []domain.TimelineItem) ([]domain.TimelineBatchSummary, error) {
	if len(items) == 0 {
		return []domain.TimelineBatchSummary{}, nil
	}
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.SessionID)
	}
	raw, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	return s.batchSummaries(ctx, string(raw))
}

func (s *Store) batchSummaries(ctx context.Context, page string) ([]domain.TimelineBatchSummary, error) {
	var args []any
	filter := ""
	if page != "" {
		filter = " AND s.id IN (SELECT value FROM json_each(?)) "
		args = append(args, page)
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT s.id,s.completed_at,
		       COALESCE(b.prepared_at,''),COALESCE(b.revealed_at,''),
		       COALESCE(json_extract(s.coverage_json,'$.timelinePresentation'),''),
		       COALESCE(json_extract(s.coverage_json,'$.trigger'),'user'),
		       COALESCE(json_extract(s.coverage_json,'$.delivery'),'visible'),
		       COUNT(t.id)
		FROM sessions s
		JOIN timeline_items t ON t.session_id=s.id
		LEFT JOIN auto_update_batches b ON b.session_id=s.id
		WHERE s.status IN ('completed','partial')
		  AND s.completed_at IS NOT NULL
		  AND (b.state IS NULL OR b.state='visible') `+filter+`
		GROUP BY s.id,s.completed_at,b.prepared_at,b.revealed_at,s.coverage_json
		ORDER BY
		  CASE WHEN COALESCE(json_extract(s.coverage_json,'$.timelinePresentation'),'')='append' THEN 1 ELSE 0 END,
		  CASE WHEN COALESCE(json_extract(s.coverage_json,'$.timelinePresentation'),'')<>'append' THEN COALESCE(b.revealed_at,s.completed_at) END DESC,
		  CASE WHEN COALESCE(json_extract(s.coverage_json,'$.timelinePresentation'),'')='append' THEN COALESCE(b.revealed_at,s.completed_at) END ASC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.TimelineBatchSummary{}
	for rows.Next() {
		var value domain.TimelineBatchSummary
		if err := rows.Scan(&value.SessionID, &value.CompletedAt, &value.PreparedAt, &value.RevealedAt, &value.Presentation, &value.Trigger, &value.Delivery, &value.ItemCount); err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}

func (s *Store) inboxRun(ctx context.Context, run domain.Run) (domain.InboxRun, error) {
	entry := domain.InboxRun{ID: run.ID, Source: run.Source, Status: run.Status, Stage: run.Stage, StartedAt: run.StartedAt, CompletedAt: run.CompletedAt, Summary: run.Summary, Error: run.Error, StageDurationsMS: map[string]int64{}, CaptureSurface: []domain.CaptureSurfaceEvent{}, CandidateDiagnostics: []domain.InboxCandidateSnapshot{}}
	var err error
	if run.Error != nil {
		entry.ReviewExpired, err = s.reviewExpired(ctx, run)
		if err != nil {
			return domain.InboxRun{}, err
		}
	}
	entry.Reasoning, err = s.inboxRunReasoning(ctx, run.ID)
	if err != nil {
		return domain.InboxRun{}, err
	}
	observations, err := s.Observations(ctx, run.ID)
	if err != nil {
		return domain.InboxRun{}, err
	}
	allSnapshots := make([]domain.Snapshot, 0)
	entry.AcquisitionRounds = len(observations)
	for roundIndex, observation := range observations {
		mergeInboxMediaAcquisition(&entry, observation.Coverage["mediaAcquisition"])
		mergeInboxIdentityResolution(&entry, observation.Coverage["contentIdentity"])
		entry.SnapshotCount += len(observation.Snapshots)
		entry.PerformedScrolls += integerValue(observation.Coverage["performedScrolls"])
		for snapshotIndex, snapshot := range observation.Snapshots {
			if snapshot.CandidateDiagnostics == nil {
				continue
			}
			diagnostics := snapshot.CandidateDiagnostics
			entry.CandidateDiagnostics = append(entry.CandidateDiagnostics, domain.InboxCandidateSnapshot{
				Round:                     roundIndex + 1,
				Snapshot:                  snapshotIndex + 1,
				Strategy:                  snapshot.SelectorStrategy,
				ScrollY:                   snapshot.ScrollY,
				ViewportHeight:            snapshot.ViewportHeight,
				NewCandidates:             snapshot.NewCandidateCount,
				StructuralCandidates:      diagnostics.StructuralCandidates,
				EligibleCandidates:        diagnostics.EligibleCandidates,
				VisibleEligibleCandidates: diagnostics.VisibleEligibleCandidates,
				ActionAnchoredCandidates:  diagnostics.ActionAnchoredCandidates,
				AdmittedReasons:           cloneStringIntMap(diagnostics.AdmittedReasons),
				RejectedReasons:           cloneStringIntMap(diagnostics.RejectedReasons),
			})
		}
		allSnapshots = append(allSnapshots, observation.Snapshots...)
	}
	entry.CapturePerformance = inboxCapturePerformance(observations)
	entry.AcquisitionPlanning = inboxAcquisitionPlanning(run.Coverage["acquisitionPlanning"])
	if descriptor, ok := domain.SourceByID(run.Source); ok && descriptor.MediaOnlyEvaluationPolicy == "bounded_vision" {
		vision, visionErr := s.VisionEvaluationSummary(ctx, run.ID, run.Source)
		if visionErr != nil {
			return domain.InboxRun{}, visionErr
		}
		entry.VisionEvaluation = &vision
	}
	evidence := map[string]bool{}
	for _, snapshot := range capture.ReconcileSnapshots(run.Source, allSnapshots) {
		for _, block := range snapshot.Blocks {
			if key := strings.TrimSpace(block.EvidenceKey); key != "" {
				evidence[key] = true
			}
		}
	}
	entry.CapturedCandidates = len(evidence)
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*),COALESCE(SUM(CASE WHEN a.selected=1 OR EXISTS (
		  SELECT 1 FROM selection_corrections c
		  WHERE c.run_id=a.run_id AND c.evidence_key=a.evidence_key AND c.undone_at IS NULL
		) THEN 1 ELSE 0 END),0)
		FROM candidate_assessments a WHERE a.run_id=?`, run.ID).Scan(&entry.EvaluatedCandidates, &entry.SelectedCandidates); err != nil {
		return domain.InboxRun{}, err
	}
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM timeline_items t
		LEFT JOIN semantic_event_reports r ON r.timeline_id=t.id
		WHERE t.run_id=? AND COALESCE(r.relation,'') != 'duplicate_report'`, run.ID).Scan(&entry.AddedItems); err != nil {
		return domain.InboxRun{}, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(duration_ms),0) FROM reasoning_invocations WHERE run_id=? AND id NOT GLOB 'adbrief_*'`, run.ID).Scan(&entry.ReasoningDurationMS); err != nil && err != sql.ErrNoRows {
		return domain.InboxRun{}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT stage,duration_ms FROM run_stage_timings WHERE run_id=?`, run.ID)
	if err != nil {
		return domain.InboxRun{}, err
	}
	for rows.Next() {
		var stage string
		var duration int64
		if err := rows.Scan(&stage, &duration); err != nil {
			rows.Close()
			return domain.InboxRun{}, err
		}
		entry.StageDurationsMS[stage] = duration
	}
	if err := rows.Close(); err != nil {
		return domain.InboxRun{}, err
	}
	if run.StartedAt != nil && run.CompletedAt != nil {
		started, startedErr := time.Parse(time.RFC3339Nano, *run.StartedAt)
		completed, completedErr := time.Parse(time.RFC3339Nano, *run.CompletedAt)
		if startedErr == nil && completedErr == nil && !completed.Before(started) {
			entry.TotalDurationMS = completed.Sub(started).Milliseconds()
		}
	}
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*),COALESCE(SUM(CASE WHEN action='fail_fast' THEN 1 ELSE 0 END),0)
		FROM content_continuity_occurrences WHERE run_id=? AND status!='fresh'`, run.ID).
		Scan(&entry.ResurfacedItems, &entry.SkippedResurfaces); err != nil {
		return domain.InboxRun{}, err
	}
	var fallbackRaw sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT error_json FROM bridge_commands WHERE run_id=? AND status='failed' AND error_json IS NOT NULL ORDER BY created_at DESC LIMIT 1`, run.ID).Scan(&fallbackRaw); err != nil && err != sql.ErrNoRows {
		return domain.InboxRun{}, err
	}
	if fallbackRaw.Valid && run.Status == "completed" {
		var failure domain.Failure
		decodeJSON(fallbackRaw.String, &failure)
		entry.FollowUpFallback = &failure
	}
	entry.CaptureSurface, err = s.CaptureSurfaceEvents(ctx, run.ID)
	if err != nil {
		return domain.InboxRun{}, err
	}
	return entry, nil
}

func (s *Store) inboxRunReasoning(ctx context.Context, runID string) (domain.InboxReasoning, error) {
	entry := domain.InboxReasoning{Providers: []string{}}
	// These are the two source-run reasoning lanes. Session resolution, async AI
	// detection and shadow experiments have separate authority and must not label a run.
	rows, err := s.db.QueryContext(ctx, `SELECT TRIM(provider),COUNT(*),SUM(CASE WHEN status='failed' THEN 1 ELSE 0 END)
		FROM reasoning_invocations WHERE run_id=? AND id NOT GLOB 'adbrief_*' AND phase IN ('acquisition_planning','candidate_evaluation')
		GROUP BY TRIM(provider) ORDER BY TRIM(provider)`, runID)
	if err != nil {
		return entry, err
	}
	defer rows.Close()
	for rows.Next() {
		var provider string
		var count, failed int
		if err := rows.Scan(&provider, &count, &failed); err != nil {
			return entry, err
		}
		entry.InvocationCount += count
		entry.FailedInvocationCount += failed
		if provider == "" {
			entry.UnknownProviderCount += count
		} else {
			entry.Providers = append(entry.Providers, provider)
		}
	}
	return entry, rows.Err()
}

func cloneStringIntMap(value map[string]int) map[string]int {
	if value == nil {
		return map[string]int{}
	}
	result := make(map[string]int, len(value))
	for key, count := range value {
		result[key] = count
	}
	return result
}

func integerValue(value any) int {
	switch number := value.(type) {
	case float64:
		return int(number)
	case int:
		return number
	case int64:
		return int(number)
	default:
		return 0
	}
}

func booleanValue(value any) bool {
	typed, _ := value.(bool)
	return typed
}

func inboxStringValue(value any) string {
	typed, _ := value.(string)
	return typed
}

func inboxAcquisitionPlanning(value any) *domain.InboxAcquisitionPlanning {
	receipt, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	result := &domain.InboxAcquisitionPlanning{
		Mode:                  inboxStringValue(receipt["mode"]),
		Decision:              inboxStringValue(receipt["decision"]),
		Reason:                inboxStringValue(receipt["reason"]),
		FollowUpQueued:        booleanValue(receipt["followUpQueued"]),
		FollowUpNewCandidates: integerValue(receipt["followUpNewCandidates"]),
	}
	if result.Mode == "" && result.Decision == "" {
		return nil
	}
	return result
}

func inboxCapturePerformance(observations []domain.Observation) *domain.InboxCapturePerformance {
	if len(observations) == 0 {
		return nil
	}
	latest := observations[len(observations)-1]
	coverage := latest.Coverage
	quality, _ := coverage["captureQuality"].(map[string]any)
	health, _ := coverage["adapterHealth"].(map[string]any)
	result := &domain.InboxCapturePerformance{
		Scope:             "bounded_viewport",
		RawCoverageStatus: inboxStringValue(coverage["status"]),
		QualityVerdict:    inboxStringValue(quality["verdict"]),
		AdapterHealth:     inboxStringValue(health["state"]),
		CaptureMethod:     inboxStringValue(coverage["captureMethod"]),
	}
	candidates := 0
	for _, snapshot := range latest.Snapshots {
		candidates += len(snapshot.Blocks)
	}
	switch {
	case result.RawCoverageStatus == "unavailable" || candidates == 0:
		result.Outcome = "unavailable"
	case result.QualityVerdict == "complete":
		result.Outcome = "complete"
	default:
		result.Outcome = "degraded"
	}
	return result
}

func mergeInboxIdentityResolution(entry *domain.InboxRun, value any) {
	receipt, ok := value.(map[string]any)
	if !ok {
		return
	}
	if entry.IdentityResolution == nil {
		entry.IdentityResolution = &domain.InboxIdentityResolution{}
	}
	target := entry.IdentityResolution
	target.NativePresent += integerValue(receipt["nativePresent"])
	target.NativeMissing += integerValue(receipt["nativeMissing"])
	target.AliasesReused += integerValue(receipt["aliasesReused"])
	target.FallbacksPromoted += integerValue(receipt["fallbacksPromoted"])
	target.NativeConflicts += integerValue(receipt["nativeConflicts"])
	target.AmbiguousFallbacks += integerValue(receipt["ambiguousFallbacks"])
}

func mergeInboxMediaAcquisition(entry *domain.InboxRun, value any) {
	summary, ok := value.(map[string]any)
	if !ok {
		return
	}
	if entry.MediaAcquisition == nil {
		entry.MediaAcquisition = &domain.InboxMediaAcquisition{
			ExpectedKindCounts: map[string]int{},
			Outcomes:           map[string]int{},
			StageCounts:        map[string]int{},
			Methods:            []string{},
		}
	}
	target := entry.MediaAcquisition
	target.Observations++
	target.CandidateCount += integerValue(summary["candidateCount"])
	target.Attempts += integerValue(summary["attempts"])
	target.RecoveredMediaCount += integerValue(summary["recoveredMediaCount"])
	target.ForegroundRequiredCount += integerValue(summary["foregroundRequiredCount"])
	mergeInboxMediaCountMap(target.ExpectedKindCounts, summary["expectedKindCounts"])
	mergeInboxMediaCountMap(target.Outcomes, summary["outcomes"])
	mergeInboxMediaCountMap(target.StageCounts, summary["stageCounts"])
	for _, method := range stringValues(summary["methods"]) {
		if !slices.Contains(target.Methods, method) {
			target.Methods = append(target.Methods, method)
		}
	}
}

func mergeInboxMediaCountMap(target map[string]int, value any) {
	values, ok := value.(map[string]any)
	if !ok {
		return
	}
	for key, count := range values {
		if amount := integerValue(count); amount > 0 {
			target[key] += amount
		}
	}
}

func stringValues(value any) []string {
	values, ok := value.([]any)
	if !ok {
		if typed, typedOK := value.([]string); typedOK {
			return typed
		}
		return nil
	}
	result := make([]string, 0, len(values))
	for _, item := range values {
		if text, ok := item.(string); ok && strings.TrimSpace(text) != "" {
			result = append(result, strings.TrimSpace(text))
		}
	}
	return result
}
