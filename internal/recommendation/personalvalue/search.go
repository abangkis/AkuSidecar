package personalvalue

import (
	"github.com/abangkis/AkuSidecar/internal/domain"
	"strings"
	"sync/atomic"
	"time"
)

// SearchPreview is the complete proposed disclosure. No profile, library
// content, credentials or inferred fields may be appended after review.
type SearchPreview struct {
	Query       string
	Destination domain.Source
	Disclosure  string
}
type SearchReview struct {
	preview SearchPreview
	expires time.Time
	decided atomic.Bool
}

func ReviewSearch(query string, destination domain.Source, expires time.Time) *SearchReview {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 512 || expires.IsZero() {
		return nil
	}
	switch destination {
	case domain.SourceX, domain.SourceLinkedIn, domain.SourceInstagram:
		return &SearchReview{preview: SearchPreview{query, destination, "The platform can associate this search with your account."}, expires: expires}
	}
	return nil
}
func (r *SearchReview) Preview() SearchPreview { return r.preview }

// Decide never performs a search. It authorizes at most one identical
// proposal for host review. Execution requires independent platform access.
func (r *SearchReview) Decide(shown SearchPreview, confirmed, permitted bool, now time.Time) (SearchPreview, bool) {
	if !r.decided.CompareAndSwap(false, true) || !confirmed || !permitted || shown != r.preview || !now.Before(r.expires) {
		return SearchPreview{}, false
	}
	return shown, true
}
