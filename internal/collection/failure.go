package collection

import (
	"errors"

	"github.com/abangkis/AkuSidecar/internal/collection/workerprotocol"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// ClassifyFailure preserves collector-specific error codes for existing sessions.
func ClassifyFailure(err error, collector string) domain.Failure {
	var typed *workerprotocol.CaptureError
	if errors.As(err, &typed) && domain.IsAccessChallenge(typed.Code) {
		return domain.Failure{Code: "challenge_required", Stage: "capture", Message: typed.Message, Retryable: false, Details: map[string]any{"challengeCategory": typed.ChallengeCategory}}
	}
	prefix := "headless_"
	if collector == BackendQuiet {
		prefix = "quiet_"
	}
	failure := domain.Failure{Code: prefix + "capture_failed", Stage: "capture", Message: err.Error(), Retryable: true}
	if typed == nil {
		return failure
	}
	failure.Code = prefix + typed.Code
	switch typed.Code {
	case "login_required", "unsupported_source", "unsupported_continuation",
		"source_access_revoked", "target_unavailable", "windowed_identity_unavailable", "windowed_identity_override_failed":
		failure.Retryable = false
	}
	return failure
}
