package collection

import (
	_ "embed"
	"encoding/json"
	"slices"
)

//go:embed headless/worker/diagnostic-reasons.json
var reasonCatalog []byte

var workerReasons = func() []string {
	var reasons []string
	if err := json.Unmarshal(reasonCatalog, &reasons); err != nil {
		panic(err) // Invalid embedded build asset.
	}
	return reasons
}()

// KnownWorkerReason reports whether a worker-supplied reason is safe to emit.
func KnownWorkerReason(reason string) bool { return slices.Contains(workerReasons, reason) }
