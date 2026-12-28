package httpapi

import (
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestRetainedUIOfflineChrome(t *testing.T) {
	chrome := os.Getenv("AKU_OFFLINE_CHROME")
	if chrome == "" {
		t.Skip("set AKU_OFFLINE_CHROME for isolated UI fixtures")
	}
	t.Run("confirmations", func(t *testing.T) {
		runOfflineUIFixture(t, chrome, "confirmations-ui-fixture.mjs", t.TempDir())
	})
	t.Run("timeline-feedback", func(t *testing.T) {
		runOfflineUIFixture(t, chrome, "timeline-feedback-ui-fixture.mjs", t.TempDir())
	})
	t.Run("timeline-value", func(t *testing.T) {
		f := newHTTPTimelineFixture(t)
		f.s.config.Dev = true
		f.s.config.Deployment.Mode = "development"
		f.s.config.Database.Path = f.s.store.Path()
		f.visible(t, 3)
		f.exec(t, `UPDATE timeline_items SET assessment_json=json_object('evidenceKey',evidence_key,'topicTags',json_array('tools'),'materiality',0.65,'evidenceStrength',0.8,'novelty',0.6)`)
		if _, err := f.s.store.CompleteOnboarding(t.Context(), []domain.Source{domain.SourceLinkedIn}); err != nil {
			t.Fatal(err)
		}
		site := httptest.NewServer(f.s.http.Handler)
		defer site.Close()
		runOfflineUIFixture(t, chrome, "timeline-value-ui-fixture.mjs", t.TempDir(), site.URL)
		items, err := f.s.store.ListTimeline(t.Context(), 3, 0)
		if err != nil || len(items) != 3 || items[0].Feedback != nil {
			t.Fatal("Timeline changed", err)
		}
	})
	t.Run("timeline-layout", func(t *testing.T) {
		f := newHTTPTimelineFixture(t)
		server, state := f.s, f.s.store
		if _, err := state.CompleteOnboarding(t.Context(), []domain.Source{domain.SourceX}); err != nil {
			t.Fatal(err)
		}
		createTimelineMemoryHTTPFixture(t, state, "completed", "First source post.", "9903")
		createTimelineMemoryHTTPFixture(t, state, "completed", "Second source post.", "9904")
		site := httptest.NewServer(server.http.Handler)
		defer site.Close()
		for _, layout := range []string{"source", "brief"} {
			settings, err := state.GetSettings(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			settings.TimelineCapacity = 10
			settings.DefaultPresentation = layout
			if err := state.SaveSettings(t.Context(), settings); err != nil {
				t.Fatal(err)
			}
			runOfflineUIFixture(t, chrome, "timeline-layout-ui-fixture.mjs", t.TempDir(), site.URL, layout)
			if got, err := state.GetSettings(t.Context()); err != nil || got.DefaultPresentation != layout {
				t.Fatal("Post toggle changed the default layout", err)
			}
		}
	})
	t.Run("read-later-playback", func(t *testing.T) {
		f := briefUIFixture(t, "source", false)
		site := httptest.NewServer(f.s.http.Handler)
		defer site.Close()
		runOfflineUIFixture(t, chrome, "read-later-playback-ui-fixture.mjs", t.TempDir(), site.URL)
		if f.count(t, "SELECT COUNT(*) FROM memory_items") != 2 || f.count(t, "SELECT COUNT(*) FROM reasoning_invocations") != 0 {
			t.Fatal("expected only one additional Saved item and no AI calls")
		}
	})
	t.Run("embedded-frontend", func(t *testing.T) {
		server, state := openLibraryHTTPFixture(t)
		// Start on Timeline after the synthetic update, without first-run calibration.
		settings, err := state.GetSettings(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		settings.CalibrationEnabled = false
		if err := state.SaveSettings(t.Context(), settings); err != nil {
			t.Fatal(err)
		}
		if _, err := state.CompleteOnboarding(t.Context(), []domain.Source{domain.SourceX}); err != nil {
			t.Fatal(err)
		}
		createTimelineMemoryHTTPFixture(t, state, "completed", "Synthetic Timeline post for UI testing.", "9902")
		site := httptest.NewServer(server.http.Handler)
		defer site.Close()
		runOfflineUIFixture(t, chrome, "frontend-auto-ui-fixture.mjs", t.TempDir(), site.URL)
	})
}

func runOfflineUIFixture(t *testing.T, chromePath, script, artifacts string, args ...string) {
	t.Helper()
	_, source, _, _ := runtime.Caller(0)
	project := filepath.Clean(filepath.Join(filepath.Dir(source), "..", ".."))
	node, err := screenshotNode(project, true)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	chrome, err := appshell.Discover(ctx, chromePath)
	if err != nil {
		t.Fatal(err)
	}
	if artifacts == "" {
		artifacts = t.TempDir()
	}
	params := []string{filepath.Join(project, "scripts", script), chrome.Executable, t.TempDir(), artifacts}
	command := exec.Command(node, append(params, args...)...)
	var output bytes.Buffer
	command.Stdout, command.Stderr = &output, &output
	owner, err := appshell.StartOwnedCommand(command)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case err = <-owner.Done():
	case <-ctx.Done():
		cleanup, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if cleanupErr := owner.CloseForRetry(cleanup); cleanupErr != nil {
			t.Fatalf("synthetic UI cleanup: %v", cleanupErr)
		}
		err = ctx.Err()
	}
	if err != nil {
		t.Fatalf("synthetic UI fixture: %v\n%s", err, output.String())
	}
	t.Log(output.String())
}
