package acquisition

import (
	"math"
	"strings"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func ContinuationFrom(value domain.Observation) map[string]any {
	startScrollY := 0.0
	anchors := ContinuationAnchors(value.Coverage)
	frontier, hasFrontier := value.Coverage["frontier"].(map[string]any)
	// The checkpoint contract is shared by current and archived worker observations.
	retained := value.Coverage["retainedFeed"] == true || value.Coverage["captureMode"] == "headless_worker"
	if value.Source == domain.SourceLinkedIn && retained {
		if len(value.Snapshots) == 0 || frontier["continuationReady"] != true {
			return nil
		}
		// The retained checkpoint's anchors survive candidate dedup.
		// Older workers retained only the terminal frontier.
		if checkpoint, exists := frontier["continuationCheckpoint"]; exists {
			var ok bool
			frontier, ok = checkpoint.(map[string]any)
			if !ok {
				return nil
			}
		}
		return retainedWorkerContinuation(frontier)
	}
	if hasFrontier {
		if readiness, explicit := frontier["continuationReady"]; explicit {
			if ready, valid := readiness.(bool); !valid || !ready {
				return nil
			}
		}
		if scrollY, ok := frontier["scrollY"].(float64); ok && scrollY >= 0 {
			startScrollY = scrollY
		}
	}
	if len(value.Snapshots) == 0 {
		return nil
	}
	// Sources that virtualize and remeasure their feed after restoration resume
	// from the preceding observed snapshot. This proves continuity against a
	// bounded overlap without placing source-specific behavior in orchestration.
	descriptor, _ := domain.SourceByID(value.Source)
	if descriptor.ContinuationOverlapRequired && len(value.Snapshots) > 1 {
		for index := len(value.Snapshots) - 2; index >= 0; index-- {
			checkpoint := value.Snapshots[index]
			checkpointAnchors := SnapshotContinuationAnchors(checkpoint)
			if len(checkpointAnchors) == 0 {
				continue
			}
			// Zero is a valid overlap position. Never pair its anchors with
			// the final viewport's nonzero position.
			return map[string]any{"startScrollY": int(checkpoint.ScrollY), "anchorKeys": checkpointAnchors, "settleMs": 900}
		}
	}
	last := value.Snapshots[len(value.Snapshots)-1]
	if startScrollY == 0 && last.ScrollY > 0 {
		startScrollY = float64(last.ScrollY)
	}
	if len(anchors) == 0 {
		for _, block := range last.Blocks {
			identity := strings.TrimSpace(block.PlatformID)
			if identity == "" {
				identity = strings.TrimSpace(block.Permalink)
			}
			if identity == "" {
				identity = strings.ToLower(strings.Join(strings.Fields(block.Text), " "))
				if len(identity) > 300 {
					identity = identity[:300]
				}
			}
			if identity != "" {
				anchors = append(anchors, identity)
			}
			if len(anchors) == 3 {
				break
			}
		}
	}
	if len(anchors) == 0 {
		return nil
	}
	return map[string]any{"startScrollY": int(startScrollY), "anchorKeys": anchors, "settleMs": 900}
}

func retainedWorkerContinuation(checkpoint map[string]any) map[string]any {
	scrollY, ok := checkpoint["scrollY"].(float64)
	if !ok || scrollY < 0 || scrollY > float64(1<<53-1) || scrollY != math.Trunc(scrollY) {
		return nil
	}
	// Preserve the worker's anchor order and values exactly across JSON.
	var anchors []string
	switch raw := checkpoint["anchorKeys"].(type) {
	case []any:
		if len(raw) > 3 {
			return nil
		}
		for _, entry := range raw {
			anchor, ok := entry.(string)
			if !ok {
				return nil
			}
			anchors = append(anchors, anchor)
		}
	case []string:
		anchors = raw
	}
	if len(anchors) == 0 || len(anchors) > 3 {
		return nil
	}
	for _, anchor := range anchors {
		if strings.TrimSpace(anchor) == "" || len(anchor) > 512 {
			return nil
		}
	}
	return map[string]any{"startScrollY": int64(scrollY), "anchorKeys": anchors, "settleMs": 900}
}

func SnapshotContinuationAnchors(snapshot domain.Snapshot) []string {
	anchors := make([]string, 0, 3)
	for _, block := range snapshot.Blocks {
		identity := strings.TrimSpace(block.PlatformID)
		if identity == "" {
			identity = strings.TrimSpace(block.Permalink)
		}
		if identity == "" {
			identity = strings.ToLower(strings.Join(strings.Fields(block.Text), " "))
			if len(identity) > 300 {
				identity = identity[:300]
			}
		}
		if identity != "" {
			anchors = append(anchors, identity)
		}
		if len(anchors) == 3 {
			break
		}
	}
	return anchors
}

func ContinuationAnchors(coverage map[string]any) []string {
	frontier, ok := coverage["frontier"].(map[string]any)
	if !ok {
		return nil
	}
	var values []string
	switch anchors := frontier["anchorKeys"].(type) {
	case []any:
		for _, value := range anchors {
			if text, ok := value.(string); ok && strings.TrimSpace(text) != "" {
				values = append(values, strings.TrimSpace(text))
			}
			if len(values) == 3 {
				break
			}
		}
	case []string:
		for _, value := range anchors {
			if strings.TrimSpace(value) != "" {
				values = append(values, strings.TrimSpace(value))
			}
			if len(values) == 3 {
				break
			}
		}
	}
	return values
}
