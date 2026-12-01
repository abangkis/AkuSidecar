package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/httpapi"
	"github.com/abangkis/AkuSidecar/internal/xaccount"
	"github.com/abangkis/AkuSidecar/internal/xcollector"
)

func configureXAccountBatch(server *httpapi.Server, chrome string, reader *appshell.Window, owner *captureruntime.Manager) {
	generation := owner.Snapshot().Generation
	probe := xaccount.ObserveHome
	server.SetXAccountBatch(func(ctx context.Context, readerOnly bool) (xcollector.AccountResult, error) {
		var protocol appshell.CaptureProtocol
		lease, err := owner.Acquire()
		if err == nil {
			defer lease.Release()
			if lease.Generation() == generation && lease.Driver() == "browser" && owner.PID() == reader.PID() {
				protocol = reader.CaptureProtocol()
			}
		}
		if readerOnly {
			return xcollector.CheckReader(ctx, protocol, probe), nil
		}
		root, err := filepath.Abs(filepath.Join("runtime", "x-collector-batches"))
		if err != nil {
			return xcollector.AccountResult{}, err
		}
		return (xcollector.Manager{Chromium: chrome, BatchRoot: root}).CheckHome(ctx, protocol, probe)
	})
}

// This development entry point exercises one collector lifetime without opening
// the application database or registering the legacy concurrent/main runtime.
func runIndependentXCollector(options config.Options, output io.Writer) error {
	if !options.Dev {
		return errors.New("x-collector-batch requires -dev")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	chromium, err := appshell.Discover(ctx, options.ChromiumPath)
	if err != nil {
		return err
	}
	root, err := filepath.Abs(filepath.Join("runtime", "x-collector-batches"))
	if err != nil {
		return err
	}
	manager := xcollector.Manager{Chromium: chromium.Executable, BatchRoot: root}
	var pid int
	err = manager.Run(ctx, func(_ context.Context, collectorPID int) error {
		pid = collectorPID
		return nil
	})
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(struct {
		PID     int    `json:"collectorPID"`
		Ready   bool   `json:"collectorReady"`
		Cleanup string `json:"cleanup"`
	}{PID: pid, Ready: true, Cleanup: "verified"})
}
