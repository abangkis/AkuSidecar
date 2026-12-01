//go:build !windows

package main

import (
	"errors"
	"io"

	"github.com/abangkis/AkuSidecar/internal/config"
)

func runIndependentXCollector(_ config.Options, _ io.Writer) error {
	return errors.New("independent X collector requires Windows")
}
