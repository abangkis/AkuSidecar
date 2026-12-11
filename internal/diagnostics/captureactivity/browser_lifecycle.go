package captureactivity

import (
	"github.com/abangkis/AkuSidecar/internal/diagnostics/operational"
	"github.com/abangkis/AkuSidecar/internal/diagnostics/resourcelifecycle"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

// ScheduledBrowserLifecycle correlates attributable capture evidence with the scheduled command.
func ScheduledBrowserLifecycle(logger operational.Logger, runID, commandID, collector string, lifecycle resourcelifecycle.Evidence) {
	runID, commandID = operational.OpaqueID(runID), operational.OpaqueID(commandID)
	if runID == "" || commandID == "" {
		return
	}
	fields := operational.Fields{
		"run_id": runID, "command_id": commandID,
		"trigger": domain.UpdateTriggerScheduler, "collector": collector,
	}
	outcome := "unknown"
	if lifecycle.Valid() {
		outcome = lifecycle.State
		fields["browser_lifecycle_id"] = lifecycle.ID
		if lifecycle.PreviousID != "" {
			fields["previous_browser_lifecycle_id"] = lifecycle.PreviousID
		}
	}
	operational.Report(logger, "headless_capture", "browser_lifecycle", outcome, fields)
}
