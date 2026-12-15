package engine

import (
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
)

func TestAutoUpdateQuotaAdmissionBoundaries(t *testing.T) {
	settings := domain.DefaultSettings("expanded", "quiet", "promote_unused_budget", true)
	settings.AutoUpdateDailyTokenBudget = 2000000
	settings.AutoUpdateManualReservePct = 25
	limits := tokenLimits(settings)
	if limits.daily != 2000000 || limits.automatic != 1500000 {
		t.Fatal(limits)
	}
	for _, estimate := range []int64{autoDeepDetectionEstimatedTokens, defaultAutoUpdateEstimatedTokens} {
		for _, d := range []int64{-1, 0, 1} {
			for _, usage := range []store.AutoUpdateBudgetUsage{
				{QuotaTotal: limits.daily - estimate + d},
				{QuotaAutomatic: limits.automatic - estimate + d, QuotaTotal: limits.automatic - estimate + d},
			} {
				if limits.allows(usage, estimate) != (d <= 0) {
					t.Fatalf("estimate=%d usage=%+v", estimate, usage)
				}
			}
		}
	}
}
