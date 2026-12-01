package xcollector

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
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
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	err := manager.run(ctx, func(ctx context.Context, window *appshell.Window) error {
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
}
