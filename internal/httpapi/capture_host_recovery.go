package httpapi

import (
	"crypto/subtle"
	_ "embed"
	"net/http"

	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
)

//go:embed capture_host_recovery.js
var captureRecoveryScript []byte

// Only the current capture generation can spend its single self-reload.
func (s *Server) captureHostRecovery(w http.ResponseWriter, r *http.Request) error {
	t := s.splitCapture
	t.mu.Lock()
	if t.closed || subtle.ConstantTimeCompare([]byte(t.key), []byte(r.Header.Get("X-Aku-Capture-Instance"))) != 1 {
		t.mu.Unlock()
		return apiError{Status: http.StatusForbidden, Code: "capture_instance_mismatch", Message: "Capture host recovery rejected."}
	}
	var outcome string
	switch {
	case t.hostBootstrapped:
		outcome = "bootstrap_observed"
	case t.hostRecoveryGranted:
		outcome = "reload_budget_spent"
	default:
		t.hostRecoveryGranted = true
		outcome = "reload_granted"
	}
	t.mu.Unlock()
	operational.Report(s.logger, "capture_startup", "host_recovery", outcome, nil)
	return writeJSON(w, http.StatusOK, map[string]string{"outcome": outcome})
}
