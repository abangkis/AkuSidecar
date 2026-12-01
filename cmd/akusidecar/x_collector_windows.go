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
	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/xcollector"
)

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
