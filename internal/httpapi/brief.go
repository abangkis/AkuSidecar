package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
)

func (s *Server) briefProjection(w http.ResponseWriter, r *http.Request, p string) error {
	id, name, ok := strings.Cut(strings.TrimPrefix(p, "/api/timeline/"), "/")
	if !ok || id == "" || len(id) > 256 || strings.HasPrefix(id, "ad:") ||
		(name != "brief-topics" && name != "brief-history") {
		return notFound("timeline item")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	var result any
	var err error
	if name == "brief-topics" {
		// This is a distinct, explicit one-post read, never part of resolving
		// history. Reject ambiguous or implicit scope before querying membership.
		if r.URL.RawQuery != "scope=this-post" {
			return badRequest("explicit one-post scope required")
		}
		var names []string
		names, err = s.store.BriefTopicNames(ctx, id)
		result = map[string]any{"topics": names}
	} else {
		if r.URL.RawQuery != "" {
			return badRequest("unexpected history parameters")
		}
		result, err = s.store.BriefHistory(ctx, id)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return notFound("timeline item")
	}
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, result)
}
