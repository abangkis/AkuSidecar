package workerassets

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateWorkerAssets(t *testing.T) {
	root := t.TempDir()
	paths := Paths{Node: filepath.Join(root, "node.exe"), Worker: filepath.Join(root, "worker.mjs"), Pin: filepath.Join(root, "node.pin.json"), BridgePath: root}
	node := []byte("fixture executable")
	pin := fmt.Sprintf(`{"protocol":1,"nodeSha256":"%x"}`, sha256.Sum256(node))
	for path, data := range map[string][]byte{paths.Pin: []byte(pin), paths.Node: node, paths.Worker: nil} {
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := paths.Validate(); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(root, "missing")
	for name, change := range map[string]func(*Paths){
		"missing Node":        func(p *Paths) { p.Node = missing },
		"missing worker":      func(p *Paths) { p.Worker = missing },
		"missing pin":         func(p *Paths) { p.Pin = missing },
		"missing Bridge":      func(p *Paths) { p.BridgePath = missing },
		"wrong checksum":      func(p *Paths) { p.Node = paths.Worker },
		"invalid pin":         func(p *Paths) { p.Pin = paths.Worker },
		"relative path":       func(p *Paths) { p.Worker = "worker.mjs" },
		"directory as worker": func(p *Paths) { p.Worker = root },
		"file as Bridge":      func(p *Paths) { p.BridgePath = paths.Worker },
	} {
		t.Run(name, func(t *testing.T) {
			invalid := paths
			change(&invalid)
			if err := invalid.Validate(); err == nil {
				t.Fatal("invalid worker assets accepted")
			}
		})
	}
}
