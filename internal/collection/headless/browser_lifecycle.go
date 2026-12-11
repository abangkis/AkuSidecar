package headless

import (
	"encoding/json"

	"github.com/abangkis/AkuSidecar/internal/collection/workerprotocol"
)

func parseBrowserLifecycle(raw json.RawMessage) workerprotocol.BrowserLifecycle {
	var evidence workerprotocol.BrowserLifecycle
	if len(raw) > 256 || json.Unmarshal(raw, &evidence) != nil || !browserLifecycleIDPattern.MatchString(evidence.ID) {
		return workerprotocol.BrowserLifecycle{}
	}
	switch evidence.State {
	case "warm_reuse":
		if evidence.PreviousID == "" {
			return evidence
		}
	case "cold_resume":
		if evidence.PreviousID != evidence.ID && browserLifecycleIDPattern.MatchString(evidence.PreviousID) {
			return evidence
		}
	}
	return workerprotocol.BrowserLifecycle{}
}
