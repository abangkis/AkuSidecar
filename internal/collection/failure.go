package collection

import (
	"errors"

	"github.com/abangkis/AkuSidecar/internal/collection/headless"
	"github.com/abangkis/AkuSidecar/internal/collection/workerprotocol"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// ClassifyFailure projects a non-nil collector error into the failure persisted by the engine.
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
	if collector != BackendHeadless {
		return failure
	}
	failure.Details = headless.NavigationDetails(typed)
	if result := headless.XFeedResult(typed); result != nil {
		failure.Details = map[string]any{"xFeedResult": result}
		if result["outcome"] == "verified_empty" {
			failure.Code = "headless_empty_verified"
			failure.Message = "The X Home feed explicitly reported that it had no posts."
		}
	}
	document, _ := failure.Details["mainDocument"].(map[string]any)
	const httpResponseFailure = "net::ERR_HTTP_RESPONSE_CODE_FAILURE"
	if typed.ChromeErrorCode == httpResponseFailure && document["errorCode"] == httpResponseFailure &&
		document["httpStatus"] == 403 {
		failure.Message = "Headless navigation to the source was refused (HTTP 403)."
		failure.Retryable = false
	}
	return failure
}
