// Package workerassets validates the packaged Node capture worker used by Quiet and Headless.
package workerassets

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const Directory = "capture-worker"

// SharedEntry resolves an entry point within the shared JavaScript runtime.
func SharedEntry(root, name string) string {
	return filepath.Join(root, "workerassets", "shared", name)
}

type Paths struct {
	Node, Worker, Pin, BridgePath string
}

func (p Paths) Validate() error {
	for _, path := range []string{p.Node, p.Worker, p.Pin, p.BridgePath} {
		if !filepath.IsAbs(path) {
			return errors.New("capture worker paths must be absolute")
		}
	}
	if err := ValidateNode(p.Node, p.Pin); err != nil {
		return err
	}
	worker, err := os.Stat(p.Worker)
	if err != nil {
		return err
	}
	if !worker.Mode().IsRegular() {
		return errors.New("capture worker entry must be a file")
	}
	bridge, err := os.Stat(p.BridgePath)
	if err != nil {
		return err
	}
	if !bridge.IsDir() {
		return errors.New("capture worker Bridge path must be a directory")
	}
	return nil
}

// ValidateNode verifies the packaged executable before any consumer starts it.
func ValidateNode(nodePath, pinPath string) error {
	if !filepath.IsAbs(nodePath) || !filepath.IsAbs(pinPath) {
		return errors.New("capture worker paths must be absolute")
	}
	var pin struct {
		Protocol   int    `json:"protocol"`
		NodeSHA256 string `json:"nodeSha256"`
	}
	raw, err := os.ReadFile(pinPath)
	if err != nil {
		return fmt.Errorf("capture worker runtime is not packaged: %w", err)
	}
	if err := json.Unmarshal(raw, &pin); err != nil || pin.Protocol != 1 || len(pin.NodeSHA256) != 64 {
		return errors.New("invalid capture worker runtime provenance")
	}
	binary, err := os.Open(nodePath)
	if err != nil {
		return err
	}
	defer binary.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, binary); err != nil {
		return err
	}
	if hex.EncodeToString(hash.Sum(nil)) != pin.NodeSHA256 {
		return errors.New("capture worker Node checksum mismatch")
	}
	return nil
}
