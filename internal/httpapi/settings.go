package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/engine"
)

func (s *Server) setNextRecommendation(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Version string `json:"version"`
	}
	if err := readJSON(r, &body); err != nil {
		return err
	}
	if !s.store.CanRecommend(body.Version) || (body.Version == domain.RecommendationPersonalValue && !s.config.Dev) {
		return badRequest("Choose an available recommendation version")
	}
	if err := s.engine.SetNextRecommendation(r.Context(), body.Version); err != nil {
		return conflict(err.Error())
	}
	return writeJSON(w, http.StatusOK, body)
}

func (s *Server) settings(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	settings, err := s.engine.Settings(ctx)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]any{"provider": s.engine.ProviderName(), "settings": settings, "collectionRuntime": s.engine.CollectionRuntime(), "reasoningProviders": s.engine.ReasoningProviders(), "reasoningRuntime": s.engine.ReasoningRuntime(), "reasoningProcesses": s.engine.ReasoningProcesses(settings), "mediaProvenanceRuntime": s.engine.MediaProvenanceRuntime()})
}

func (s *Server) saveSettings(w http.ResponseWriter, r *http.Request) (result error) {
	start := time.Now()
	var timing struct {
		engine.SettingsSaveTiming
		PreflightMS int64 `json:"preflightMs"`
		TotalMS     int64 `json:"totalMs"`
	}
	outcome := "failed"
	defer func() {
		timing.TotalMS = time.Since(start).Milliseconds()
		if result != nil && timing.Persisted {
			outcome = "saved_with_error"
		}
		operational.Report(s.logger, "settings_save", "request", outcome, timing)
	}()
	ctx := r.Context()
	var body struct {
		Settings           domain.Settings `json:"settings"`
		ConfirmationPhrase string          `json:"confirmationPhrase"`
	}
	if err := readJSON(r, &body); err != nil {
		return err
	}
	current, err := s.engine.Settings(ctx)
	if err != nil {
		return err
	}
	if body.Settings.AIDetectionEnabled && body.Settings.AIDetectionPresentation == "hide" && current.AIDetectionPresentation != "hide" && body.ConfirmationPhrase != domain.AIHideConfirmationPhrase {
		return badRequest("activating Hide requires the exact confirmation phrase")
	}
	timing.PreflightMS = time.Since(start).Milliseconds()
	settings, err := s.engine.SaveSettingsTimed(ctx, body.Settings, &timing.SettingsSaveTiming)
	if err != nil && !errors.Is(err, engine.ErrSettingsRetention) {
		if timing.Persisted {
			return badRequest("Settings saved, but could not be read back. Reload before editing again.")
		}
		return badRequest(err.Error())
	}
	outcome = "saved"
	if err != nil {
		outcome = "retention_failed"
	}
	return writeJSON(w, http.StatusOK, map[string]any{"retentionFailed": err != nil, "provider": s.engine.ProviderName(), "settings": settings, "collectionRuntime": s.engine.CollectionRuntime(), "reasoningProviders": s.engine.ReasoningProviders(), "reasoningRuntime": s.engine.ReasoningRuntime(), "reasoningProcesses": s.engine.ReasoningProcesses(settings), "mediaProvenanceRuntime": s.engine.MediaProvenanceRuntime()})
}
