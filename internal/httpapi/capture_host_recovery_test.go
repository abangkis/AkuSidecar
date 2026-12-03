package httpapi

import (
	"encoding/json"
	"testing"
)

func TestCaptureHostRecoveryIsBoundToCurrentGeneration(t *testing.T) {
	s, _ := splitTestServer(t)
	const path = "/api/bridge/split-capture/host-recovery"
	request := func(key string) (int, string) {
		r := splitRequest(s, "", key, "POST", path, "")
		var result struct{ Outcome string }
		_ = json.Unmarshal(r.Body.Bytes(), &result)
		return r.Code, result.Outcome
	}
	key := s.splitCapture.key
	if code, _ := request("retired"); code != 403 {
		t.Fatalf("stale owner received %d", code)
	}
	outcomes := make(chan string, 2)
	for i := 0; i < 2; i++ {
		go func() { _, outcome := request(key); outcomes <- outcome }()
	}
	counts := map[string]int{<-outcomes: 1}
	counts[<-outcomes]++
	if counts["reload_granted"] != 1 || counts["reload_budget_spent"] != 1 {
		t.Fatalf("concurrent outcomes %v", counts)
	}
	if err := s.RotateSplitCapture(); err != nil {
		t.Fatal(err)
	}
	if code, _ := request(key); code != 403 {
		t.Fatal("retired owner can still request a reload")
	}
	key = s.splitCapture.key
	if _, outcome := request(key); outcome != "reload_granted" {
		t.Fatal("new owner did not receive a new budget")
	}
	r := splitRequest(s, "", key, "POST", "/api/bridge/split-capture/bootstrap", "")
	if r.Code != 200 {
		t.Fatalf("bootstrap failed: %d", r.Code)
	}
	if _, outcome := request(key); outcome != "bootstrap_observed" {
		t.Fatal("bootstrapped host requested a reload")
	}
}
