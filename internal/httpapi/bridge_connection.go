package httpapi

import (
	"time"

	"github.com/abangkis/AkuSidecar/internal/engine"
)

type bridgeConnection struct {
	Phase string `json:"phase"`
	AgeMS *int64 `json:"ageMs,omitempty"`
}

type observedBridgeStatus struct {
	engine.BridgeStatus
	Connection                  bridgeConnection `json:"connection"`
	LastVerifiedReloadRequestAt string           `json:"lastVerifiedReloadRequestAt,omitempty"`
}

// Read the startup milestone and heartbeat from the same capture generation.
func (s *Server) bridgeStatusAt(now time.Time) observedBridgeStatus {
	bootstrapped := false
	if t := s.splitCapture; t != nil {
		t.mu.Lock()
		defer t.mu.Unlock()
		bootstrapped = t.hostBootstrapped
	}
	status := projectBridgeConnection(s.engine.BridgeStatus(), bootstrapped, now)
	status.LastVerifiedReloadRequestAt = s.engine.LastVerifiedReloadRequestAt()
	return status
}

func projectBridgeConnection(status engine.BridgeStatus, bootstrapped bool, now time.Time) observedBridgeStatus {
	connection := bridgeConnection{Phase: "waiting_for_heartbeat"}
	if status.Actual == nil {
		if bootstrapped {
			connection.Phase = "bootstrap_accepted"
		}
	} else {
		received, err := time.Parse(time.RFC3339Nano, status.Actual.ReceivedAt)
		age := now.Sub(received)
		switch {
		case err != nil || age < -engine.BridgeHeartbeatClockSkew:
			connection.Phase = "unverified"
		default:
			ms := max(age.Milliseconds(), 0)
			connection.AgeMS = &ms
			connection.Phase = "fresh"
			if age > engine.BridgeHeartbeatMaxAge {
				connection.Phase = "stale"
			}
		}
		if status.Compatible && connection.Phase != "fresh" {
			status.State = "reconnecting"
		}
	}
	return observedBridgeStatus{BridgeStatus: status, Connection: connection}
}
