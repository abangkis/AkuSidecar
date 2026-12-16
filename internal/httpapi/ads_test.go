package httpapi

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/engine"
)

func TestHTTPAdsLatestEmptyAndPreviousBatches(t *testing.T) {
	f := newHTTPTimelineFixture(t)
	f.ready(t)
	add := func(id string, ad bool, age time.Duration) {
		at := f.now.Add(-age).Format(time.RFC3339Nano)
		f.seed(t, id, "completed", true)
		f.exec(t, "DELETE FROM timeline_items WHERE session_id=?", id)
		f.exec(t, "UPDATE sessions SET completed_at=?,created_at=? WHERE id=?", at, at, id)
		f.exec(t, "UPDATE runs SET status='completed',completed_at=?,created_at=? WHERE session_id=?", at, at, id)
		f.exec(t, "INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at) VALUES(?,?,'collect_visible','completed','{}',?)", id+"-cmd", id+"-run", at)
		b := domain.Block{EvidenceKey: "linkedin:" + id, Author: "Company", Text: "Captured " + id}
		if ad {
			b.Presentation = map[string]any{"adEvidence": map[string]any{"kind": "platform_ad_label", "source": "linkedin", "label": "Promoted"}}
		}
		data, err := json.Marshal(domain.Observation{Source: domain.SourceLinkedIn, CapturedAt: at, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{b}}}})
		if err != nil {
			t.Fatal(err)
		}
		f.exec(t, "INSERT INTO observations(id,run_id,command_id,source,observation_json,captured_at,created_at) VALUES(?,?,?,'linkedin',?,?,?)", id+"-obs", id+"-run", id+"-cmd", string(data), at, at)
	}
	check := func(before, want string, more bool, n int) {
		t.Helper()
		w := f.serve(sessionUpdatesRequest("GET", "/api/ads?before="+before, ""))
		var out struct {
			BatchID     string
			HasOlder    bool
			Ads         []engine.CapturedAd
			RetainedAds []domain.TimelineItem
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil || out.BatchID != want || out.HasOlder != more || len(out.Ads) != n || len(out.RetainedAds) != 0 {
			t.Fatalf("after %s: %s", before, w.Body.String())
		}
		for _, card := range out.Ads {
			if card.SessionID != want {
				t.Fatal("mixed batches")
			}
		}
	}
	add("oldest", true, 4*time.Hour)
	add("gap", false, 3*time.Hour)
	add("prior", true, 2*time.Hour)
	add("empty", false, time.Hour)
	check("", "empty", true, 0)
	check("empty", "prior", true, 1)
	check("prior", "oldest", false, 1)
	check("oldest", "", false, 0)
	add("newest", true, 0)
	check("", "newest", true, 1)
	check("empty", "prior", true, 1)
	check("newest", "prior", true, 1)
}

func TestHTTPAdsBeforeOrganicPagination(t *testing.T) {
	f := newHTTPTimelineFixture(t)
	f.ready(t)
	f.visible(t, 14)
	const key = "linkedin:http-timeline-00"
	ad := domain.Block{Author: "AML Watcher", EvidenceKey: key, Text: "Upcoming webinar", ContentKind: "post", RelationshipType: "original",
		Permalink:    "https://www.linkedin.com/feed/update/urn:li:share:7519392001784639489/",
		Presentation: map[string]any{"promoted": false, "attributionText": "Promoted", "headline": "70,371 followers", "timestampSource": "unavailable", "timestampAvailability": "unavailable", "permalinkSource": "embed_urn"}}
	obs := domain.Observation{Source: domain.SourceLinkedIn, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{ad}}}}
	raw, err := json.Marshal(obs)
	if err != nil {
		t.Fatal(err)
	}
	at := f.now.Format(time.RFC3339Nano)
	f.exec(t, `INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at) VALUES('old-command','visible-run','collect_visible','completed','{}',?)`, at)
	f.exec(t, `INSERT INTO observations(id,run_id,command_id,source,observation_json,captured_at,created_at) VALUES('old-obs','visible-run','old-command','linkedin',?,?,?)`, string(raw), at, at)
	get := func(path string) []domain.TimelineItem {
		t.Helper()
		return f.response(t, f.serve(sessionUpdatesRequest("GET", path, ""))).Items
	}
	page := get("/api/timeline?limit=12")
	if len(page) != 12 || page[0].ID != "item-01" || page[11].ID != "item-12" {
		t.Fatal("organic page gap", len(page))
	}
	if last := get("/api/timeline?limit=12&offset=12"); len(last) != 1 || last[0].ID != "item-13" {
		t.Fatal("offset counts ads")
	}
	var out struct{ RetainedAds []domain.TimelineItem }
	w := f.serve(sessionUpdatesRequest("GET", "/api/ads", ""))
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil || len(out.RetainedAds) != 1 || out.RetainedAds[0].ID != "item-00" {
		t.Fatal("historical ad missing")
	}
	// A corrected override supersedes the original label, even on a warm cache.
	f.exec(t, `INSERT INTO media_recaptures(id,timeline_id,source,target_url,evidence_key,status,payload_json,created_at) VALUES('old-job','item-00','linkedin',?,?,'queued','{}',?)`, ad.Permalink, key, at)
	f.exec(t, `INSERT INTO timeline_evidence_overrides(timeline_id,recapture_id,evidence_json,updated_at) VALUES('item-00','old-job','{"text":"Organic"}',?)`, at)
	if items := get("/api/timeline?limit=1"); len(items) != 1 || items[0].ID != "item-00" {
		t.Fatal("override did not invalidate classification")
	}
	f.exec(t, "DELETE FROM timeline_evidence_overrides WHERE timeline_id='item-00'")
	if items := get("/api/timeline?limit=1"); len(items) != 1 || items[0].ID != "item-01" {
		t.Fatal("original ad not restored")
	}
}

func TestHTTPAdsRetainedBelowAdmission(t *testing.T) {
	f := newHTTPTimelineFixture(t)
	f.ready(t)
	f.visible(t, 0)
	at := f.now.UTC().Format(time.RFC3339Nano)
	f.exec(t, `UPDATE runs SET created_at=? WHERE id='visible-run'`, at)
	f.exec(t, `INSERT INTO bridge_commands(id,run_id,type,status,payload_json,created_at) VALUES('ads-command','visible-run','collect_visible','completed','{}',?)`, at)
	const key = "linkedin:b2fd9bbacabe9c9b8efc283f"
	block := domain.Block{Author: "AML Watcher", Text: "Canada FATF evaluation", EvidenceKey: key, Presentation: map[string]any{"adEvidence": map[string]any{"kind": "platform_ad_label", "label": "Promoted", "source": "linkedin"}}}
	obs := domain.Observation{Source: domain.SourceLinkedIn, CapturedAt: at, Snapshots: []domain.Snapshot{{Blocks: []domain.Block{block, block}}}}
	raw, err := json.Marshal(obs)
	if err != nil {
		t.Fatal(err)
	}
	f.exec(t, `INSERT INTO observations(id,run_id,command_id,source,observation_json,captured_at,created_at) VALUES('ads-observation','visible-run','ads-command','linkedin',?,?,?)`, string(raw), at, at)
	f.exec(t, `INSERT INTO candidate_assessments(run_id,evidence_key,source,assessment_json,base_score,preference_score,final_score,selected,created_at) VALUES('visible-run',?,'linkedin','{"selectionDecision":{"reason":"below_admission"}}',0.357,-0.10125,0.25575,0,?)`, key, at)
	get := func() []engine.CapturedAd {
		w := f.serve(sessionUpdatesRequest("GET", "/api/ads", ""))
		var out struct{ Ads []engine.CapturedAd }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatal(w.Code, w.Body.String())
		}
		return out.Ads
	}
	ads := get()
	if len(ads) != 1 || ads[0].EvidenceKey != key {
		t.Fatal(ads)
	}
	if w := f.serve(sessionUpdatesRequest("POST", "/api/ads/evaluate", fmt.Sprintf(`{"id":%q}`, ads[0].ID))); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := f.serve(sessionUpdatesRequest("POST", "/api/ads/evaluate", `{"id":"fake","text":"injected"}`)); w.Code != 400 {
		t.Fatal(w.Code)
	}
	var n int
	if err := f.db.QueryRow("SELECT count(*) FROM reasoning_invocations WHERE id GLOB 'adbrief_*' AND phase='candidate_evaluation'").Scan(&n); err != nil || n != 1 {
		t.Fatal("manual evaluation telemetry", n, err)
	}
	f.exec(t, "UPDATE reasoning_invocations SET input_tokens=100,output_tokens=10,created_at=? WHERE id GLOB 'adbrief_*'", at)
	f.exec(t, `UPDATE sessions SET coverage_json='{"budgetAuthority":"automatic"}' WHERE id='visible'`)
	if total, auto, err := f.s.store.DailyTokenUsage(t.Context()); err != nil || total != 110 || auto != 0 {
		t.Fatal("manual budget", total, auto, err)
	}
	if err := f.db.QueryRow("select count(*) from timeline_items").Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	// A failed organic evaluation must not erase accepted ads. Simulate
	// another retained capture with a distinct observation identity.
	f.exec(t, "UPDATE runs SET status='failed' WHERE id='visible-run'")
	blocks := []domain.Block{}
	for i := 0; i < 55; i++ {
		b := block
		b.EvidenceKey = fmt.Sprintf("linkedin:cap-%d", i)
		b.Text = fmt.Sprintf("Independent post %d", i)
		blocks = append(blocks, b)
	}
	obs.Snapshots[0].Blocks = blocks
	raw, err = json.Marshal(obs)
	if err != nil {
		t.Fatal(err)
	}
	f.exec(t, "UPDATE observations SET id='next-ads-observation', observation_json=? WHERE id='ads-observation'", string(raw))
	if cards := get(); len(cards) != 50 || cards[0].EvidenceKey != "linkedin:cap-0" || cards[49].EvidenceKey != "linkedin:cap-49" {
		t.Fatal("independent Ads capacity", len(cards))
	}
	f.exec(t, "DELETE FROM observations WHERE id='next-ads-observation'")
	if len(get()) != 0 {
		t.Fatal("retained stale ads after deletion")
	}
}
