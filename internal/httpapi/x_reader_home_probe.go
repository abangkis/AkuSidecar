package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
	"github.com/abangkis/AkuSidecar/internal/xcollector"
)

func (s *Server) SetXAccountBatch(run func(context.Context, bool) (xcollector.AccountResult, error)) {
	s.appShellActionsMu.Lock()
	defer s.appShellActionsMu.Unlock()
	s.xAccountBatch = run
}

func (s *Server) runXAccountBatch(w http.ResponseWriter, r *http.Request, readerOnly bool) error {
	s.appShellActionsMu.RLock()
	run := s.xAccountBatch
	s.appShellActionsMu.RUnlock()
	if !s.config.Dev || run == nil {
		return notFound("X collector account check")
	}
	if err := s.requireBridge(r); err != nil {
		return err
	}
	if r.Header.Get("X-Aku-Split-Epoch") != s.engine.Epoch() {
		return apiError{Status: http.StatusConflict, Code: "capture_epoch_mismatch", Message: "Refresh the testing runtime."}
	}
	permission := "checkCollectorAccount"
	if readerOnly {
		permission = "checkReaderAccount"
	}
	input, err := readConsentFields(r, []string{permission})
	if r.URL.RawQuery != "" || err != nil || !input[permission] {
		return badRequest("Explicit account check required.")
	}
	if !s.xAccountBatchMu.TryLock() {
		return apiError{Status: http.StatusConflict, Code: "collector_busy", Message: "An account check is already active."}
	}
	defer s.xAccountBatchMu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 95*time.Second)
	defer cancel()
	result, err := run(ctx, readerOnly)
	if result.RunID != "" && s.logger != nil {
		if readerOnly {
			operational.Report(s.logger, "x_reader", "account_check", result.Outcome, operational.Fields{"run_id": result.RunID, "observation": result.Reader})
		} else {
			operational.Report(s.logger, "x_collector", "account_check", result.Outcome, operational.Fields{"run_id": result.RunID, "navigation": result.Navigation})
		}
	}
	if err != nil {
		return apiError{Status: http.StatusConflict, Code: "collector_batch_failed", Message: "Independent collector lifecycle failed.", Details: result}
	}
	if readerOnly {
		return writeJSON(w, http.StatusOK, map[string]string{"runId": result.RunID, "readerOutcome": result.Outcome, "readerObservation": result.Reader})
	}
	return writeJSON(w, http.StatusOK, result)
}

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
