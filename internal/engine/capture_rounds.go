package engine

import (
	"strings"

	"github.com/abangkis/AkuSidecar/internal/diagnostics/xreply"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func mergeObservations(values []domain.Observation) domain.Observation {
	result := values[len(values)-1]
	result.Snapshots = nil
	// Candidate evidence spans all rounds; navigation and planning telemetry
	// belongs exclusively to the last round. Missing latest fields stay unknown.
	result.Coverage = cloneCoverageMap(xreply.WithoutReport(result.Coverage))
	result.Coverage["acquisitionRounds"] = len(values)
	rounds := make([]map[string]any, 0, len(values))
	for _, value := range values {
		result.Snapshots = append(result.Snapshots, value.Snapshots...)
		rounds = append(rounds, xreply.WithoutReport(value.Coverage))
	}
	result.Snapshots = reconcileCapturedSnapshots(result.Source, result.Snapshots)
	result.Coverage["rounds"] = rounds
	return result
}

func mergeDurableRunCoverage(target, durable map[string]any) {
	captureFields := map[string]bool{"rounds": true, "acquisitionRounds": true}
	if rounds, ok := target["rounds"].([]map[string]any); ok {
		for _, round := range rounds {
			for key := range round {
				captureFields[key] = true
			}
		}
	}
	for key, value := range durable {
		if captureFields[key] {
			continue
		}
		target[key] = value
	}
}

func cloneCoverageMap(value map[string]any) map[string]any {
	result := make(map[string]any, len(value))
	for key, item := range value {
		result[key] = item
	}
	return result
}

func followUpNewCandidateCount(observations []domain.Observation) int {
	if len(observations) < 2 {
		return 0
	}
	first := observationEvidenceKeys(observations[0].Source, observations[0].Snapshots)
	allSnapshots := []domain.Snapshot{}
	for _, observation := range observations {
		allSnapshots = append(allSnapshots, observation.Snapshots...)
	}
	all := observationEvidenceKeys(observations[0].Source, allSnapshots)
	count := 0
	for key := range all {
		if !first[key] {
			count++
		}
	}
	return count
}

func observationEvidenceKeys(source domain.Source, snapshots []domain.Snapshot) map[string]bool {
	result := map[string]bool{}
	for _, snapshot := range reconcileCapturedSnapshots(source, snapshots) {
		for _, block := range snapshot.Blocks {
			if key := strings.TrimSpace(block.EvidenceKey); key != "" {
				result[key] = true
			}
		}
	}
	return result
}
