package httpapi

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/collection"
	"github.com/abangkis/AkuSidecar/internal/engine"
	"log"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

const testCommentProfile = "https://www.linkedin.com/in/alice"
const testCommentURL = "https://www.linkedin.com/feed/update/urn:li:activity:12345678/"

func TestLinkedInCommentTargetAndAdmission(t *testing.T) {
	for _, kind := range []string{"activity", "share", "ugcPost"} {
		short := "https://www.linkedin.com/posts/author-" + kind + "-12345678-abcd?tracking=1"
		if url, _ := canonicalCommentPost(short); url != "https://www.linkedin.com/feed/update/urn:li:"+kind+":12345678/" {
			t.Fatalf("invalid target %q", url)
		}
	}
	ref := domain.DirectContext{Kind: "feed_comment", ActorURL: testCommentProfile, Provenance: "observed_dom", Target: domain.ContextObject{Kind: "comment", Availability: "reference_only"}}
	entry := domain.TimelineItem{Source: domain.SourceLinkedIn, Evidence: &domain.Block{Permalink: testCommentURL + "?tracking=discard", PlatformID: "linkedin:activity:12345678", DirectContext: []domain.DirectContext{ref}}}
	if u, a := commentTarget(entry); u != testCommentURL || a != testCommentProfile {
		t.Fatalf("not bound %q %q", u, a)
	}
	for _, mutate := range []func(*domain.Block){
		func(b *domain.Block) { b.Permalink = "https://example.org/?url=" + testCommentURL },
		func(b *domain.Block) { b.PlatformID = "linkedin:activity:88888888" },
		func(b *domain.Block) { b.DirectContext[0].ActorURL = "" },
		func(b *domain.Block) { b.DirectContext[0].ActorURL += "?id=123" },
		func(b *domain.Block) {
			b.DirectContext[0].Target.Availability = "captured"
			b.DirectContext[0].Target.Text = "already available"
		},
		func(b *domain.Block) {
			other := ref
			other.ActorURL += "-another"
			b.DirectContext = append(b.DirectContext, other)
		},
	} {
		b := *entry.Evidence
		b.DirectContext = []domain.DirectContext{ref}
		mutate(&b)
		if u, _ := commentTarget(domain.TimelineItem{Source: entry.Source, Evidence: &b}); u != "" {
			t.Fatal("unsafe or redundant lookup")
		}
	}
	a := splitCaptureAction{Type: "linkedin_comment", Source: "linkedin", TimelineID: "item", LookupIntent: "manual"}
	if err := validateSplitAction(a); err != nil {
		t.Fatal(err)
	}
	a.URL = testCommentURL
	if validateSplitAction(a) == nil {
		t.Fatal("client-supplied target")
	}
	a.URL = ""
	a.ActorURL = testCommentProfile
	if validateSplitAction(a) == nil {
		t.Fatal("client-supplied actor")
	}
}

func TestLinkedInCommentResultIsProfileBound(t *testing.T) {
	a := splitCaptureAction{ActorURL: testCommentProfile, URL: testCommentURL}
	row := domain.DirectContext{Kind: "feed_comment", MatchBasis: "actor_profile", ActorURL: a.ActorURL, Provenance: "observed_dom", CapturedAt: "2026-01-01T00:00:00Z", Target: domain.ContextObject{Kind: "comment", Availability: "partial", Text: "body"}}
	check := func(want bool) {
		raw, _ := json.Marshal(commentResponse{Status: "found", PostURL: testCommentURL, DirectContext: []domain.DirectContext{row}})
		if validatedCommentResult(a, splitActionResult{OK: true, Result: raw}).OK != want {
			t.Fatalf("unexpected result for %+v", row)
		}
	}
	check(true)
	row.ObservedText = "made up a trigger"
	check(false)
	row.ObservedText = ""
	row.ActorURL += "-different"
	check(false)
}

func TestLinkedInCommentActiveBoundToClaimAndOwner(t *testing.T) {
	s, token := splitTestServer(t)
	tr := s.splitCapture
	e := &pendingSplitAction{action: splitCaptureAction{ID: "one", Type: "linkedin_comment"}, claimed: true}
	tr.actions = []*pendingSplitAction{e}
	get := func(key string) int { return splitRequest(s, token, key, "GET", commentActivePath+"one", "").Code }
	if get("wrong") == 204 || get(tr.key) != 204 {
		t.Fatal("invalid capture owner check")
	}
	for _, typ := range []string{"ping", "probe_source_sessions"} {
		probe := &pendingSplitAction{action: splitCaptureAction{Type: typ}}
		tr.actions = []*pendingSplitAction{probe}
		if tr.commentContended(nil) {
			t.Fatal("probe blocked admission")
		}
		tr.actions = append(tr.actions, e)
		if get(tr.key) != 204 {
			t.Fatal("probe interrupted observation")
		}
	}
	work := &pendingSplitAction{action: splitCaptureAction{Type: "dispatch"}}
	tr.actions = append(tr.actions, work)
	if get(tr.key) != 423 || !tr.commentContended(nil) {
		t.Fatal("collection must win")
	}
	work.completed = true
	if get(tr.key) != 204 || !tr.commentContended(nil) {
		t.Fatal("completed work blocked owner or another lookup allowed")
	}
	e.detached = true
	if get(tr.key) != 409 {
		t.Fatal("continued after close")
	}
	tr.actions = nil
}

func TestLinkedInCommentDiagnosticsAreBoundedAndAnonymous(t *testing.T) {
	var logData bytes.Buffer
	srv := &Server{logger: log.New(&logData, "", 0)}
	for _, tt := range []struct {
		reason, phase, cleanup string
		elapsed                int
		valid                  bool
	}{
		{"reader_left", "read", "closed", 700, true},
		{"document_changed", "document", "preserved", 125, true},
		{"tab_moved", "window", "failed", 10, true},
		{"matched", "read", "none", 10, false},
		{"reader_left", testCommentURL, "closed", 1, false},
		{testCommentProfile, "read", "closed", 1, false},
		{"reader_left", "read", "secret", 1, false},
		{"reader_left", "read", "closed", 60001, false},
	} {
		logData.Reset()
		raw, _ := json.Marshal(map[string]any{"status": "cancelled", "postUrl": testCommentURL, "cached": true,
			"diagnostics": map[string]any{"phase": tt.phase, "reason": tt.reason, "cleanup": tt.cleanup, "elapsedMs": tt.elapsed, "token": "secret"}})
		got := validatedCommentResult(splitCaptureAction{}, splitActionResult{OK: true, Result: raw})
		srv.logCommentResult(got)
		data := string(got.Result) + logData.String()
		if !got.OK || strings.Contains(data, "linkedin.com") || strings.Contains(data, "secret") || strings.Contains(data, "cached") ||
			strings.Contains(string(got.Result), "diagnostics") != tt.valid || strings.Contains(logData.String(), "reason="+tt.reason) != tt.valid {
			t.Fatal(data)
		}
	}
}

func TestLinkedInCommentSettingsDefaultAndChoices(t *testing.T) {
	s := domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true)
	s.LinkedInCommentMode = ""
	s.Normalize()
	if s.LinkedInCommentMode != "manual" {
		t.Fatal("legacy profile should require explicit click")
	}
	for _, mode := range []string{"manual", "local", "on_open", "always"} {
		s.LinkedInCommentMode = mode
		if err := s.Validate(); (err != nil) != (mode == "always") {
			t.Fatalf("%s: %v", mode, err)
		}
	}
}

// Exercise both authenticated HTTP paths with a fake browser and a real
// organic Timeline row. No LinkedIn requests, provider or browser process.
func TestLinkedInCommentSplitRoundTrip(t *testing.T) {
	s, token := splitTestServer(t)
	ctx := t.Context()
	settings, err := s.store.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.ActiveSources = []domain.Source{domain.SourceLinkedIn}
	settings.LinkedInCommentMode = "manual"
	if err := s.store.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	s.engine.RecordHeartbeat(engine.ExpectedHeartbeat())
	owner, err := captureruntime.New(&collectionUIFixtureProcess{splitLeaseProcess: splitLeaseProcess{done: make(chan error, 1)}, mode: "browser"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.Terminate)
	if err = s.SetSplitCaptureRuntime(owner); err != nil {
		t.Fatal(err)
	}
	if err = s.engine.AttachCaptureRuntime(ctx, owner); err != nil {
		t.Fatal(err)
	}
	coordinator := collection.NewBrowserCoordinator(owner, func(context.Context, string, uint64) (captureruntime.Process, error) {
		t.Error("unexpected owner replacement")
		return nil, captureruntime.ErrUnavailable
	})
	coordinator.SetBrowserCollector(owner.Snapshot().Generation, collectionUIFixtureCollector{})
	s.engine.AttachCollectionCoordinator(coordinator)

	db, err := sql.Open("sqlite", s.store.Path())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := httpTimelineFixture{sessionUpdatesFixture: sessionUpdatesFixture{s, db}, now: time.Now()}
	f.visible(t, 1)
	post := "https://www.linkedin.com/feed/update/urn:li:activity:1234567890000000000/"
	ref := domain.DirectContext{Kind: "feed_comment", ActorURL: testCommentProfile, Provenance: "observed_dom", Target: domain.ContextObject{Kind: "comment", Availability: "reference_only"}}
	block := domain.Block{PlatformID: "linkedin:activity:1234567890000000000", Permalink: post, DirectContext: []domain.DirectContext{ref}}
	raw, _ := json.Marshal(block)
	f.exec(t, "UPDATE timeline_items SET evidence_snapshot_json=? WHERE id='item-00'", string(raw))
	const path = "/api/split-capture/actions"
	const body = `{"type":"linkedin_comment","source":"linkedin","timelineId":"item-00","lookupIntent":"manual"}`
	if w := splitRequest(s, token, "", "POST", path, strings.Replace(body, "manual", "on_open", 1)); w.Code != 409 || !strings.Contains(w.Body.String(), "comment_local") {
		t.Fatalf("manual gate %d %s", w.Code, w.Body)
	}
	probeLease, err := owner.Acquire()
	if err != nil {
		t.Fatal(err)
	}
	probe := &pendingSplitAction{action: splitCaptureAction{Type: "ping", ID: "ping"}, claimed: true, runtimeLease: probeLease}
	tr := s.splitCapture
	tr.mu.Lock()
	tr.actions = append(tr.actions, probe)
	tr.mu.Unlock()
	defer func() { tr.mu.Lock(); tr.removeAction(probe); tr.mu.Unlock() }()
	ch := make(chan *httptest.ResponseRecorder, 1)
	go func() { ch <- splitRequest(s, token, "", "POST", path, body) }()
	key := s.splitCapture.key
	w := splitRequest(s, token, key, "GET", "/api/bridge/split-capture/next", "")
	var claim struct {
		Action splitCaptureAction `json:"action"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &claim) != nil || claim.Action.ActorURL != testCommentProfile || claim.Action.URL != post {
		select {
		case got := <-ch:
			t.Fatalf("rejected %s", got.Body)
		default:
			t.Fatalf("claim: %s", w.Body)
		}
	}
	if w := splitRequest(s, token, key, "GET", commentActivePath+claim.Action.ID, ""); w.Code != 204 {
		t.Fatalf("inactive: %s", w.Body)
	}
	collectionLease, err := owner.Acquire()
	if err != nil {
		t.Fatal(err)
	}
	blocked := splitRequest(s, token, key, "GET", commentActivePath+claim.Action.ID, "")
	collectionLease.Release()
	if blocked.Code != 423 {
		t.Fatalf("other work not prioritized: %d", blocked.Code)
	}
	res := `{"ok":true,"result":{"status":"found","postUrl":"https://www.linkedin.com/feed/update/urn:li:activity:1234567890000000000/","directContext":[{"kind":"feed_comment","actorUrl":"https://www.linkedin.com/in/alice","provenance":"observed_dom","matchBasis":"actor_profile","capturedAt":"2026-01-01T00:00:00Z","target":{"kind":"comment","availability":"captured","text":"Verified comment"}}]}}`
	if w := splitRequest(s, token, key, "POST", "/api/bridge/split-capture/results/"+claim.Action.ID, res); w.Code != 204 {
		t.Fatal(w.Body)
	}
	select {
	case got := <-ch:
		if got.Code != 200 || !strings.Contains(got.Body.String(), "Verified comment") {
			t.Fatal(got.Body)
		}
	case <-time.After(time.Second):
		t.Fatal("missing UI result")
	}
	item, err := s.store.OrganicTimelineItem(ctx, "item-00")
	if err != nil || item.Evidence.DirectContext[0].Target.Text != "" {
		t.Fatal("unexpected write to Timeline")
	}
}
