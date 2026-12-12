//go:build windows

package appshell_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func smokeDevToolsEndpoint(t *testing.T, ctx context.Context, profile string) string {
	t.Helper()
	var endpoint string
	smokeWait(t, ctx, func() bool {
		raw, err := os.ReadFile(filepath.Join(profile, "DevToolsActivePort"))
		if err != nil {
			return false
		}
		lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
		if len(lines) != 2 {
			return false
		}
		endpoint = "ws://127.0.0.1:" + strings.TrimSpace(lines[0]) + strings.TrimSpace(lines[1])
		return true
	})
	return endpoint
}

func smokeWait(t *testing.T, ctx context.Context, check func() bool) {
	t.Helper()
	for !check() {
		select {
		case <-ctx.Done():
			t.Fatal("isolated host handoff smoke timed out:", ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
}
