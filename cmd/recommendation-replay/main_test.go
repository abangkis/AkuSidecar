package main

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/preference"
)

func TestAsOfFeedback(t *testing.T) {
	now := time.Unix(100, 0)
	first := event{item: identity{"x", "id"}, at: now.Add(-time.Second), signal: preference.Signal{Direction: "less", Tags: []string{"topic"}}}
	second := first
	second.at = now
	second.signal.Direction = "more"
	third := second
	third.item.source = "instagram"
	events := []event{first, second, third}
	cache := replayCache{position: -1}
	if !cache.advance(events, now) || cache.current.NegativeSignals != 1 || cache.current.PositiveSignals != 0 {
		t.Fatal("future feedback")
	}
	if cache.advance(events, now) {
		t.Fatal("same watermark refitted")
	}
	if !cache.advance(events, now.Add(time.Second)) || cache.current.NegativeSignals != 0 || cache.current.PositiveSignals != 2 {
		t.Fatal("correction or source binding")
	}
}

func TestReadOnlyReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fixture.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`
 CREATE TABLE meta(key,value);
 CREATE TABLE sessions(id,created_at,completed_at,max_items_per_source,coverage_json,status);
 CREATE TABLE runs(id,session_id,source,status,ordinal);
 CREATE TABLE candidate_assessments(run_id,evidence_key,assessment_json,item_json,selected);
 CREATE TABLE content_continuity_occurrences(run_id,evidence_key,action);
 CREATE TABLE preference_learning_ledger(source,evidence_key,created_at,event_id,direction,reason,origin,assessment_json,active);
 INSERT INTO sessions VALUES ('session','2026-12-01T00:00:00.1Z','2026-12-01T00:00:03Z',1,'{"delivery":"prepared"}','completed');
 INSERT INTO runs VALUES ('run','session','x','completed',1);
 INSERT INTO candidate_assessments VALUES ('run','private-key','{"evidenceKey":"private-key","topicTags":["private-tag"],"evidenceStrength":1,"materiality":1,"selectionDecision":{"selected":false}}','{}',0);
 INSERT INTO content_continuity_occurrences VALUES ('run','private-key','evaluate');
 INSERT INTO preference_learning_ledger VALUES ('x','item','2026-11-30T00:00:00Z','a','less',null,'routine','{"topicTags":["private-tag"]}',1);
 INSERT INTO preference_learning_ledger VALUES ('x','item','2026-11-30T00:00:00Z','z','more',null,'calibration','{}',1);
 INSERT INTO preference_learning_ledger VALUES ('x','item','2026-12-02T00:00:00.1Z','f','more',null,'routine','{}',1);
 `)
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	until := from.Add(24 * time.Hour)
	ro, err := openLocal(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	tx, err := ro.Begin()
	if err != nil {
		t.Fatal(err)
	}
	events, err := readEvents(tx, until)
	if err != nil || len(events) != 2 || events[1].signal.Origin != "routine" {
		t.Fatal(events, err)
	}
	if _, err = tx.Exec("DELETE FROM sessions"); err == nil {
		t.Fatal("replay writable")
	}
	tx.Rollback()
	if _, err = ro.Exec("PRAGMA query_only=OFF"); err != nil {
		t.Fatal(err)
	}
	if _, err = ro.Exec("DELETE FROM sessions"); err == nil {
		t.Fatal("URI allows writes")
	}
	a, err := replay(path, from, until, false)
	if err != nil {
		t.Fatal(err)
	}
	b, err := replay(path, from, until, false)
	if err != nil || !reflect.DeepEqual(a, b) || a.Total.RecordedMismatch != 1 || a.Total.Current != 1 || a.Total.New != 1 {
		t.Fatal(a, b, err)
	}
	raw, _ := json.Marshal(a)
	if strings.Contains(string(raw), "private-") {
		t.Fatal("private output")
	}
	if _, err = db.Exec("INSERT INTO meta VALUES('preference_signal_reset_at','2026-12-01T01:00:00Z')"); err != nil {
		t.Fatal(err)
	}
	if _, err = replay(path, from, until, false); err == nil {
		t.Fatal("crossed reset")
	}
}

func TestMissingDatabaseIsNeverCreated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.db")
	db, err := openLocal(path)
	if err == nil {
		defer db.Close()
		if db.Ping() == nil {
			t.Fatal("unexpectedly opened missing database")
		}
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
