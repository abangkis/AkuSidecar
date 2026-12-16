package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/abangkis/AkuSidecar/internal/diagnostics/captureactivity"
)

func waitSplitResult(w http.ResponseWriter, r *http.Request, entry *pendingSplitAction, stopped <-chan struct{}, timeout <-chan time.Time, releaseNativeAction func(), endWait func(captureactivity.WaitOutcome)) error {
	progress := entry.foregroundReady
	started := false
	failure := func(err apiError) error {
		if !started {
			return err
		}
		// Headers already sent. Preserve the terminal error in the action envelope.
		return json.NewEncoder(w).Encode(splitActionResult{Error: err.Code, Message: err.Message})
	}
	for {
		select {
		case <-progress:
			progress = nil
			// Only the foreground gate ends here. The queued action still owns
			// the profile lease, deadline and terminal diagnostics.
			releaseNativeAction()
			started = true
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store, max-age=0")
			w.Header().Set("X-Aku-Reader-Progress", "foreground")
			// JSON whitespace lets fetch observe the headers before the final body.
			if _, err := w.Write([]byte("\n")); err != nil {
				return err
			}
			if err := http.NewResponseController(w).Flush(); err != nil && !errors.Is(err, http.ErrNotSupported) {
				return err
			}
		case result := <-entry.result:
			if started {
				return json.NewEncoder(w).Encode(result)
			}
			return writeJSON(w, 200, result)
		case <-stopped:
			endWait(captureactivity.TransportStopped)
			return failure(apiError{Status: 503, Code: "capture_stopped", Message: "Capture process stopped."})
		case <-r.Context().Done():
			if errors.Is(r.Context().Err(), context.DeadlineExceeded) {
				endWait(captureactivity.TimedOut)
			} else {
				endWait(captureactivity.ClientCancelled)
			}
			if started {
				return failure(apiError{Status: 504, Code: "capture_timeout", Message: r.Context().Err().Error()})
			}
			return r.Context().Err()
		case <-timeout:
			endWait(captureactivity.TimedOut)
			return failure(apiError{Status: 504, Code: "capture_timeout", Message: "Capture action timed out; an already claimed action may still finish. It was not replayed."})
		}
	}
}
