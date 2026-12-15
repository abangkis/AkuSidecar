package engine

import (
	"context"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/store"
)

const defaultAutoUpdateEstimatedTokens int64 = 100000
const autoDeepDetectionEstimatedTokens int64 = 20000

func (e *Engine) autoDeepDetectionAllowed(ctx context.Context, settings domain.Settings) bool {
	if pause, err := e.store.AutoUpdateUsageLimitPause(ctx); err != nil || pause != nil {
		return false
	}
	usage, err := e.store.AutoUpdateBudgetUsage(ctx)
	if err != nil {
		return false
	}
	return tokenLimits(settings).allows(usage, autoDeepDetectionEstimatedTokens)
}

func (e *Engine) estimatedAutoUpdateTokens(ctx context.Context) int64 {
	estimate, err := e.store.EstimatedSessionTokens(ctx)
	if err != nil || estimate <= 0 {
		return defaultAutoUpdateEstimatedTokens
	}
	if estimate < 50000 {
		return 50000
	}
	if estimate > 250000 {
		return 250000
	}
	return estimate
}

type autoTokenLimits struct{ daily, automatic int64 }

func tokenLimits(settings domain.Settings) autoTokenLimits {
	daily := int64(settings.AutoUpdateDailyTokenBudget)
	return autoTokenLimits{daily: daily, automatic: daily * int64(100-settings.AutoUpdateManualReservePct) / 100}
}

func (l autoTokenLimits) allows(usage store.AutoUpdateBudgetUsage, estimate int64) bool {
	return estimate <= l.daily-usage.QuotaTotal && estimate <= l.automatic-usage.QuotaAutomatic
}
