package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

type routineMemoryTimelineFixture struct {
	Session domain.Session
	Run     domain.Run
	Item    domain.TimelineItem
}

func createRoutineMemoryTimelineFixture(t *testing.T, state *Store, ctx context.Context, sessionStatus string, evidenceKey string) routineMemoryTimelineFixture {
	t.Helper()
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	session, err := createVisibleUpdateSession(state, ctx, "routine memory fixture", settings)
	if err != nil {
		t.Fatal(err)
	}
	runs, err := state.listRuns(ctx, session.ID)
	if err != nil || len(runs) == 0 {
		t.Fatalf("runs=%+v err=%v", runs, err)
	}
	run := runs[0]
	command, err := state.StartRun(ctx, run.ID, map[string]any{"source": run.Source})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := state.ClaimCommand(ctx, run.ID, "routine-memory-test"); err != nil {
		t.Fatal(err)
	}
	publishedAt := "2026-08-29T10:00:00Z"
	statusID := strings.TrimPrefix(evidenceKey, "x:routine-memory:")
	block := domain.Block{
		EvidenceKey: evidenceKey,
		PlatformID:  statusID,
		Author:      "Example Author",
		Text:        "A bounded source body retained only as recall metadata for " + statusID + ".",
		Permalink:   "https://x.com/example/status/" + statusID + "?utm_source=feed",
		PublishedAt: &publishedAt,
		Media: []map[string]any{{
			"kind": "image", "url": "https://pbs.twimg.com/media/example-" + statusID + ".jpg",
			"altText": "bounded preview",
		}},
	}
	if err := state.SaveObservation(ctx, command.ID, run.ID, domain.Observation{
		Source: run.Source, CapturedAt: publishedAt,
		Snapshots: []domain.Snapshot{{Blocks: []domain.Block{block}}},
		Coverage:  map[string]any{"status": "complete"},
	}); err != nil {
		t.Fatal(err)
	}
	assessment := domain.CandidateAssessment{
		EvidenceKey: evidenceKey, TopicTags: []string{"local ai", "memory"},
		TopicFacets: []string{"ai_models"},
	}
	item := domain.ReasonedItem{
		ID: evidenceKey, EvidenceKey: evidenceKey, Source: run.Source,
		WhatChanged: "A bounded source update.", WhyItMatters: "It is useful to the user's workflow.",
		SourceURL: "https://x.com/example/status/" + statusID, Author: "Example Author",
		PublishedAt: &publishedAt,
	}
	itemRaw, _ := json.Marshal(item)
	assessmentRaw, _ := json.Marshal(assessment)
	if _, err := state.db.ExecContext(ctx, `
		INSERT INTO candidate_assessments(run_id,evidence_key,source,assessment_json,item_json,base_score,preference_score,final_score,selected,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?)`, run.ID, evidenceKey, run.Source, string(assessmentRaw), string(itemRaw), .8, 0, .8, 1, publishedAt); err != nil {
		t.Fatal(err)
	}
	timelineID := "timeline-routine-memory-" + evidenceKey
	if _, err := state.db.ExecContext(ctx, `
		INSERT INTO timeline_items(id,session_id,run_id,source,evidence_key,rank,item_json,assessment_json,coverage_json,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?)`, timelineID, session.ID, run.ID, run.Source, evidenceKey, 0, string(itemRaw), string(assessmentRaw), "{}", publishedAt); err != nil {
		t.Fatal(err)
	}
	if sessionStatus == "completed" || sessionStatus == "partial" {
		if _, err := state.db.ExecContext(ctx, `UPDATE runs SET status='completed',stage='completed',completed_at=? WHERE id=?`, publishedAt, run.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := state.db.ExecContext(ctx, `UPDATE sessions SET status=?,completed_at=? WHERE id=?`, sessionStatus, publishedAt, session.ID); err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := state.TimelineItem(ctx, timelineID)
	if err != nil {
		t.Fatal(err)
	}
	return routineMemoryTimelineFixture{Session: session, Run: run, Item: loaded}
}

func TestRoutineMoreNeverOwnsMemory(t *testing.T) {
	for _, status := range []string{"completed", "partial", "running"} {
		ctx := context.Background()
		state := openTestStore(t)
		f := createRoutineMemoryTimelineFixture(t, state, ctx, status, "x:routine-memory:1001")
		for _, direction := range []string{"more", "more", "less", "more"} {
			input := domain.Feedback{Direction: direction, Origin: "calibration"}
			if direction == "less" {
				input.Reason = stringPointer("not_interested")
			}
			feedback, err := state.AddFeedback(ctx, f.Item.ID, input)
			if err != nil || feedback.Origin != "routine" {
				t.Fatal(feedback, err)
			}
			if n := storeFeatureCount(t, state, "SELECT count(*) FROM memory_items"); n != 0 {
				t.Fatal("implicit save", n)
			}
		}
		if n := storeFeatureCount(t, state, "SELECT count(*) FROM preference_learning_ledger"); n != 4 {
			t.Fatal(n)
		}
		if status != "running" {
			saved, _, err := state.ReadLaterTimeline(ctx, f.Item.ID)
			if err != nil || !saved.Saved || saved.PermanentKeep {
				t.Fatal("explicit save after More", err)
			}
		}
	}
}
func TestRoutineLessPreservesFullCopyAndIndependentMemory(t *testing.T) {
	ctx := context.Background()
	state := openTestStore(t)
	fullCopyFixture := createRoutineMemoryTimelineFixture(t, state, ctx, "completed", "x:routine-memory:1010")
	if _, err := state.AddFeedback(ctx, fullCopyFixture.Item.ID, domain.Feedback{Direction: "more"}); err != nil {
		t.Fatal(err)
	}
	if _, err := state.CreateMemoryRecallStub(ctx, routineMoreMemoryInput(fullCopyFixture.Item)); err != nil {
		t.Fatal(err)
	}
	items, err := state.ListMemoryItems(ctx, false, 10)
	if err != nil || len(items) != 1 {
		t.Fatalf("full-copy fixture memories=%+v err=%v", items, err)
	}
	fullCopyID := items[0].ID
	if _, err := state.KeepMemoryFullCopy(ctx, fullCopyID, domain.MemoryFullCopyInput{Content: "keep this full copy"}); err != nil {
		t.Fatal(err)
	}
	if _, err := state.AddFeedback(ctx, fullCopyFixture.Item.ID, domain.Feedback{Direction: "less", Reason: stringPointer("not_interested")}); err != nil {
		t.Fatal(err)
	}
	kept, err := state.MemoryItem(ctx, fullCopyID)
	if err != nil || kept.LifecycleState != domain.MemoryStateActive || kept.RetentionTier != domain.MemoryTierFullCopy || kept.FullContent == nil || *kept.FullContent != "keep this full copy" {
		t.Fatalf("Less removed full copy=%+v err=%v", kept, err)
	}
	var provenance int
	if err := state.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM memory_provenance WHERE memory_item_id=?`, fullCopyID).Scan(&provenance); err != nil {
		t.Fatal(err)
	}
	if provenance != 1 {
		t.Fatalf("Less changed historical provenance on full copy=%d", provenance)
	}

	independentFixture := createRoutineMemoryTimelineFixture(t, state, ctx, "completed", "x:routine-memory:1011")
	if _, err := state.AddFeedback(ctx, independentFixture.Item.ID, domain.Feedback{Direction: "more"}); err != nil {
		t.Fatal(err)
	}
	if _, err := state.CreateMemoryRecallStub(ctx, routineMoreMemoryInput(independentFixture.Item)); err != nil {
		t.Fatal(err)
	}
	items, err = state.ListMemoryItems(ctx, false, 10)
	if err != nil || len(items) != 2 {
		t.Fatalf("independent fixture memories=%+v err=%v", items, err)
	}
	var independentID string
	for _, item := range items {
		if item.CanonicalEvidenceKey == independentFixture.Item.EvidenceKey {
			independentID = item.ID
		}
	}
	if independentID == "" {
		t.Fatalf("independent fixture memory not found: %+v", items)
	}
	if _, err := state.RecordMemoryProvenance(ctx, domain.MemoryProvenance{
		MemoryItemID: independentID, ProvenanceKind: "captured", Source: domain.SourceX,
		CanonicalEvidenceKey: independentFixture.Item.EvidenceKey, SourceURL: independentFixture.Item.Item.SourceURL,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := state.AddFeedback(ctx, independentFixture.Item.ID, domain.Feedback{Direction: "less", Reason: stringPointer("not_interested")}); err != nil {
		t.Fatal(err)
	}
	retained, err := state.MemoryItem(ctx, independentID)
	if err != nil || retained.LifecycleState != domain.MemoryStateActive || retained.RetentionTier != domain.MemoryTierRecall {
		t.Fatalf("Less removed independently retained memory=%+v err=%v", retained, err)
	}
	if err := state.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM memory_provenance WHERE memory_item_id=?`, independentID).Scan(&provenance); err != nil {
		t.Fatal(err)
	}
	if provenance != 2 {
		t.Fatalf("Less removed independent provenance=%d", provenance)
	}
}

func TestTimelineKeepFullCopyUsesAuthoritativeEvidenceAndReleaseRestoresRecall(t *testing.T) {
	ctx := context.Background()
	state := openTestStore(t)
	fixture := createRoutineMemoryTimelineFixture(t, state, ctx, "completed", "x:routine-memory:1030")

	kept, alreadyKept, err := state.KeepTimelineFullCopy(ctx, fixture.Item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if alreadyKept || kept.RetentionTier != domain.MemoryTierFullCopy || kept.FullContent == nil || *kept.FullContent != fixture.Item.Evidence.Text {
		t.Fatalf("authoritative Keep=%+v already=%v", kept, alreadyKept)
	}
	var feedbacks, keepActions, manualProvenance int
	if err := state.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM feedback_events WHERE timeline_id=?`, fixture.Item.ID).Scan(&feedbacks); err != nil {
		t.Fatal(err)
	}
	if err := state.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM memory_actions WHERE memory_item_id=? AND action='keep_full_copy'`, kept.ID).Scan(&keepActions); err != nil {
		t.Fatal(err)
	}
	if err := state.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM memory_provenance WHERE memory_item_id=? AND provenance_kind='manual' AND reason='timeline_keep_full_copy'`, kept.ID).Scan(&manualProvenance); err != nil {
		t.Fatal(err)
	}
	if feedbacks != 0 || keepActions != 1 || manualProvenance != 1 {
		t.Fatalf("Keep wrote unexpected audit feedback=%d keepActions=%d manual=%d", feedbacks, keepActions, manualProvenance)
	}
	projected, err := state.TimelineItem(ctx, fixture.Item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if projected.PersonalMemory == nil || projected.PersonalMemory.RetentionTier != domain.MemoryTierFullCopy {
		t.Fatalf("Timeline did not restore full-copy projection=%+v", projected.PersonalMemory)
	}

	repeated, alreadyKept, err := state.KeepTimelineFullCopy(ctx, fixture.Item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !alreadyKept || repeated.ID != kept.ID || repeated.FullContent == nil || *repeated.FullContent != *kept.FullContent {
		t.Fatalf("idempotent Keep=%+v already=%v original=%+v", repeated, alreadyKept, kept)
	}
	if err := state.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM memory_actions WHERE memory_item_id=? AND action='keep_full_copy'`, kept.ID).Scan(&keepActions); err != nil {
		t.Fatal(err)
	}
	if keepActions != 1 {
		t.Fatalf("idempotent Keep duplicated action count=%d", keepActions)
	}

	if _, err := state.AddFeedback(ctx, fixture.Item.ID, domain.Feedback{Direction: "less", Reason: stringPointer("not_interested")}); err != nil {
		t.Fatal(err)
	}
	lessKept, err := state.MemoryItem(ctx, kept.ID)
	if err != nil || lessKept.RetentionTier != domain.MemoryTierFullCopy || lessKept.FullContent == nil {
		t.Fatalf("Less downgraded explicitly kept copy=%+v err=%v", lessKept, err)
	}

	released, err := state.ReleaseMemoryFullCopy(ctx, kept.ID)
	if err != nil {
		t.Fatal(err)
	}
	if released.RetentionTier != domain.MemoryTierRecall || released.FullContent != nil || released.ContentBytes != 0 {
		t.Fatalf("Release did not downgrade full copy=%+v", released)
	}
	projected, err = state.TimelineItem(ctx, fixture.Item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if projected.PersonalMemory == nil || projected.PersonalMemory.RetentionTier != domain.MemoryTierRecall {
		t.Fatalf("Timeline did not restore released recall projection=%+v", projected.PersonalMemory)
	}

	if err := state.RemoveMemory(ctx, kept.ID); err != nil {
		t.Fatal(err)
	}
	recreated, alreadyKept, err := state.KeepTimelineFullCopy(ctx, fixture.Item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if alreadyKept || recreated.ID == kept.ID || recreated.RetentionTier != domain.MemoryTierFullCopy {
		t.Fatalf("Keep after ordinary Remove=%+v already=%v previous=%s", recreated, alreadyKept, kept.ID)
	}
}

func TestTimelineKeepFullCopyRejectsNonFinalBlankAndForgottenEvidence(t *testing.T) {
	ctx := context.Background()
	state := openTestStore(t)
	nonFinal := createRoutineMemoryTimelineFixture(t, state, ctx, "running", "x:routine-memory:1040")
	if _, _, err := state.KeepTimelineFullCopy(ctx, nonFinal.Item.ID); !errors.Is(err, ErrTimelineMemoryNotEligible) {
		t.Fatalf("non-final Keep err=%v", err)
	}
	if items, err := state.ListMemoryItems(ctx, false, 10); err != nil || len(items) != 0 {
		t.Fatalf("non-final Keep created memory items=%+v err=%v", items, err)
	}
	if err := state.CancelSession(ctx, nonFinal.Session.ID); err != nil {
		t.Fatal(err)
	}

	blank := createRoutineMemoryTimelineFixture(t, state, ctx, "completed", "x:routine-memory:1041")
	var observationRaw string
	if err := state.db.QueryRowContext(ctx, `SELECT observation_json FROM observations WHERE run_id=? LIMIT 1`, blank.Item.RunID).Scan(&observationRaw); err != nil {
		t.Fatal(err)
	}
	var observation domain.Observation
	if err := json.Unmarshal([]byte(observationRaw), &observation); err != nil {
		t.Fatal(err)
	}
	observation.Snapshots[0].Blocks[0].Text = "   "
	updatedObservation, err := json.Marshal(observation)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := state.db.ExecContext(ctx, `UPDATE observations SET observation_json=? WHERE run_id=?`, string(updatedObservation), blank.Item.RunID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := state.KeepTimelineFullCopy(ctx, blank.Item.ID); !errors.Is(err, ErrTimelineMemoryTextUnavailable) {
		t.Fatalf("blank-text Keep err=%v", err)
	}

	forgotten := createRoutineMemoryTimelineFixture(t, state, ctx, "completed", "x:routine-memory:1042")
	if _, err := state.AddFeedback(ctx, forgotten.Item.ID, domain.Feedback{Direction: "more"}); err != nil {
		t.Fatal(err)
	}
	if _, err := state.CreateMemoryRecallStub(ctx, routineMoreMemoryInput(forgotten.Item)); err != nil {
		t.Fatal(err)
	}
	items, err := state.ListMemoryItems(ctx, false, 10)
	if err != nil || len(items) != 1 {
		t.Fatalf("forgotten fixture projection=%+v err=%v", items, err)
	}
	forgottenID := items[0].ID
	if _, err := state.ForgetMemory(ctx, forgottenID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := state.KeepTimelineFullCopy(ctx, forgotten.Item.ID); !errors.Is(err, ErrMemoryTombstoned) {
		t.Fatalf("forgotten Keep err=%v", err)
	}
}

func TestRoutineMoreRejectsDeletedSurvivorWithoutCreatingMemory(t *testing.T) {
	ctx := context.Background()
	state := openTestStore(t)
	fixture := createRoutineMemoryTimelineFixture(t, state, ctx, "completed", "x:routine-memory:1005")
	if _, err := state.db.ExecContext(ctx, `DELETE FROM timeline_items WHERE id=?`, fixture.Item.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := state.AddFeedback(ctx, fixture.Item.ID, domain.Feedback{Direction: "more"}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("deleted survivor err=%v", err)
	}
	var memories int
	if err := state.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM memory_items`).Scan(&memories); err != nil {
		t.Fatal(err)
	}
	if memories != 0 {
		t.Fatalf("deleted survivor projected memory count=%d", memories)
	}
}

func TestLegacyRecallSurvivesOperationalRetention(t *testing.T) {
	ctx := context.Background()
	state := openTestStore(t)
	retained := createRoutineMemoryTimelineFixture(t, state, ctx, "completed", "x:routine-memory:1006")
	if _, err := state.AddFeedback(ctx, retained.Item.ID, domain.Feedback{Direction: "more"}); err != nil {
		t.Fatal(err)
	}
	if _, err := state.CreateMemoryRecallStub(ctx, routineMoreMemoryInput(retained.Item)); err != nil {
		t.Fatal(err)
	}
	memoryItems, err := state.ListMemoryItems(ctx, false, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(memoryItems) != 1 {
		t.Fatalf("memory items=%+v", memoryItems)
	}
	memoryID := memoryItems[0].ID
	other := createRoutineMemoryTimelineFixture(t, state, ctx, "completed", "x:routine-memory:1007")
	if _, err := state.db.ExecContext(ctx, `UPDATE sessions SET completed_at='2000-01-01T00:00:00Z' WHERE id=?`, retained.Session.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := state.db.ExecContext(ctx, `UPDATE sessions SET completed_at='2000-01-02T00:00:00Z' WHERE id=?`, other.Session.ID); err != nil {
		t.Fatal(err)
	}
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	result, err := state.EnforceRetention(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	if result.RemovedSessions == 0 {
		t.Fatalf("retention did not remove the old operational session: %+v", result)
	}
	if _, err := state.MemoryItem(ctx, memoryID); err != nil {
		t.Fatalf("retention removed personal memory: %v", err)
	}
}

func stringPointer(value string) *string { return &value }
