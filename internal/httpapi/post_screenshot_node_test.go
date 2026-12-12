package httpapi

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/collection/workerassets"
)

func TestScreenshotUsesOnlyPinnedSharedNode(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	name := "node"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	stage := func(dir string) string {
		t.Helper()
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		node := filepath.Join(dir, name)
		data := []byte("synthetic executable")
		pin := fmt.Sprintf(`{"protocol":1,"nodeSha256":"%x"}`, sha256.Sum256(data))
		if err := os.WriteFile(node, data, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "node.pin.json"), []byte(pin), 0600); err != nil {
			t.Fatal(err)
		}
		return node
	}
	stage(filepath.Join(bin, "headless-worker"))
	dev := stage(filepath.Join(root, "runtime", "dev", workerassets.Directory))
	if _, err := screenshotNodeAt(bin, root, false); err == nil {
		t.Fatal("accepted an old or development runtime in a packaged build")
	}
	if got, err := screenshotNodeAt(bin, root, true); err != nil || got != dev {
		t.Fatalf("development lookup: %q, %v", got, err)
	}
	packaged := stage(filepath.Join(bin, workerassets.Directory))
	if got, err := screenshotNodeAt(bin, root, false); err != nil || got != packaged {
		t.Fatalf("packaged lookup: %q, %v", got, err)
	}
	if err := os.WriteFile(packaged, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := screenshotNodeAt(bin, root, false); err == nil {
		t.Fatal("accepted a modified Node executable")
	}
}
