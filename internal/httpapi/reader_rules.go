package httpapi

import (
	"errors"
	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
	"net/http"
)

func (s *Server) readerRules(w http.ResponseWriter, r *http.Request) error {
	var p domain.ReaderRules
	var err error
	if r.Method == http.MethodGet {
		p, err = s.store.ReaderRules(r.Context())
	} else {
		if readJSON(r, &p) != nil || p.Validate() != nil {
			return badRequest("Invalid local rules. Use one rule per topic and source, up to 64 rules.")
		}
		p, err = s.engine.SaveReaderRules(r.Context(), p)
		if errors.Is(err, store.ErrRulesChanged) {
			return conflict(err.Error())
		}
	}
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, p)
}
