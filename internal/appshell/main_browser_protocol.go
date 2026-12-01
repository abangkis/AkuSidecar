package appshell

import (
	"context"
	"encoding/json"
	"time"
)

// MainBrowserTransportOptions selects an explicitly packaged Node transport.
// It owns CDP bytes only. The Window remains the sole Chrome lifecycle owner.
type MainBrowserTransportOptions struct {
	Node, Driver             string
	NodeSHA256, DriverSHA256 string
	StartupTimeout           time.Duration
	// ObserveWorkerDiagnostic receives only the closed lifecycle projection.
	ObserveWorkerDiagnostic func(json.RawMessage)
	ObserveBatchCall        func(BatchCallDiagnostic)
}

// BatchCallDiagnostic contains only local process observations and timestamps.
type BatchCallDiagnostic struct {
	RequestID          int64      `json:"requestId,omitempty"`
	WorkerPID          int        `json:"workerPid,omitempty"`
	Started            time.Time  `json:"started"`
	WriteCompleted     *time.Time `json:"writeCompleted,omitempty"`
	ReceiptObserved    *time.Time `json:"receiptObserved,omitempty"`
	Finished           time.Time  `json:"finished"`
	Outcome            string     `json:"outcome"`
	WorkerReason       string     `json:"workerReason,omitempty"`
	WorkerExitObserved bool       `json:"workerExitObserved"`
}

// MainBrowserProtocol adds a private X lane to the ordinary projected calls.
// Neither lane exposes raw network events/cookie responses to Go.
type MainBrowserProtocol interface {
	CaptureProtocol
	CallX(context.Context, string, map[string]any) (json.RawMessage, error)
	TransportWorker() *OwnedCommand
}

// MainBrowserProgressProtocol is optional so existing protocol implementations
// and test doubles remain source-compatible. Progress stays a bounded private
// diagnostic callback on a single X operation.
type MainBrowserProgressProtocol interface {
	CallXWithProgress(context.Context, string, map[string]any, func([]byte)) (json.RawMessage, error)
}

type XReaderHomeProbeResult struct {
	TimeoutSurface                string `json:"timeoutSurface"`
	HomeSamples                   int    `json:"homeSamples"`
	AccountSwitcherVisibleSamples int    `json:"accountSwitcherVisibleSamples"`
	ProfileLinkVisibleSamples     int    `json:"profileLinkVisibleSamples"`
	PageState                     string `json:"pageState"`
	Phase                         string `json:"phase"`
	Outcome                       string `json:"outcome"`
	Cleanup                       string `json:"cleanup"`
	Polls                         int    `json:"polls"`
	ElapsedMS                     int64  `json:"elapsedMS"`
}

type XReaderHomeProber interface {
	ProbeXReaderHome(context.Context) (XReaderHomeProbeResult, error)
}

// MainBrowserSourceProtocol is an optional, source-bound private lane. Existing
// X implementations retain their original wire contract and interfaces.
type MainBrowserSourceProtocol interface {
	CallSource(context.Context, string, string, map[string]any) (json.RawMessage, error)
}

// MainBrowserInstagramDiagnosticProtocol is an optional sealed reader diagnostic.
// It accepts only a caller nonce and returns a closed, privacy-safe projection.
type MainBrowserInstagramDiagnosticProtocol interface {
	DiagnoseInstagramReader(context.Context, string) (json.RawMessage, error)
}

// Diagnostics are a closed, Node-normalized projection. Formatting never emits
// payloads; callers explicitly decode the private diagnostic when needed.
type MainBrowserError struct {
	Code       string
	Diagnostic json.RawMessage
}

func (*MainBrowserError) Error() string { return "main browser operation rejected" }
