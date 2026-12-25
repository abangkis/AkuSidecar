package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestDiscoveryHTTPPreviewAndFollow(t *testing.T) {
	server, s := openLibraryHTTPFixture(t)
	ctx := context.Background()
	input := libraryHTTPInput("9311")
	input.Title = "Startup grant"
	item, err := s.CreateMemoryRecallStub(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	post := func(route, body string, code int) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/living-topics/"+route, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		reply := httptest.NewRecorder()
		server.api().ServeHTTP(reply, req)
		if reply.Code != code {
			t.Fatalf("%d %s", reply.Code, reply.Body)
		}
		return reply.Body.String()
	}
	query := `{"queries":["grant"],"sources":["memory"],"seeds":[]}`
	if !strings.Contains(post("discover", query, 200), item.ID) {
		t.Fatal("missing evidence")
	}
	post("discover/analysis", `{"query":`+query+`,"allowAnalysis":false}`, 400)
	if topics, err := s.ListLivingTopics(ctx); err != nil || len(topics) > 0 {
		t.Fatal(topics, err)
	}
	body := `{"name":"Startup Funding Opportunities","topicId":"","evidence":[{"kind":"memory","id":"` + item.ID + `"}],"follow":{"requestId":"8392cb9b-576c-4ed1-8992-7c216ef3c785","expectedRevision":0,"expectedUpdatedAt":"","description":"Track grants","includeCriteria":"","excludeCriteria":"","notify":true}}`
	a := post("investigation", body, 200)
	if a != post("investigation", body, 200) {
		t.Fatal("duplicate destination")
	}
	if topics, err := s.ListLivingTopics(ctx); err != nil || len(topics) != 1 || topics[0].MemberCount != 1 {
		t.Fatal(topics, err)
	}
}

func TestTopicInvestigationHTTP(t *testing.T) {
	server, state := openLibraryHTTPFixture(t)
	input := libraryHTTPInput("9201")
	input.Title = "Funding opportunity"
	item, err := state.CreateMemoryRecallStub(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	const route = "/api/living-topics/investigation"
	run := func(method, path, body string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		server.api().ServeHTTP(response, request)
		return response
	}
	response := run(http.MethodGet, route+"?q=funding", "")
	var result struct{ Hits []domain.TopicHit }
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &result) != nil || len(result.Hits) != 1 || result.Hits[0].Ref.ID != item.ID || strings.Contains(response.Body.String(), "canonicalPermalink") {
		t.Fatal(response.Code, response.Body)
	}
	response = run(http.MethodPost, route, `{"name":"Funding","evidence":[{"kind":"memory","id":"`+item.ID+`"}]}`)
	var topic struct{ TopicID string }
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &topic) != nil || topic.TopicID == "" {
		t.Fatal(response.Code, response.Body)
	}
	if run(http.MethodPost, route, `{"name":"Empty","evidence":[]}`).Code != 400 {
		t.Fatal("empty evidence allowed")
	}
}

func TestLivingTopicsHTTPManualWorkflowAndPrivacy(t *testing.T) {
	server, state := openLibraryHTTPFixture(t)
	ctx := context.Background()
	item, err := state.CreateMemoryRecallStub(ctx, libraryHTTPInput("2302"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := state.KeepMemoryFullCopy(ctx, item.ID, domain.MemoryFullCopyInput{Content: "private full text", CapturedAt: "2026-08-25T01:00:00Z"}); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/living-topics", strings.NewReader(`{"name":"GPT Astra","description":"Track releases and capabilities"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", response.Code, response.Body.String())
	}
	var created struct {
		Topic struct {
			ID string `json:"id"`
		} `json:"topic"`
	}
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}

	request = httptest.NewRequest(http.MethodPost, "/api/living-topics/"+created.Topic.ID+"/snapshots", nil)
	response = httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusAccepted || !strings.Contains(response.Body.String(), `"understandingStatus":`) {
		t.Fatalf("understanding refresh status=%d body=%s", response.Code, response.Body.String())
	}

	request = httptest.NewRequest(http.MethodPost, "/api/living-topics/"+created.Topic.ID+"/members", strings.NewReader(`{"memoryItemId":"`+item.ID+`"}`))
	request.Header.Set("Content-Type", "application/json")
	response = httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("member status=%d body=%s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "private full text") || strings.Contains(response.Body.String(), "fullContent") || !strings.Contains(response.Body.String(), `"origin":"manual"`) {
		t.Fatalf("topic detail exposed retained content: %s", response.Body.String())
	}

	request = httptest.NewRequest(http.MethodGet, "/api/living-topics/"+created.Topic.ID, nil)
	response = httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"memberCount":1`) || !strings.Contains(response.Body.String(), `"description":"Track releases and capabilities"`) {
		t.Fatalf("detail status=%d body=%s", response.Code, response.Body.String())
	}

	request = httptest.NewRequest(http.MethodPost, "/api/living-topics/"+created.Topic.ID+"/snapshots", strings.NewReader(`{}`))
	response = httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("snapshot body status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestLivingTopicsHTTPActivationCriteriaAndCandidateReview(t *testing.T) {
	server, state := openLibraryHTTPFixture(t)
	ctx := context.Background()
	item, err := state.CreateMemoryRecallStub(ctx, libraryHTTPInput("2303"))
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/living-topics", strings.NewReader(`{"name":"Codex Reset","description":"Track reset timing","aliases":["Codex quota reset"],"includeCriteria":"Reset dates","excludeCriteria":"Generic coding tips"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", response.Code, response.Body.String())
	}
	var created struct {
		Topic domain.LivingTopic `json:"topic"`
	}
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if len(created.Topic.Aliases) != 1 || created.Topic.IncludeCriteria != "Reset dates" || created.Topic.ExcludeCriteria != "Generic coding tips" || created.Topic.CriteriaRevision != 1 {
		t.Fatalf("topic=%+v", created.Topic)
	}

	decision := domain.LivingTopicRoutingDecision{TopicID: created.Topic.ID, Match: true, Confidence: 0.91, Mode: "llm", Reason: "Reset timing matches"}
	if err := state.SaveLivingTopicCandidateDecision(ctx, created.Topic, item, decision); err != nil {
		t.Fatal(err)
	}
	request = httptest.NewRequest(http.MethodPost, "/api/living-topics/"+created.Topic.ID+"/candidates/"+item.ID+"/accept", nil)
	response = httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"status":"accepted"`) || !strings.Contains(response.Body.String(), `"matchMode":"candidate_accept"`) {
		t.Fatalf("accept status=%d body=%s", response.Code, response.Body.String())
	}

	request = httptest.NewRequest(http.MethodPost, "/api/living-topics/"+created.Topic.ID+"/candidates/"+item.ID+"/undo", nil)
	response = httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"status":"suggested"`) || !strings.Contains(response.Body.String(), `"members":[]`) {
		t.Fatalf("undo status=%d body=%s", response.Code, response.Body.String())
	}

	request = httptest.NewRequest(http.MethodPost, "/api/living-topics/"+created.Topic.ID+"/activation", nil)
	response = httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusAccepted || !strings.Contains(response.Body.String(), `"routingStatus":`) {
		t.Fatalf("activation status=%d body=%s", response.Code, response.Body.String())
	}

}

func TestLivingTopicsHTTPNewEvidenceNotificationAndAcknowledgment(t *testing.T) {
	server, state := openLibraryHTTPFixture(t)
	ctx := context.Background()
	topic, err := state.CreateLivingTopic(ctx, "Codex")
	if err != nil {
		t.Fatal(err)
	}
	item := domain.TimelineItem{
		ID: "timeline-new-topic-evidence", SessionID: "session-new-topic-evidence", RunID: "run-new-topic-evidence",
		Source: domain.SourceX, EvidenceKey: "x:new-topic-evidence",
		Item: domain.ReasonedItem{Source: domain.SourceX, EvidenceKey: "x:new-topic-evidence", WhatChanged: "Codex added a new capability", WhyItMatters: "The topic understanding should refresh", SourceURL: "https://x.com/example/status/2304", Author: "Example"},
	}
	decision := domain.LivingTopicRoutingDecision{TopicID: topic.ID, Match: true, Confidence: 0.9, Mode: "deterministic", Reason: "Codex criteria matched"}
	if added, err := state.AddAutomaticLivingTopicMember(ctx, topic.ID, item, decision); err != nil || !added {
		t.Fatalf("added=%v err=%v", added, err)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/living-topics/notifications", nil)
	response := httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"newEvidenceCount":1`) || !strings.Contains(response.Body.String(), `"topicsWithNewEvidence":1`) {
		t.Fatalf("notifications status=%d body=%s", response.Code, response.Body.String())
	}

	detail, err := state.LivingTopicDetail(ctx, topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	request = httptest.NewRequest(http.MethodPost, "/api/living-topics/"+topic.ID+"/seen", strings.NewReader(`{"seenThrough":"`+detail.Topic.NewEvidenceAt+`"}`))
	request.Header.Set("Content-Type", "application/json")
	response = httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"newEvidenceCount":0`) || !strings.Contains(response.Body.String(), `"evidenceSeenAt":`) {
		t.Fatalf("seen status=%d body=%s", response.Code, response.Body.String())
	}

	request = httptest.NewRequest(http.MethodGet, "/api/living-topics/notifications", nil)
	response = httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"newEvidenceCount":0`) {
		t.Fatalf("cleared notifications status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestLivingTopicsHTTPMoveAndUndo(t *testing.T) {
	server, state := openLibraryHTTPFixture(t)
	ctx := context.Background()
	from, err := state.CreateLivingTopic(ctx, "Codex Reset")
	if err != nil {
		t.Fatal(err)
	}
	to, err := state.CreateLivingTopic(ctx, "Codex")
	if err != nil {
		t.Fatal(err)
	}
	item, err := state.CreateMemoryRecallStub(ctx, libraryHTTPInput("2305"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := state.AddLivingTopicMember(ctx, from.ID, item.ID); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/living-topics/"+from.ID+"/members/"+item.ID+"/move", strings.NewReader(`{"toTopicId":"`+to.ID+`"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("move status=%d body=%s", response.Code, response.Body.String())
	}
	var payload struct {
		Move domain.LivingTopicMembershipMove `json:"move"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.Move.ID == "" || payload.Move.FromTopicID != from.ID || payload.Move.ToTopicID != to.ID || payload.Move.MemoryItemID != item.ID {
		t.Fatalf("move payload=%+v", payload.Move)
	}
	request = httptest.NewRequest(http.MethodPost, "/api/living-topic-moves/"+payload.Move.ID+"/undo", nil)
	response = httptest.NewRecorder()
	server.api().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"undoneAt":`) {
		t.Fatalf("undo status=%d body=%s", response.Code, response.Body.String())
	}
	detail, err := state.LivingTopicDetail(ctx, from.ID)
	if err != nil || len(detail.Members) != 1 || detail.Members[0].ID != item.ID {
		t.Fatalf("restored detail=%+v err=%v", detail, err)
	}
}
