package store

import (
	"reflect"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestRecommendationDefaultAndLegacySession(t *testing.T) {
	ctx := t.Context()
	s := openTestStore(t)
	if next, err := s.NextRecommendation(ctx); err != nil || next != domain.RecommendationNew {
		t.Fatal(next, err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO sessions(id,intent,status,max_items_per_source,max_items_total,created_at,coverage_json)
		VALUES('legacy','before switch','completed',1,1,?,'{}')`, domain.Now()); err != nil {
		t.Fatal(err)
	}
	if got, _, err := s.SessionRecommendation(ctx, "legacy"); err != nil || got != domain.RecommendationCurrent {
		t.Fatal(got, err)
	}
	if err := s.SetNextRecommendation(ctx, domain.RecommendationCurrent); err != nil {
		t.Fatal(err)
	}
	if err := s.ResetLearning(ctx); err != nil {
		t.Fatal(err)
	}
	if got, err := s.NextRecommendation(ctx); err != nil || got != domain.RecommendationCurrent {
		t.Fatal(got, err)
	}
	settings, err := s.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.FullReset(ctx, settings); err != nil {
		t.Fatal(err)
	}
	if got, err := s.NextRecommendation(ctx); err != nil || got != domain.RecommendationNew {
		t.Fatal(got, err)
	}
}

func TestRecommendationSwitchAcrossActiveFullAndRestart(t *testing.T) {
	ctx := t.Context()
	s := openTestStore(t)
	settings, err := s.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.CompleteOnboarding(ctx, settings.ActiveSources); err != nil {
		t.Fatal(err)
	}
	original, err := s.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	versions := []string{domain.RecommendationNew, domain.RecommendationCurrent}
	ids := []string{}
	for i, version := range versions {
		session, err := createPreparedUpdateSession(s, ctx, "recommendation trial", settings)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, session.ID)
		if err = s.SetNextRecommendation(ctx, versions[1-i]); err != nil {
			t.Fatal(err)
		}
		if _, err = createPreparedUpdateSession(s, ctx, "overlap", settings); err == nil {
			t.Fatal("overlapping admission")
		}
		pinned, mode, err := s.SessionRecommendation(ctx, session.ID)
		if err != nil || pinned != version || mode != settings.PreferenceEligibilityMode {
			t.Fatal(pinned, mode, err)
		}
		runs, err := s.listRuns(ctx, session.ID)
		if err != nil {
			t.Fatal(err)
		}
		now := domain.Now()
		if _, err = s.db.ExecContext(ctx, `UPDATE runs SET status='completed',stage='completed',started_at=?,completed_at=? WHERE session_id=?`, now, now, session.ID); err != nil {
			t.Fatal(err)
		}
		if _, err = s.db.ExecContext(ctx, `INSERT INTO timeline_items(id,session_id,run_id,source,evidence_key,rank,item_json,assessment_json,created_at) VALUES(?,?,?,?,?,0,'{}','{}',?)`, session.ID, session.ID, runs[0].ID, runs[0].Source, session.ID, now); err != nil {
			t.Fatal(err)
		}
		if err = s.FinalizeSession(ctx, session.ID); err != nil {
			t.Fatal(err)
		}
	}
	before, err := s.PreparedBatches(ctx)
	if err != nil || len(before) != 2 {
		t.Fatal(before, err)
	}
	if err = s.SetNextRecommendation(ctx, domain.RecommendationCurrent); err != nil {
		t.Fatal(err)
	}
	if err = s.SetNextRecommendation(ctx, "unknown"); err == nil {
		t.Fatal("unknown accepted")
	}
	path := s.Path()
	s.Close()
	reopened, err := Open(path, settings)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if next, err := reopened.NextRecommendation(ctx); err != nil || next != domain.RecommendationCurrent {
		t.Fatal(next, err)
	}
	if err = reopened.SetNextRecommendation(ctx, domain.RecommendationNew); err != nil {
		t.Fatal(err)
	}
	if after, err := reopened.PreparedBatches(ctx); err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal(after, err)
	}
	for i, b := range before {
		if b.SessionID != ids[i] || b.RecommendationVersion != versions[i] {
			t.Fatal(b)
		}
		revealed, err := reopened.RevealPreparedBatch(ctx, b.SessionID, "append")
		if err != nil || revealed.RecommendationVersion != versions[i] {
			t.Fatal(revealed, err)
		}
		if _, err = reopened.RevealPreparedBatch(ctx, b.SessionID, "append"); err == nil {
			t.Fatal("duplicate publication")
		}
	}
	if now, err := reopened.GetSettings(ctx); err != nil || !reflect.DeepEqual(now, original) {
		t.Fatal("switch affected settings", err)
	}
}
