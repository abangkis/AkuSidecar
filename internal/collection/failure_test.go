package collection

import (
	"fmt"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/collection/workerprotocol"
)

func TestCaptureFailureKeepsCollectorCode(t *testing.T) {
	cause := &workerprotocol.CaptureError{Code: "login_required", Message: "sign in"}
	err := fmt.Errorf("worker: %w", cause)
	got := ClassifyFailure(err, BackendHeadless)
	if got.Code != "headless_login_required" || got.Stage != "capture" || got.Retryable || got.Details != nil || got.Message != err.Error() {
		t.Fatalf("unexpected standalone failure: %+v", got)
	}

	got = ClassifyFailure(err, BackendQuiet)
	if got.Code != "quiet_login_required" || got.Retryable {
		t.Fatalf("unexpected Quiet failure: %+v", got)
	}
}
