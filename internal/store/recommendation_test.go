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
	if err := s.SetNextRecommendation(ctx, domain.RecommendationCurrent); err == nil {
		t.Fatal("Current accepted")
	}
	if _, err := s.db.ExecContext(ctx, "INSERT OR REPLACE INTO settings(key,value_json,updated_at) VALUES('recommendation.next.v1',json_quote(?),?)", domain.RecommendationCurrent, domain.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.ResetLearning(ctx); err != nil {
		t.Fatal(err)
	}
	if got, err := s.NextRecommendation(ctx); err != nil || got != domain.RecommendationNew {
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
	t.Run("legacy", func(t *testing.T) { checkRecommendationQueue(t, true) })
	t.Run("pilot", func(t *testing.T) { checkRecommendationQueue(t, false) })
}

func checkRecommendationQueue(t *testing.T, legacy bool) {
	t.Helper()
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
	path := s.Path()
	s.Close()
	open := OpenWithPersonalValuePilot
	if legacy {
		open = Open
	}
	s, err = open(path, settings)
	if err != nil {
		t.Fatal(err)
	}
	versions := []string{domain.RecommendationNew, domain.RecommendationPersonalValue}
	if legacy {
		versions[0], versions[1] = domain.RecommendationCurrent, domain.RecommendationNew
	}
	ids := []string{}
	for i, version := range versions {
		session, err := createPreparedUpdateSession(s, ctx, "recommendation trial", settings)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, session.ID)
		next := versions[1-i]
		if legacy {
			if i == 0 {
				if _, err = s.db.Exec("UPDATE sessions SET coverage_json=json_remove(coverage_json,'$.recommendationVersion') WHERE id=?", session.ID); err != nil {
					t.Fatal(err)
				}
			}
			next = domain.RecommendationNew
		}
		if err = s.SetNextRecommendation(ctx, next); err != nil {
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
	if err = s.SetNextRecommendation(ctx, versions[1]); err != nil {
		t.Fatal(err)
	}
	if err = s.SetNextRecommendation(ctx, "unknown"); err == nil {
		t.Fatal("unknown accepted")
	}
	s.Close()
	reopened, err := open(path, settings)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if next, err := reopened.NextRecommendation(ctx); err != nil || next != versions[1] {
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

func TestRecommendationLegacyAndUnavailableChoices(t *testing.T) {
	s := openTestStore(t)
	ctx := t.Context()
	for _, v := range []string{domain.RecommendationCurrent, domain.RecommendationPersonalValue, "future-version"} {
		if err := s.SetNextRecommendation(ctx, v); err == nil {
			t.Fatal("accepted", v)
		}
		if _, err := s.db.Exec("INSERT OR REPLACE INTO settings(key,value_json,updated_at) VALUES('recommendation.next.v1',json_quote(?),?)", v, domain.Now()); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.Exec("INSERT INTO sessions(id,intent,status,max_items_per_source,max_items_total,created_at,coverage_json) VALUES(?,'history','completed',1,1,?,json_object('recommendationVersion',?))", v, domain.Now(), v); err != nil {
			t.Fatal(err)
		}
		next, err := s.NextRecommendation(ctx)
		if v == domain.RecommendationCurrent {
			if err != nil || next != domain.RecommendationNew {
				t.Fatal(next, err)
			}
		} else if err == nil {
			t.Fatal("silent fallback", v, next)
		}
		pinned, _, err := s.SessionRecommendation(ctx, v)
		if v == "future-version" {
			if err == nil {
				t.Fatal("unknown session accepted")
			}
		} else if err != nil || pinned != v {
			t.Fatal("relabelled", pinned, err)
		}
		if err := s.SetNextRecommendation(ctx, domain.RecommendationNew); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPersonalValueGlobalCapacity(t *testing.T) {
	for _, version := range []string{domain.RecommendationPersonalValue, domain.RecommendationNew} {
		s, id := compositionPlanFixture(t)
		if _, err := s.db.Exec("UPDATE sessions SET max_items_total=1,coverage_json=json_set(coverage_json,'$.recommendationVersion',?) WHERE id=?", version, id); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.Exec("UPDATE candidate_assessments SET assessment_json=json_object('selectionDecision',json_object('policyVersion',?,'reason','protected')),final_score=0.3 WHERE evidence_key='composition-a'", version); err != nil {
			t.Fatal(err)
		}
		if err := s.ComposeSession(t.Context(), id); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := s.db.QueryRow("SELECT group_concat(id) FROM timeline_items WHERE session_id=?", id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		want := "composition-b"
		if version == domain.RecommendationPersonalValue {
			want = "composition-a"
		}
		if got != want {
			t.Fatal(version, got, want)
		}
	}
}
