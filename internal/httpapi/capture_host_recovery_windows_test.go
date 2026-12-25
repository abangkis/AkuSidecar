//go:build windows

package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
)

// The disposable Chrome sends its loopback traffic to the fixture only.
// With no extension installed, two missing-script probes must exhaust recovery.
func TestCaptureHostRecoveryChrome(t *testing.T) {
	chrome := os.Getenv("AKU_CDP_PIPE_SMOKE_CHROME")
	if chrome == "" {
		t.Skip("explicit staged Chrome path required")
	}
	s, _ := splitTestServer(t)
	var documents, sentinelLoads atomic.Int32
	probes := make(chan int, 4)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "localhost:11122" {
			http.NotFound(w, r)
			return
		}
		switch r.URL.Path {
		case "/sentinel":
			sentinelLoads.Add(1)
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<!doctype html><title>Other tab</title>"))
			return
		case "/split-capture-host":
			documents.Add(1)
		}
		s.http.Handler.ServeHTTP(w, r)
		if r.URL.Path == "/api/bridge/split-capture/host-recovery" {
			select {
			case probes <- int(documents.Load()):
			default:
			}
		}
	}))
	defer proxy.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 55*time.Second)
	defer cancel()
	startURL := SplitCaptureStartURL("http://localhost:11122")
	profile := t.TempDir()
	window, err := appshell.Launch(ctx, appshell.LaunchOptions{
		Executable: chrome, UserDataDir: profile, URL: startURL,
		PrivateCDP: true, NormalWindow: true, ExtraArgs: []string{"--headless=new", "--disable-extensions", "--disable-background-networking",
			"--disable-background-timer-throttling", "--proxy-server=" + proxy.URL, "--proxy-bypass-list=<-loopback>"},
	})
	if err != nil {
		t.Fatal("launch disposable Chrome:", err)
	}
	t.Logf("Chrome pid=%d profile=%s", window.PID(), profile)
	defer func() {
		window.Terminate()
		select {
		case <-window.Done():
		case <-time.After(10 * time.Second):
			t.Error("disposable Chrome did not exit")
		}
	}()
	_, err = window.CaptureProtocol().Call(ctx, "Target.createTarget", map[string]any{"url": "http://localhost:11122/sentinel", "background": true}, "")
	if err != nil {
		t.Fatal("open independent fixture tab:", err)
	}
	err = appshell.NavigateCaptureHost(ctx, window.CaptureProtocol(), startURL, "http://localhost:11122/split-capture-host#" + s.splitCapture.key)
	if err != nil {
		t.Fatal("open fixture capture host:", err)
	}
	for _, want := range []int{1, 2} {
		select {
		case got := <-probes:
			if got != want {
				t.Fatalf("missing-script probe on document %d, want %d", got, want)
			}
		case <-ctx.Done():
			t.Fatalf("missing probe on document %d; documents=%d otherTabLoads=%d", want, documents.Load(), sentinelLoads.Load())
		}
	}
	if sentinelLoads.Load() != 1 || documents.Load() != 2 {
		t.Fatalf("capture documents=%d other tab loads=%d", documents.Load(), sentinelLoads.Load())
	}
}
