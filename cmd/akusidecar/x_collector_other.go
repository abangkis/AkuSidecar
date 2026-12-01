//go:build !windows

package main

import (
	"errors"
	"io"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/captureruntime"
	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/httpapi"
)

func configureXAccountBatch(_ *httpapi.Server, _ string, _ *appshell.Window, _ *captureruntime.Manager) {
}

func runIndependentXCollector(_ config.Options, _ io.Writer) error {
	return errors.New("independent X collector requires Windows")
}
