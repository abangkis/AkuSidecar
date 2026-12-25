package httpapi

import (
	"context"
	"net/http"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// The browser already has the scheduler snapshot. Refresh only the volatile
// queue and the batch markers needed by this page. Admission stays authoritative.
type timelinePage struct {
	Items    []domain.TimelineItem         `json:"items"`
	Batches  []domain.TimelineBatchSummary `json:"timelineBatches"`
	Latest   *domain.TimelineCheckSummary  `json:"latestCheck"`
	Prepared []domain.PreparedBatch        `json:"preparedBatches"`
}

func (s *Server) timelinePage(ctx context.Context, items []domain.TimelineItem) (timelinePage, error) {
	page := timelinePage{Items: items}
	var err error
	if page.Latest, err = s.engine.LatestTimelineCheck(ctx); err != nil {
		return page, err
	}
	if page.Batches, err = s.store.PageBatchSummaries(ctx, items); err != nil {
		return page, err
	}
	page.Prepared, err = s.store.PreparedBatches(ctx)
	return page, err
}

func (s *Server) timeline(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	limit := boundedInt(r.URL.Query().Get("limit"), 24, 1, 50)
	offset := boundedInt(r.URL.Query().Get("offset"), 0, 0, 100000)
	items, err := s.engine.Timeline(ctx, limit, offset)
	if err != nil {
		return err
	}
	if r.URL.Query().Get("scope") == "page" {
		page, err := s.timelinePage(ctx, items)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusOK, page)
	}
	latestCheck, err := s.engine.LatestTimelineCheck(ctx)
	if err != nil {
		return err
	}
	timelineBatches, err := s.engine.TimelineBatchSummaries(ctx)
	if err != nil {
		return err
	}
	autoUpdate, err := s.engine.AutoUpdateStatus(ctx)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]any{"items": items, "timelineBatches": timelineBatches, "latestCheck": latestCheck, "autoUpdate": autoUpdate})
}
