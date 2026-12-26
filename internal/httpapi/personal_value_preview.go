package httpapi

import "net/http"

func (s *Server) personalValuePreview(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet:
	case http.MethodPost:
		var req struct {
			Consent string `json:"consent"`
		}
		if err := readJSON(r, &req); err != nil {
			return err
		}
		var started bool
		switch req.Consent {
		case "compare-one-new-evaluation":
			started = s.engine.StartValuePreview()
		case "compare-30-new-evaluations-24h":
			started = s.engine.StartPassiveValuePreview()
		default:
			return badRequest("Explicit comparison consent required")
		}
		if !started {
			return conflict("A preview is already active or unavailable")
		}
	case http.MethodDelete:
		s.engine.ClearValuePreview()
	default:
		return notFound("preview")
	}
	return writeJSON(w, http.StatusOK, s.engine.ValuePreview())
}
