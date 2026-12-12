package httpapi

import (
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/batchbehavior"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func (s *Server) nextBridgeCommand(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := s.requireBridge(r); err != nil {
		return err
	}
	runID := r.URL.Query().Get("runId")
	if runID == "" {
		return badRequest("runId is required")
	}
	bridgeID := r.Header.Get("X-Aku-Bridge-Id")
	command, decision, err := s.engine.ClaimBridgeCommandWithDecision(ctx, runID, bridgeID)
	if err != nil {
		return err
	}
	if command == nil {
		writeDispatchDecision(w, decision)
		return nil
	}
	s.startNativeCaptureTrace(command)
	return writeJSON(w, http.StatusOK, map[string]any{"command": command})
}

// Keep the bodyless 204 contract for older extensions. Never round a pacing
// deadline down to an earlier JavaScript millisecond.
func writeDispatchDecision(w http.ResponseWriter, decision batchbehavior.Decision) {
	state := decision.Reason
	switch state {
	case "capture_spacing", "temporary_backoff":
		if !decision.NotBefore.IsZero() {
			until := decision.NotBefore.UTC().Add(time.Millisecond - 1).Truncate(time.Millisecond)
			w.Header().Set("X-Aku-Dispatch-Not-Before", until.Format(time.RFC3339Nano))
		}
	case "empty", "already_claimed", "capture_active":
	default:
		state = "unavailable"
	}
	w.Header().Set("X-Aku-Dispatch-State", state)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) pendingBridgeCommand(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := s.requireBridge(r); err != nil {
		return err
	}
	runID, err := s.engine.PendingBridgeRunID(ctx)
	if err != nil {
		return err
	}
	if runID == "" {
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	return writeJSON(w, http.StatusOK, map[string]any{"runId": runID})
}

func (s *Server) acceptBridgeCommandObservation(w http.ResponseWriter, r *http.Request, p string) error {
	ctx := r.Context()
	if err := s.requireBridge(r); err != nil {
		return err
	}
	commandID := path.Base(strings.TrimSuffix(p, "/observation"))
	var body struct {
		RunID       string             `json:"runId"`
		Observation domain.Observation `json:"observation"`
	}
	if err := readJSON(r, &body); err != nil {
		return err
	}
	run, err := s.engine.AcceptObservation(ctx, commandID, body.RunID, body.Observation)
	if err != nil {
		return badRequest(err.Error())
	}
	return writeJSON(w, http.StatusAccepted, map[string]any{"run": run})
}

func (s *Server) failBridgeCommand(w http.ResponseWriter, r *http.Request, p string) error {
	ctx := r.Context()
	if err := s.requireBridge(r); err != nil {
		return err
	}
	commandID := path.Base(strings.TrimSuffix(p, "/failure"))
	var body struct {
		RunID string         `json:"runId"`
		Error domain.Failure `json:"error"`
	}
	if err := readJSON(r, &body); err != nil {
		return err
	}
	run, err := s.engine.FailCommand(ctx, commandID, body.RunID, body.Error)
	if err != nil {
		return badRequest(err.Error())
	}
	return writeJSON(w, http.StatusOK, map[string]any{"run": run})
}
