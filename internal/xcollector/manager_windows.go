// Package xcollector owns the lifetime of independent headless X batches.
package xcollector

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/ownedprocess"
)

// Manager needs only a Chromium executable and a directory for disposable profiles.
// It owns no reader process, user profile, or daily scheduler state.
type Manager struct {
	Chromium  string
	BatchRoot string
}

// Run starts one isolated browser, calls work once Chrome has loaded its local
// startup page, and waits for the process tree to exit before removing its profile.
// Work must honor its context, including when the browser exits unexpectedly.
func (m Manager) Run(ctx context.Context, work func(context.Context, int) error) (err error) {
	if work == nil {
		return errors.New("collector work required")
	}
	return m.run(ctx, func(batch context.Context, w *appshell.Window) error {
		return work(batch, w.PID())
	})
}

func (m Manager) run(ctx context.Context, work func(context.Context, *appshell.Window) error) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	if work == nil || !filepath.IsAbs(m.Chromium) || !filepath.IsAbs(m.BatchRoot) {
		return errors.New("collector requires an absolute executable, batch root and work function")
	}
	if err := os.MkdirAll(m.BatchRoot, 0700); err != nil {
		return err
	}
	if _, err := ownedprocess.DirectoryID(m.BatchRoot); err != nil {
		return err
	}
	profile, err := os.MkdirTemp(m.BatchRoot, "batch-")
	if err != nil {
		return err
	}
	profileID, err := ownedprocess.DirectoryID(profile)
	if err != nil {
		return fmt.Errorf("identify new collector profile %s: %w", profile, err)
	}
	var browser *appshell.Window
	defer func() {
		if browser == nil && appshell.StartupCleanupUnverified(err) {
			err = fmt.Errorf("collector startup cleanup uncertain; retained %s: %w", profile, err)
			return
		}
		if browser != nil {
			cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			// This process owns only this batch's disposable profile.
			browser.Terminate()
			if closeErr := browser.WaitForNaturalClose(cleanup); closeErr != nil {
				err = errors.Join(err, fmt.Errorf("collector cleanup uncertain; retained %s: %w", profile, closeErr))
				return
			}
		}
		currentID, idErr := ownedprocess.DirectoryID(profile)
		if idErr != nil || currentID != profileID {
			err = errors.Join(err, fmt.Errorf("collector profile identity changed; retained %s", profile))
			return
		}
		err = errors.Join(err, os.RemoveAll(profile))
	}()

	// Observe a navigation from this launch rather than reporting a spawned PID as ready.
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	ready := make(chan struct{})
	markReady := sync.OnceFunc(func() { close(ready) })
	path := "/" + filepath.Base(profile)
	server := &http.Server{ReadHeaderTimeout: 3 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != path {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<!doctype html><title>AkuSidecar collector</title>"))
		markReady()
	})}
	defer server.Close()
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	defer listener.Close()
	browser, err = appshell.Launch(ctx, appshell.LaunchOptions{
		Executable: m.Chromium, UserDataDir: profile, URL: "http://" + listener.Addr().String() + path,
		NormalWindow: true, PrivateCDP: true, ExtraArgs: []string{"--headless", "--disable-background-networking"},
	})
	if err != nil {
		return fmt.Errorf("start headless collector: %w", err)
	}
	batch, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	earlyExit := errors.New("collector exited before batch completed")
	go func() {
		select {
		case <-browser.Closed():
			cancel(earlyExit)
		case <-batch.Done():
		}
	}()
	startup := time.NewTimer(30 * time.Second)
	defer startup.Stop()
	select {
	case <-ready:
	case err := <-serveErr:
		return fmt.Errorf("collector startup page: %w", err)
	case <-batch.Done():
		return context.Cause(batch)
	case <-startup.C:
		return errors.New("collector startup page timed out")
	}
	if err := context.Cause(batch); err != nil {
		return err
	}
	workErr := work(batch, browser)
	select {
	case <-browser.Closed():
		cancel(earlyExit)
	default:
	}
	return errors.Join(workErr, context.Cause(batch))
}
