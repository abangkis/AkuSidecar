package headless

import (
	"github.com/abangkis/AkuSidecar/internal/collection/workerprotocol"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// EnrichCaptureFailure projects validated worker diagnostics onto the shared failure.
func EnrichCaptureFailure(typed *workerprotocol.CaptureError, failure domain.Failure) domain.Failure {
	failure.Details = navigationDetails(typed)
	if result := xFeedResult(typed); result != nil {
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
