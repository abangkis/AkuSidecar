package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
)

// The development main binds only the existing main-profile browser.
func (s *Server) SetXReaderHomeProbe(run func(context.Context) (appshell.XReaderHomeProbeResult, error)) {
	s.appShellActionsMu.Lock()
	defer s.appShellActionsMu.Unlock()
	s.xReaderHomeProbe = run
}

func (s *Server) runXReaderHomeProbe(w http.ResponseWriter, r *http.Request) error {
	s.appShellActionsMu.RLock()
	run := s.xReaderHomeProbe
	s.appShellActionsMu.RUnlock()
	if !s.config.Dev || run == nil {
		return notFound("X reader Home probe")
	}
	if r.Header.Get("X-Aku-Split-Epoch") != s.engine.Epoch() {
		return apiError{Status: http.StatusConflict, Code: "capture_epoch_mismatch", Message: "Refresh the testing runtime."}
	}
	input, err := readConsentFields(r, []string{"checkReaderHome"})
	if r.URL.RawQuery != "" || err != nil || !input["checkReaderHome"] {
		return badRequest("Explicit reader Home check required.")
	}
	status := s.engine.XCaptureStatus()
	if !status.MaintenanceHeld || status.DerivationAuthorized || status.State != "disabled" {
		return apiError{Status: http.StatusConflict, Code: "x_probe_busy", Message: "The X reader must be held and idle."}
	}
	// Finish the bounded check and tab cleanup even if the HTTP client leaves.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 95*time.Second)
	defer cancel()
	result, err := run(ctx)
	if err != nil {
		return apiError{Status: http.StatusConflict, Code: "x_probe_unavailable", Message: "The existing reader could not run the Home probe."}
	}
	return writeJSON(w, http.StatusOK, result)
}
