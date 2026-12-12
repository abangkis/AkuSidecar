package main

import (
	"context"
	"io"
	"log"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/collection/workerassets"
	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/engine"
	"github.com/abangkis/AkuSidecar/internal/reasoning"
	"github.com/abangkis/AkuSidecar/internal/store"
)

func TestStartupCollectionPreference(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "startup.db")
	defaults := domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true)
	db, err := store.Open(path, defaults)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.CompleteOnboarding(ctx, []domain.Source{domain.SourceX}); err != nil {
		t.Fatal(err)
	}
	saved, err := db.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	saved.CollectionMode = collection.BackendHeadless
	if err := db.SaveSettings(ctx, saved); err != nil {
		t.Fatal(err)
	}
	archiveID := saveHistoricalUpdate(t, db, saved)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = store.Open(path, defaults)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	check := func(manual, wantChange bool, want domain.Settings) {
		t.Helper()
		got, changed, err := loadStartupSettings(ctx, db, manual)
		if err != nil || changed != wantChange || !reflect.DeepEqual(got, want) {
			t.Fatalf("manual=%t recovered=%t mode=%s err=%v, expected recovered=%t mode=%s and unchanged unrelated settings", manual, changed, got.CollectionMode, err, wantChange, want.CollectionMode)
		}
		persisted, err := db.GetSettings(ctx)
		if err != nil || !reflect.DeepEqual(persisted, want) {
			t.Fatalf("unexpected persisted settings: %v", err)
		}
	}
	check(true, false, saved)
	if legacyHeadlessEnabled {
		check(false, false, saved)
		return
	}
	saved.CollectionMode = "browser"
	check(false, true, saved)
	check(false, false, saved)
	history, err := db.GetSession(ctx, archiveID)
	if err != nil {
		t.Fatal(err)
	}
	if history.Coverage["collectionPolicy"] != "hybrid_headless_v1" || !reflect.DeepEqual(history.Coverage["collectionSourceDrivers"], map[string]any{"x": "headless"}) {
		t.Fatalf("historical collection plan changed: %v", history.Coverage)
	}
	rows, err := db.ListTimeline(ctx, 10, 0)
	if err != nil || len(rows) != 1 || rows[0].SessionID != archiveID || rows[0].RunID != history.Runs[0].ID || rows[0].Item.WhatChanged != "Archived text" {
		t.Fatalf("historical Timeline changed: rows=%v err=%v", rows, err)
	}

	runtime := engine.New(db, reasoning.Deterministic{}, config.Config{Capture: config.CaptureConfig{MaxAcquisitionRounds: 2}}, log.New(io.Discard, "", 0))
	owner, err := captureruntime.New(&diagnosticOperatorProcess{done: make(chan error), driver: "browser"})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Terminate()
	defer func() { runtime.Shutdown(); runtime.WaitForIdle(time.Second) }()
	if err := runtime.AttachCaptureRuntime(ctx, owner); err != nil {
		t.Fatal(err)
	}
	launcher := newLegacyHeadlessLauncher(workerassets.Paths{}, "", "", "", nil)
	coordinator := collection.NewCoordinator(owner, nil, launcher.validate)
	runtime.AttachCollectionCoordinator(coordinator)
	restored, err := runtime.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	coordinator.Request(restored.CollectionMode)
	if s := coordinator.Status(); s.Requested != "browser" || s.Effective != "browser" || s.Pending || s.Failure != "" || s.HeadlessAvailable {
		t.Fatalf("unexpected startup status: %+v", s)
	}
	stale := restored
	stale.CollectionMode = collection.BackendHeadless
	if _, err := runtime.SaveSettings(ctx, stale); err == nil {
		t.Fatal("a new Headless preference was accepted after recovery")
	}
	check(false, false, saved)
	if _, err := runtime.StartVisibleUpdate(ctx, "before bridge"); err == nil {
		t.Fatal("startup recovery bypassed Bridge readiness")
	}
	runtime.RecordHeartbeat(engine.ExpectedHeartbeat())
	session, err := runtime.StartVisibleUpdate(ctx, "after recovery")
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.CancelSession(ctx, session.ID)
	if len(session.Runs) != 1 || session.Runs[0].Source != domain.SourceX || session.Coverage["collectionPolicy"] != nil {
		t.Fatalf("unexpected session: %+v", session)
	}
	command, err := runtime.ClaimCommand(ctx, session.Runs[0].ID, "browser-fixture")
	if err != nil || command == nil {
		t.Fatalf("Browser could not claim Update: %v", err)
	}
	stamp, ok := command.Payload["captureRuntime"].(map[string]any)
	if !ok || stamp["driver"] != "browser" {
		t.Fatalf("unexpected driver: %v", stamp)
	}
}

func saveHistoricalUpdate(t *testing.T, db *store.Store, settings domain.Settings) string {
	t.Helper()
	ctx := context.Background()
	archived, err := db.CreateUpdateSession(ctx, "Historical update", settings, domain.UpdatePolicy{
		Trigger: domain.UpdateTriggerUser, Delivery: domain.UpdateDeliveryVisible, BudgetAuthority: domain.BudgetAuthorityUser,
	})
	if err != nil {
		t.Fatal(err)
	}
	run := archived.Runs[0]
	item := domain.TimelineItem{
		ID: "historical-item", EvidenceKey: "x:post:12345", Source: run.Source,
		SessionID: archived.ID, RunID: run.ID,
		Item: domain.ReasonedItem{EvidenceKey: "x:post:12345", WhatChanged: "Archived text"},
	}
	if err := db.CompleteRun(ctx, run, domain.ReasoningResult{}, nil, []domain.TimelineItem{item}, map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if err := db.FinalizeSession(ctx, archived.ID); err != nil {
		t.Fatal(err)
	}
	return archived.ID
}
