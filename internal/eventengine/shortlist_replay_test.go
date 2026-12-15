package eventengine

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
)

// Historical labels measure retrieval, not the accuracy of a fresh model call.
// Use reports preceding each invocation to reconstruct recency. Descriptors
// reflect the retained catalog, which can include later corrections.
func TestHistoricalShortlistReplay(t *testing.T) {
	path := os.Getenv("AKU_SHORTLIST_REPLAY_DB")
	if path == "" {
		t.Skip("requires an explicit read-only database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	state, err := store.OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer state.Close()
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	settings, err := state.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := state.ListSemanticEvents(ctx, "", 20000)
	if err != nil {
		t.Fatal(err)
	}
	labels, err := db.QueryContext(ctx, `SELECT session_id,event_id,relation,created_at FROM semantic_event_reports ORDER BY created_at`)
	if err != nil {
		t.Fatal(err)
	}
	type label struct{ session, event, relation, at string }
	var history []label
	bySession := map[string][]label{}
	for labels.Next() {
		var v label
		if err := labels.Scan(&v.session, &v.event, &v.relation, &v.at); err != nil {
			t.Fatal(err)
		}
		history = append(history, v)
		bySession[v.session] = append(bySession[v.session], v)
	}
	if err := labels.Err(); err != nil {
		t.Fatal(err)
	}
	labels.Close()
	rows, err := db.QueryContext(ctx, `SELECT session_id,created_at,candidate_count,input_tokens,duration_ms FROM event_resolution_invocations
 WHERE input_tokens>0 AND shortlist_count>0 ORDER BY created_at`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type variant struct {
		name                              string
		entries, bytes, duplicates, links int
	}
	full, adaptive := variant{name: "fixed"}, variant{name: "adaptive"}
	guarded := variant{name: "guarded"}
	var total, archived, missing, duplicate, newEvent, linked, actualTokens, actualMS int
	var oldTime, newTime time.Duration
	invoker := &fakeStructuredInvoker{}
	resolver := &StructuredResolver{invoker: invoker, schema: semanticResolverTestSchema()}
	for rows.Next() {
		var session, at string
		var expected, input, ms int
		if err := rows.Scan(&session, &at, &expected, &input, &ms); err != nil {
			t.Fatal(err)
		}
		cs, err := state.SemanticCandidates(ctx, session)
		if err != nil {
			t.Fatal(err)
		}
		if len(cs) != expected && len(bySession[session]) == expected {
			cs, err = archivedCandidates(ctx, db, session)
			if err != nil {
				t.Fatal(err)
			}
			if len(cs) == expected {
				archived++
			}
		}
		if len(cs) != expected || len(bySession[session]) != expected {
			missing++
			continue
		}
		when, err := time.Parse(time.RFC3339Nano, at)
		if err != nil {
			t.Fatal(err)
		}
		cutoff := when.AddDate(0, 0, -settings.KnowledgeRetentionDays).UTC().Format(time.RFC3339Nano)
		latest := map[string]string{}
		for _, v := range history {
			if v.at >= at {
				break
			}
			if v.at >= cutoff && v.session != session {
				latest[v.event] = v.at
			}
		}
		var prior []domain.SemanticEvent
		for _, event := range catalog {
			if latest[event.ID] == "" || event.FirstSeenAt >= at {
				continue
			}
			event.LastSeenAt = latest[event.ID]
			var deltas []domain.SemanticEventDelta
			for _, d := range event.KnownDeltas {
				if d.FirstSeenAt < at {
					deltas = append(deltas, d)
				}
			}
			event.KnownDeltas = deltas
			prior = append(prior, event)
		}
		sort.SliceStable(prior, func(i, j int) bool { return prior[i].LastSeenAt > prior[j].LastSeenAt })
		prior = prior[:min(len(prior), localCatalogLimit)]
		total++
		actualTokens += input
		actualMS += ms
		start := time.Now()
		list, signal := rankShortlist(cs, prior, settings.SemanticEventShortlist)
		newTime += time.Since(start)
		start = time.Now()
		before, oldSignal := referenceShortlist(cs, prior, settings.SemanticEventShortlist)
		oldTime += time.Since(start)
		if !reflect.DeepEqual(list, before) || !reflect.DeepEqual(signal, oldSignal) {
			t.Fatal("fixed shortlist changed")
		}
		shorter := adaptiveReplayList(cs, list)
		for _, v := range bySession[session] {
			if v.relation == "new_event" {
				newEvent++
				continue
			}
			if latest[v.event] == "" {
				continue
			}
			linked++
			if v.relation == "duplicate_report" {
				duplicate++
			}
		}
		for _, variant := range []*variant{&full, &adaptive, &guarded} {
			events := list
			if variant == &adaptive {
				events = shorter
			} else if variant == &guarded {
				events = guardedReplayList(cs, list, shorter)
			}
			variant.entries += len(events)
			if _, _, _, err := resolver.Resolve(ctx, cs, events); err != nil {
				t.Fatal(err)
			}
			variant.bytes += len(invoker.prompt)
			for _, v := range bySession[session] {
				if v.relation == "new_event" {
					continue
				}
				for _, e := range events {
					if e.ID == v.event {
						variant.links++
						if v.relation == "duplicate_report" {
							variant.duplicates++
						}
						break
					}
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if total == 0 {
		t.Fatal("no historical cases")
	}
	t.Logf("sessions=%d excluded=%d new=%d historicalLinks=%d duplicates=%d recordedInput=%d recordedMS=%d rankingBefore=%s rankingAfter=%s", total, missing, newEvent, linked, duplicate, actualTokens, actualMS, oldTime, newTime)
	t.Logf("reconstructed=%d", archived)
	t.Logf("retrieval and prompt bytes: %+v %+v %+v", full, adaptive, guarded)
}

// Rehydrate ranking fields for archived Timeline rows. Original source excerpts
// are unavailable here, so prompt sizes are reconstructed, not billed usage.
func archivedCandidates(ctx context.Context, db *sql.DB, session string) ([]domain.SemanticCandidate, error) {
	rows, err := db.QueryContext(ctx, `SELECT r.item_json,a.assessment_json
 FROM semantic_event_reports r JOIN candidate_assessments a ON a.run_id=r.run_id AND a.evidence_key=r.evidence_key
 WHERE r.session_id=? ORDER BY r.rowid`, session)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cs []domain.SemanticCandidate
	for rows.Next() {
		var item, assessment string
		if err := rows.Scan(&item, &assessment); err != nil {
			return nil, err
		}
		var v domain.ReasonedItem
		var a domain.CandidateAssessment
		if err := json.Unmarshal([]byte(item), &v); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(assessment), &a); err != nil {
			return nil, err
		}
		cs = append(cs, domain.SemanticCandidate{Alias: fmt.Sprintf("candidate_%03d", len(cs)+1), Source: v.Source, Author: v.Author, PublishedAt: v.PublishedAt, WhatChanged: v.WhatChanged, EventKey: v.EventKey, TopicTags: a.TopicTags})
	}
	return cs, rows.Err()
}

// Trial only: preserve at least five entries and every event scoring
// above the minimum. Do not change live resolver thresholds.
func adaptiveReplayList(cs []domain.SemanticCandidate, list []domain.SemanticEvent) []domain.SemanticEvent {
	keep := min(len(list), 5)
	for i := keep; i < len(list); i++ {
		words := tokens(eventText(list[i]))
		for _, c := range cs {
			if len(intersection(words, tokens(candidateText(c)))) > historicalOverlapMinimum {
				keep = i + 1
				break
			}
		}
	}
	return list[:keep]
}

// A shared actor or object can matter even when the total overlap is low.
// Retain the prefix through the last such match so aliases stay stable.
func guardedReplayList(cs []domain.SemanticCandidate, list, shorter []domain.SemanticEvent) []domain.SemanticEvent {
	keep := len(shorter)
	for i := keep; i < len(list); i++ {
		anchors := tokens(list[i].Actor + " " + list[i].Object)
		for _, c := range cs {
			if len(intersection(anchors, tokens(candidateText(c)+" "+c.Author))) > 0 {
				keep = i + 1
				break
			}
		}
	}
	return list[:keep]
}

func referenceShortlist(candidates []domain.SemanticCandidate, catalog []domain.SemanticEvent, limit int) ([]domain.SemanticEvent, triggerSignal) {
	ranked := make([]rankedEvent, 0, len(catalog))
	for _, event := range catalog {
		best := 0
		var bestTokens []string
		for _, candidate := range candidates {
			shared := intersection(tokens(candidateText(candidate)), tokens(eventText(event)))
			score := len(shared)
			if score > best {
				best = score
				bestTokens = shared
			}
		}
		if best >= historicalOverlapMinimum {
			ranked = append(ranked, rankedEvent{event: event, score: best, tokens: bestTokens})
		}
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].score == ranked[j].score {
			return ranked[i].event.LastSeenAt > ranked[j].event.LastSeenAt
		}
		return ranked[i].score > ranked[j].score
	})
	if limit > len(ranked) {
		limit = len(ranked)
	}
	result := make([]domain.SemanticEvent, 0, limit)
	for _, value := range ranked[:limit] {
		result = append(result, value.event)
	}
	signal := triggerSignal{Reason: "historical_shortlist"}
	if len(ranked) > 0 {
		signal.Strong = true
		signal.Overlap = ranked[0].score
		signal.Tokens = append([]string(nil), ranked[0].tokens...)
	}
	return result, signal
}
