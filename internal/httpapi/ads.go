package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/abangkis/AkuSidecar/internal/engine"
)

func (s *Server) listAds(w http.ResponseWriter, r *http.Request) error {
	ads, err := s.engine.Ads(r.Context())
	if err != nil {
		return err
	}
	runs := make([]string, 0, len(ads))
	for _, ad := range ads {
		runs = append(runs, ad.RunID)
	}
	page, err := s.store.AdPage(r.Context(), runs, r.URL.Query().Get("before"))
	if err != nil {
		return err
	}
	current := ads[:0]
	for _, ad := range ads {
		if ad.SessionID == page.SessionID {
			current = append(current, ad)
		}
	}
	return writeJSON(w, http.StatusOK, map[string]any{
		"ads": current, "retainedAds": page.Retained, "batchId": page.SessionID,
		"capturedAt": page.At, "hasOlder": page.HasOlder,
	})
}

func (s *Server) evaluateAd(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		ID string `json:"id"`
	}
	if err := readJSON(r, &request); err != nil {
		return err
	}
	if request.ID == "" {
		return badRequest("ad ID is required")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	brief, err := s.engine.EvaluateAd(ctx, request.ID)
	switch {
	case errors.Is(err, engine.ErrAdUnavailable):
		return notFound("ad")
	case errors.Is(err, engine.ErrAdBusy):
		return conflict(err.Error())
	case err != nil:
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]any{"item": brief})
}
