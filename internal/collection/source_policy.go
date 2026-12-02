package collection

import (
	"errors"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// PreferredDriver plans normal collection before process ownership/admission.
// Facebook's experimental headless capability remains available to explicit
// QA, but it is not the normal collector for the approved hybrid direction.
func PreferredDriver(mode string, source domain.Source) (string, error) {
	if mode != "browser" && mode != "headless" {
		return "", errors.New("unsupported collection mode")
	}
	if !HeadlessSourceSupported(source) {
		return "", errors.New("unsupported collection source")
	}
	if mode == "browser" || source == domain.SourceFacebook {
		return "browser", nil
	}
	return "headless", nil
}

// SelectBackend chooses the backend for new work. Quiet readiness can query
// the live runtime and permissions, so consult it only for a quiet browser run.
func SelectBackend(driver, visibility string, quietReady func() bool) string {
	if driver == "headless" {
		return BackendHeadless
	}
	if (visibility == "quiet" || visibility == "quiet_multi_window") && quietReady() {
		return BackendQuiet
	}
	return BackendBridge
}

// RunBackend preserves the first command's backend across rounds and restarts.
// plannedDriver is empty for ordinary sessions. A frozen hybrid plan takes
// precedence over current availability when it mandates a backend.
func RunBackend(source domain.Source, plannedDriver, pinned string, hasPin bool, selectNew func() string) (string, error) {
	if hasPin {
		if plannedDriver != "" {
			expected := BackendBridge
			if plannedDriver == "headless" {
				expected = BackendHeadless
			}
			if pinned != expected {
				return "", errors.New("durable collector conflicts with the frozen hybrid source plan")
			}
		}
		return pinned, nil
	}
	switch {
	case plannedDriver == "headless":
		return BackendHeadless, nil
	case plannedDriver == "browser" && source == domain.SourceFacebook:
		return BackendBridge, nil
	default:
		return selectNew(), nil
	}
}
