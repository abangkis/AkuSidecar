// Offline runner. No provider, SQLite writes, or content in the output.
package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/abangkis/AkuSidecar/internal/domain"
	se "github.com/abangkis/AkuSidecar/internal/sharedevidence"
	_ "modernc.org/sqlite"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type row struct {
	Assessment        domain.CandidateAssessment
	Item              domain.ReasonedItem
	Source            domain.Source
	New, Truth        bool
	Input, Output, Ms int
}
type totals struct{ N, TP, FP, FN, Calls, Input, Output, Ms, Auto, Skipped int }

func (t *totals) add(v row, r se.Route) {
	t.N++
	yes := r == se.Match
	if r == se.Review {
		t.Calls++
		t.Input += v.Input
		t.Output += v.Output
		t.Ms += v.Ms
		yes = v.Truth
	} else if yes {
		t.Auto++
	} else {
		t.Skipped++
	}
	if yes && v.Truth {
		t.TP++
	}
	if yes && !v.Truth {
		t.FP++
	}
	if !yes && v.Truth {
		t.FN++
	}
}
func main() {
	c := se.Criteria{Names: []string{"dot", "dots"}, Context: []string{"openai", "chatgpt", "gpt", "codex"}, Adjacent: []string{"agent", "agents", "mcp", "subagents", "agentic", "ai", "artificial intelligence", "llm", "assistant", "assistants", "model", "models", "automation"}}
	results := map[string]*totals{}
	path := flag.String("db", "", "local Sidecar database")
	flag.Parse()
	if *path == "" {
		flag.Usage()
		os.Exit(2)
	}
	abs, err := filepath.Abs(*path)
	if err != nil {
		panic(err)
	}
	name := filepath.ToSlash(abs)
	if !strings.HasPrefix(name, "/") {
		name = "/" + name
	}
	uri := url.URL{Scheme: "file", Path: name, RawQuery: "mode=ro&_pragma=query_only(1)&_pragma=temp_store(2)"}
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		panic(err)
	}
	defer db.Close()
	rows, err := db.Query(`SELECT t.assessment_json,t.item_json,t.source,
 coalesce(json_extract(a.assessment_json,'$.selectionDecision.policyVersion')='new-repeated-v1',0),
 json_extract(j.result_json,'$[0].match'),m.input_tokens,m.output_tokens,m.duration_ms
 FROM living_topic_routing_jobs j JOIN timeline_items t ON t.id=j.timeline_id
 JOIN living_topic_model_invocations m ON m.owner_id=t.id AND m.category='living_topic_routing'
 LEFT JOIN candidate_assessments a ON a.run_id=t.run_id AND a.evidence_key=t.evidence_key
 WHERE json_extract(j.result_json,'$[0].match') IS NOT NULL
 AND j.queued_at<'2026-12-24T13:33:24Z' ORDER BY j.queued_at,j.id`)
	if err != nil {
		panic(err)
	}
	defer rows.Close()
	var routeTime time.Duration
	for rows.Next() {
		var v row
		var assessment, item []byte
		if err := rows.Scan(&assessment, &item, &v.Source, &v.New, &v.Truth, &v.Input, &v.Output, &v.Ms); err != nil {
			panic(err)
		}
		if json.Unmarshal(assessment, &v.Assessment) != nil || json.Unmarshal(item, &v.Item) != nil {
			panic("invalid replay row")
		}
		a := v.Assessment
		e := se.Evidence{Key: se.Key{Source: v.Source, Evidence: a.EvidenceKey}, Tags: a.TopicTags, Novelty: a.Novelty, Strength: a.EvidenceStrength, Uncertain: true}
		start := time.Now()
		route := c.Simulate(e, v.Item, false)
		routeTime += time.Since(start)
		strict := se.Skip
		for _, tag := range strings.Fields(strings.ToLower(strings.Join(a.TopicTags, " "))) {
			if tag == "dot" || tag == "dots" {
				strict = se.Match
			}
		}
		for k, r := range map[string]se.Route{"all": se.Review, "tags": strict, "conservative": c.Simulate(e, v.Item, true), "guarded": route} {
			for _, group := range []string{"total", "new"} {
				if !v.New && group == "new" {
					continue
				}
				key := group + "/" + k
				if results[key] == nil {
					results[key] = &totals{}
				}
				results[key].add(v, r)
			}
		}
	}
	if err := rows.Err(); err != nil {
		panic(err)
	}
	fmt.Fprintln(os.Stderr, "Local guarded runtime", routeTime)
	if err := json.NewEncoder(os.Stdout).Encode(results); err != nil {
		panic(err)
	}
}
