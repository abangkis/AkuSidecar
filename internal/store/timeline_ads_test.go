package store

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestTimelineAdPages(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	session, first := insertSemanticTimelineFixture(t, s, "new_event")
	runs, err := s.listRuns(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	run := runs[0].ID
	add := func(id string, b domain.Block, source string, rank int) {
		t.Helper()
		b.EvidenceKey = source + ":" + id
		raw, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.db.ExecContext(ctx, `INSERT INTO timeline_items(id,session_id,run_id,source,evidence_key,rank,item_json,assessment_json,coverage_json,created_at,evidence_snapshot_json) VALUES(?,?,?,?,?,?,'{}','{}','{}',?,?)`, id, session.ID, run, source, b.EvidenceKey, rank, domain.Now(), string(raw)); err != nil {
			t.Fatal(err)
		}
	}
	legacy := domain.Block{Author: "AML Watcher", Text: "The payment moves fast.", Permalink: "https://www.linkedin.com/feed/update/urn:li:share:7519392001784639489/", ContentKind: "post", RelationshipType: "original", Presentation: map[string]any{"attributionText": "Promoted", "promoted": false, "headline": "70,371 followers", "timestampSource": "unavailable", "timestampAvailability": "unavailable", "permalinkSource": "embed_urn"}}
	add("aml", legacy, "linkedin", 1)
	legacy.Text = "I was promoted today"
	add("body", legacy, "linkedin", 2)
	explicit := domain.Block{Presentation: map[string]any{"adEvidence": map[string]any{"kind": "platform_ad_label", "source": "x", "label": "Iklan"}}}
	add("xad", explicit, "x", 3)
	add("mismatch", explicit, "linkedin", 4)
	legacy.Text = "Company update"
	legacy.Presentation["adLabelVersion"] = 2
	add("negative", legacy, "linkedin", 5)
	add("prepared", explicit, "x", 6)
	if _, err = s.db.ExecContext(ctx, "UPDATE timeline_items SET batch_state='prepared' WHERE id='prepared'"); err != nil {
		t.Fatal(err)
	}
	ids := func(items []domain.TimelineItem) []string {
		var result []string
		for _, item := range items {
			result = append(result, item.ID)
		}
		return result
	}
	for _, mode := range []string{"show_all", "collapse", "hide"} {
		settings, err := s.GetSettings(ctx)
		if err != nil {
			t.Fatal(err)
		}
		settings.SemanticEventMode = mode
		if err = s.SaveSettings(ctx, settings); err != nil {
			t.Fatal(err)
		}
		for page, want := range [][]string{{first, "body"}, {"mismatch", "negative"}, nil} {
			items, err := s.ListTimeline(ctx, 2, 2*page)
			if err != nil || !reflect.DeepEqual(ids(items), want) {
				t.Fatalf("%s page %d got %v want %v err %v", mode, page, ids(items), want, err)
			}
		}
	}
	ads, err := s.RetainedTimelineAds(ctx)
	if err != nil || !reflect.DeepEqual(ids(ads), []string{"aml", "xad"}) {
		t.Fatal(ids(ads), err)
	}
	if _, err = s.db.ExecContext(ctx, "UPDATE timeline_items SET batch_state='visible' WHERE id='prepared'"); err != nil {
		t.Fatal(err)
	}
	ads, err = s.RetainedTimelineAds(ctx)
	if err != nil || len(ads) != 3 {
		t.Fatal(ids(ads), err)
	}
	// The read path leaves the historical product records intact.
	if item, err := s.TimelineItem(ctx, "aml"); err != nil || item.Evidence.Author != "AML Watcher" {
		t.Fatal(err)
	}
}

func TestTimelineAdBeforeHorizon(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	session, first := insertSemanticTimelineFixture(t, s, "new_event")
	runs, err := s.listRuns(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE timeline_items SET evidence_snapshot_json='{"presentation":{"adEvidence":{"kind":"platform_ad_label","source":"x","label":"Ad"}}}' WHERE id=?`, first); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i<1001)
 INSERT INTO timeline_items(id,session_id,run_id,source,evidence_key,rank,item_json,assessment_json,coverage_json,created_at)
 SELECT 'entry-'||i,?,?,'x','x:'||i,i,'{}','{}','{}',? FROM n`, session.ID, runs[0].ID, domain.Now()); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"collapse", "hide"} {
		got, err := s.timelinePageIDs(ctx, mode, 2, 999)
		if err != nil || !reflect.DeepEqual(got, []string{"entry-1000"}) {
			t.Fatal(mode, got, err)
		}
	}
}
