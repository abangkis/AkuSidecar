package workerprotocol

import "encoding/json"

// CaptureError is the error payload returned by a capture worker.
type CaptureError struct {
	Code                string          `json:"code"`
	Message             string          `json:"message"`
	ChallengeCategory   string          `json:"challengeCategory,omitempty"`
	CDPCommand          string          `json:"cdpCommand,omitempty"`
	ChromeErrorCategory string          `json:"chromeErrorCategory,omitempty"`
	ChromeErrorCode     string          `json:"chromeErrorCode,omitempty"`
	MainDocument        json.RawMessage `json:"mainDocument,omitempty"`
	XFeedEvidence       json.RawMessage `json:"xFeedEvidence,omitempty"`
}

func (e *CaptureError) Error() string { return e.Code + ": " + e.Message }
