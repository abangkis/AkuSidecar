package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestHeartbeatReceiptTracksCurrentCaptureOwner(t *testing.T) {
	s, token := splitTestServer(t)
	const path = "/api/bridge/heartbeat"
	send := func(token, key, id string, wantCode int, wantOutcome, wantError string) {
		t.Helper()
		response := ownerGuardRequest(s, token, key, "POST", path, `{"capabilities":{"bridgeId":"`+id+`"}}`)
		var reply struct {
			HeartbeatOutcome, InstanceEpoch, Error string
		}
		if err := json.Unmarshal(response.Body.Bytes(), &reply); err != nil {
			t.Fatal(err)
		}
		if response.Code != wantCode || reply.HeartbeatOutcome != wantOutcome || reply.Error != wantError {
			t.Fatalf("%s: status=%d outcome=%q error=%q", id, response.Code, reply.HeartbeatOutcome, reply.Error)
		}
		if wantOutcome != "" && reply.InstanceEpoch != s.engine.Epoch() {
			t.Fatal("receipt has the wrong Sidecar epoch")
		}
	}
	old := s.splitCapture.key
	send(token, old, "first", http.StatusAccepted, "recorded", "")
	before := s.engine.BridgeStatus().Actual
	send(token, "", "ui", http.StatusAccepted, "status_only", "")
	send("invalid", old, "invalid-token", http.StatusUnauthorized, "", "invalid_bridge_token")
	after := s.engine.BridgeStatus().Actual
	if before == nil || after == nil || before.BridgeID != "first" || after.BridgeID != before.BridgeID || after.ReceivedAt != before.ReceivedAt {
		t.Fatal("UI handshake or invalid token changed the stored heartbeat")
	}
	if err := s.RotateSplitCapture(); err != nil {
		t.Fatal(err)
	}
	send(token, old, "retired", http.StatusConflict, "", "capture_instance_mismatch")
	if s.engine.BridgeStatus().Actual != nil {
		t.Fatal("retired owner refreshed the new generation")
	}
	send(token, s.splitCapture.key, "replacement", http.StatusAccepted, "recorded", "")
	s.splitCapture.close()
	send(token, s.splitCapture.key, "closed", http.StatusConflict, "", "capture_instance_mismatch")
	if got := s.engine.BridgeStatus().Actual; got == nil || got.BridgeID != "replacement" {
		t.Fatal("closed owner overwrote the replacement heartbeat")
	}
	s.splitCapture = nil
	send(token, old, "retired-split", http.StatusConflict, "", "capture_instance_mismatch")
	send(token, "", "unsplit", http.StatusAccepted, "recorded", "")
}
