package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/abangkis/AkuSidecar/internal/capture"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

type inboxTraceAssessment struct {
	value    domain.CandidateAssessment
	selected bool
	decision *domain.SelectionDecision
}

type inboxTraceTimeline struct {
	item     domain.ReasonedItem
	relation string
	reason   string
}

func (s *Store) InboxRunTrace(ctx context.Context, runID, stage string, limit, offset int) (domain.InboxFlowTrace, error) {
	run, err := s.GetRun(ctx, runID)
	if err != nil {
		return domain.InboxFlowTrace{}, err
	}
	expired, err := s.reviewExpired(ctx, run)
	if err != nil {
		return domain.InboxFlowTrace{}, err
	}
	observations, err := s.Observations(ctx, runID)
	if err != nil {
		return domain.InboxFlowTrace{}, err
	}

	allSnapshots := make([]domain.Snapshot, 0)
	for _, observation := range observations {
		allSnapshots = append(allSnapshots, observation.Snapshots...)
	}
	canonicalSnapshots := capture.ReconcileSnapshots(run.Source, allSnapshots)
	blocks := map[string]domain.Block{}
	order := make([]string, 0)
	for _, snapshot := range canonicalSnapshots {
		for _, block := range snapshot.Blocks {
			key := strings.TrimSpace(block.EvidenceKey)
			if key == "" {
				continue
			}
			if _, exists := blocks[key]; !exists {
				order = append(order, key)
			}
			blocks[key] = mergeInboxTraceBlock(blocks[key], block)
		}
	}

	assessments, err := s.inboxTraceAssessments(ctx, runID)
	if err != nil {
		return domain.InboxFlowTrace{}, err
	}
	timeline, err := s.inboxTraceTimeline(ctx, runID)
	if err != nil {
		return domain.InboxFlowTrace{}, err
	}
	corrections, err := s.inboxTraceCorrections(ctx, runID)
	if err != nil {
		return domain.InboxFlowTrace{}, err
	}
	continuity, err := s.ContentContinuityDecisions(ctx, runID)
	if err != nil {
		return domain.InboxFlowTrace{}, err
	}

	trace := domain.InboxFlowTrace{
		RunID:  run.ID,
		Source: run.Source,
		Stage:  stage,
		Counts: domain.InboxFlowCounts{Captured: len(order)},
		Items:  []domain.InboxFlowItem{},
		Limit:  limit,
		Offset: offset,
	}
	filtered := make([]domain.InboxFlowItem, 0, len(order))
	for _, key := range order {
		block := blocks[key]
		assessment, evaluated := assessments[key]
		timelineValue, hasTimeline := timeline[key]
		correction, corrected := corrections[key]
		selected := evaluated && (assessment.selected || corrected)
		added := hasTimeline && timelineValue.relation != "duplicate_report"
		continuityDecision, hasContinuity := continuity[key]
		if evaluated {
			trace.Counts.Evaluated++
		}
		if selected {
			trace.Counts.Selected++
		}
		if added {
			trace.Counts.Added++
		}

		item := domain.InboxFlowItem{
			EvidenceKey:       key,
			Author:            strings.TrimSpace(block.Author),
			Excerpt:           compactInboxTraceText(block.Text, 220),
			SourceURL:         strings.TrimSpace(block.Permalink),
			Captured:          true,
			Evaluated:         evaluated,
			Selected:          selected,
			Added:             added,
			SelectionDecision: assessment.decision,
		}
		if hasContinuity && continuityDecision.Status != "fresh" {
			item.ContinuityStatus = continuityDecision.Status
			item.ContinuityDetail = continuityDecision.Reason
		}
		if hasContinuity && continuityDecision.Status == "resurfaced_unchanged" && continuityDecision.Action == "fail_fast" && !evaluated {
			trace.Counts.Skipped++
		}
		if evaluated && assessment.value.KnowledgeRelation == "prior_knowledge_overlap" && item.ContinuityStatus == "" {
			item.ContinuityStatus = "prior_knowledge_overlap"
			item.ContinuityDetail = "Candidate Evaluation found substantial overlap with retained prior knowledge."
		}
		if evaluated && !assessment.selected && !expired {
			item.CandidateRef = candidateRef(runID, key)
		}
		if corrected {
			copy := correction
			item.Correction = &copy
		}
		if item.Author == "" {
			item.Author = strings.TrimSpace(timelineValue.item.Author)
		}
		if item.Excerpt == "" {
			item.Excerpt = compactInboxTraceText(timelineValue.item.WhatChanged, 220)
		}
		if item.SourceURL == "" {
			item.SourceURL = strings.TrimSpace(timelineValue.item.SourceURL)
		}

		switch {
		case item.ContinuityStatus == "resurfaced_unchanged" && continuityDecision.Action == "fail_fast" && !evaluated:
			item.Outcome = "resurfaced_unchanged"
			item.Reason = item.ContinuityDetail
		case hasTimeline && timelineValue.relation == "duplicate_report":
			if timelineValue.reason == "Exact native source post was already captured." {
				item.Outcome = "exact_replay"
			} else {
				item.Outcome = "collapsed_duplicate"
			}
			item.Reason = strings.TrimSpace(timelineValue.reason)
			if item.Reason == "" {
				item.Reason = "Matched an already retained semantic event."
			}
		case corrected && added:
			item.Outcome = "user_selected"
			item.Reason = "Restored to the Timeline by the user and recorded as high-authority preference evidence."
		case added:
			item.Outcome = "added"
			item.Reason = strings.TrimSpace(assessment.value.Rationale)
		case selected:
			item.Outcome = "selected"
			item.Reason = strings.TrimSpace(assessment.value.Rationale)
		case evaluated:
			item.Outcome = "not_selected"
			item.Reason = strings.TrimSpace(assessment.value.Rationale)
		default:
			item.Outcome = "captured_only"
			item.Reason = inboxTraceCaptureReason(block, run)
		}
		if item.Reason == "" {
			item.Reason = inboxTraceFallbackReason(item.Outcome)
		}
		item.Reason = compactInboxTraceText(item.Reason, 180)
		if expired && !selected && !hasTimeline {
			// Preserve stage counts without exposing the missed post or its recovery handle.
			item = domain.InboxFlowItem{
				Captured: true, Evaluated: evaluated, Outcome: item.Outcome,
				ReviewExpired: true, Reason: "Review window expired.",
			}
		}
		if inboxTraceMatchesStage(item, stage) {
			filtered = append(filtered, item)
		}
	}

	trace.Total = len(filtered)
	if offset >= len(filtered) {
		return trace, nil
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	trace.Items = append(trace.Items, filtered[offset:end]...)
	return trace, nil
}

func (s *Store) inboxTraceCorrections(ctx context.Context, runID string) (map[string]domain.SelectionCorrection, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id,session_id,run_id,evidence_key,COALESCE(timeline_id,''),action,created_at
		FROM selection_corrections WHERE run_id=? AND undone_at IS NULL`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := map[string]domain.SelectionCorrection{}
	for rows.Next() {
		var value domain.SelectionCorrection
		if err := rows.Scan(&value.ID, &value.SessionID, &value.RunID, &value.EvidenceKey, &value.TimelineID, &value.Action, &value.CreatedAt); err != nil {
			return nil, err
		}
		values[value.EvidenceKey] = value
	}
	return values, rows.Err()
}

func (s *Store) inboxTraceAssessments(ctx context.Context, runID string) (map[string]inboxTraceAssessment, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT evidence_key,assessment_json,selected FROM candidate_assessments WHERE run_id=?`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := map[string]inboxTraceAssessment{}
	for rows.Next() {
		var key, raw string
		var selected int
		if err := rows.Scan(&key, &raw, &selected); err != nil {
			return nil, err
		}
		var assessment storedCandidateAssessment
		if err := json.Unmarshal([]byte(raw), &assessment); err != nil {
			return nil, err
		}
		values[key] = inboxTraceAssessment{value: assessment.CandidateAssessment, selected: selected == 1, decision: assessment.SelectionDecision}
	}
	return values, rows.Err()
}

func (s *Store) inboxTraceTimeline(ctx context.Context, runID string) (map[string]inboxTraceTimeline, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.evidence_key,t.item_json,COALESCE(r.relation,''),COALESCE(r.reason,'')
		FROM timeline_items t
		LEFT JOIN semantic_event_reports r ON r.timeline_id=t.id
		WHERE t.run_id=?`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := map[string]inboxTraceTimeline{}
	for rows.Next() {
		var key, raw, relation, reason string
		if err := rows.Scan(&key, &raw, &relation, &reason); err != nil {
			return nil, err
		}
		var item domain.ReasonedItem
		if err := json.Unmarshal([]byte(raw), &item); err != nil {
			return nil, err
		}
		values[key] = inboxTraceTimeline{item: item, relation: relation, reason: reason}
	}
	return values, rows.Err()
}

func mergeInboxTraceBlock(current, next domain.Block) domain.Block {
	if strings.TrimSpace(next.Author) == "" {
		next.Author = current.Author
	}
	if strings.TrimSpace(next.Text) == "" {
		next.Text = current.Text
	}
	if strings.TrimSpace(next.Permalink) == "" {
		next.Permalink = current.Permalink
	}
	if len(next.CaptureQuality) == 0 {
		next.CaptureQuality = current.CaptureQuality
	}
	return next
}

func inboxTraceMatchesStage(item domain.InboxFlowItem, stage string) bool {
	switch stage {
	case "skipped":
		return item.Outcome == "resurfaced_unchanged" && !item.Evaluated
	case "evaluated":
		return item.Evaluated
	case "selected":
		return item.Selected
	case "added":
		return item.Added
	default:
		return item.Captured
	}
}

func inboxTraceCaptureReason(block domain.Block, run domain.Run) string {
	if run.Error != nil && strings.TrimSpace(run.Error.Message) != "" {
		return fmt.Sprintf("Run stopped before evaluation: %s", strings.TrimSpace(run.Error.Message))
	}
	for _, key := range []string{"reason", "detail"} {
		if value, ok := block.CaptureQuality[key].(string); ok && strings.TrimSpace(value) != "" {
			return compactInboxTraceText(value, 180)
		}
	}
	if verdict, ok := block.CaptureQuality["verdict"].(string); ok && strings.TrimSpace(verdict) != "" && verdict != "complete" {
		return compactInboxTraceText(verdict, 180)
	}
	if issues, ok := block.CaptureQuality["issues"].([]any); ok {
		values := make([]string, 0, len(issues))
		for _, issue := range issues {
			if value, ok := issue.(string); ok && strings.TrimSpace(value) != "" {
				values = append(values, strings.TrimSpace(value))
			}
		}
		if len(values) > 0 {
			return compactInboxTraceText(strings.Join(values, ", "), 180)
		}
	}
	return "Captured as source evidence but not evaluated in this run."
}

func inboxTraceFallbackReason(outcome string) string {
	switch outcome {
	case "added":
		return "Selected and retained as unique Timeline information."
	case "selected":
		return "Selected by reasoning but not retained as a unique Timeline addition."
	case "not_selected":
		return "Evaluated but not selected within this bounded update."
	default:
		return "Captured as source evidence."
	}
}

func compactInboxTraceText(value string, limit int) string {
	value = strings.Join(strings.Fields(value), " ")
	if utf8.RuneCountInString(value) <= limit {
		return value
	}
	runes := []rune(value)
	return strings.TrimSpace(string(runes[:limit])) + "…"
}
