package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

type briefExample struct {
	Author, Text, Summary, ContentType string
	Source                             domain.Source
}

func briefUIFixture(t *testing.T, layout string, matched bool) httpTimelineFixture {
	t.Helper()
	f := newHTTPTimelineFixture(t)
	f.s.config.Dev = true
	f.s.config.Deployment.Mode = "development"
	f.s.config.Database.Path = f.s.store.Path()
	f.ready(t)
	f.visible(t, 12)
	store := f.s.store
	settings, err := store.GetSettings(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	settings.DefaultPresentation = layout
	settings.TimelineCapacity = 12
	settings.SemanticEventMode = "collapse"
	settings.StreamWidth = "social"
	if err = store.SaveSettings(t.Context(), settings); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join("..", "..", "test", "fixtures", "brief-posts.json"))
	var examples []briefExample
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &examples); err != nil || len(examples) != 8 {
		t.Fatal("expected eight synthetic posts", err)
	}
	if matched {
		var variants []briefExample
		data, err = os.ReadFile(filepath.Join("..", "..", "test", "fixtures", "brief-matched.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(data, &variants); err != nil || len(variants) != 6 {
			t.Fatal("expected two sets of three matched posts", err)
		}
		copy(examples[1:7], variants)
	}
	examples = append(examples, briefExample{Author: "Other reporter", Text: "Apply to Seed42 and get:\n\n~ Up to $12,000 non-dilutive grant\nCheck the terms.", Summary: "A third party mentioned a grant.", ContentType: "promotion", Source: domain.SourceX})
	for i, ex := range examples {
		id := fmt.Sprintf("item-%02d", i)
		key := fmt.Sprintf("%s:fixture-%02d", ex.Source, i)
		when := f.now.Add(-time.Duration(i+1) * time.Hour).Format(time.RFC3339Nano)
		rawURL := fmt.Sprintf("https://www.linkedin.com/feed/update/urn:li:activity:%d/", 1234567890000000000+int64(i))
		if ex.Source == domain.SourceX {
			rawURL = fmt.Sprintf("https://x.com/fixture/status/%d", 1234567890000000000+int64(i))
		}
		if ex.Source == domain.SourceInstagram {
			rawURL = fmt.Sprintf("https://www.instagram.com/p/testcase%d/", i)
		}
		block := domain.Block{EvidenceKey: key, Author: ex.Author, Text: ex.Text, PublishedAt: &when, Permalink: rawURL}
		if ex.ContentType == "tutorial" {
			block.ContentKind = "video"
		}
		item := domain.ReasonedItem{ID: id, Source: ex.Source, SourceURL: rawURL, SourceURLKind: "native_post", Author: ex.Author,
			WhatChanged: ex.Summary, WhyItMatters: "Test interpretation.", Confidence: .96, EvidenceState: "primary",
			EvidenceKey: key, KnowledgeDelta: "material_update", PublishedAt: &when}
		a := domain.CandidateAssessment{EvidenceKey: key, ContentType: ex.ContentType, TopicTags: []string{"tools"}}
		encode := func(value any) string {
			raw, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			return string(raw)
		}
		f.exec(t, `UPDATE timeline_items SET source=?,evidence_key=?,evidence_snapshot_json=?,item_json=?,assessment_json=?,created_at=?,batch_state='visible' WHERE id=?`,
			ex.Source, key, encode(block), encode(item), encode(a), when, id)
		if i == 0 || i == 8 {
			f.exec(t, `INSERT INTO semantic_events(id,canonical_claim,actor,aliases_json,first_seen_at,last_seen_at)
               VALUES(?,'Private claim',?,'["Seed42"]',?,?)`, "evt"+id, ex.Author, when, when)
			f.exec(t, `INSERT INTO semantic_event_reports(id,event_id,timeline_id,session_id,run_id,evidence_key,source,relation,confidence,reason,created_at)
              SELECT 'report-'||id,?,id,session_id,run_id,evidence_key,source,'new_event',0.92,'Private reason',created_at FROM timeline_items WHERE id=?`, "evt"+id, id)
		}
	}
	topic, err := store.CreateLivingTopic(t.Context(), "Test topic link")
	if err != nil {
		t.Fatal(err)
	}
	m, _, err := store.ReadLaterTimeline(t.Context(), "item-00")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.AddLivingTopicMember(t.Context(), topic.ID, m.ID); err != nil {
		t.Fatal(err)
	}
	if h, err := store.BriefHistory(t.Context(), "item-00"); err != nil || h.Prior == nil {
		t.Fatalf("invalid history fixture: %v %+v", err, h)
	}
	return f
}

// Optionally serve a local export of the old web assets against the same
// isolated SQLite fixture. Never start a second Sidecar or a real provider.
func TestBriefOfflineChrome(t *testing.T) { compareBriefLayouts(t, false) }

func TestBriefMatchedChrome(t *testing.T) { compareBriefLayouts(t, true) }

// The review is a self-contained file, separate from Sidecar and its store.
func TestBriefReadingStudyChrome(t *testing.T) {
	chrome := os.Getenv("AKU_OFFLINE_CHROME")
	artifacts := os.Getenv("AKU_BRIEF_ARTIFACTS")
	if chrome == "" || artifacts == "" || os.Getenv("AKU_BRIEF_REFERENCE_WEB") == "" || os.Getenv("AKU_BRIEF_QUICK") != "" {
		t.Skip("requires screenshots and timings from the full Brief comparison")
	}
	runOfflineUIFixture(t, chrome, "brief-study-ui-fixture.mjs", artifacts, "main")
	if _, err := os.Stat(filepath.Join(artifacts, "old-matched-0.png")); err == nil {
		runOfflineUIFixture(t, chrome, "brief-study-ui-fixture.mjs", artifacts, "matched")
	}
}

func compareBriefLayouts(t *testing.T, matched bool) {
	chrome := os.Getenv("AKU_OFFLINE_CHROME")
	if chrome == "" {
		t.Skip("set AKU_OFFLINE_CHROME for the isolated UI comparison")
	}
	for _, version := range []string{"current", "reference"} {
		base := os.Getenv("AKU_BRIEF_REFERENCE_WEB")
		if version == "reference" && base == "" {
			continue
		}
		for _, layout := range []string{"source", "brief"} {
			if matched && version == "reference" && layout == "source" {
				continue
			}
			t.Run(version+"-"+layout, func(t *testing.T) {
				f := briefUIFixture(t, layout, matched)
				artifacts := os.Getenv("AKU_BRIEF_ARTIFACTS")
				if artifacts == "" {
					artifacts = t.TempDir()
				}
				handler := f.s.http.Handler
				if version == "reference" {
					if _, err := os.Stat(filepath.Join(base, "timeline-content.js")); err != nil {
						t.Fatal(err)
					}
					mux := http.NewServeMux()
					mux.Handle("/api/", handler)
					mux.Handle("/", f.s.security(f.s.static(http.Dir(base))))
					handler = mux
				}
				// Any attempts to contact a provider fail before execution.
				site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if strings.HasSuffix(r.URL.Path, "/analysis") || strings.HasSuffix(r.URL.Path, "/evaluate") {
						t.Errorf("automatic analysis requested %s", r.URL.Path)
						http.Error(w, "disabled in fixture", http.StatusForbidden)
						return
					}
					handler.ServeHTTP(w, r)
				}))
				defer site.Close()
				sample := "main"
				if matched {
					sample = "matched"
				}
				runOfflineUIFixture(t, chrome, "brief-ui-fixture.mjs", artifacts, site.URL, layout, version, sample)
				if s, err := f.s.store.GetSettings(t.Context()); err != nil || s.DefaultPresentation != layout {
					t.Fatal("default changed", err)
				}
				if f.count(t, `SELECT COUNT(*) FROM reasoning_invocations`) != 0 ||
					f.count(t, `SELECT COUNT(*) FROM living_topic_model_invocations`) != 0 ||
					f.count(t, `SELECT COUNT(*) FROM living_topic_memberships`) != 1 ||
					f.count(t, `SELECT COUNT(*) FROM living_topics`) != 1 ||
					f.count(t, `SELECT COUNT(*) FROM timeline_items`) != 12 {
					t.Fatal("unexpected AI or data side effect")
				}
				want := 1
				if !matched && version == "current" && layout == "source" {
					want++
				} // One explicit Read later.
				if got := f.count(t, `SELECT COUNT(*) FROM memory_items`); got != want {
					t.Fatalf("saved %d, want %d", got, want)
				}
			})
		}
	}
}
