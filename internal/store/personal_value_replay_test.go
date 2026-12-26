package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
	pv "github.com/abangkis/AkuSidecar/internal/recommendation/personalvalue"
)

// Opt-in, aggregate-only replay. Use the dev instance's own preview profile.
// Never include post text, notes, topic names or reader identifiers in output.
func valueReplayProfile(t *testing.T) (*Store, pv.Policy, string) {
	t.Helper()
	path := os.Getenv("AKU_PERSONAL_VALUE_REPLAY_DB")
	if path == "" {
		t.Skip("set AKU_PERSONAL_VALUE_REPLAY_DB for local read-only comparison")
	}
	if !filepath.IsAbs(path) || strings.ContainsAny(path, "?#%") {
		t.Fatal("expected an absolute local database path")
	}
	ctx := t.Context()
	s, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	v, err := OpenReadOnly(path + ".value-preview.db")
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	var p pv.Policy
	p.Rules, err = s.ReaderRules(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var raw string
	err = v.db.QueryRowContext(ctx, `SELECT json_set(CAST(profile AS TEXT),'$.Events',
 (SELECT json_group_array(json_remove(e.value,'$.Note','$.Reason')) FROM json_each(CAST(profile AS TEXT),'$.Events') e))
 FROM value_trial WHERE id=1`).Scan(&raw)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal([]byte(raw), &p.Profile); err != nil {
		t.Fatal(err)
	}
	ads, err := s.timelineAdIDs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return s, p, ads
}

func valueReplayInputs(t *testing.T) (pv.Policy, []pv.Candidate) {
	t.Helper()
	s, p, ads := valueReplayProfile(t)
	ctx := t.Context()
	rows, err := s.db.QueryContext(ctx, `SELECT source,evidence_key,json_remove(assessment_json,'$.rationale'),
 COALESCE(json_extract(item_json,'$.knowledgeDelta'),'')
 FROM timeline_items WHERE `+organicTimelineSQL+` ORDER BY created_at DESC,id LIMIT 1000`, ads)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var pool []pv.Candidate
	for rows.Next() {
		var c pv.Candidate
		var key, assessment, delta string
		if err := rows.Scan(&c.Source, &key, &assessment, &delta); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(assessment), &c.CandidateAssessment); err != nil {
			t.Fatal(err)
		}
		if c.Source == "" || key == "" || key != c.EvidenceKey {
			continue
		}
		switch delta {
		case "material_update", "contradiction":
			c.MaterialChange = true
		case "new_event", "context":
		default:
			continue
		}
		pool = append(pool, c)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return p, pool
}

func TestPersonalValueTopicReplay(t *testing.T) {
	p, pool := valueReplayInputs(t)
	at := time.Now()
	seen := map[string]bool{}
	var unique []pv.Candidate
	for _, c := range pool {
		if !seen[c.EvidenceKey] {
			unique = append(unique, c)
			seen[c.EvidenceKey] = true
		}
	}
	result := p.CompareTopics(unique, 3, at)
	type counts struct{ Evaluated, ExactEffects, Additional int }
	sources := map[domain.Source]counts{}
	for i, d := range result.Exact.Decisions {
		src := unique[i].Source
		n := sources[src]
		n.Evaluated++
		if len(d.Factors) > 0 {
			n.ExactEffects++
		}
		if _, ok := result.Links[d.Item]; ok {
			n.Additional++
		}
		sources[src] = n
	}
	for src, n := range sources {
		t.Logf("%s: unique=%d original effects=%d extra links=%d", src, n.Evaluated, n.ExactEffects, n.Additional)
	}
	t.Logf("feedback=%d rows=%d extra links=%d (coverage only)", len(p.Profile.Events), len(pool), len(result.Links))
}

// Use assessed candidates before selection, including those that never
// reached Timeline. Reject known historical ads and omit incomplete runs.
func TestPersonalValueIndependentReplay(t *testing.T) {
	s, p, ads := valueReplayProfile(t)
	at := time.Now()
	rows, err := s.db.QueryContext(t.Context(), `
 SELECT a.source,a.evidence_key,json_remove(a.assessment_json,'$.rationale'),
 COALESCE(json_extract(a.item_json,'$.knowledgeDelta'),''),a.created_at,
 COALESCE(c.content_fingerprint,''),COALESCE(sr.event_id,''),COALESCE(c.first_seen_at,'')
 FROM candidate_assessments a JOIN runs r ON r.id=a.run_id
 LEFT JOIN content_continuity c ON c.source=a.source AND c.evidence_key=a.evidence_key
 LEFT JOIN timeline_items t ON t.run_id=a.run_id AND t.evidence_key=a.evidence_key
 LEFT JOIN semantic_event_reports sr ON sr.timeline_id=t.id
 WHERE r.status='completed' AND NOT EXISTS (
 SELECT 1 FROM timeline_items ad WHERE ad.id IN (SELECT value FROM json_each(?))
 AND ad.evidence_key=a.evidence_key AND ad.source=a.source)
 ORDER BY a.created_at DESC,a.run_id,a.evidence_key LIMIT 10000`, ads)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var pool []pv.ReplayRow
	skipped := 0
	for rows.Next() {
		var row pv.ReplayRow
		var key, assessment, delta, created, firstSeen string
		if err := rows.Scan(&row.Source, &key, &assessment, &delta, &created, &row.Fingerprint, &row.EventID, &firstSeen); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(assessment), &row.CandidateAssessment); err != nil {
			t.Fatal(err)
		}
		if row.Observed, err = time.Parse(time.RFC3339Nano, created); err != nil {
			t.Fatal(err)
		}
		if firstSeen != "" {
			if row.FirstSeen, err = time.Parse(time.RFC3339Nano, firstSeen); err != nil {
				t.Fatal(err)
			}
		}
		if key != row.EvidenceKey {
			skipped++
			continue
		}
		switch delta {
		case "material_update", "contradiction":
			row.MaterialChange = true
		case "new_event", "context":
		default:
			skipped++
			continue
		}
		pool = append(pool, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	report := p.CompareIndependent(pool, at)
	if len(pool) != report.Rated+report.Duplicates+report.Unverified+report.Later.Candidates+report.Historical.Candidates {
		t.Fatal("unaccounted candidates")
	}
	t.Logf("input=%d skipped=%d rated=%d duplicates=%d unverified=%d unmatched votes=%d", len(pool), skipped, report.Rated, report.Duplicates, report.Unverified, report.UnmatchedFeedback)
	t.Logf("retrospective exposure: %+v", report.Historical)
	t.Logf("first observed after feedback: %+v", report.Later)
	t.Logf("shifted historical windows (first window, picks, exact replacements, extra replacements, protected losses): %v", report.HistoricalOffsets)
	t.Log("No independent reader labels. Utility is unknown. A window with no competition cannot demonstrate selection benefit.")
}
