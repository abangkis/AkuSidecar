package store

import (
	"context"
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestHybridHeadlessV1HistorySurvivesReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "history.db")
	defaults := domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true)
	defaults.CollectionMode = "browser"
	defaults.ActiveSources = []domain.Source{domain.SourceX, domain.SourceFacebook}
	state, err := Open(path, defaults)
	if err != nil {
		t.Fatal(err)
	}
	defer state.Close()
	session, err := createVisibleUpdateSession(state, ctx, "Historical collection", defaults)
	if err != nil {
		t.Fatal(err)
	}

	// Keep the historical wire format independent of today's policy writer.
	const archived = `{"collectionPolicy":"hybrid_headless_v1","collectionSources":["x","facebook"],"collectionSourceDrivers":{"x":"headless","facebook":"browser"}}`
	if _, err := state.db.ExecContext(ctx, "UPDATE sessions SET coverage_json=?, status='completed', completed_at=? WHERE id=?", archived, domain.Now(), session.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := state.db.ExecContext(ctx, "UPDATE runs SET status='completed' WHERE session_id=?", session.ID); err != nil {
		t.Fatal(err)
	}
	for i, run := range session.Runs {
		key := string(run.Source) + ":post:12345"
		post := domain.ReasonedItem{EvidenceKey: key, Author: "Example", WhatChanged: "Archived " + key}
		raw, err := json.Marshal(post)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := state.db.ExecContext(ctx, `INSERT INTO timeline_items(id,session_id,run_id,source,evidence_key,rank,item_json,assessment_json,coverage_json,created_at)
 VALUES(?,?,?,?,?,?,?,'{}','{}',?)`, "saved-"+key, session.ID, run.ID, run.Source, key, i, string(raw), domain.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if err := state.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path, defaults)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	got, err := reopened.GetSession(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]any
	if err := json.Unmarshal([]byte(archived), &want); err != nil {
		t.Fatal(err)
	}
	for key, value := range want {
		if !reflect.DeepEqual(got.Coverage[key], value) {
			t.Fatalf("%s=%v want %v", key, got.Coverage[key], value)
		}
	}
	items, err := reopened.ListSessionItems(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	timeline, err := reopened.ListTimeline(ctx, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	for view, rows := range map[string][]domain.TimelineItem{"session": items, "timeline": timeline} {
		if len(rows) != 2 {
			t.Fatalf("%s: got %d archived items", view, len(rows))
		}
		for i, row := range rows {
			run := session.Runs[i]
			key := string(run.Source) + ":post:12345"
			if row.ID != "saved-"+key || row.RunID != run.ID || row.SessionID != session.ID || row.Source != run.Source || row.EvidenceKey != key || row.Item.WhatChanged != "Archived "+key {
				t.Fatalf("%s: archived item %d changed: %+v", view, i, row)
			}
		}
	}
}

func TestDailySourcePlansStayDistinctFromGlobalHeadless(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name, mode             string
		daily                  []domain.Source
		x, instagram, linkedin string
	}{
		{"X", "browser", []domain.Source{domain.SourceX}, "headless", "browser", "browser"},
		{"Instagram", "browser", []domain.Source{domain.SourceInstagram}, "browser", "headless", "browser"},
		{"both", "browser", []domain.Source{domain.SourceX, domain.SourceInstagram}, "headless", "headless", "browser"},
		{"global with Daily", "headless", []domain.Source{domain.SourceX}, "headless", "headless", "headless"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := openTestStore(t)
			saved, err := state.GetSettings(ctx)
			if err != nil {
				t.Fatal(err)
			}
			settings := saved
			settings.CollectionMode = tc.mode
			settings.ActiveSources = []domain.Source{domain.SourceFacebook, domain.SourceLinkedIn, domain.SourceX, domain.SourceInstagram}
			session, err := state.CreateDailySourceUpdateSession(ctx, "Daily routes", settings, domain.UpdatePolicy{Trigger: domain.UpdateTriggerUser, Delivery: domain.UpdateDeliveryVisible, BudgetAuthority: domain.BudgetAuthorityUser}, tc.daily)
			if err != nil {
				t.Fatal(err)
			}
			got, err := state.GetSession(ctx, session.ID)
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]any{"x": tc.x, "instagram": tc.instagram, "linkedin": tc.linkedin, "facebook": "browser"}
			if got.Coverage["collectionPolicy"] != "hybrid_headless_v1" || !reflect.DeepEqual(got.Coverage["collectionSourceDrivers"], want) {
				t.Fatalf("unexpected plan: %+v want %v", got.Coverage, want)
			}
			after, err := state.GetSettings(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if after.CollectionMode != saved.CollectionMode || !reflect.DeepEqual(after.ActiveSources, saved.ActiveSources) {
				t.Fatal("Daily changed saved preferences")
			}
		})
	}
}
