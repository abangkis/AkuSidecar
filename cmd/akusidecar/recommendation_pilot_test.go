package main

import (
	"path/filepath"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/config"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestPersonalValueDevSwitchPersistsOnlyExplicitChoice(t *testing.T) {
	ctx := t.Context()
	defaults := domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true)
	for _, tc := range []struct {
		mode           string
		dev, available bool
	}{
		{"development", true, true}, {"development", false, false}, {"production-installed-app", true, false}, {"", true, false},
	} {
		cfg := config.Config{Dev: tc.dev}
		cfg.Deployment.Mode = tc.mode
		cfg.Database.Path = filepath.Join(t.TempDir(), "pilot.db")
		want := domain.RecommendationNew
		for _, target := range []string{domain.RecommendationPersonalValue, domain.RecommendationNew, ""} {
			s, err := openRecommendationStore(cfg, defaults)
			if err != nil {
				t.Fatal(err)
			}
			if s.PersonalValueAvailable() != tc.available {
				t.Fatal("unexpected capability", tc)
			}
			if v, err := s.NextRecommendation(ctx); err != nil || v != want {
				t.Fatal("wrong next version after restart", tc, v, err)
			}
			if target != "" {
				err = s.SetNextRecommendation(ctx, target)
				if target == domain.RecommendationPersonalValue && !tc.available {
					if err == nil {
						t.Fatal("pilot outside dev", tc)
					}
				} else if err != nil {
					t.Fatal(err)
				} else {
					want = target
				}
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}
