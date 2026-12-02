package httpapi

import (
	_ "embed"
	"net/http"
	"strings"

	"github.com/abangkis/AkuSidecar/internal/diagnostics/capturestartup"
)

//go:embed capture_startup.js
var captureStartupScript []byte

func (s *Server) captureStartupSample(w http.ResponseWriter, r *http.Request) error {
	if s.captureStartup == nil {
		return notFound("startup diagnostic")
	}
	t := s.splitCapture
	if !t.authorized(r) {
		return apiError{Status: http.StatusForbidden, Code: "capture_instance_mismatch", Message: "Capture sample rejected."}
	}
	var sample struct {
		Doc                                   int
		Phase, ConnectResults                 string
		Reload, ScriptStarted, WorkerReceived *bool
	}
	r.Body = http.MaxBytesReader(w, r.Body, 256)
	if readJSON(r, &sample) != nil || (sample.Phase != "early" && sample.Phase != "late" && sample.Phase != "connect_complete") ||
		sample.Doc < 1 || sample.Reload == nil || sample.ScriptStarted == nil || sample.WorkerReceived == nil {
		return badRequest("invalid startup sample")
	}
	results := strings.Split(sample.ConnectResults, ",")
	if sample.ConnectResults != "" {
		if len(results) > 6 || !*sample.ScriptStarted {
			return badRequest("invalid CONNECT results")
		}
		for i, result := range results {
			switch result {
			case "accepted":
				if i != len(results)-1 {
					return badRequest("invalid CONNECT order")
				}
			case "timeout", "send_failed", "not_acknowledged", "bootstrap_rejected":
			default:
				return badRequest("invalid CONNECT result")
			}
		}
	}
	doc := capturestartup.Document{Number: sample.Doc, Loaded: true, Reload: *sample.Reload, ScriptStarted: *sample.ScriptStarted, WorkerReceived: *sample.WorkerReceived, ConnectResults: sample.ConnectResults}
	if sample.Phase == "connect_complete" {
		if len(results) != 6 && results[len(results)-1] != "accepted" {
			return badRequest("CONNECT still pending")
		}
		s.captureStartup.ConnectComplete(doc)
	} else {
		s.captureStartup.Sample(doc, sample.Phase == "late")
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
