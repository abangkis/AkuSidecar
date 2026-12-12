package collection

import (
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestRunBackendConsultsLiveRouteOnlyForUnpinnedWork(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		source                 domain.Source
		plan, pin, want        string
		wantLive, wantConflict bool
	}{
		{"pinned quiet", domain.SourceX, "", BackendQuiet, BackendQuiet, false, false},
		{"pinned hybrid agrees", domain.SourceX, "headless", BackendHeadless, BackendHeadless, false, false},
		{"pinned hybrid conflicts", domain.SourceX, "headless", BackendBridge, "", false, true},
		{"new hybrid headless", domain.SourceX, "headless", "", BackendHeadless, false, false},
		{"new hybrid Facebook", domain.SourceFacebook, "browser", "", BackendBridge, false, false},
		{"pinned Daily browser X retains Quiet", domain.SourceX, "browser", BackendQuiet, BackendQuiet, false, false},
		{"hybrid Facebook requires Bridge", domain.SourceFacebook, "browser", BackendQuiet, "", false, true},
		{"hybrid LinkedIn refuses Quiet", domain.SourceLinkedIn, "browser", BackendQuiet, "", false, true},
		{"headless X refuses Quiet", domain.SourceX, "headless", BackendQuiet, "", false, true},
		{"new hybrid browser X", domain.SourceX, "browser", "", BackendQuiet, true, false},
		{"new ordinary browser", domain.SourceFacebook, "", "", BackendQuiet, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			consulted := false
			got, err := RunBackend(tc.source, tc.plan, tc.pin, tc.pin != "", func() string {
				consulted = true
				return BackendQuiet
			})
			if got != tc.want || (err != nil) != tc.wantConflict || consulted != tc.wantLive {
				t.Fatalf("backend=%q, err=%v, consulted live route=%v", got, err, consulted)
			}
		})
	}
}
