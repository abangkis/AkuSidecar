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
		if req.Consent != "compare-one-new-evaluation" {
			return badRequest("Explicit comparison consent required")
		}
		if !s.engine.StartValuePreview() {
			return conflict("A preview is already active or unavailable")
		}
	case http.MethodDelete:
		s.engine.ClearValuePreview()
	default:
		return notFound("preview")
	}
	return writeJSON(w, http.StatusOK, s.engine.ValuePreview())
}
