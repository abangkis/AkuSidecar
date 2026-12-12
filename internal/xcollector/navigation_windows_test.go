package xcollector

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/xaccount"
)

func TestHomeNavigationLocalChrome(t *testing.T) {
	chrome := os.Getenv("AKU_X_COLLECTOR_TEST_CHROMIUM")
	if chrome == "" {
		t.Skip("set AKU_X_COLLECTOR_TEST_CHROMIUM for local browser fixtures")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	defer server.Close()
	manager := Manager{Chromium: chrome, BatchRoot: t.TempDir()}
	// A sibling profile is not owned by this batch, even under the same root.
	sibling := filepath.Join(manager.BatchRoot, "batch-other")
	if err := os.Mkdir(sibling, 0700); err != nil {
		t.Fatal(err)
	}
	var owned *appshell.Window
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	err := manager.run(ctx, func(ctx context.Context, window *appshell.Window) error {
		owned = window
		profiles, err := os.ReadDir(manager.BatchRoot)
		if err != nil || len(profiles) != 2 || window.PID() <= 0 {
			t.Fatalf("expected a separate owned batch process and profile: %+v %v", profiles, err)
		}
		for _, profile := range profiles {
			if !profile.IsDir() || !strings.HasPrefix(profile.Name(), "batch-") {
				t.Fatalf("unexpected batch profile %s", profile.Name())
			}
		}
		for _, fixture := range []struct {
			code   string
			status int
		}{{"ERR_HTTP_RESPONSE_CODE_FAILURE", 403}, {"ERR_CONNECTION_REFUSED", 0}} {
			if fixture.status == 0 {
				server.Close()
			}
			var nav HomeNavigation
			got := observeHome(ctx, window.CaptureProtocol(), &nav, server.URL+"/home", xaccount.ObserveHome)
			if got.State != "browser_error" || nav.Phase != "error_document" || nav.BrowserCode != fixture.code || nav.HTTPStatus != fixture.status {
				t.Errorf("local fixture %s: state=%s navigation=%+v", fixture.code, got.State, nav)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-owned.Closed():
	default:
		t.Fatal("collector still running after batch cleanup")
	}
	profiles, err := os.ReadDir(manager.BatchRoot)
	if err != nil || len(profiles) != 1 || profiles[0].Name() != filepath.Base(sibling) {
		t.Fatalf("cleanup crossed batch boundary or leaked profile: %+v %v", profiles, err)
	}
}
