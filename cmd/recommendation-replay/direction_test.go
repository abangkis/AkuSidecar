package main

import (
	"os"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/recommendation"
	"github.com/abangkis/AkuSidecar/internal/selection"
)

// Opt-in offline check. Never load private rules or expose topics in output.
func TestReaderDirectionReplay(t *testing.T) {
	path := os.Getenv("AKU_DIRECTION_REPLAY_DB")
	if path == "" {
		t.Skip("requires an explicit read-only database")
	}
	db, err := openLocal(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var first, reset string
	err = tx.QueryRow(`SELECT min(created_at),coalesce((SELECT value FROM meta WHERE key='preference_signal_reset_at'),'')
 FROM sessions WHERE json_extract(coverage_json,'$.recommendationVersion')=?`, domain.RecommendationNew).Scan(&first, &reset)
	if err != nil {
		t.Fatal(err)
	}
	from, err := time.Parse(time.RFC3339Nano, first)
	if err != nil {
		t.Fatal(err)
	}
	until := time.Now().UTC()
	events, err := readEvents(tx, until)
	if err != nil {
		t.Fatal(err)
	}
	if reset != "" {
		boundary, err := time.Parse(time.RFC3339Nano, reset)
		if err != nil {
			t.Fatal(err)
		}
		if !from.After(boundary) {
			from = boundary.Truncate(time.Second).Add(time.Second)
		}
		for len(events) > 0 && !events[0].at.After(boundary) {
			events = events[1:]
		}
	}
	runs, err := readRuns(tx, from, until)
	if err != nil {
		t.Fatal(err)
	}
	cache := replayCache{position: -1}
	var candidates, checks, isolated, scoreErrors, selectionErrors int
	for _, run := range runs {
		cache.advance(events, run.at)
		model := cache.newModel.WithRepeatedVeto()
		opts := selection.Options{Mode: "guarded_live", Limit: run.limit, ProtectedEvidence: run.protected}
		before := make(map[string]recommendation.Proposal, len(run.values))
		for _, p := range model.Assess(run.values, opts) {
			before[p.EvidenceKey] = p
		}
		candidates += len(before)
		// Check each distinct hypothetical topic once per run. If a rule affects
		// competitors too, only the score has a per-item directional guarantee.
		topics := map[string]map[string]bool{}
		for _, a := range run.values {
			for _, tag := range a.TopicTags {
				key := domain.TopicKey(tag)
				if key == "" {
					continue
				}
				if topics[key] == nil {
					topics[key] = map[string]bool{}
				}
				topics[key][a.EvidenceKey] = true
			}
		}
		for topic, affected := range topics {
			for _, dir := range []string{"more", "less"} {
				rules := map[string]domain.ReaderRule{topic: {Direction: dir, Locked: true, Enabled: true}}
				for _, after := range model.AssessLocal(run.values, opts, rules) {
					if !affected[after.EvidenceKey] {
						continue
					}
					prev, ok := before[after.EvidenceKey]
					if !ok {
						t.Fatal("unexpected candidate")
					}
					checks++
					if dir == "more" && after.FinalScore < prev.FinalScore || dir == "less" && after.FinalScore > prev.FinalScore {
						scoreErrors++
					}
					if len(affected) == 1 {
						isolated++
						if prev.Decision.Selected != after.Decision.Selected && after.Decision.Selected != (dir == "more") {
							selectionErrors++
						}
					}
				}
			}
		}
	}
	t.Logf("runs=%d candidates=%d scoreChecks=%d isolatedChecks=%d scoreReversals=%d selectionReversals=%d", len(runs), candidates, checks, isolated, scoreErrors, selectionErrors)
	if isolated == 0 || scoreErrors != 0 || selectionErrors != 0 {
		t.Fail()
	}
}
