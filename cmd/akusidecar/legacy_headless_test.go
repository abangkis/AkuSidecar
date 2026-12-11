package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/collection/workerassets"
)

func TestLegacyHeadlessLaunchFailureBeforeStartHasNoOwner(t *testing.T) {
	root := t.TempDir()
	paths := workerassets.Paths{
		Node: filepath.Join(root, "node.exe"), Pin: filepath.Join(root, "node.pin.json"),
		Worker: filepath.Join(root, "quiet-worker.mjs"), BridgePath: root,
	}
	launcher := newLegacyHeadlessLauncher(paths, filepath.Join(root, "chrome.exe"), root, "Default", nil)
	process, err := launcher.launch(context.Background())
	if err == nil || process != nil {
		t.Fatalf("missing runtime must fail without a process owner: process=%v, err=%v", process, err)
	}
}
