package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/abangkis/AkuSidecar/internal/engine"
)

func TestBridgeHealthAgesAndRecoversWithCurrentOwner(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, token := splitTestServer(t)
		post := func(path, owner, body string, want int) {
			t.Helper()
			if got := ownerGuardRequest(s, token, owner, "POST", path, body).Code; got != want {
				t.Fatalf("%s: status %d, want %d", path, got, want)
			}
		}
		health := func(phase, state string, ageMS int64, compatible bool) {
			t.Helper()
			r := ownerGuardRequest(s, "", "", "GET", "/api/bridge/health", "")
			var reply struct{ Bridge observedBridgeStatus }
			if err := json.Unmarshal(r.Body.Bytes(), &reply); err != nil || r.Code != 200 {
				t.Fatalf("health response %d: %v", r.Code, err)
			}
			b := reply.Bridge
			if b.Connection.Phase != phase || b.State != state || b.Compatible != compatible {
				t.Fatalf("phase=%s state=%s compatible=%t", b.Connection.Phase, b.State, b.Compatible)
			}
			if ageMS < 0 && b.Connection.AgeMS != nil || ageMS >= 0 && (b.Connection.AgeMS == nil || *b.Connection.AgeMS != ageMS) {
				t.Fatalf("%s: expected age %d, got %v", phase, ageMS, b.Connection.AgeMS)
			}
		}
		const path = "/api/bridge/heartbeat"
		old := s.splitCapture.key
		health("waiting_for_heartbeat", "reconnecting", -1, false)
		post("/api/bridge/split-capture/bootstrap", old, "{}", 200)
		health("bootstrap_accepted", "reconnecting", -1, false)
		body, err := json.Marshal(map[string]any{"capabilities": engine.ExpectedHeartbeat()})
		if err != nil {
			t.Fatal(err)
		}
		post(path, old, string(body), 202)
		health("fresh", "healthy", 0, true)
		time.Sleep(2 * time.Minute)
		health("fresh", "healthy", 120000, true)
		time.Sleep(time.Millisecond)
		post(path, "", "{}", 202)
		health("stale", "reconnecting", 120001, true)
		if err := s.RotateSplitCapture(); err != nil {
			t.Fatal(err)
		}
		post(path, old, string(body), 409)
		health("waiting_for_heartbeat", "reconnecting", -1, false)
		post(path, s.splitCapture.key, string(body), 202)
		health("fresh", "healthy", 0, true)
	})
}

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
