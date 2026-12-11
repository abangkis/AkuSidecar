package collection

import (
	"fmt"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/collection/workerprotocol"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestCaptureFailureWithoutHeadlessDiagnostics(t *testing.T) {
	cause := &workerprotocol.CaptureError{Code: "login_required", Message: "sign in"}
	err := fmt.Errorf("worker: %w", cause)
	got := ClassifyFailure(err, BackendHeadless, nil)
	if got.Code != "headless_login_required" || got.Stage != "capture" || got.Retryable || got.Details != nil || got.Message != err.Error() {
		t.Fatalf("unexpected standalone failure: %+v", got)
	}

	got = ClassifyFailure(err, BackendQuiet, func(*workerprotocol.CaptureError, domain.Failure) domain.Failure {
		t.Fatal("Quiet error reached Headless diagnostics")
		return domain.Failure{}
	})
	if got.Code != "quiet_login_required" || got.Retryable {
		t.Fatalf("unexpected Quiet failure: %+v", got)
	}
}
