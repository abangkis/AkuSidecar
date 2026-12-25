package httpapi

import (
	"net/http"

	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
)

// A dev-only interaction sample contains no session, item or post identifiers.
type batchTiming struct {
	Outcome   string `json:"outcome"`
	Placement string `json:"placement"`
	Status    int    `json:"statusMs"`
	Reveal    int    `json:"revealMs"`
	Timeline  int    `json:"timelineMs"`
	Render    int    `json:"renderMs"`
	Frame     int    `json:"frameMs"`
	Total     int    `json:"totalMs"`
}

func (s *Server) recordBatchTiming(w http.ResponseWriter, r *http.Request) error {
	var sample batchTiming
	r.Body = http.MaxBytesReader(w, r.Body, 512)
	if err := readJSON(r, &sample); err != nil {
		return err
	}
	switch sample.Outcome {
	case "rendered", "not_inline", "hidden", "empty", "status_failed", "reveal_failed", "timeline_failed", "render_failed", "frame_timeout":
	default:
		return badRequest("invalid batch outcome")
	}
	if sample.Placement != "append" && sample.Placement != "prepend" {
		return badRequest("invalid batch placement")
	}
	if sample.Total < 0 || sample.Total > 300000 {
		return badRequest("invalid batch duration")
	}
	for _, ms := range []int{sample.Status, sample.Reveal, sample.Timeline, sample.Render, sample.Frame} {
		if ms < 0 || ms > sample.Total {
			return badRequest("invalid batch timing")
		}
	}
	operational.Report(s.logger, "timeline_batch", "load", sample.Outcome, sample)
	w.WriteHeader(http.StatusNoContent)
	return nil
}
