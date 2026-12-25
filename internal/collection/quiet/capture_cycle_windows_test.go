//go:build windows

package quiet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/collection/workerassets"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Only the feed destination is substituted. Chrome handles page evaluation,
// target ownership and teardown through the production Quiet broker.
type localFeedProtocol struct {
	appshell.CaptureProtocol
	feedURL string
}

func (p localFeedProtocol) Call(ctx context.Context, method string, params any, session string) (json.RawMessage, error) {
	if method == "Page.navigate" {
		var navigation struct {
			URL string `json:"url"`
		}
		raw, ok := params.(json.RawMessage)
		if !ok || json.Unmarshal(raw, &navigation) != nil || navigation.URL != "https://x.com/home" {
			return nil, errors.New("unexpected fixture navigation")
		}
		params = map[string]string{"url": p.feedURL}
	}
	return p.CaptureProtocol.Call(ctx, method, params, session)
}

func isolatedQuietEntry(t *testing.T) string {
	t.Helper()
	src := filepath.Join("..", "workerassets", "shared")
	dst := t.TempDir()
	files, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		switch f.Name() {
		case "vendor":
			if err := os.CopyFS(filepath.Join(dst, "vendor"), os.DirFS(filepath.Join(src, "vendor"))); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if f.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, f.Name()), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dst, WorkerEntry)
}

func TestQuietCaptureCycleWithoutHeadlessLauncher(t *testing.T) {
	root, chrome, bridge := os.Getenv("AKU_QUIET_SMOKE_RUNTIME"), os.Getenv("AKU_QUIET_SMOKE_CHROME"), os.Getenv("AKU_QUIET_SMOKE_BRIDGE")
	if root == "" || chrome == "" || bridge == "" {
		t.Skip("set AKU_QUIET_SMOKE_RUNTIME, AKU_QUIET_SMOKE_CHROME and AKU_QUIET_SMOKE_BRIDGE for the disposable browser fixture")
	}
	var entry string
	if os.Getenv("AKU_QUIET_SMOKE_PACKAGED") == "1" {
		entry = workerassets.SharedEntry(root, WorkerEntry)
	} else {
		entry = isolatedQuietEntry(t)
	}
	paths := workerassets.Paths{Node: filepath.Join(root, "node.exe"), Pin: filepath.Join(root, "node.pin.json"), Worker: entry, BridgePath: bridge}
	const fixtureText = "Quiet capture cycle fixture post"
	hostLoads := make(chan struct{}, 8)
	mux := http.NewServeMux()
	mux.HandleFunc("/host", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, "<!doctype html><title>Quiet fixture host</title>")
		select {
		case hostLoads <- struct{}{}:
		default:
		}
	})
	mux.HandleFunc("/home", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `<!doctype html><title>Quiet fixture feed</title><main><div data-testid="primaryColumn">
<article data-testid="tweet"><div data-testid="User-Name"><a href="https://x.com/example">Fixture Author</a>
<a href="https://x.com/example/status/1890000000000000000"><time datetime="2026-01-02T03:04:00Z">1h</time></a></div>
<div data-testid="tweetText">%s</div></article></div></main>`, fixtureText)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	hostURL := server.URL + "/host"
	window, err := appshell.Launch(ctx, appshell.LaunchOptions{
		Executable: chrome, UserDataDir: filepath.Join(t.TempDir(), "profile"), URL: hostURL,
		StartMinimized: true, PrivateCDP: true,
		ExtraArgs: []string{"--start-minimized", "--disable-background-networking", "--no-proxy-server", "--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Terminate()
	host := window.CaptureProtocol()
	navigateHostAndWait := func() {
		t.Helper()
		// A load from the initial launch must not satisfy a later navigation.
		for len(hostLoads) > 0 {
			<-hostLoads
		}
		if err := appshell.NavigateCaptureHost(ctx, host, hostURL, hostURL); err != nil {
			t.Fatalf("navigate fixture host: %v", err)
		}
		select {
		case <-hostLoads:
		case <-ctx.Done():
			t.Fatal("host did not load the local fixture")
		}
	}
	navigateHostAndWait()
	targets, err := NewTargets(ctx, localFeedProtocol{host, server.URL + "/home"})
	if err != nil {
		t.Fatal(err)
	}
	worker := NewWorker(targets, Options{Paths: paths})
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := worker.Retire(cleanup); err != nil {
			t.Error(err)
		}
	}()
	observation, err := worker.Capture(ctx, domain.SourceX, map[string]any{
		"acquisitionRound": 1, "scrolls": 0, "sourceHydrationTimeoutMs": 4000, "captureTimeoutMs": 12000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if observation.Source != domain.SourceX || observation.Coverage["captureMode"] != "browser_quiet_hidden" || len(observation.Snapshots) != 1 || len(observation.Snapshots[0].Blocks) != 1 {
		t.Fatal("expected one Quiet X fixture block")
	}
	block := observation.Snapshots[0].Blocks[0]
	if block.PlatformID != "x:status:1890000000000000000" || block.Text != fixtureText {
		t.Fatalf("unexpected fixture block: id=%q text=%q", block.PlatformID, block.Text)
	}
	owned := targets.owned[domain.SourceX]
	if owned == nil || owned.targetID == "" {
		t.Fatal("capture did not acquire an X target")
	}
	if err := worker.Retire(ctx); err != nil {
		t.Fatal(err)
	}
	raw, err := host.Call(ctx, "Target.getTargets", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	var listing struct {
		TargetInfos []struct {
			TargetID string `json:"targetId"`
		} `json:"targetInfos"`
	}
	if err := json.Unmarshal(raw, &listing); err != nil {
		t.Fatal(err)
	}
	for _, target := range listing.TargetInfos {
		if target.TargetID == owned.targetID {
			t.Fatal("owned Quiet target survived retirement")
		}
	}
	navigateHostAndWait()
}
