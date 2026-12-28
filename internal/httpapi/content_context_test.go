package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
)

func TestContentContextHTTPRouteIsGETOnlyAndBounded(t *testing.T) {
	server, _ := openLibraryHTTPFixture(t)
	for _, test := range []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{name: "missing Timeline", method: http.MethodGet, path: "/api/timeline/missing/content-context", want: http.StatusNotFound},
		{name: "unknown source", method: http.MethodGet, path: "/api/timeline/missing/content-context?include=private", want: http.StatusBadRequest},
		{name: "ambiguous scope", method: http.MethodGet, path: "/api/timeline/missing/content-context?include=history&include=library", want: http.StatusBadRequest},
		{name: "zero limit", method: http.MethodGet, path: "/api/timeline/missing/content-context?limit=0", want: http.StatusBadRequest},
		{name: "large limit", method: http.MethodGet, path: "/api/timeline/missing/content-context?limit=6", want: http.StatusBadRequest},
		{name: "non numeric limit", method: http.MethodGet, path: "/api/timeline/missing/content-context?limit=nope", want: http.StatusBadRequest},
		{name: "mutation method", method: http.MethodPost, path: "/api/timeline/missing/content-context", want: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			response := httptest.NewRecorder()
			server.api().ServeHTTP(response, request)
			if response.Code != test.want {
				t.Fatalf("status=%d want=%d body=%s", response.Code, test.want, response.Body.String())
			}
		})
	}
}

func TestContentContextHTTPReturnsBoundedPublicMatchReasonAndProjection(t *testing.T) {
	server, state := openLibraryHTTPFixture(t)
	ctx := context.Background()
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.ActiveSources = []domain.Source{domain.SourceX}
	if err := state.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	session, err := state.CreateUpdateSession(ctx, "content context HTTP fixture", settings, domain.UpdatePolicy{
		Trigger: domain.UpdateTriggerUser, Delivery: domain.UpdateDeliveryVisible, BudgetAuthority: domain.BudgetAuthorityUser,
	})
	if err != nil || len(session.Runs) != 1 {
		t.Fatalf("session=%+v err=%v", session, err)
	}
	run := session.Runs[0]
	evidenceKey := "x:http-content-context"
	reasoned := domain.ReasonedItem{
		EvidenceKey: evidenceKey, Source: domain.SourceX,
		WhatChanged: "Quantum systems research update", WhyItMatters: "Quantum systems research context",
		SourceURL: "https://x.com/reader/status/http-content-context", Author: "Timeline Author",
	}
	assessment := domain.CandidateAssessment{
		EvidenceKey: evidenceKey, TopicTags: []string{"quantum", "research"},
	}
	if err := state.CompleteRun(ctx, run,
		domain.ReasoningResult{Items: []domain.ReasonedItem{reasoned}, CandidateAssessments: []domain.CandidateAssessment{assessment}},
		[]store.ScoredAssessment{{Assessment: assessment, Selected: true}},
		[]domain.TimelineItem{{ID: "timeline-http-content-context", SessionID: session.ID, RunID: run.ID, Source: domain.SourceX, EvidenceKey: evidenceKey, Item: reasoned}},
		map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if err := state.FinalizeSession(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	memoryInput := libraryHTTPInput("2502")
	memoryInput.Identity.CanonicalEvidenceKey = "x:http-content-context-memory"
	memoryInput.Identity.CanonicalPermalink = "https://x.com/reader/status/2502"
	memoryInput.Title = "Quantum systems research context"
	memoryInput.Summary = "Local context for the update"
	memoryInput.Tags = []string{"quantum", "research"}
	memory, err := state.CreateMemoryRecallStub(ctx, memoryInput)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := state.KeepMemoryFullCopy(ctx, memory.ID, domain.MemoryFullCopyInput{Content: "private retained context payload"}); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/timeline/timeline-http-content-context/content-context?limit=5", nil)
	response := httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	var payload struct {
		Matches []struct {
			Item        map[string]json.RawMessage `json:"item"`
			MatchReason string                     `json:"matchReason"`
		} `json:"matches"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Matches) != 1 {
		t.Fatalf("matches=%+v", payload.Matches)
	}
	if !strings.Contains(response.Header().Get("Cache-Control"), "no-store") {
		t.Fatal("context must not be cached")
	}
	for _, scope := range []string{"", "history", "topics"} {
		restricted := httptest.NewRecorder()
		server.api().ServeHTTP(restricted, httptest.NewRequest(http.MethodGet, request.URL.String()+"&include="+scope, nil))
		if restricted.Code != http.StatusOK || strings.Contains(restricted.Body.String(), memory.ID) {
			t.Fatalf("scope %q leaked a Library result: %s", scope, restricted.Body.String())
		}
	}
	var returnedID, returnedTitle, reason string
	if err := json.Unmarshal(payload.Matches[0].Item["id"], &returnedID); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(payload.Matches[0].Item["title"], &returnedTitle); err != nil {
		t.Fatal(err)
	}
	reason = payload.Matches[0].MatchReason
	if returnedID != memory.ID || returnedTitle != memoryInput.Title || reason == "" {
		t.Fatalf("match id=%q title=%q reason=%q", returnedID, returnedTitle, reason)
	}
	if !strings.Contains(strings.ToLower(reason), "quantum") || strings.Contains(reason, "author") {
		t.Fatalf("unexpected deterministic reason=%q", reason)
	}
	for _, forbidden := range []string{"fullContent", "provenance", "actions", "identityDigest", "contentFingerprint", "lifecycleState", "fullContentVersionId", "contentBytes", "reason"} {
		if _, exists := payload.Matches[0].Item[forbidden]; exists {
			t.Fatalf("context item exposed private field %q: %s", forbidden, response.Body.String())
		}
	}

	feedbackRequest := httptest.NewRequest(http.MethodPost, "/api/timeline/timeline-http-content-context/content-context-feedback", strings.NewReader(`{"memoryItemId":"`+memory.ID+`","verdict":"not_relevant"}`))
	feedbackRequest.Header.Set("Content-Type", "application/json")
	feedbackResponse := httptest.NewRecorder()
	server.api().ServeHTTP(feedbackResponse, feedbackRequest)
	if feedbackResponse.Code != http.StatusCreated {
		t.Fatalf("feedback status=%d body=%s", feedbackResponse.Code, feedbackResponse.Body.String())
	}
	var feedbackPayload struct {
		Feedback domain.ContentContextFeedbackEvent `json:"feedback"`
	}
	if err := json.NewDecoder(feedbackResponse.Body).Decode(&feedbackPayload); err != nil {
		t.Fatal(err)
	}
	if feedbackPayload.Feedback.ID == "" || feedbackPayload.Feedback.Verdict != domain.ContentContextFeedbackNotRelevant || feedbackPayload.Feedback.ResultRank != 1 {
		t.Fatalf("feedback=%+v", feedbackPayload.Feedback)
	}

	suppressedRequest := httptest.NewRequest(http.MethodGet, "/api/timeline/timeline-http-content-context/content-context?limit=5", nil)
	suppressedResponse := httptest.NewRecorder()
	server.api().ServeHTTP(suppressedResponse, suppressedRequest)
	if suppressedResponse.Code != http.StatusOK || !strings.Contains(suppressedResponse.Body.String(), `"matches":[]`) {
		t.Fatalf("suppressed status=%d body=%s", suppressedResponse.Code, suppressedResponse.Body.String())
	}

	var reopened domain.ContentContextResult
	if err := json.Unmarshal(suppressedResponse.Body.Bytes(), &reopened); err != nil || len(reopened.Dismissed) != 1 || reopened.Dismissed[0].ID != feedbackPayload.Feedback.ID || strings.Contains(suppressedResponse.Body.String(), returnedTitle) {
		t.Fatalf("expected only the hidden relationship handle: %s", suppressedResponse.Body.String())
	}
	undoRequest := httptest.NewRequest(http.MethodPost, "/api/content-context-feedback/"+reopened.Dismissed[0].ID+"/undo", nil)
	undoResponse := httptest.NewRecorder()
	server.api().ServeHTTP(undoResponse, undoRequest)
	if undoResponse.Code != http.StatusOK || !strings.Contains(undoResponse.Body.String(), `"verdict":"clear"`) {
		t.Fatalf("undo status=%d body=%s", undoResponse.Code, undoResponse.Body.String())
	}
}

func TestContentContextHTTPReturnsDirectEvidenceWithoutLexicalTerms(t *testing.T) {
	server, state := openLibraryHTTPFixture(t)
	ctx := context.Background()
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.ActiveSources = []domain.Source{domain.SourceX}
	session, err := state.CreateUpdateSession(ctx, "direct HTTP fixture", settings, domain.UpdatePolicy{Trigger: domain.UpdateTriggerUser, Delivery: domain.UpdateDeliveryVisible, BudgetAuthority: domain.BudgetAuthorityUser})
	if err != nil {
		t.Fatal(err)
	}
	run := session.Runs[0]
	command, err := state.StartRun(ctx, run.ID, map[string]any{"source": run.Source})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = state.ClaimCommand(ctx, run.ID, "direct-context-test"); err != nil {
		t.Fatal(err)
	}
	key := "x:status:12345"
	quote := domain.DirectContext{Kind: "quotes", Provenance: "observed_dom", Target: domain.ContextObject{Kind: "post", ID: "67890", Permalink: "https://x.com/parent/status/67890", Text: "Inline quote evidence", Availability: "captured"}}
	reply := domain.DirectContext{Kind: "replies_to", Provenance: "observed_response", Target: domain.ContextObject{Kind: "post", ID: "99999", Permalink: "https://x.com/parent/status/99999", Text: "Captured reply target", Availability: "captured"}}
	block := domain.Block{EvidenceKey: key, PlatformID: key, Permalink: "https://x.com/owner/status/12345", Text: "!", QuotedPost: map[string]any{"text": "Inline quote evidence", "permalink": "https://x.com/parent/status/67890"}, DirectContext: []domain.DirectContext{quote, reply}}
	if err = state.SaveObservation(ctx, command.ID, run.ID, domain.Observation{Source: run.Source, CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{Blocks: []domain.Block{block}}}, Coverage: map[string]any{"status": "complete"}}); err != nil {
		t.Fatal(err)
	}
	item := domain.ReasonedItem{EvidenceKey: key, Source: run.Source, SourceURL: block.Permalink}
	assessment := domain.CandidateAssessment{EvidenceKey: key}
	if err = state.CompleteRun(ctx, run, domain.ReasoningResult{Items: []domain.ReasonedItem{item}}, []store.ScoredAssessment{{Assessment: assessment, Selected: true}}, []domain.TimelineItem{{ID: "direct-http", SessionID: session.ID, RunID: run.ID, Source: run.Source, EvidenceKey: key, Item: item}}, map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if err = state.FinalizeSession(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	server.api().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/timeline/direct-http/content-context", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d %s", response.Code, response.Body.String())
	}
	var result domain.ContentContextResult
	if err = json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.DirectContext) != 1 || result.DirectContext[0].Kind != "replies_to" || result.DirectContext[0].Target.Text != "Captured reply target" || len(result.Matches) != 0 || len(result.TopicInsights) != 0 {
		t.Fatalf("quote leaked or reply missing: %+v", result)
	}
	timelineItem, timelineErr := state.TimelineItem(ctx, "direct-http")
	if timelineErr != nil || timelineItem.Evidence == nil || timelineItem.Evidence.QuotedPost["text"] != "Inline quote evidence" || len(timelineItem.Evidence.DirectContext) != 2 {
		t.Fatalf("quote capture not retained on Timeline: %+v %v", timelineItem.Evidence, timelineErr)
	}
}

func TestContentContextHTTPReturnsAllMatchingAccountComments(t *testing.T) {
	server, state := openLibraryHTTPFixture(t)
	ctx := context.Background()
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.ActiveSources = []domain.Source{domain.SourceLinkedIn}
	session, err := state.CreateUpdateSession(ctx, "synthetic comments", settings, domain.UpdatePolicy{Trigger: domain.UpdateTriggerUser, Delivery: domain.UpdateDeliveryVisible, BudgetAuthority: domain.BudgetAuthorityUser})
	if err != nil {
		t.Fatal(err)
	}
	run := session.Runs[0]
	command, err := state.StartRun(ctx, run.ID, map[string]any{"source": run.Source})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = state.ClaimCommand(ctx, run.ID, "synthetic-comments-test"); err != nil {
		t.Fatal(err)
	}
	first := domain.DirectContext{Kind: "feed_comment", Actor: "Synthetic account", ActorURL: "https://www.linkedin.com/in/synthetic", MatchBasis: "actor_profile", ObservedText: "Synthetic account commented", Provenance: "observed_dom", Target: domain.ContextObject{Kind: "comment", ID: "12345", Text: "First observed comment", Availability: "captured"}}
	second := first
	second.Target.ID = "67890"
	second.Target.Text = "Second observed comment"
	missing := first
	missing.Target = domain.ContextObject{Kind: "comment", ID: "99999", Availability: "reference_only", CaptureReason: "comment_body_not_observed"}
	first.CommentReadErrorCount = 1
	key := "linkedin:activity:1234567890123456789"
	block := domain.Block{EvidenceKey: key, PlatformID: key, Permalink: "https://www.linkedin.com/feed/update/urn:li:activity:1234567890123456789/", Text: "Synthetic post", DirectContext: []domain.DirectContext{first, second, missing}}
	if err = state.SaveObservation(ctx, command.ID, run.ID, domain.Observation{Source: run.Source, CapturedAt: domain.Now(), Snapshots: []domain.Snapshot{{Blocks: []domain.Block{block}}}, Coverage: map[string]any{"status": "complete"}}); err != nil {
		t.Fatal(err)
	}
	item := domain.ReasonedItem{EvidenceKey: key, Source: run.Source, SourceURL: block.Permalink}
	if err = state.CompleteRun(ctx, run, domain.ReasoningResult{Items: []domain.ReasonedItem{item}}, []store.ScoredAssessment{{Assessment: domain.CandidateAssessment{EvidenceKey: key}, Selected: true}}, []domain.TimelineItem{{ID: "comments-http", SessionID: session.ID, RunID: run.ID, Source: run.Source, EvidenceKey: key, Item: item}}, map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if err = state.FinalizeSession(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	server.api().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/timeline/comments-http/content-context", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d %s", response.Code, response.Body.String())
	}
	var result domain.ContentContextResult
	if err = json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.DirectContext) != 3 || result.DirectContext[0].Target.Text != first.Target.Text || result.DirectContext[1].Target.Text != second.Target.Text || result.DirectContext[2].Target.CaptureReason != "comment_body_not_observed" || result.DirectContext[0].MatchBasis != "actor_profile" || result.DirectContext[0].CommentReadErrorCount != 1 {
		t.Fatalf("comments or diagnostics lost: %+v", result)
	}
}
