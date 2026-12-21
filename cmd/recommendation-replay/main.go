// Command recommendation-replay compares policies on a fixed local history.
// It deliberately does not start the application or open a writable Store.
package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/preference"
	_ "modernc.org/sqlite"
)

type identity struct{ source, key string }
type event struct {
	item   identity
	at     time.Time
	id     string
	signal preference.Signal
}
type historical struct {
	session, run, source string
	at                   time.Time
	limit                int
	values               []domain.CandidateAssessment
	protected, selected  map[string]bool
}

func openLocal(path string) (*sql.DB, error) {
	if path == "" {
		return nil, errors.New("a local SQLite file is required")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	name := filepath.ToSlash(abs)
	if strings.HasPrefix(name, "//") {
		return nil, errors.New("network paths unsupported")
	}
	if !strings.HasPrefix(name, "/") {
		name = "/" + name
	}
	uri := url.URL{Scheme: "file", Path: name, RawQuery: "mode=ro&_pragma=query_only(1)&_pragma=temp_store(2)"}
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

func readEvents(tx *sql.Tx, until time.Time) ([]event, error) {
	rows, err := tx.Query(`SELECT source,evidence_key,created_at,event_id,direction,reason,origin,
 json_extract(assessment_json,'$.topicTags'),json_extract(assessment_json,'$.topicFacets')
 FROM preference_learning_ledger WHERE active=1 AND substr(created_at,1,19) < ?`, utcSecond(until))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []event
	for rows.Next() {
		var e event
		var at string
		var tags, facets []byte
		if err := rows.Scan(&e.item.source, &e.item.key, &at, &e.id, &e.signal.Direction, &e.signal.Reason, &e.signal.Origin, &tags, &facets); err != nil {
			return nil, err
		}
		e.at, err = time.Parse(time.RFC3339Nano, at)
		if err != nil {
			return nil, err
		}
		if len(tags) > 0 {
			if err = json.Unmarshal(tags, &e.signal.Tags); err != nil {
				return nil, err
			}
		}
		if len(facets) > 0 {
			if err = json.Unmarshal(facets, &e.signal.Facets); err != nil {
				return nil, err
			}
		}
		if e.at.Before(until) {
			events = append(events, e)
		}
	}
	priority := map[string]int{"routine": 3, "selection_correction": 2}
	sort.Slice(events, func(i, j int) bool {
		a, b := events[i], events[j]
		if !a.at.Equal(b.at) {
			return a.at.Before(b.at)
		}
		if priority[a.signal.Origin] != priority[b.signal.Origin] {
			return priority[a.signal.Origin] < priority[b.signal.Origin]
		}
		return a.id < b.id
	})
	return events, rows.Err()
}

// Stored timestamps are UTC with variable fractional precision. Compare
// complete seconds to avoid ordering a fractional value before the Z suffix.
func utcSecond(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05") }

// Admission order in the database already reflects Current. Use a stable
// evidence-key tie break instead. Never pass recorded decisions to a policy.
func readRuns(tx *sql.Tx, from, until time.Time) ([]historical, error) {
	rows, err := tx.Query(`SELECT s.id,r.id,r.source,s.created_at,s.max_items_per_source,
 a.evidence_key,json_remove(a.assessment_json,'$.selectionDecision','$.rationale'),
 coalesce(json_extract(a.item_json,'$.knowledgeDelta'),''),a.selected,coalesce(c.action,'')
 FROM sessions s JOIN runs r ON r.session_id=s.id
 JOIN candidate_assessments a ON a.run_id=r.id
 LEFT JOIN content_continuity_occurrences c ON c.run_id=r.id AND c.evidence_key=a.evidence_key
 WHERE json_extract(s.coverage_json,'$.delivery')='prepared'
 AND s.status IN ('completed','partial') AND r.status='completed'
 AND substr(s.created_at,1,19)>=? AND substr(s.created_at,1,19)<? AND substr(s.completed_at,1,19)<?
 ORDER BY s.id,r.ordinal,r.id,a.evidence_key`, utcSecond(from), utcSecond(until), utcSecond(until))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var runs []historical
	for rows.Next() {
		var h historical
		var at, key, delta, action string
		var selected bool
		var raw []byte
		if err := rows.Scan(&h.session, &h.run, &h.source, &at, &h.limit, &key, &raw, &delta, &selected, &action); err != nil {
			return nil, err
		}
		if action != "evaluate" {
			return nil, errors.New("missing eligible continuity record")
		}
		var a domain.CandidateAssessment
		if err = json.Unmarshal(raw, &a); err != nil {
			return nil, err
		}
		if key == "" || key != a.EvidenceKey {
			return nil, errors.New("candidate identity mismatch")
		}
		if len(runs) == 0 || runs[len(runs)-1].run != h.run {
			h.at, err = time.Parse(time.RFC3339Nano, at)
			if err != nil {
				return nil, err
			}
			h.protected = map[string]bool{}
			h.selected = map[string]bool{}
			runs = append(runs, h)
		}
		run := &runs[len(runs)-1]
		run.values = append(run.values, a)
		run.selected[key] = selected
		run.protected[key] = delta == "material_update" || delta == "contradiction"
	}
	sort.SliceStable(runs, func(i, j int) bool { return runs[i].at.Before(runs[j].at) })
	return runs, rows.Err()
}

func replay(path string, from, until time.Time, repeated bool) (Report, error) {
	db, err := openLocal(path)
	if err != nil {
		return Report{}, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return Report{}, err
	}
	defer tx.Rollback()
	var reset string
	if err = tx.QueryRow("SELECT coalesce((SELECT value FROM meta WHERE key='preference_signal_reset_at'),'')").Scan(&reset); err != nil {
		return Report{}, err
	}
	var boundary time.Time
	if reset != "" {
		boundary, err = time.Parse(time.RFC3339Nano, reset)
		if err != nil || from.Before(boundary) {
			return Report{}, errors.New("window crosses feedback reset")
		}
	}
	events, err := readEvents(tx, until)
	if err != nil {
		return Report{}, err
	}
	if reset != "" {
		first := sort.Search(len(events), func(i int) bool { return events[i].at.After(boundary) })
		events = events[first:]
	}
	runs, err := readRuns(tx, from, until)
	if err != nil {
		return Report{}, err
	}
	if len(runs) == 0 {
		return Report{}, errors.New("no eligible prepared runs")
	}
	report := compare(runs, events, repeated)
	report.From, report.Until = from, until
	return report, nil
}

func main() {
	path := flag.String("db", "", "local AkuSidecar SQLite database")
	repeated := flag.Bool("respect-repeated", false, "permit a veto supported by three distinct negative items on one tag")
	start := flag.String("from", "", "inclusive UTC second (RFC3339)")
	end := flag.String("until", "", "exclusive UTC second (RFC3339)")
	flag.Parse()
	from, a := time.Parse(time.RFC3339, *start)
	until, b := time.Parse(time.RFC3339, *end)
	if a != nil || b != nil || !from.Before(until) || from.UTC().Format(time.RFC3339) != *start || until.UTC().Format(time.RFC3339) != *end {
		fmt.Fprintln(os.Stderr, "provide ordered UTC boundaries in YYYY-MM-DDTHH:MM:SSZ")
		os.Exit(2)
	}
	report, err := replay(*path, from, until, *repeated)
	if err == nil {
		err = json.NewEncoder(os.Stdout).Encode(report)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
