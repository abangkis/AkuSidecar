package collection

import (
	"errors"

	"github.com/abangkis/AkuSidecar/internal/collection/workerprotocol"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// FailureEnricher projects a backend's validated diagnostics onto a classified error.
type FailureEnricher func(*workerprotocol.CaptureError, domain.Failure) domain.Failure

// ClassifyFailure classifies a non-nil collector error. For a typed Headless error,
// enrichHeadless can attach backend-specific diagnostics after the shared rules run.
func ClassifyFailure(err error, collector string, enrichHeadless FailureEnricher) domain.Failure {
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
	if collector == BackendHeadless && enrichHeadless != nil {
		return enrichHeadless(typed, failure)
	}
	return failure
}
