package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
)

func briefPair(t *testing.T) httpTimelineFixture {
	t.Helper()
	f := newHTTPTimelineFixture(t)
	f.visible(t, 2)
	f.mode(t, "collapse")
	for i, entry := range []struct{ author, text string }{
		{"Seed42", "At Seed42, we’re looking to meet founders building tools. Apply:"},
		{"Other reporter", "Apply to Seed42 and get:\n\n~ Up to $12,000 non-dilutive grant\nThe grant has separate requirements."},
	} {
		id := fmt.Sprintf("item-%02d", i)
		event := fmt.Sprintf("event-%d", i)
		when := f.now.Add(-time.Duration(i+1) * time.Hour).Format(time.RFC3339Nano)
		block := domain.Block{Author: entry.author, Text: entry.text, PublishedAt: &when, EvidenceKey: fmt.Sprintf("linkedin:http-timeline-%02d", i)}
		raw, err := json.Marshal(block)
		if err != nil {
			t.Fatal(err)
		}
		f.exec(t, `UPDATE timeline_items SET evidence_snapshot_json=?,created_at=? WHERE id=?`, string(raw), when, id)
		f.exec(t, `INSERT INTO semantic_events(id,canonical_claim,actor,aliases_json,first_seen_at,last_seen_at)
      VALUES(?,'Private canonical claim',?,'["Seed42"]',?,?)`, event, entry.author, when, when)
		f.exec(t, `INSERT INTO semantic_event_reports(id,event_id,timeline_id,session_id,run_id,evidence_key,source,relation,confidence,reason,created_at)
      SELECT 'report-'||id,?,id,session_id,run_id,evidence_key,source,'new_event',0.92,'Private reasoning',created_at FROM timeline_items WHERE id=?`, event, id)
	}
	return f
}

func briefGet(t *testing.T, f httpTimelineFixture, suffix string, status int) string {
	t.Helper()
	res := f.serve(sessionUpdatesRequest(http.MethodGet, "/api/timeline/"+suffix, ""))
	if res.Code != status {
		t.Fatalf("GET %s %d want %d %s", suffix, res.Code, status, res.Body.String())
	}
	if status == 200 && !strings.Contains(res.Header().Get("Cache-Control"), "no-store") {
		t.Fatal("cacheable Brief")
	}
	return res.Body.String()
}

func readBriefProjection(t *testing.T, f httpTimelineFixture) store.BriefHistory {
	t.Helper()
	raw := briefGet(t, f, "item-00/brief-history", 200)
	var history store.BriefHistory
	if err := json.Unmarshal([]byte(raw), &history); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(raw, "Private") || strings.Contains(raw, "separate requirements") {
		t.Fatalf("unexpected source payload %s", raw)
	}
	return history
}

func TestBriefPriorOfferMustBeIndependentlyCited(t *testing.T) {
	f := briefPair(t)
	result := readBriefProjection(t, f)
	if result.ValidForMS != 300000 || result.Kind != "separate_offer" || result.Relation != "new_event" || result.Prior == nil ||
		result.Prior.Author != "Other reporter" || !strings.Contains(result.Prior.Text, "Up to $12,000") {
		t.Fatalf("%+v", result)
	}
	for _, tc := range []struct{ name, sql string }{
		{"hidden batch", `UPDATE timeline_items SET batch_state='prepared' WHERE id='item-01'`},
		{"expired", `UPDATE timeline_items SET created_at='2001-01-01' WHERE id='item-01'`},
		{"corrected previous", `UPDATE semantic_event_reports SET corrected=1 WHERE timeline_id='item-01'`},
		{"corrected current", `UPDATE semantic_event_reports SET corrected=1 WHERE timeline_id='item-00'`},
		{"no comparison confidence", `UPDATE semantic_event_reports SET confidence=0 WHERE timeline_id='item-00'`},
		{"earlier source gone", `DELETE FROM timeline_items WHERE id='item-01'`},
		{"no earlier capture", `UPDATE timeline_items SET evidence_snapshot_json=NULL WHERE id='item-01'`},
		{"partial prior capture", `UPDATE timeline_items SET evidence_snapshot_json=json_set(evidence_snapshot_json,'$.presentation',json_object('textCompleteness','truncated')) WHERE id='item-01'`},
		{"partial invitation", `UPDATE timeline_items SET evidence_snapshot_json=json_set(evidence_snapshot_json,'$.captureQuality',json_object('verdict','partial')) WHERE id='item-00'`},
		{"wrong exact identity", `UPDATE timeline_items SET evidence_snapshot_json=replace(evidence_snapshot_json,'Seed42','Seed421') WHERE id='item-01'`},
		{"longer actor in invitation", `UPDATE timeline_items SET evidence_snapshot_json=json_set(evidence_snapshot_json,'$.text','At Seed421, we are looking to meet founders.') WHERE id='item-00'`},
		{"same author", `UPDATE timeline_items SET evidence_snapshot_json=replace(evidence_snapshot_json,'Other reporter','Seed42') WHERE id='item-01'`},
		{"grant denied", `UPDATE timeline_items SET evidence_snapshot_json=replace(evidence_snapshot_json,'Up to','No grant of') WHERE id='item-01'`},
		{"current source has its own terms", `UPDATE timeline_items SET evidence_snapshot_json=replace(evidence_snapshot_json,'Apply:','Apply for a grant here.') WHERE id='item-00'`},
		{"unavailable ad", `UPDATE timeline_items SET evidence_snapshot_json=json_set(evidence_snapshot_json,'$.presentation',json('{"adEvidence":{"kind":"platform_ad_label","source":"linkedin","label":"Promoted"}}')) WHERE id='item-01'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := briefPair(t)
			f.exec(t, tc.sql)
			if h := readBriefProjection(t, f); h.Prior != nil {
				t.Fatalf("invalid retained evidence %+v", h.Prior)
			}
		})
	}
	f.mode(t, "show_all")
	briefGet(t, f, "item-00/brief-history", 404)
	briefGet(t, f, "item-00/brief-history?scope=this-post", 400)
	briefGet(t, f, "ad:1/brief-history", 404)
	briefGet(t, f, "a/b/brief-history", 404)
}

func TestBriefLifetimeNeverOutlastsSupportingEvidence(t *testing.T) {
	f := briefPair(t)
	settings, err := f.s.store.GetSettings(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	created := f.now.AddDate(0, 0, -settings.KnowledgeRetentionDays).Add(17 * time.Second).Format(time.RFC3339Nano)
	f.exec(t, `UPDATE timeline_items SET created_at=? WHERE id='item-01'`, created)
	if h := readBriefProjection(t, f); h.Prior == nil || h.ValidForMS != 17000 {
		t.Fatal("citation exceeds remaining retention", h)
	}
	f.clock.nano.Store(f.now.Add(18 * time.Second).UnixNano())
	if h := readBriefProjection(t, f); h.Prior != nil || h.ValidForMS != 0 {
		t.Fatal("citation survived retention", h)
	}
}

func TestBriefFollowsCurrentCorrectionAndDropsStaleComparison(t *testing.T) {
	f := briefPair(t)
	f.exec(t, `UPDATE semantic_event_reports SET event_id='event-1',relation='material_update',confidence=0,corrected=1 WHERE timeline_id='item-00'`)
	f.exec(t, `INSERT INTO semantic_event_corrections(id,report_id,timeline_id,action,from_event_id,from_relation,to_event_id,to_relation,created_at) VALUES('correction','report-item-00','item-00','same_event','event-0','new_event','event-1','material_update','2026-11-03')`)
	// A short introduction ending in a colon is not an independent citation.
	if h := readBriefProjection(t, f); h.Prior != nil || h.CorrectionID != "correction" {
		t.Fatal("incomplete evidence", h)
	}
	f.exec(t, `UPDATE timeline_items SET evidence_snapshot_json=json_set(evidence_snapshot_json,'$.text','The first report on this event.') WHERE id='item-01'`)
	if h := readBriefProjection(t, f); h.Kind != "same_event" || !h.Corrected || h.CorrectionID != "correction" || h.Prior == nil || h.Prior.Text != "The first report on this event." {
		t.Fatal("user correction lost", h)
	}
	f.exec(t, `UPDATE semantic_event_reports SET corrected=1 WHERE timeline_id='item-01'`)
	if h := readBriefProjection(t, f); h.Prior != nil {
		t.Fatal("stale prior persisted after correction")
	}
}

func TestBriefContextRequiresOnePostScopeAndLiveMembership(t *testing.T) {
	f := briefPair(t)
	const path = "item-00/brief-topics?scope=this-post"
	for _, suffix := range []string{"", "?scope=all", "?scope=this-post&scope=all"} {
		briefGet(t, f, "item-00/brief-topics"+suffix, 400)
	}
	ctx := t.Context()
	s := f.s.store
	topic, err := s.CreateLivingTopic(ctx, "Confidential topic")
	if err != nil {
		t.Fatal(err)
	}
	memory, _, err := s.ReadLaterTimeline(ctx, "item-00")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.AddLivingTopicMember(ctx, topic.ID, memory.ID); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(briefGet(t, f, path, 200)); got != `{"topics":["Confidential topic"]}` {
		t.Fatal(got)
	}
	if got := briefGet(t, f, "item-01/brief-topics?scope=this-post", 200); strings.Contains(got, "Confidential") {
		t.Fatal("same tag leaked")
	}
	if got := briefGet(t, f, "item-00/brief-history", 200); strings.Contains(got, "Confidential") {
		t.Fatal("history leaked")
	}
	before := f.count(t, `SELECT COUNT(*) FROM memory_items`)
	if _, err = s.RemoveLivingTopicMember(ctx, topic.ID, memory.ID); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(briefGet(t, f, path, 200)); got != `{"topics":[]}` {
		t.Fatal("stale link", got)
	}
	if before != f.count(t, `SELECT COUNT(*) FROM memory_items`) || f.count(t, `SELECT COUNT(*) FROM living_topic_memberships`) != 0 {
		t.Fatal("read changed membership")
	}
	f.exec(t, `UPDATE timeline_items SET batch_state='prepared' WHERE id='item-00'`)
	briefGet(t, f, path, 404)
	briefGet(t, f, "item-00/brief-history", 404)
}
