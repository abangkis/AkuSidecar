package httpapi

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestBatchRevealPage(t *testing.T) {
	for _, mode := range []string{"show_all", "collapse", "hide"} {
		t.Run(mode, func(t *testing.T) {
			f := newHTTPTimelineFixture(t)
			f.mode(t, mode)
			f.visible(t, 5)
			f.batch(t, "new", "prepared", f.now.Add(time.Hour))
			f.batch(t, "other", "prepared", f.now.Add(time.Hour))
			f.batch(t, "expired", "prepared", f.now.Add(-time.Hour))
			send := func(id, body string, code int) []byte {
				t.Helper()
				w := f.serve(sessionUpdatesRequest("POST", "/api/auto-update/batches/"+id+"/reveal", body))
				if w.Code != code {
					t.Fatalf("%s: %d %s", id, w.Code, w.Body.String())
				}
				return w.Body.Bytes()
			}
			const body = `{"presentation":"append","timelineCapacity":2}`
			send("new", `{"timelineCapacity":51}`, 400)
			send("expired", body, 409)
			var got struct {
				Page       timelinePage
				TimelineMs *int
			}
			if err := json.Unmarshal(send("new", body, 200), &got); err != nil {
				t.Fatal(err)
			}
			p := got.Page
			if got.TimelineMs == nil || len(p.Items) != 3 || p.Items[0].SessionID != "new" || p.Items[1].ID != "item-00" || p.Items[2].ID != "item-01" || len(p.Prepared) != 1 || p.Prepared[0].SessionID != "other" || len(p.Batches) != 2 || p.Batches[0].ItemCount != 5 || p.Batches[1].SessionID != "new" {
				t.Fatalf("items %d batches %+v queue %+v", len(p.Items), p.Batches, p.Prepared)
			}
			send("new", body, 409)
			var legacy map[string]json.RawMessage
			if err := json.Unmarshal(send("other", `{"presentation":"prepend"}`, 200), &legacy); err != nil || len(legacy) != 1 || legacy["batch"] == nil {
				t.Fatalf("legacy response: %v", legacy)
			}
		})
	}
}
func TestBatchRevealCommittedReadFailure(t *testing.T) {
	f := newHTTPTimelineFixture(t)
	f.batch(t, "new", "prepared", f.now.Add(time.Hour))
	f.exec(t, "DROP TABLE timeline_evidence_overrides")
	for _, code := range []int{200, 409} {
		w := f.serve(sessionUpdatesRequest("POST", "/api/auto-update/batches/new/reveal", `{"presentation":"prepend","timelineCapacity":2}`))
		var got struct{ RefreshRequired bool }
		if w.Code != code || code == 200 && (json.Unmarshal(w.Body.Bytes(), &got) != nil || !got.RefreshRequired) {
			t.Fatalf("status %d %s", w.Code, w.Body.String())
		}
	}
}

func TestPageTimingAndMetadata(t *testing.T) {
	f := newHTTPTimelineFixture(t)
	f.visible(t, 12)
	f.exec(t, `WITH RECURSIVE seq(x) AS (VALUES(1) UNION ALL SELECT x+1 FROM seq WHERE x<519)
INSERT INTO sessions(id,intent,status,max_items_per_source,max_items_total,created_at,completed_at,coverage_json)
SELECT 's'||x,'fixture','completed',2,2,'2026-01-01T00:00:00Z','2026-01-01T00:00:00Z','{}' FROM seq`)
	f.exec(t, `INSERT INTO runs(id,session_id,source,ordinal,status,stage,created_at,coverage_json)
SELECT id||'-run',id,'linkedin',0,'completed','completed',created_at,'{}' FROM sessions WHERE id LIKE 's%'`)
	f.exec(t, `INSERT INTO timeline_items(id,session_id,run_id,source,evidence_key,rank,item_json,assessment_json,created_at)
SELECT id||'-item',id,id||'-run','linkedin',id,0,'{}','{}',created_at FROM sessions WHERE id LIKE 's%'`)
	var durations [2][]time.Duration
	var sizes [2]int
	var pages [2]timelinePage
	for round := 0; round < 8; round++ {
		for i := 0; i < 2; i++ {
			j := (round + i) % 2
			req := sessionUpdatesRequest("GET", "/api/timeline?limit=12&offset=0"+[]string{"", "&scope=page"}[j], "")
			start := time.Now()
			w := f.serve(req)
			elapsed := time.Since(start)
			if w.Code != 200 {
				t.Fatal(w.Body.String())
			}
			if round > 0 {
				durations[j] = append(durations[j], elapsed)
				continue
			}
			sizes[j] = w.Body.Len()
			if err := json.Unmarshal(w.Body.Bytes(), &pages[j]); err != nil {
				t.Fatal(err)
			}
		}
	}
	a, b := pages[0], pages[1]
	if len(a.Batches) != 520 || len(b.Batches) != 1 || len(b.Items) != 12 || b.Latest == nil || !reflect.DeepEqual(a.Items, b.Items) || !reflect.DeepEqual(a.Latest, b.Latest) || !reflect.DeepEqual(a.Batches[0], b.Batches[0]) || sizes[1] >= sizes[0] {
		t.Fatalf("batches %d/%d items %d/%d bytes %v", len(a.Batches), len(b.Batches), len(a.Items), len(b.Items), sizes)
	}
	for i, d := range durations {
		slices.Sort(d)
		t.Logf("scope %d: %d bytes, median %v", i, sizes[i], d[len(d)/2])
	}
}
