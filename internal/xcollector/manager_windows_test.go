package xcollector

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
)

func expectEmptyRoot(t *testing.T, root string) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("batch root after cleanup: %v, %v", entries, err)
	}
}

func TestStartupFailureCleansBatchProfile(t *testing.T) {
	root := t.TempDir()
	manager := Manager{Chromium: filepath.Join(root, "missing.exe"), BatchRoot: root}
	err := manager.Run(context.Background(), func(context.Context, int) error { t.Fatal("work ran after launch failed"); return nil })
	if err == nil {
		t.Fatal("expected start error")
	}
	expectEmptyRoot(t, root)
}

func TestCancelledBatchDoesNotStart(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	manager := Manager{Chromium: filepath.Join(root, "missing.exe"), BatchRoot: root}
	err := manager.Run(ctx, func(context.Context, int) error { t.Fatal("work ran after cancellation"); return nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	expectEmptyRoot(t, root)
}

func TestEarlyProcessExitCleansBatchProfile(t *testing.T) {
	// The test executable rejects Chromium's flags and exits without loading
	// the startup page. This exercises partial startup with a real owned tree.
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	manager := Manager{Chromium: executable, BatchRoot: t.TempDir()}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = manager.Run(ctx, func(context.Context, int) error {
		t.Fatal("work ran without a ready browser")
		return nil
	})
	if err == nil || ctx.Err() != nil {
		t.Fatalf("expected prompt collector exit, got %v (context %v)", err, ctx.Err())
	}
	expectEmptyRoot(t, manager.BatchRoot)
}

// An ordinary, separate browser owns the fixture reader. Its page acknowledges
// a new request only after the collector is ready, demonstrating actual overlap.
func TestChromiumBatchAlongsideReader(t *testing.T) {
	chrome := os.Getenv("AKU_X_COLLECTOR_TEST_CHROMIUM")
	if chrome == "" {
		t.Skip("set AKU_X_COLLECTOR_TEST_CHROMIUM to run the Chromium integration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	opened, tick, ack := make(chan struct{}), make(chan struct{}), make(chan struct{})
	markOpened := sync.OnceFunc(func() { close(opened) })
	markAck := sync.OnceFunc(func() { close(ack) })
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<!doctype html><title>Fixture reader</title><script>fetch('/wait').then(r=>r.text()).then(()=>fetch('/ack'))</script>`)
		case "/wait":
			markOpened()
			select {
			case <-tick:
			case <-r.Context().Done():
			}
		case "/ack":
			markAck()
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	readerProfile := t.TempDir()
	reader, err := appshell.StartOwnedCommand(exec.Command(chrome, "--no-first-run", "--no-default-browser-check", "--disable-background-networking", "--start-minimized", "--user-data-dir="+readerProfile, server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 30*time.Second)
		defer stop()
		if err := reader.CloseForRetry(cleanup); err != nil {
			t.Error(err)
		}
	}()
	select {
	case <-opened:
	case <-ctx.Done():
		t.Fatal("reader did not load")
	}
	manager := Manager{Chromium: chrome, BatchRoot: t.TempDir()}
	if err := manager.Run(ctx, func(batch context.Context, pid int) error {
		if pid == reader.PID() {
			return errors.New("reader reused as collector")
		}
		close(tick)
		select {
		case <-ack:
			return nil
		case <-batch.Done():
			return batch.Err()
		}
	}); err != nil {
		t.Fatal(err)
	}
	expectEmptyRoot(t, manager.BatchRoot)
	batchCtx, stopBatch := context.WithCancel(ctx)
	defer stopBatch()
	err = manager.Run(batchCtx, func(work context.Context, _ int) error { stopBatch(); <-work.Done(); return work.Err() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled batch: %v", err)
	}
	expectEmptyRoot(t, manager.BatchRoot)
	select {
	case <-reader.Closed():
		t.Fatal("collector closed reader")
	default:
	}
}
