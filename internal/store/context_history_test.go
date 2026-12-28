package store

import (
	"context"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestContentContextLocalSequenceAndEvidenceBoundaries(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	id := insertContentContextTimelineFixture(t, s, false)
	hidden := insertContentContextTimelineFixture(t, s, true)
	at := s.Now().UTC().Add(-6 * time.Hour)
	stamp := func(hours int) string { return at.Add(time.Duration(hours) * time.Hour).Format(time.RFC3339Nano) }
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO semantic_events(id,canonical_claim,first_seen_at,last_seen_at) VALUES('launch','launch',?,?)`, stamp(-1), stamp(4))
	add := func(parent, row, native, text, rel string, h int) {
		t.Helper()
		date := stamp(h)
		if row != id {
			exec(`INSERT INTO timeline_items(id,session_id,run_id,source,evidence_key,rank,item_json,assessment_json,coverage_json,created_at,evidence_snapshot_json)
     SELECT ?,session_id,run_id,source,?,1,'{}','{}','{}',?,'{}' FROM timeline_items WHERE id=?`, row, "key-"+row, date, parent)
		}
		b := domain.Block{PlatformID: native, Permalink: "https://x.com/owner/status/" + native, Author: "Same author", Text: text, PublishedAt: &date}
		if rel == "reply" {
			b.DirectContext = []domain.DirectContext{{Kind: "replies_to", Provenance: "observed_response", Target: domain.ContextObject{Kind: "post", Permalink: "https://x.com/i/status/12345", Availability: "reference_only"}}}
		}
		if row == "undated" {
			b.PublishedAt = nil
		}
		directFixture(t, s, row, b)
		if rel != "" && rel != "reply" {
			exec(`INSERT INTO semantic_event_reports(id,event_id,timeline_id,session_id,run_id,evidence_key,source,relation,confidence,created_at)
    SELECT 'r-'||id,'launch',id,session_id,run_id,evidence_key,source,?,.95,created_at FROM timeline_items WHERE id=?`, rel, row)
		}
	}
	add(id, id, "12345", "Launch announced", "new_event", 0)
	add(id, "before", "12346", "Launch plans", "new_event", -1)
	add(id, "outcome", "12347", "Launch reached 10 users", "new_consequence", 1)
	add(id, "correction", "12348", "Correction to the launch total", "contradiction", 2)
	add(id, "repeat", "12349", " Launch  announced ", "material_update", 3)
	add(id, "same", "12345", "Launch alternate rendering", "material_update", 3)
	add(id, "undated", "12350", "Missing publication date", "material_update", 4)
	add(id, "unrelated", "12351", "Launch, same author and topic", "", 3)
	add(id, "response", "12352", "Follow-up from the thread", "reply", 3)
	add(hidden, "prepared", "12353", "Not yet visible", "material_update", 4)
	add(id, "expired", "12354", "No longer retained", "new_event", -36500)
	add(id, "discarded", "12355", "Rejected event link", "material_update", 4)
	exec("UPDATE semantic_event_reports SET corrected=1 WHERE timeline_id='discarded'")
	got, err := s.ContentContext(ctx, id, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Earlier) != 1 || got.Earlier[0].Text != "Launch plans" || len(got.FollowUp) != 3 {
		t.Fatalf("earlier=%+v follow-up=%+v", got.Earlier, got.FollowUp)
	}
	for i, r := range []string{"new_consequence", "contradiction", "reply"} {
		c := got.FollowUp[i]
		if c.Relation != r || c.At != stamp(i+1) || !c.Published || c.URL == "" || c.Source != domain.SourceX {
			t.Fatalf("citation %d: %+v", i, c)
		}
	}
	m, _, err := s.KeepTimelineFullCopy(ctx, "outcome")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ForgetMemory(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	after, err := s.ContentContext(ctx, id, 5)
	if err != nil || len(after.FollowUp) != 2 || after.FollowUp[0].Relation != "contradiction" {
		t.Fatalf("forgotten citation: %+v err=%v", after.FollowUp, err)
	}
	off, err := s.ScopedContentContext(ctx, id, 5, domain.ContextSources{Library: true})
	if err != nil || len(off.FollowUp)+len(off.Earlier) != 0 {
		t.Fatalf("history disabled: %+v %v", off, err)
	}
}

func TestContentContextIndependentClaimsAndReopenedUndo(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	id := insertContentContextTimelineFixture(t, s, false)
	m, err := s.CreateMemoryRecallStub(ctx, libraryInput("context-other", domain.SourceX, "Quantum systems research notes", "Local context for systems", domain.Now()))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.KeepMemoryFullCopy(ctx, m.ID, domain.MemoryFullCopyInput{Content: "Authored full copy"}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("INSERT INTO memory_retention_claims(memory_item_id,claim_kind,claimed_at) VALUES(?,'saved',?)", m.ID, domain.Now()); err != nil {
		t.Fatal(err)
	}
	saved := domain.ContextSources{Saved: true}
	library := domain.ContextSources{Library: true}
	read := func(scope domain.ContextSources, n, hidden int) domain.ContentContextResult {
		t.Helper()
		result, err := s.ScopedContentContext(ctx, id, 3, scope)
		if err != nil || len(result.Matches) != n || len(result.Dismissed) != hidden {
			t.Fatalf("scope=%+v result=%+v err=%v", scope, result, err)
		}
		return result
	}
	read(domain.ContextSources{History: true}, 0, 0)
	if item := read(saved, 1, 0).Matches[0].Item; !item.Saved || item.PermanentKeep {
		t.Fatal("Saved revealed Library claim")
	}
	if item := read(library, 1, 0).Matches[0].Item; item.Saved || !item.PermanentKeep {
		t.Fatal("Library revealed Saved claim")
	}
	if _, err = s.DoneSavedMemory(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	read(saved, 0, 0)
	read(library, 1, 0)
	in := domain.ContentContextFeedbackInput{MemoryItemID: m.ID, Verdict: domain.ContentContextFeedbackNotRelevant}
	if _, err = s.AddScopedContentContextFeedback(ctx, id, in, saved); err == nil {
		t.Fatal("accepted inaccessible feedback")
	}
	hide := func() string {
		t.Helper()
		e, err := s.AddScopedContentContextFeedback(ctx, id, in, library)
		if err != nil {
			t.Fatal(err)
		}
		read(saved, 0, 0)
		got := read(library, 0, 1)
		if got.Dismissed[0].ID != e.ID || got.Dismissed[0].MemoryItemID != m.ID {
			t.Fatal("wrong undo pair")
		}
		return e.ID
	}
	if _, err = s.UndoContentContextFeedback(ctx, hide()); err != nil {
		t.Fatal(err)
	}
	read(library, 1, 0)
	stale := hide()
	if _, err = s.ForgetMemory(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	read(domain.AllContextSources(), 0, 0)
	if _, err = s.UndoContentContextFeedback(ctx, stale); err == nil {
		t.Fatal("accepted undo after Forget")
	}
}
