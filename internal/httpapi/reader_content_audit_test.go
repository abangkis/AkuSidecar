package httpapi

import (
	"context"
	"encoding/json"
	"testing"
)

func TestReaderContentSettlement(t *testing.T) {
	s, token := splitTestServer(t)
	e := &pendingSplitAction{
		action:  splitCaptureAction{ID: "split_readiness", Type: "open_native_post", Source: "instagram"},
		claimed: true, readerForegroundVerified: true, readerCollection: "idle", result: make(chan splitActionResult, 1),
	}
	s.splitCapture.actions = []*pendingSplitAction{e}
	body := `{"ok":true,"result":{"state":"native_post_opened","readerContent":{"state":"unverified","readerMode":"tab","reason":"card_only","waitMs":10000,"retry":"none","visibility":{"firstHiddenMs":300,"hiddenSamples":2,"recovered":true}}}}`
	w := splitRequest(s, token, s.splitCapture.key, "POST", "/api/bridge/split-capture/results/"+e.action.ID, body)
	if w.Code != 204 {
		t.Fatalf("settlement %d: %s", w.Code, w.Body)
	}
	if !(<-e.result).OK {
		t.Fatal("unverified content rejected the action")
	}
	rows, err := s.engine.ReadSplitActionAudit(context.Background(), "", 10)
	if err != nil || len(rows) != 1 || rows[0].Outcome != "accepted" || rows[0].ActionID != e.action.ID {
		t.Fatalf("%+v %v", rows, err)
	}
	r := rows[0].Reader
	if r == nil || r.FirstHiddenMS != 300 || r.HiddenSamples != 2 || !r.Recovered {
		t.Fatal(r)
	}
	if r == nil || r.State != "unverified" || r.Reason != "card_only" || r.WaitMS != 10000 || r.Mode != "tab" || r.Source != "instagram" {
		t.Fatalf("%+v", r)
	}
}

func TestReaderContentMinimizationEvidence(t *testing.T) {
	e := &pendingSplitAction{action: splitCaptureAction{Type: "open_native_post", Source: "x"}}
	for i, visibility := range []string{`{"firstHiddenMs":0,"hiddenSamples":4,"recovered":false}`, `{"hiddenSamples":4}`, `"unknown"`} {
		v := splitActionResult{OK: true, Result: json.RawMessage(`{"readerContent":{"state":"hidden","reason":"minimized","readerMode":"window","retry":"none","waitMs":900,"visibility":` + visibility + `}}`)}
		r := projectReaderContent(e, v)
		if r.State != "hidden" || r.Reason != "minimized" || r.WaitMS != 900 || r.Recovered {
			t.Fatal(r)
		}
		if (r.HiddenSamples == 4) != (i == 0) {
			t.Fatal(visibility, r)
		}
	}
}

func TestReaderContentProjection(t *testing.T) {
	e := &pendingSplitAction{action: splitCaptureAction{Type: "open_native_post", Source: "linkedin"}, readerCollection: "active"}
	project := func(raw string) splitActionResult { return splitActionResult{OK: true, Result: json.RawMessage(raw)} }
	v := project(`{"source":"x","url":"PRIVATE","readerContent":{"reason":"unmatched_text","readerMode":"window","waitMs":10000,"retry":"skipped","state":"unverified","text":"PRIVATE"}}`)
	r := projectReaderContent(e, v)
	if r.Source != "linkedin" || r.Mode != "window" || r.Collection != "active" || r.WaitMS != 10000 || r.Reason != "unmatched_text" || r.Retry != "skipped" || r.State != "unverified" {
		t.Fatal(r)
	}
	old := projectReaderContent(e, project(`{"readerContent":{"readerMode":"tab","waitMs":0,"attempted":true,"state":"ready"}}`))
	if old.State != "ready" || old.Retry != "unknown" || old.WaitMS != 0 {
		t.Fatal(old)
	}
	for _, raw := range []string{"{}", `{"readerContent":{"state":"ready"}}`, "invalid"} {
		if r := projectReaderContent(e, project(raw)); r.State != "unobserved" || r.WaitMS != -1 {
			t.Fatal(r)
		}
	}
	e.directReader = true
	if r := projectReaderContent(e, v); r.Route != "direct" || r.State != "unobserved" {
		t.Fatal(r)
	}
	e.readerManualForegroundRequired = true
	if r := projectReaderContent(e, v); r.Reason != "manual_required" {
		t.Fatal(r)
	}
	if r := projectReaderContent(e, splitActionResult{}); r.Reason != "rejected" {
		t.Fatal(r)
	}
}
