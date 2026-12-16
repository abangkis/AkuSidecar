package httpapi

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/engine"
)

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
