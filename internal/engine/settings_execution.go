package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/codexselection"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

func (e *Engine) SaveSettings(ctx context.Context, value domain.Settings) (domain.Settings, error) {
	return e.SaveSettingsTimed(ctx, value, &SettingsSaveTiming{})
}

// SettingsSaveTiming only contains phase durations and persistence state.
type SettingsSaveTiming struct {
	WaitMS       int64             `json:"waitMs"`
	LockWait     *SettingsLockWait `json:"lockWait,omitempty"`
	ValidateMS   int64             `json:"validateMs"`
	WriteMS      int64             `json:"writeMs"`
	ApplyMS      int64             `json:"applyMs"`
	RetentionMS  int64             `json:"retentionMs"`
	Persisted    bool              `json:"persisted"`
	RetentionRan bool              `json:"retentionRan"`
}

// ErrSettingsRetention means preferences were committed but cleanup failed.
var ErrSettingsRetention = errors.New("apply retention settings")

// SaveSettingsTimed fills timing even on validation or storage failure.
func (e *Engine) SaveSettingsTimed(ctx context.Context, value domain.Settings, timing *SettingsSaveTiming) (domain.Settings, error) {
	e.operation.lockSettings(timing)
	defer e.operation.Unlock()
	start := time.Now()
	phase := &timing.ValidateMS
	defer func() { *phase = time.Since(start).Milliseconds() }()
	next := func(ms *int64) {
		*phase = time.Since(start).Milliseconds()
		phase = ms
		start = time.Now()
	}
	value.Normalize()
	if err := e.validateDevelopmentSelection(value); err != nil {
		return domain.Settings{}, err
	}
	if e.collectionRuntime != nil {
		if err := e.collectionRuntime.ValidateSelection(value.CollectionMode, value.ActiveSources); err != nil {
			return domain.Settings{}, err
		}
	} else if value.CollectionMode == "headless" {
		return domain.Settings{}, errors.New("headless requires the managed Windows split capture runtime")
	}
	current, err := e.store.GetSettings(ctx)
	if err != nil {
		return domain.Settings{}, err
	}
	activeCodex := e.provider != nil && e.ProviderName() == "codex-app-server"
	codexSelection := activeCodex || value.ReasoningProvider == "codex-app-server" || current.ReasoningExecutableMode != ""
	if codexSelection {
		if value.ReasoningExecutableMode == "" {
			if strings.TrimSpace(value.ReasoningExecutablePath) != strings.TrimSpace(current.ReasoningExecutablePath) {
				value.ReasoningExecutableMode = codexselection.Explicit
				if strings.TrimSpace(value.ReasoningExecutablePath) == "" {
					value.ReasoningExecutableMode = codexselection.Automatic
				}
			} else {
				value.ReasoningExecutableMode = codexselection.Mode(current)
			}
		}
		if err := value.Validate(); err != nil {
			return domain.Settings{}, err
		}
	}
	if target := strings.TrimSpace(value.ReasoningProvider); target != "" && target != current.ReasoningProvider && len(e.config.Reasoning.Providers) > 0 {
		provider, selectable := e.reasoningProviderConfiguration(target)
		if !selectable {
			return domain.Settings{}, fmt.Errorf("reasoning provider %q is not selectable", target)
		}
		if !provider.Configured {
			return domain.Settings{}, fmt.Errorf("%s is not configured: set %s before selecting it", provider.Label, provider.CredentialName)
		}
		if err := e.ensureReasoningProviderReadyWithSettings(ctx, target, value); err != nil {
			return domain.Settings{}, err
		}
	}
	requested := value.ReasoningExecutablePath
	if activeCodex && (codexselection.Mode(current) != value.ReasoningExecutableMode || strings.TrimSpace(requested) != strings.TrimSpace(current.ReasoningExecutablePath)) {
		requested = codexselection.Request(e.config.Root, e.config.Reasoning.Providers["codex-app-server"].Executable, value)
	}
	// A switch to Codex validates and constructs the target runtime below; the
	// current remote provider cannot validate an executable for that target.
	currentPath := current.ReasoningExecutablePath
	if !activeCodex && value.ReasoningProvider == "codex-app-server" {
		requested = currentPath
	}
	executableRuntime, resolvedExecutable, err := e.prepareReasoningExecutableChange(ctx, currentPath, requested)
	if err != nil {
		return domain.Settings{}, err
	}
	if executableRuntime != nil {
		value.ReasoningExecutablePath = resolvedExecutable
	}
	value.ReasoningProfilesByProvider = mergeReasoningProfilesByProvider(current, value)
	value.Normalize()
	var swap *providerSwapPlan
	if strings.TrimSpace(value.ReasoningProvider) != current.ReasoningProvider {
		if err := e.ensureIdleForProviderSwap(ctx); err != nil {
			return domain.Settings{}, err
		}
		swap, err = e.planProviderSwap(ctx, value.ReasoningProvider, &value)
		if err != nil {
			return domain.Settings{}, err
		}
	}
	defer func() {
		if swap != nil {
			swap.closeCandidate()
		}
	}()
	if swap != nil {
		if err := validateReasoningProfilesAgainst(swap.candidate, value); err != nil {
			return domain.Settings{}, err
		}
	} else if err := e.validateReasoningProfiles(value); err != nil {
		return domain.Settings{}, err
	}
	next(&timing.WriteMS)
	if err := e.store.SaveSettings(ctx, value); err != nil {
		return domain.Settings{}, err
	}
	timing.Persisted = true
	next(&timing.ApplyMS)
	if e.collectionRuntime != nil {
		e.collectionRuntime.Request(value.CollectionMode)
	}
	if current.AIDetectionEnabled && !value.AIDetectionEnabled {
		e.cancelDeepDetections()
	}
	if executableRuntime != nil {
		executableRuntime.UseExecutable(resolvedExecutable)
	}
	if swap != nil {
		swap.apply(e)
		swap = nil
	}
	saved, err := e.store.GetSettings(ctx)
	if err != nil {
		return domain.Settings{}, err
	}
	defer e.scheduler.notify()
	// Session finalization still performs routine maintenance. Ordinary preferences
	// must not trigger a database-wide integrity scan and cleanup.
	if current.KnowledgeRetentionDays != saved.KnowledgeRetentionDays || current.KnowledgeStorageLimitMB != saved.KnowledgeStorageLimitMB {
		next(&timing.RetentionMS)
		timing.RetentionRan = true
		if _, err := e.store.EnforceRetention(ctx, saved); err != nil {
			return saved, fmt.Errorf("%w: %w", ErrSettingsRetention, err)
		}
	}
	return saved, nil
}
