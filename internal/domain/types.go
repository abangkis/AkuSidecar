package domain

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"
)

const (
	ApplicationVersion                      = "0.9.0"
	BridgeContractVersion                   = "aku-browser.bridge.v2"
	SidecarUpdateProtocolVersion            = "aku-sidecar.software-update.v1"
	DefaultTimelineBatchGapPX               = 36
	DefaultTimelineBoundaryCueMode          = "follow"
	DefaultTimelineBoundaryReturnMS         = 350
	DefaultSemanticShortlist                = 10
	DefaultSemanticMergeThreshold           = 0.92
	MinSemanticMergeThreshold               = 0.85
	MaxSemanticMergeThreshold               = 0.95
	DefaultRetentionDays                    = 30
	DefaultStorageLimitMB                   = 100
	DefaultAIDetectionPresentation          = "drawer"
	DefaultAIDetectionEnabled               = true
	DefaultResurfaceMode                    = "smart"
	DefaultResurfaceCooldownDays            = 7
	DefaultReasoningAcquisition             = "gpt6_luna_high"
	DefaultReasoningEvaluation              = "gpt6_luna_high"
	DefaultReasoningSemantic                = "gpt6_luna_high"
	DefaultReasoningAIDeep                  = "gpt6_luna_high"
	DefaultSourceWaitMode                   = "progressive_wait"
	DefaultAutoUpdateMode                   = "adaptive"
	DefaultAutoUpdateRefillMin              = 15
	DefaultPreparedBatchLimit               = 2
	DefaultAutoUpdateDailyTokens            = 2000000
	DefaultAutoUpdateManualReserve          = 25
	DefaultPreparedBatchMaxAgeHours         = 24
	DefaultNextBatchBehavior                = "require_action"
	AIHideConfirmationPhrase                = "HIDE STRONG AI SIGNALS"
	CurrentAIDeepDetectorVersion            = "codex-deep-v5"
	SessionCollectionPolicyHybridHeadlessV1 = "hybrid_headless_v1"
	SessionCollectionPolicyNativeDailyV1    = "native_daily_v1"
	SessionCollectionPolicyNativePilotV1    = "native_pilot_v1"
	CaptureDriverNativePilot                = "native_pilot"
)

type Source string

const (
	SourceX         Source = "x"
	SourceLinkedIn  Source = "linkedin"
	SourceFacebook  Source = "facebook"
	SourceInstagram Source = "instagram"
)

func (s Source) Valid() bool {
	_, ok := SourceByID(s)
	return ok
}

type Settings struct {
	LoadProfile                 string                     `json:"loadProfile"`
	CaptureVisibility           string                     `json:"captureVisibility"`
	CollectionMode              string                     `json:"collectionMode"`
	OpenMissingSource           bool                       `json:"openMissingSource"`
	ActiveSources               []Source                   `json:"activeSources"`
	SourceHydrationTimeoutMS    map[Source]int             `json:"sourceHydrationTimeoutMs"`
	SourceWaitMode              string                     `json:"sourceWaitMode"`
	TimelineCapacity            int                        `json:"timelineCapacity"`
	MaxItemsPerSource           int                        `json:"maxItemsPerSource"`
	MaxItemsTotal               int                        `json:"maxItemsTotal"`
	MaxScrolls                  int                        `json:"maxScrolls"`
	QualityRetrySettleMS        int                        `json:"qualityRetrySettleMs"`
	PreferenceEligibilityMode   string                     `json:"preferenceEligibilityMode"`
	CalibrationEnabled          bool                       `json:"calibrationEnabled"`
	CalibrationBatchSize        int                        `json:"calibrationBatchSize"`
	DefaultPresentation         string                     `json:"defaultPresentation"`
	StreamWidth                 string                     `json:"streamWidth"`
	SingleImageFit              string                     `json:"singleImageFit"`
	PostFreshnessStyle          string                     `json:"postFreshnessStyle"`
	LinkedInCommentMode         string                     `json:"linkedInCommentMode"`
	ContentContextUpScrollMode  ContentContextUpScrollMode `json:"contentContextUpScrollMode"`
	TimelineBatchGapPX          int                        `json:"timelineBatchGapPx"`
	TimelineBoundaryCueMode     string                     `json:"timelineBoundaryCueMode"`
	TimelineBoundaryReturnMS    int                        `json:"timelineBoundaryReturnMs"`
	ShowLearningPanel           bool                       `json:"showLearningPanel"`
	SemanticEventMode           string                     `json:"semanticEventMode"`
	SemanticEventShortlist      int                        `json:"semanticEventShortlist"`
	SemanticEventMergeThreshold float64                    `json:"semanticEventMergeThreshold"`
	KnowledgeRetentionDays      int                        `json:"knowledgeRetentionDays"`
	KnowledgeStorageLimitMB     int                        `json:"knowledgeStorageLimitMb"`
	AIDetectionPresentation     string                     `json:"aiDetectionPresentation"`
	AIDetectionEnabled          bool                       `json:"aiDetectionEnabled"`
	ResurfaceMode               string                     `json:"resurfaceMode"`
	ResurfaceCooldownDays       int                        `json:"resurfaceCooldownDays"`
	ReasoningProvider           string                     `json:"reasoningProvider"`
	ReasoningExecutablePath     string                     `json:"reasoningExecutablePath"`
	ReasoningExecutableMode     string                     `json:"reasoningExecutableMode,omitempty"`
	ReasoningAcquisitionProfile string                     `json:"reasoningAcquisitionProfile"`
	ReasoningEvaluationProfile  string                     `json:"reasoningEvaluationProfile"`
	ReasoningSemanticProfile    string                     `json:"reasoningSemanticProfile"`
	ReasoningAIDeepProfile      string                     `json:"reasoningAiDeepProfile"`
	// ReasoningProfilesByProvider keeps each backend's selections independent.
	// The four top-level fields above remain the active provider projection for
	// backwards-compatible API and runtime consumers.
	ReasoningProfilesByProvider map[string]ReasoningProfileSet `json:"reasoningProfilesByProvider,omitempty"`
	AutoUpdateEnabled           bool                           `json:"autoUpdateEnabled"`
	AutoUpdateMode              string                         `json:"autoUpdateMode"`
	AutoUpdateRefillMinutes     int                            `json:"autoUpdateRefillMinutes"`
	PreparedBatchLimit          int                            `json:"preparedBatchLimit"`
	AutoUpdateDailyTokenBudget  int                            `json:"autoUpdateDailyTokenBudget"`
	AutoUpdateManualReservePct  int                            `json:"autoUpdateManualReservePct"`
	PreparedBatchMaxAgeHours    int                            `json:"preparedBatchMaxAgeHours"`
	NextBatchBehavior           string                         `json:"nextBatchBehavior"`
}

// ReasoningProfileSet is the persisted selection for one reasoning backend.
// Profile IDs remain opaque to the domain; the active provider validates them
// against its own catalog before invocation.
type ReasoningProfileSet struct {
	Acquisition string `json:"acquisition"`
	Evaluation  string `json:"evaluation"`
	Semantic    string `json:"semantic"`
	AIDeep      string `json:"aiDeep"`
}

func (s Settings) ActiveReasoningProfileSet() ReasoningProfileSet {
	return ReasoningProfileSet{
		Acquisition: s.ReasoningAcquisitionProfile,
		Evaluation:  s.ReasoningEvaluationProfile,
		Semantic:    s.ReasoningSemanticProfile,
		AIDeep:      s.ReasoningAIDeepProfile,
	}
}

func (s *Settings) ApplyReasoningProfileSet(value ReasoningProfileSet) {
	s.ReasoningAcquisitionProfile = value.Acquisition
	s.ReasoningEvaluationProfile = value.Evaluation
	s.ReasoningSemanticProfile = value.Semantic
	s.ReasoningAIDeepProfile = value.AIDeep
}

// RememberReasoningProfileSet records the active projection under provider.
// It returns true when the durable settings value changed.
func (s *Settings) RememberReasoningProfileSet(provider string) bool {
	provider = strings.TrimSpace(provider)
	if provider == "" {
		return false
	}
	if s.ReasoningProfilesByProvider == nil {
		s.ReasoningProfilesByProvider = map[string]ReasoningProfileSet{}
	}
	value := s.ActiveReasoningProfileSet()
	if current, ok := s.ReasoningProfilesByProvider[provider]; ok && current == value {
		return false
	}
	s.ReasoningProfilesByProvider[provider] = value
	return true
}

func DefaultSettings(profile, visibility, preferenceMode string, openMissing bool) Settings {
	settings := Settings{
		LoadProfile:                 profile,
		CaptureVisibility:           visibility,
		CollectionMode:              "browser",
		OpenMissingSource:           openMissing,
		ActiveSources:               DefaultSources(),
		SourceHydrationTimeoutMS:    DefaultSourceHydrationTimeouts(),
		SourceWaitMode:              DefaultSourceWaitMode,
		PreferenceEligibilityMode:   preferenceMode,
		CalibrationEnabled:          true,
		CalibrationBatchSize:        10,
		DefaultPresentation:         "source",
		StreamWidth:                 "social",
		SingleImageFit:              "cover",
		PostFreshnessStyle:          "header_shade",
		LinkedInCommentMode:         "manual",
		ContentContextUpScrollMode:  DefaultContentContextUpScrollMode,
		TimelineBatchGapPX:          DefaultTimelineBatchGapPX,
		TimelineBoundaryCueMode:     DefaultTimelineBoundaryCueMode,
		TimelineBoundaryReturnMS:    DefaultTimelineBoundaryReturnMS,
		ShowLearningPanel:           true,
		SemanticEventMode:           "collapse",
		SemanticEventShortlist:      DefaultSemanticShortlist,
		SemanticEventMergeThreshold: DefaultSemanticMergeThreshold,
		KnowledgeRetentionDays:      DefaultRetentionDays,
		KnowledgeStorageLimitMB:     DefaultStorageLimitMB,
		AIDetectionPresentation:     DefaultAIDetectionPresentation,
		AIDetectionEnabled:          DefaultAIDetectionEnabled,
		ResurfaceMode:               DefaultResurfaceMode,
		ResurfaceCooldownDays:       DefaultResurfaceCooldownDays,
		ReasoningAcquisitionProfile: DefaultReasoningAcquisition,
		ReasoningEvaluationProfile:  DefaultReasoningEvaluation,
		ReasoningSemanticProfile:    DefaultReasoningSemantic,
		ReasoningAIDeepProfile:      DefaultReasoningAIDeep,
		AutoUpdateEnabled:           true,
		AutoUpdateMode:              DefaultAutoUpdateMode,
		AutoUpdateRefillMinutes:     DefaultAutoUpdateRefillMin,
		PreparedBatchLimit:          DefaultPreparedBatchLimit,
		AutoUpdateDailyTokenBudget:  DefaultAutoUpdateDailyTokens,
		AutoUpdateManualReservePct:  DefaultAutoUpdateManualReserve,
		PreparedBatchMaxAgeHours:    DefaultPreparedBatchMaxAgeHours,
		NextBatchBehavior:           DefaultNextBatchBehavior,
	}
	settings.ApplyProfile()
	return settings
}

func (s *Settings) ApplyProfile() {
	switch s.LoadProfile {
	case "standard":
		s.MaxScrolls, s.MaxItemsPerSource, s.MaxItemsTotal = 2, 5, 10
		s.TimelineCapacity, s.QualityRetrySettleMS = 12, 300
	case "expanded":
		s.MaxScrolls, s.MaxItemsPerSource, s.MaxItemsTotal = 4, 10, 20
		s.TimelineCapacity, s.QualityRetrySettleMS = 24, 1000
	case "stress":
		s.MaxScrolls, s.MaxItemsPerSource, s.MaxItemsTotal = 6, 15, 30
		s.TimelineCapacity, s.QualityRetrySettleMS = 36, 1000
	case "custom":
		// Custom keeps its explicit, policy-bounded values.
	default:
		s.LoadProfile = "standard"
		s.MaxScrolls, s.MaxItemsPerSource, s.MaxItemsTotal = 2, 5, 10
		s.TimelineCapacity, s.QualityRetrySettleMS = 12, 300
	}
}

func (s *Settings) Normalize() {
	if s.CollectionMode == "" {
		s.CollectionMode = "browser"
	}
	if s.SourceWaitMode == "" {
		s.SourceWaitMode = DefaultSourceWaitMode
	}
	if s.SourceHydrationTimeoutMS == nil {
		s.SourceHydrationTimeoutMS = DefaultSourceHydrationTimeouts()
	} else {
		for _, descriptor := range Sources() {
			if s.SourceHydrationTimeoutMS[descriptor.ID] == 0 {
				s.SourceHydrationTimeoutMS[descriptor.ID] = descriptor.HydrationTimeoutDefaultMS
			}
		}
	}
	if s.DefaultPresentation == "" {
		s.DefaultPresentation = "source"
	}
	if s.StreamWidth == "" {
		s.StreamWidth = "social"
	}
	if s.SingleImageFit == "" {
		s.SingleImageFit = "cover"
	}
	if s.PostFreshnessStyle == "" {
		s.PostFreshnessStyle = "header_shade"
	} else {
		switch s.PostFreshnessStyle {
		case "pill", "header_tint":
			s.PostFreshnessStyle = "header_shade"
		case "card_tint":
			s.PostFreshnessStyle = "border_shade"
		}
	}
	if s.LinkedInCommentMode == "" {
		s.LinkedInCommentMode = "manual"
	}
	if s.ContentContextUpScrollMode == "" {
		s.ContentContextUpScrollMode = DefaultContentContextUpScrollMode
	}
	if s.TimelineBatchGapPX == 0 {
		s.TimelineBatchGapPX = DefaultTimelineBatchGapPX
	}
	if s.TimelineBoundaryCueMode == "" {
		s.TimelineBoundaryCueMode = DefaultTimelineBoundaryCueMode
	}
	if s.TimelineBoundaryReturnMS == 0 {
		s.TimelineBoundaryReturnMS = DefaultTimelineBoundaryReturnMS
	}
	if s.SemanticEventMode == "" {
		s.SemanticEventMode = "collapse"
	}
	if s.SemanticEventShortlist == 0 {
		s.SemanticEventShortlist = DefaultSemanticShortlist
	}
	if s.SemanticEventMergeThreshold == 0 {
		s.SemanticEventMergeThreshold = DefaultSemanticMergeThreshold
	}
	if s.KnowledgeRetentionDays == 0 {
		s.KnowledgeRetentionDays = DefaultRetentionDays
	}
	if s.KnowledgeStorageLimitMB == 0 {
		s.KnowledgeStorageLimitMB = DefaultStorageLimitMB
	}
	if s.AIDetectionPresentation == "" {
		s.AIDetectionPresentation = DefaultAIDetectionPresentation
	}
	if s.ResurfaceMode == "" {
		s.ResurfaceMode = DefaultResurfaceMode
	}
	if s.ResurfaceCooldownDays == 0 {
		s.ResurfaceCooldownDays = DefaultResurfaceCooldownDays
	}
	if s.ReasoningAcquisitionProfile == "" {
		s.ReasoningAcquisitionProfile = DefaultReasoningAcquisition
	}
	if s.ReasoningEvaluationProfile == "" {
		s.ReasoningEvaluationProfile = DefaultReasoningEvaluation
	}
	if s.ReasoningSemanticProfile == "" {
		s.ReasoningSemanticProfile = DefaultReasoningSemantic
	}
	if s.ReasoningAIDeepProfile == "" {
		s.ReasoningAIDeepProfile = DefaultReasoningAIDeep
	}
	if s.AutoUpdateMode == "" {
		s.AutoUpdateMode = DefaultAutoUpdateMode
		// A missing mode identifies settings written before Auto Update existed.
		s.AutoUpdateEnabled = true
	}
	if s.PreparedBatchLimit == 0 {
		s.PreparedBatchLimit = DefaultPreparedBatchLimit
	}
	if s.AutoUpdateRefillMinutes == 0 || s.AutoUpdateRefillMinutes == 3 {
		s.AutoUpdateRefillMinutes = DefaultAutoUpdateRefillMin
	}
	if s.AutoUpdateDailyTokenBudget < 1000000 {
		s.AutoUpdateDailyTokenBudget = DefaultAutoUpdateDailyTokens
	}
	if s.AutoUpdateManualReservePct == 0 {
		s.AutoUpdateManualReservePct = DefaultAutoUpdateManualReserve
	}
	if s.PreparedBatchMaxAgeHours == 0 {
		s.PreparedBatchMaxAgeHours = DefaultPreparedBatchMaxAgeHours
	}
	if s.NextBatchBehavior == "" {
		s.NextBatchBehavior = DefaultNextBatchBehavior
	}
	s.ApplyProfile()
}

func (s Settings) Validate() error {
	if s.CollectionMode != "" && s.CollectionMode != "browser" && s.CollectionMode != "headless" {
		return fmt.Errorf("unsupported collection mode %q", s.CollectionMode)
	}
	if s.LoadProfile != "standard" && s.LoadProfile != "expanded" && s.LoadProfile != "stress" && s.LoadProfile != "custom" {
		return fmt.Errorf("unsupported load profile %q", s.LoadProfile)
	}
	if s.CaptureVisibility != "quiet_multi_window" && s.CaptureVisibility != "quiet" && s.CaptureVisibility != "adaptive_fidelity" {
		return fmt.Errorf("unsupported capture visibility %q", s.CaptureVisibility)
	}
	if s.SourceWaitMode != "full_wait" && s.SourceWaitMode != "progressive_wait" {
		return fmt.Errorf("unsupported source wait mode %q", s.SourceWaitMode)
	}
	if s.PreferenceEligibilityMode != "rank_only" && s.PreferenceEligibilityMode != "promote_unused_budget" && s.PreferenceEligibilityMode != "guarded_live" {
		return fmt.Errorf("unsupported preference mode %q", s.PreferenceEligibilityMode)
	}
	if s.DefaultPresentation != "source" && s.DefaultPresentation != "brief" {
		return fmt.Errorf("unsupported default presentation %q", s.DefaultPresentation)
	}
	if s.StreamWidth != "compact" && s.StreamWidth != "social" && s.StreamWidth != "comfortable" && s.StreamWidth != "wide" {
		return fmt.Errorf("unsupported stream width %q", s.StreamWidth)
	}
	if s.SingleImageFit != "cover" && s.SingleImageFit != "contain" {
		return fmt.Errorf("unsupported single image fit %q", s.SingleImageFit)
	}
	if s.PostFreshnessStyle != "header_shade" && s.PostFreshnessStyle != "border_shade" && s.PostFreshnessStyle != "off" {
		return fmt.Errorf("unsupported post freshness style %q", s.PostFreshnessStyle)
	}
	if s.LinkedInCommentMode != "manual" && s.LinkedInCommentMode != "on_open" && s.LinkedInCommentMode != "local" {
		return fmt.Errorf("unsupported LinkedIn comment mode")
	}
	if !s.ContentContextUpScrollMode.Valid() {
		return fmt.Errorf("unsupported content context upward scroll mode %q", s.ContentContextUpScrollMode)
	}
	if s.TimelineBatchGapPX < 16 || s.TimelineBatchGapPX > 80 {
		return errors.New("timelineBatchGapPx must be between 16 and 80")
	}
	if s.TimelineBoundaryCueMode != "follow" && s.TimelineBoundaryCueMode != "static" {
		return fmt.Errorf("unsupported timeline boundary cue mode %q", s.TimelineBoundaryCueMode)
	}
	if s.TimelineBoundaryReturnMS < 100 || s.TimelineBoundaryReturnMS > 1000 {
		return errors.New("timelineBoundaryReturnMs must be between 100 and 1000")
	}
	if s.SemanticEventMode != "collapse" && s.SemanticEventMode != "show_all" && s.SemanticEventMode != "hide" {
		return fmt.Errorf("unsupported semantic event mode %q", s.SemanticEventMode)
	}
	if s.SemanticEventShortlist != 5 && s.SemanticEventShortlist != 10 && s.SemanticEventShortlist != 15 {
		return errors.New("semanticEventShortlist must be 5, 10, or 15")
	}
	if s.SemanticEventMergeThreshold < MinSemanticMergeThreshold || s.SemanticEventMergeThreshold > MaxSemanticMergeThreshold {
		return fmt.Errorf("semanticEventMergeThreshold must be between %.2f and %.2f", MinSemanticMergeThreshold, MaxSemanticMergeThreshold)
	}
	if scaled := s.SemanticEventMergeThreshold * 100; math.Abs(scaled-math.Round(scaled)) > 1e-9 {
		return errors.New("semanticEventMergeThreshold must use increments of 0.01")
	}
	if s.KnowledgeRetentionDays != 30 && s.KnowledgeRetentionDays != 60 && s.KnowledgeRetentionDays != 90 {
		return errors.New("knowledgeRetentionDays must be 30, 60, or 90")
	}
	if s.KnowledgeStorageLimitMB != 100 && s.KnowledgeStorageLimitMB != 200 && s.KnowledgeStorageLimitMB != 300 && s.KnowledgeStorageLimitMB != 400 && s.KnowledgeStorageLimitMB != 500 && s.KnowledgeStorageLimitMB != 1024 {
		return errors.New("knowledgeStorageLimitMb must be 100, 200, 300, 400, 500, or 1024")
	}
	if s.AIDetectionPresentation != "inline" && s.AIDetectionPresentation != "drawer" && s.AIDetectionPresentation != "hide" {
		return fmt.Errorf("unsupported AI detection presentation %q", s.AIDetectionPresentation)
	}
	if s.ResurfaceMode != "smart" && s.ResurfaceMode != "evaluate_all" {
		return fmt.Errorf("unsupported resurface mode %q", s.ResurfaceMode)
	}
	if s.ResurfaceCooldownDays != 1 && s.ResurfaceCooldownDays != 2 && s.ResurfaceCooldownDays != 7 && s.ResurfaceCooldownDays != 14 && s.ResurfaceCooldownDays != 30 {
		return errors.New("resurfaceCooldownDays must be 1, 2, 7, 14, or 30")
	}
	if s.AutoUpdateMode != "adaptive" && s.AutoUpdateMode != "fixed" {
		return fmt.Errorf("unsupported auto update mode %q", s.AutoUpdateMode)
	}
	if s.AutoUpdateRefillMinutes != 5 && s.AutoUpdateRefillMinutes != 10 && s.AutoUpdateRefillMinutes != 15 && s.AutoUpdateRefillMinutes != 30 && s.AutoUpdateRefillMinutes != 60 {
		return errors.New("autoUpdateRefillMinutes must be 5, 10, 15, 30, or 60")
	}
	if s.PreparedBatchLimit < 1 || s.PreparedBatchLimit > 3 {
		return errors.New("preparedBatchLimit must be between 1 and 3")
	}
	if s.AutoUpdateDailyTokenBudget != 1000000 && s.AutoUpdateDailyTokenBudget != 2000000 && s.AutoUpdateDailyTokenBudget != 3000000 && s.AutoUpdateDailyTokenBudget != 5000000 {
		return errors.New("autoUpdateDailyTokenBudget must be 1000000, 2000000, 3000000, or 5000000")
	}
	if s.AutoUpdateManualReservePct != 10 && s.AutoUpdateManualReservePct != 25 && s.AutoUpdateManualReservePct != 40 {
		return errors.New("autoUpdateManualReservePct must be 10, 25, or 40")
	}
	if s.PreparedBatchMaxAgeHours != 6 && s.PreparedBatchMaxAgeHours != 12 && s.PreparedBatchMaxAgeHours != 24 && s.PreparedBatchMaxAgeHours != 48 {
		return errors.New("preparedBatchMaxAgeHours must be 6, 12, 24, or 48")
	}
	if s.NextBatchBehavior != "require_action" && s.NextBatchBehavior != "auto_at_finish" {
		return fmt.Errorf("unsupported next batch behavior %q", s.NextBatchBehavior)
	}
	if len(s.ReasoningExecutablePath) > 4096 || strings.ContainsRune(s.ReasoningExecutablePath, '\x00') {
		return errors.New("reasoningExecutablePath is invalid")
	}
	if s.ReasoningExecutableMode != "" && s.ReasoningExecutableMode != "automatic" && s.ReasoningExecutableMode != "explicit" {
		return errors.New("reasoningExecutableMode is invalid")
	}
	if s.ReasoningExecutableMode == "explicit" && strings.TrimSpace(s.ReasoningExecutablePath) == "" {
		return errors.New("explicit reasoning executable requires a path")
	}
	for name, profile := range map[string]string{
		"reasoningAcquisitionProfile": s.ReasoningAcquisitionProfile,
		"reasoningEvaluationProfile":  s.ReasoningEvaluationProfile,
		"reasoningSemanticProfile":    s.ReasoningSemanticProfile,
		"reasoningAiDeepProfile":      s.ReasoningAIDeepProfile,
	} {
		if !validReasoningProfileID(profile) {
			return fmt.Errorf("%s contains an invalid profile id", name)
		}
	}
	if len(s.ReasoningProfilesByProvider) > 32 {
		return errors.New("reasoningProfilesByProvider contains too many providers")
	}
	for provider, profiles := range s.ReasoningProfilesByProvider {
		if !validReasoningProfileID(provider) {
			return fmt.Errorf("reasoningProfilesByProvider contains an invalid provider id %q", provider)
		}
		for name, profile := range map[string]string{
			"acquisition": profiles.Acquisition,
			"evaluation":  profiles.Evaluation,
			"semantic":    profiles.Semantic,
			"aiDeep":      profiles.AIDeep,
		} {
			// Empty provider-specific entries are allowed so the active
			// provider's legacy resolver can fill missing values exactly as it
			// did before provider-specific snapshots existed.
			if profile != "" && !validReasoningProfileID(profile) {
				return fmt.Errorf("reasoningProfilesByProvider[%q].%s contains an invalid profile id", provider, name)
			}
		}
	}
	if s.MaxScrolls < 0 || s.MaxScrolls > 6 {
		return errors.New("maxScrolls must be between 0 and 6")
	}
	if s.MaxItemsPerSource < 1 || s.MaxItemsPerSource > 15 {
		return errors.New("maxItemsPerSource must be between 1 and 15")
	}
	if s.MaxItemsTotal < 1 || s.MaxItemsTotal > 30 {
		return errors.New("maxItemsTotal must be between 1 and 30")
	}
	if s.TimelineCapacity < 1 || s.TimelineCapacity > 50 {
		return errors.New("timelineCapacity must be between 1 and 50")
	}
	if s.QualityRetrySettleMS < 0 || s.QualityRetrySettleMS > 5000 {
		return errors.New("qualityRetrySettleMs must be between 0 and 5000")
	}
	if s.CalibrationBatchSize < 2 || s.CalibrationBatchSize > 10 {
		return errors.New("calibrationBatchSize must be between 2 and 10")
	}
	if len(s.ActiveSources) == 0 || len(s.ActiveSources) > len(Sources()) {
		return fmt.Errorf("activeSources must contain between one and %d sources", len(Sources()))
	}
	seen := map[Source]bool{}
	for _, source := range s.ActiveSources {
		if !source.Valid() || seen[source] {
			return fmt.Errorf("invalid active source %q", source)
		}
		seen[source] = true
	}
	if len(s.SourceHydrationTimeoutMS) != len(Sources()) {
		return fmt.Errorf("sourceHydrationTimeoutMs must contain exactly %d registered sources", len(Sources()))
	}
	for source, timeoutMS := range s.SourceHydrationTimeoutMS {
		descriptor, ok := SourceByID(source)
		if !ok {
			return fmt.Errorf("sourceHydrationTimeoutMs contains unknown source %q", source)
		}
		if timeoutMS < descriptor.HydrationTimeoutMinMS || timeoutMS > descriptor.HydrationTimeoutMaxMS {
			return fmt.Errorf("sourceHydrationTimeoutMs.%s must be between %d and %d", source, descriptor.HydrationTimeoutMinMS, descriptor.HydrationTimeoutMaxMS)
		}
		if timeoutMS%1000 != 0 {
			return fmt.Errorf("sourceHydrationTimeoutMs.%s must use 1000 ms increments", source)
		}
	}
	return nil
}

func (s Settings) SourceHydrationTimeout(source Source) int {
	if value := s.SourceHydrationTimeoutMS[source]; value > 0 {
		return value
	}
	if descriptor, ok := SourceByID(source); ok {
		return descriptor.HydrationTimeoutDefaultMS
	}
	return 12000
}

func validReasoningProfileID(value string) bool {
	if len(value) == 0 || len(value) > 64 {
		return false
	}
	for _, char := range value {
		if (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '_' && char != '-' {
			return false
		}
	}
	return true
}

type OnboardingProfile struct {
	Version       int      `json:"version"`
	Status        string   `json:"status"`
	Origin        string   `json:"origin"`
	ActiveSources []Source `json:"activeSources"`
	CompletedAt   string   `json:"completedAt"`
}

type OnboardingState struct {
	Status  string             `json:"status"`
	Profile *OnboardingProfile `json:"profile"`
}

type UpdateTrigger string

const (
	UpdateTriggerOnboarding UpdateTrigger = "onboarding"
	UpdateTriggerScheduler  UpdateTrigger = "scheduler"
	UpdateTriggerUser       UpdateTrigger = "user"
)

type UpdateDelivery string

const (
	UpdateDeliveryPrepared UpdateDelivery = "prepared"
	UpdateDeliveryVisible  UpdateDelivery = "visible"
)

type BudgetAuthority string

const (
	BudgetAuthorityAutomatic BudgetAuthority = "automatic"
	BudgetAuthorityUser      BudgetAuthority = "user"
)

// CaptureBudgetStart freezes the existing admission counters for observation only.
type CaptureBudgetStart struct {
	DailyLeft     int64 `json:"dailyLeft"`
	AutomaticLeft int64 `json:"automaticLeft"`
}

type UpdatePolicy struct {
	CaptureBudgetStart *CaptureBudgetStart `json:"-"`
	CaptureTarget      *CaptureTarget      `json:"captureTarget,omitempty"`
	Trigger            UpdateTrigger       `json:"trigger"`
	Delivery           UpdateDelivery      `json:"delivery"`
	BudgetAuthority    BudgetAuthority     `json:"budgetAuthority"`
}

func (policy UpdatePolicy) Validate() error {
	if policy.CaptureTarget != nil {
		if err := policy.CaptureTarget.Validate(); err != nil {
			return err
		}
		if policy.Trigger != UpdateTriggerUser || policy.Delivery != UpdateDeliveryVisible || policy.BudgetAuthority != BudgetAuthorityUser {
			return errors.New("targeted capture requires a visible user update")
		}
	}
	if policy.Trigger != UpdateTriggerOnboarding && policy.Trigger != UpdateTriggerScheduler && policy.Trigger != UpdateTriggerUser {
		return fmt.Errorf("unsupported update trigger %q", policy.Trigger)
	}
	if policy.Delivery != UpdateDeliveryPrepared && policy.Delivery != UpdateDeliveryVisible {
		return fmt.Errorf("unsupported update delivery %q", policy.Delivery)
	}
	if policy.BudgetAuthority != BudgetAuthorityAutomatic && policy.BudgetAuthority != BudgetAuthorityUser {
		return fmt.Errorf("unsupported budget authority %q", policy.BudgetAuthority)
	}
	switch policy.Trigger {
	case UpdateTriggerOnboarding:
		if policy.Delivery != UpdateDeliveryVisible || policy.BudgetAuthority != BudgetAuthorityUser {
			return errors.New("onboarding updates must be visible and user-authorized")
		}
	case UpdateTriggerScheduler:
		if policy.Delivery != UpdateDeliveryPrepared || policy.BudgetAuthority != BudgetAuthorityAutomatic {
			return errors.New("scheduler updates must be prepared and use automatic budget")
		}
	case UpdateTriggerUser:
		validVisible := policy.Delivery == UpdateDeliveryVisible && policy.BudgetAuthority == BudgetAuthorityUser
		validPrepared := policy.Delivery == UpdateDeliveryPrepared && policy.BudgetAuthority == BudgetAuthorityAutomatic
		if !validVisible && !validPrepared {
			return errors.New("user updates must either publish with user budget or prepare with automatic budget")
		}
	}
	return nil
}

type Session struct {
	ID                string          `json:"id"`
	Intent            string          `json:"intent"`
	Status            string          `json:"status"`
	ActiveSource      *Source         `json:"activeSource"`
	MaxItemsPerSource int             `json:"maxItemsPerSource"`
	MaxItemsTotal     int             `json:"maxItemsTotal"`
	CreatedAt         string          `json:"createdAt"`
	StartedAt         *string         `json:"startedAt"`
	CompletedAt       *string         `json:"completedAt"`
	Runs              []Run           `json:"runs"`
	Items             []TimelineItem  `json:"items"`
	ItemCount         int             `json:"itemCount,omitempty"`
	Coverage          map[string]any  `json:"coverage"`
	Error             *Failure        `json:"error"`
	Trigger           UpdateTrigger   `json:"trigger"`
	Delivery          UpdateDelivery  `json:"delivery"`
	BudgetAuthority   BudgetAuthority `json:"budgetAuthority"`
	DeliveryState     string          `json:"deliveryState,omitempty"`
}

type PreparedBatch struct {
	RecommendationVersion string  `json:"recommendationVersion"`
	SessionID             string  `json:"sessionId"`
	Status                string  `json:"status"`
	PreparedAt            string  `json:"preparedAt"`
	ExpiresAt             string  `json:"expiresAt"`
	ItemCount             int     `json:"itemCount"`
	Urgency               float64 `json:"highestUrgency"`
}

type AutoUpdateTickReceipt struct {
	ID             string `json:"id"`
	TickAt         string `json:"tickAt"`
	DecidedAt      string `json:"decidedAt,omitempty"`
	Mode           string `json:"mode"`
	CadenceTier    string `json:"cadenceTier"`
	CadenceMinutes int    `json:"cadenceMinutes"`
	NextTickAt     string `json:"nextTickAt"`
	Outcome        string `json:"outcome"`
	Reason         string `json:"reason,omitempty"`
	SessionID      string `json:"sessionId,omitempty"`
}

type AutoUpdateUsageLimitPause struct {
	PausedAt  string `json:"pausedAt"`
	Message   string `json:"message"`
	SessionID string `json:"sessionId,omitempty"`
}

type AutoUpdateStatus struct {
	CaptureBehavior                     []CaptureBehaviorStatus `json:"captureBehavior,omitempty"`
	SourceCapturePause                  *SourceCapturePause     `json:"sourceCapturePause,omitempty"`
	Enabled                             bool                    `json:"enabled"`
	NativeReaderBlocked                 bool                    `json:"nativeReaderBlocked"`
	NativeReaderBlockedSince            string                  `json:"nativeReaderBlockedSince,omitempty"`
	Mode                                string                  `json:"mode"`
	State                               string                  `json:"state"`
	Reason                              string                  `json:"reason,omitempty"`
	LastUserActivityAt                  string                  `json:"lastUserActivityAt,omitempty"`
	RecentUserActivity                  bool                    `json:"recentUserActivity"`
	ActivityWindowMinutes               int                     `json:"activityWindowMinutes"`
	LastSchedulerTickAt                 string                  `json:"lastSchedulerTickAt,omitempty"`
	NextCheckAt                         string                  `json:"nextCheckAt,omitempty"`
	CadenceTier                         string                  `json:"cadenceTier"`
	CadenceMinutes                      int                     `json:"cadenceMinutes"`
	BudgetResetAt                       string                  `json:"budgetResetAt"`
	LastManualBudgetResetAt             string                  `json:"lastManualBudgetResetAt,omitempty"`
	DailyTokenBudget                    int64                   `json:"dailyTokenBudget"`
	DailyTokensUsed                     int64                   `json:"dailyTokensUsed"`
	QuotaTokensUsed                     int64                   `json:"quotaTokensUsed"`
	DailyTokensRemaining                int64                   `json:"dailyTokensRemaining"`
	AutomaticTokensUsed                 int64                   `json:"automaticTokensUsed"`
	AutomaticTokensRemaining            int64                   `json:"automaticTokensRemaining"`
	ManualReserveTokens                 int64                   `json:"manualReserveTokens"`
	EstimatedNextRunTokens              int64                   `json:"estimatedNextRunTokens"`
	AutomaticTokenLimit                 int64                   `json:"automaticTokenLimit"`
	PreparedBatchLimit                  int                     `json:"preparedBatchLimit"`
	AvailablePreparedSlots              int                     `json:"availablePreparedSlots"`
	RefillIntervalMinutes               int                     `json:"refillIntervalMinutes"`
	AdaptiveTargetBatches               int                     `json:"adaptiveTargetBatches"`
	AdaptiveBaseTargetBatches           int                     `json:"adaptiveBaseTargetBatches"`
	AdaptiveReadyItems                  int                     `json:"adaptiveReadyItems"`
	AdaptiveReadyItemTarget             int                     `json:"adaptiveReadyItemTarget"`
	AdaptiveReadingGraceUntil           string                  `json:"adaptiveReadingGraceUntil,omitempty"`
	ConsumptionPaceMinutes              int                     `json:"consumptionPaceMinutes,omitempty"`
	ConsumptionSamples                  int                     `json:"consumptionSamples"`
	PreparationLeadMinutes              int                     `json:"preparationLeadMinutes,omitempty"`
	GenerationWindowMinutes             int                     `json:"generationWindowMinutes,omitempty"`
	GenerationAllowanceUsed             int                     `json:"generationAllowanceUsed"`
	GenerationAllowanceLimit            int                     `json:"generationAllowanceLimit"`
	LastPreparedYieldItems              int                     `json:"lastPreparedYieldItems"`
	EmptyYieldStreak                    int                     `json:"emptyYieldStreak"`
	SupplyBackoffUntil                  string                  `json:"supplyBackoffUntil,omitempty"`
	LastAdaptiveOutcome                 string                  `json:"lastAdaptiveOutcome,omitempty"`
	LastAdaptiveOutcomeAt               string                  `json:"lastAdaptiveOutcomeAt,omitempty"`
	LastAdaptiveOutcomeItems            int                     `json:"lastAdaptiveOutcomeItems,omitempty"`
	LastAdaptiveOutcomeTrigger          string                  `json:"lastAdaptiveOutcomeTrigger,omitempty"`
	LastAdaptiveOutcomeCompletedSources int                     `json:"lastAdaptiveOutcomeCompletedSources,omitempty"`
	LastAdaptiveOutcomeFailedSources    int                     `json:"lastAdaptiveOutcomeFailedSources,omitempty"`
	LastAdaptiveOutcomeCancelledSources int                     `json:"lastAdaptiveOutcomeCancelledSources,omitempty"`
	TechnicalFailureStreak              int                     `json:"technicalFailureStreak,omitempty"`
	TechnicalBackoffUntil               string                  `json:"technicalBackoffUntil,omitempty"`
	ReplenishmentPressure               int                     `json:"replenishmentPressure"`
	ReplenishmentPressureTier           string                  `json:"replenishmentPressureTier,omitempty"`
	PressureWindowMinutes               int                     `json:"pressureWindowMinutes,omitempty"`
	PressureHalfLifeMinutes             int                     `json:"pressureHalfLifeMinutes,omitempty"`
	PressureFromReveals                 int                     `json:"pressureFromReveals"`
	PressureFromUpdates                 int                     `json:"pressureFromUpdates"`
	PressureFromYield                   int                     `json:"pressureFromYield"`
	PressureAdditionalDelayMinutes      int                     `json:"pressureAdditionalDelayMinutes"`
	PressureRefillNotBefore             string                  `json:"pressureRefillNotBefore,omitempty"`
	UsageLimitPausedAt                  string                  `json:"usageLimitPausedAt,omitempty"`
	UsageLimitMessage                   string                  `json:"usageLimitMessage,omitempty"`
	PreparedBatches                     []PreparedBatch         `json:"preparedBatches"`
	SchedulerReceipts                   []AutoUpdateTickReceipt `json:"schedulerReceipts"`
}

type Run struct {
	ID                  string         `json:"id"`
	SessionID           string         `json:"sessionId"`
	Source              Source         `json:"source"`
	Ordinal             int            `json:"ordinal"`
	Status              string         `json:"status"`
	Stage               string         `json:"stage"`
	BridgeCommandStatus string         `json:"bridgeCommandStatus,omitempty"`
	CaptureCollector    string         `json:"captureCollector,omitempty"`
	CreatedAt           string         `json:"createdAt"`
	StartedAt           *string        `json:"startedAt"`
	CompletedAt         *string        `json:"completedAt"`
	Summary             string         `json:"summary"`
	Coverage            map[string]any `json:"coverage"`
	Error               *Failure       `json:"error"`
}

type InboxSession struct {
	ID                  string                    `json:"id"`
	Intent              string                    `json:"intent"`
	Status              string                    `json:"status"`
	CreatedAt           string                    `json:"createdAt"`
	StartedAt           *string                   `json:"startedAt"`
	CompletedAt         *string                   `json:"completedAt"`
	CapturedCandidates  int                       `json:"capturedCandidates"`
	SkippedResurfaces   int                       `json:"skippedResurfaces"`
	EvaluatedCandidates int                       `json:"evaluatedCandidates"`
	SelectedCandidates  int                       `json:"selectedCandidates"`
	AddedItems          int                       `json:"addedItems"`
	DuplicateReports    int                       `json:"duplicateReports"`
	EventResolution     *EventResolutionSummary   `json:"eventResolution,omitempty"`
	AIDetection         *AIDetectionJob           `json:"aiDetection,omitempty"`
	AIDetectorYield     *AIDetectorYield          `json:"aiDetectorYield,omitempty"`
	PreferenceDecisions []InboxPreferenceDecision `json:"preferenceDecisions"`
	Runs                []InboxRun                `json:"runs"`
	Error               *Failure                  `json:"error"`
	Trigger             UpdateTrigger             `json:"trigger"`
	Delivery            UpdateDelivery            `json:"delivery"`
	BudgetAuthority     BudgetAuthority           `json:"budgetAuthority"`
	DeliveryState       string                    `json:"deliveryState,omitempty"`
}

type AIDetectorYield struct {
	FastReviewed      int `json:"fastReviewed"`
	FastStrong        int `json:"fastStrong"`
	FastNoSignal      int `json:"fastNoSignal"`
	FastInsufficient  int `json:"fastInsufficient"`
	DeepEligible      int `json:"deepEligible"`
	DeepReviewed      int `json:"deepReviewed"`
	DeepSkipped       int `json:"deepSkipped"`
	C2PAInspected     int `json:"c2paInspected"`
	C2PANoManifest    int `json:"c2paNoManifest"`
	C2PAWithManifest  int `json:"c2paWithManifest"`
	C2PAAIOrigin      int `json:"c2paAiOrigin"`
	C2PAFailed        int `json:"c2paFailed"`
	PlatformAISignals int `json:"platformAiSignals"`
}

type InboxPreferenceDecision struct {
	TimelineID  string `json:"timelineId"`
	EvidenceKey string `json:"evidenceKey"`
	Source      Source `json:"source"`
	Author      string `json:"author"`
	Summary     string `json:"summary"`
	SourceURL   string `json:"sourceUrl"`
	Direction   string `json:"direction"`
	Origin      string `json:"origin"`
	UpdatedAt   string `json:"updatedAt"`
}

type TimelineCheckSummary struct {
	SessionID        string                    `json:"sessionId"`
	Status           string                    `json:"status"`
	CompletedAt      string                    `json:"completedAt"`
	AddedItems       int                       `json:"addedItems"`
	DuplicateReports int                       `json:"duplicateReports"`
	Outcome          string                    `json:"outcome,omitempty"`
	Diagnostics      *TimelineCheckDiagnostics `json:"diagnostics,omitempty"`
}

type TimelineCheckDiagnostics struct {
	CapturedCandidates   int `json:"capturedCandidates"`
	SkippedResurfaces    int `json:"skippedResurfaces"`
	EvaluatedCandidates  int `json:"evaluatedCandidates"`
	FailedCaptureRuns    int `json:"failedCaptureRuns"`
	FailedReasoningRuns  int `json:"failedReasoningRuns"`
	FailedPlanningRuns   int `json:"failedPlanningRuns"`
	PlanningFallbackRuns int `json:"planningFallbackRuns"`
}

// TimelineBatchSummary is the durable session-level metadata needed to render
// boundaries between retained checks. Prepared batches are included only
// after they become visible, so the Timeline never exposes hidden work.
type TimelineBatchSummary struct {
	SessionID    string         `json:"sessionId"`
	CompletedAt  string         `json:"completedAt"`
	PreparedAt   string         `json:"preparedAt,omitempty"`
	RevealedAt   string         `json:"revealedAt,omitempty"`
	Presentation string         `json:"presentation,omitempty"`
	Trigger      UpdateTrigger  `json:"trigger"`
	Delivery     UpdateDelivery `json:"delivery"`
	ItemCount    int            `json:"itemCount"`
}

type InboxRun struct {
	ReviewExpired        bool                      `json:"reviewExpired,omitempty"`
	ID                   string                    `json:"id"`
	Source               Source                    `json:"source"`
	Status               string                    `json:"status"`
	Stage                string                    `json:"stage"`
	StartedAt            *string                   `json:"startedAt"`
	CompletedAt          *string                   `json:"completedAt"`
	Summary              string                    `json:"summary"`
	Reasoning            InboxReasoning            `json:"reasoning"`
	CapturedCandidates   int                       `json:"capturedCandidates"`
	EvaluatedCandidates  int                       `json:"evaluatedCandidates"`
	SelectedCandidates   int                       `json:"selectedCandidates"`
	AddedItems           int                       `json:"addedItems"`
	AcquisitionRounds    int                       `json:"acquisitionRounds"`
	SnapshotCount        int                       `json:"snapshotCount"`
	PerformedScrolls     int                       `json:"performedScrolls"`
	ReasoningDurationMS  int64                     `json:"reasoningDurationMs"`
	TotalDurationMS      int64                     `json:"totalDurationMs"`
	StageDurationsMS     map[string]int64          `json:"stageDurationsMs"`
	ResurfacedItems      int                       `json:"resurfacedItems"`
	SkippedResurfaces    int                       `json:"skippedResurfaces"`
	Error                *Failure                  `json:"error"`
	FollowUpFallback     *Failure                  `json:"followUpFallback,omitempty"`
	CaptureSurface       []CaptureSurfaceEvent     `json:"captureSurface"`
	CandidateDiagnostics []InboxCandidateSnapshot  `json:"candidateDiagnostics"`
	MediaAcquisition     *InboxMediaAcquisition    `json:"mediaAcquisition,omitempty"`
	AcquisitionPlanning  *InboxAcquisitionPlanning `json:"acquisitionPlanning,omitempty"`
	IdentityResolution   *InboxIdentityResolution  `json:"identityResolution,omitempty"`
	CapturePerformance   *InboxCapturePerformance  `json:"capturePerformance,omitempty"`
	VisionEvaluation     *InboxVisionEvaluation    `json:"visionEvaluation,omitempty"`
}

// InboxReasoning describes recorded in-run provider attempts, including failures.
// An empty ledger cannot distinguish an uninvoked run from missing old telemetry.
type InboxReasoning struct {
	Providers             []string `json:"providers"`
	InvocationCount       int      `json:"invocationCount"`
	FailedInvocationCount int      `json:"failedInvocationCount"`
	UnknownProviderCount  int      `json:"unknownProviderCount"`
}

// VisionEvaluationJob is the durable state of a media-only candidate in the
// source-specific bounded vision lane. CandidateJSON is deliberately kept as
// captured evidence, not model output; it lets a later vision-capable
// evaluator replay the exact bounded input without re-reading the source.
type VisionEvaluationJob struct {
	ID                string         `json:"id"`
	RunID             string         `json:"runId"`
	SessionID         string         `json:"sessionId"`
	Source            Source         `json:"source"`
	EvidenceKey       string         `json:"evidenceKey"`
	CanonicalIdentity string         `json:"canonicalIdentity"`
	MediaFingerprint  string         `json:"mediaFingerprint"`
	Status            string         `json:"status"`
	Reason            string         `json:"reason,omitempty"`
	AttemptCount      int            `json:"attemptCount"`
	QueuePosition     int            `json:"queuePosition,omitempty"`
	QueuedAt          string         `json:"queuedAt"`
	NextAttemptAt     string         `json:"nextAttemptAt,omitempty"`
	LastError         string         `json:"lastError,omitempty"`
	Candidate         map[string]any `json:"candidate,omitempty"`
	ManualLabel       string         `json:"manualLabel"`
	CreatedAt         string         `json:"createdAt"`
	StartedAt         string         `json:"startedAt,omitempty"`
	CompletedAt       string         `json:"completedAt,omitempty"`
}

type InboxVisionEvaluation struct {
	Policy       string                `json:"policy"`
	Available    bool                  `json:"available"`
	Availability string                `json:"availability,omitempty"`
	Capacity     int                   `json:"capacity"`
	Active       int                   `json:"active"`
	Pending      int                   `json:"pending"`
	Deferred     int                   `json:"deferred"`
	Evaluating   int                   `json:"evaluating"`
	Retrying     int                   `json:"retrying"`
	Ready        int                   `json:"ready"`
	Failed       int                   `json:"failed"`
	Jobs         []VisionEvaluationJob `json:"jobs"`
}

type VisionEvaluationInput struct {
	EvidenceKey string `json:"evidenceKey"`
	Candidate   Block  `json:"candidate"`
}

type InboxCapturePerformance struct {
	Outcome           string `json:"outcome"`
	Scope             string `json:"scope"`
	RawCoverageStatus string `json:"rawCoverageStatus,omitempty"`
	QualityVerdict    string `json:"qualityVerdict,omitempty"`
	AdapterHealth     string `json:"adapterHealth,omitempty"`
	CaptureMethod     string `json:"captureMethod,omitempty"`
}

type InboxAcquisitionPlanning struct {
	Mode                  string `json:"mode"`
	Decision              string `json:"decision"`
	Reason                string `json:"reason"`
	FollowUpQueued        bool   `json:"followUpQueued"`
	FollowUpNewCandidates int    `json:"followUpNewCandidates"`
}

type InboxIdentityResolution struct {
	NativePresent      int `json:"nativePresent"`
	NativeMissing      int `json:"nativeMissing"`
	AliasesReused      int `json:"aliasesReused"`
	FallbacksPromoted  int `json:"fallbacksPromoted"`
	NativeConflicts    int `json:"nativeConflicts"`
	AmbiguousFallbacks int `json:"ambiguousFallbacks"`
}

type InboxCandidateSnapshot struct {
	Round                     int            `json:"round"`
	Snapshot                  int            `json:"snapshot"`
	Strategy                  string         `json:"strategy"`
	ScrollY                   int64          `json:"scrollY"`
	ViewportHeight            int64          `json:"viewportHeight"`
	NewCandidates             int            `json:"newCandidates"`
	StructuralCandidates      int            `json:"structuralCandidates"`
	EligibleCandidates        int            `json:"eligibleCandidates"`
	VisibleEligibleCandidates int            `json:"visibleEligibleCandidates"`
	ActionAnchoredCandidates  int            `json:"actionAnchoredCandidates"`
	AdmittedReasons           map[string]int `json:"admittedReasons"`
	RejectedReasons           map[string]int `json:"rejectedReasons"`
}

type InboxMediaAcquisition struct {
	Observations            int            `json:"observations"`
	CandidateCount          int            `json:"candidateCount"`
	Attempts                int            `json:"attempts"`
	RecoveredMediaCount     int            `json:"recoveredMediaCount"`
	ForegroundRequiredCount int            `json:"foregroundRequiredCount"`
	ExpectedKindCounts      map[string]int `json:"expectedKindCounts"`
	Outcomes                map[string]int `json:"outcomes"`
	StageCounts             map[string]int `json:"stageCounts"`
	Methods                 []string       `json:"methods"`
}

type CaptureSurfaceEvent struct {
	ID         string         `json:"id"`
	SessionID  string         `json:"sessionId"`
	RunID      string         `json:"runId,omitempty"`
	Source     Source         `json:"source,omitempty"`
	Event      string         `json:"event"`
	Outcome    string         `json:"outcome,omitempty"`
	Detail     map[string]any `json:"detail"`
	OccurredAt string         `json:"occurredAt"`
}

// ModelUsage records provider-reported token counters. Cached input and
// reasoning output are breakouts of the corresponding primary counters and
// must not be added to them when presenting a total.
type ModelUsage struct {
	Input           *int64 `json:"inputTokens"`
	CachedInput     *int64 `json:"cachedInputTokens"`
	Output          *int64 `json:"outputTokens"`
	ReasoningOutput *int64 `json:"reasoningOutputTokens"`
	// Receipt metadata is provider-reported execution fact, not a model
	// capability declaration. It is retained for workload telemetry.
	ProviderModel          string `json:"providerModel,omitempty"`
	NativeReasoning        string `json:"nativeReasoning,omitempty"`
	ReasoningTier          string `json:"reasoningTier,omitempty"`
	ModelDescriptorVersion string `json:"modelDescriptorVersion,omitempty"`
	ModelMaturity          string `json:"modelMaturity,omitempty"`
	// Timing is retained separately from token receipt metadata. DurationMS on
	// the containing invocation remains the caller-observed compatibility
	// latency; these fields describe the SDK response when available.
	CallerLatencyMS     int64 `json:"callerLatencyMs,omitempty"`
	QueueWaitMS         int64 `json:"queueWaitMs,omitempty"`
	ProviderExecutionMS int64 `json:"providerExecutionMs,omitempty"`
	ResponseTotalMS     int64 `json:"responseTotalMs,omitempty"`
}

type ModelUsageEntry struct {
	ID                     string     `json:"id"`
	CategoryID             string     `json:"categoryId"`
	Source                 Source     `json:"source,omitempty"`
	Status                 string     `json:"status"`
	Provider               string     `json:"provider"`
	Model                  string     `json:"model"`
	Effort                 string     `json:"effort"`
	ModelDescriptorVersion string     `json:"modelDescriptorVersion,omitempty"`
	ModelMaturity          string     `json:"modelMaturity,omitempty"`
	InvocationCount        int        `json:"invocationCount"`
	DurationMS             int64      `json:"durationMs"`
	CallerLatencyMS        int64      `json:"callerLatencyMs,omitempty"`
	QueueWaitMS            int64      `json:"queueWaitMs,omitempty"`
	ProviderExecutionMS    int64      `json:"providerExecutionMs,omitempty"`
	ResponseTotalMS        int64      `json:"responseTotalMs,omitempty"`
	Usage                  ModelUsage `json:"usage"`
	UsageCoverage          string     `json:"usageCoverage"`
	CreatedAt              string     `json:"createdAt,omitempty"`
}

type ModelUsageCategory struct {
	ID              string            `json:"id"`
	Label           string            `json:"label"`
	Execution       string            `json:"execution"`
	Status          string            `json:"status"`
	InvocationCount int               `json:"invocationCount"`
	DurationMS      int64             `json:"durationMs"`
	Usage           ModelUsage        `json:"usage"`
	UsageCoverage   string            `json:"usageCoverage"`
	Note            string            `json:"note,omitempty"`
	Entries         []ModelUsageEntry `json:"entries"`
}

type ModelUsageReport struct {
	Scope         string               `json:"scope"`
	SessionID     string               `json:"sessionId,omitempty"`
	WindowDays    int                  `json:"windowDays,omitempty"`
	SessionCount  int                  `json:"sessionCount"`
	From          string               `json:"from,omitempty"`
	To            string               `json:"to"`
	GeneratedAt   string               `json:"generatedAt"`
	Status        string               `json:"status"`
	Usage         ModelUsage           `json:"usage"`
	UsageCoverage string               `json:"usageCoverage"`
	DurationMS    int64                `json:"durationMs"`
	Categories    []ModelUsageCategory `json:"categories"`
}

type InboxFlowCounts struct {
	Captured  int `json:"captured"`
	Skipped   int `json:"skipped"`
	Evaluated int `json:"evaluated"`
	Selected  int `json:"selected"`
	Added     int `json:"added"`
}

type InboxFlowTrace struct {
	RunID  string          `json:"runId"`
	Source Source          `json:"source"`
	Stage  string          `json:"stage"`
	Counts InboxFlowCounts `json:"counts"`
	Items  []InboxFlowItem `json:"items"`
	Total  int             `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
}

type InboxFlowItem struct {
	ReviewExpired     bool                 `json:"reviewExpired,omitempty"`
	EvidenceKey       string               `json:"-"`
	CandidateRef      string               `json:"candidateRef,omitempty"`
	Author            string               `json:"author,omitempty"`
	Excerpt           string               `json:"excerpt"`
	SourceURL         string               `json:"sourceUrl,omitempty"`
	Outcome           string               `json:"outcome"`
	ContinuityStatus  string               `json:"continuityStatus,omitempty"`
	ContinuityDetail  string               `json:"continuityDetail,omitempty"`
	Reason            string               `json:"reason,omitempty"`
	Captured          bool                 `json:"captured"`
	Evaluated         bool                 `json:"evaluated"`
	Selected          bool                 `json:"selected"`
	Added             bool                 `json:"added"`
	Correction        *SelectionCorrection `json:"correction,omitempty"`
	SelectionDecision *SelectionDecision   `json:"selectionDecision,omitempty"`
}

type SelectionCorrection struct {
	ID          string  `json:"id"`
	SessionID   string  `json:"sessionId"`
	RunID       string  `json:"runId"`
	EvidenceKey string  `json:"-"`
	TimelineID  string  `json:"timelineId,omitempty"`
	Action      string  `json:"action"`
	CreatedAt   string  `json:"createdAt"`
	UndoneAt    *string `json:"undoneAt,omitempty"`
}

type Failure struct {
	Code      string         `json:"code"`
	Stage     string         `json:"stage"`
	Message   string         `json:"message"`
	Retryable bool           `json:"retryable"`
	Details   map[string]any `json:"details,omitempty"`
}

type BridgeCommand struct {
	ID        string         `json:"id"`
	RunID     string         `json:"runId"`
	Type      string         `json:"type"`
	Status    string         `json:"status"`
	Payload   map[string]any `json:"payload"`
	CreatedAt string         `json:"createdAt"`
	ClaimedAt *string        `json:"claimedAt"`
}

type MediaRecaptureMode string

const (
	MediaRecaptureBackground MediaRecaptureMode = "background"
	MediaRecaptureForeground MediaRecaptureMode = "foreground"
)

type MediaRecaptureReason string

const (
	MediaRecaptureMissingMedia    MediaRecaptureReason = "missing_media"
	MediaRecapturePlaybackError   MediaRecaptureReason = "playback_error"
	MediaRecaptureUnresolvedVideo MediaRecaptureReason = "unresolved_video"
)

func (value MediaRecaptureReason) Valid() bool {
	return value == MediaRecaptureMissingMedia || value == MediaRecapturePlaybackError || value == MediaRecaptureUnresolvedVideo
}

const MediaRecaptureAdmissionHybridHeadlessV1 = "hybrid_headless_v1"

// MediaRecaptureCaptureAdmission remains in the durable job payload after
// admission so transport and recovery can identify Browser-owned jobs.
type MediaRecaptureCaptureAdmission struct {
	Policy string `json:"policy"`
	Driver string `json:"driver"`
	Phase  string `json:"phase"`
}

// VideoTarget refers to stored evidence. Clients cannot supply a replacement URL.
type VideoTarget struct {
	AssetRef     string `json:"assetRef"`
	Generation   int64  `json:"generation"`
	CandidateRef string `json:"candidateRef,omitempty"`
}

type MediaRecapture struct {
	ID          string         `json:"id"`
	TimelineID  string         `json:"timelineId"`
	Source      Source         `json:"source"`
	TargetURL   string         `json:"targetUrl"`
	EvidenceKey string         `json:"evidenceKey"`
	Status      string         `json:"status"`
	Outcome     string         `json:"outcome,omitempty"`
	Payload     map[string]any `json:"payload,omitempty"`
	CreatedAt   string         `json:"createdAt"`
	ClaimedAt   *string        `json:"claimedAt,omitempty"`
	CompletedAt *string        `json:"completedAt,omitempty"`
	Error       *Failure       `json:"error,omitempty"`
}

// PassiveXMediaEvidence is the bounded, sanitized media-only contract accepted
// from AkuBridge's X evidence cache. It deliberately carries no post text or
// source response payload.
type PassiveXMediaEvidence struct {
	CandidateID string                   `json:"candidateId"`
	Media       []PassiveXMediaCandidate `json:"media"`
	Provenance  string                   `json:"provenance"`
}

type PassiveXMediaCandidate struct {
	Kind         string `json:"kind"`
	URL          string `json:"url"`
	PosterURL    string `json:"posterUrl,omitempty"`
	PlaybackURL  string `json:"playbackUrl,omitempty"`
	PlaybackMode string `json:"playbackMode,omitempty"`
	Width        int    `json:"width,omitempty"`
	Height       int    `json:"height,omitempty"`
	Provenance   string `json:"provenance,omitempty"`
	ObservedAtMS int64  `json:"observedAtMs,omitempty"`
}

type BridgeHeartbeat struct {
	CaptureSurfacePolicy         BridgeCaptureSurfacePolicy `json:"captureSurfacePolicy"`
	BridgeID                     string                     `json:"bridgeId"`
	ExtensionVersion             string                     `json:"extensionVersion"`
	RuntimeRevision              string                     `json:"runtimeRevision"`
	BuildID                      string                     `json:"buildId"`
	FocusPolicyRevision          string                     `json:"focusPolicyRevision,omitempty"`
	ProtocolMajor                int                        `json:"protocolMajor,omitempty"`
	ProtocolMinor                int                        `json:"protocolMinor,omitempty"`
	UpdateCapabilities           []string                   `json:"updateCapabilities,omitempty"`
	AdapterVersions              map[string]string          `json:"adapterVersions"`
	MediaEvidenceAdapterVersions map[string]string          `json:"mediaEvidenceAdapterVersions"`
	ContractVersion              string                     `json:"contractVersion"`
	ManifestVersion              int                        `json:"manifestVersion"`
	Sources                      []string                   `json:"sources"`
	Actions                      []string                   `json:"actions"`
	Authority                    string                     `json:"authority"`
	CaptureLimits                BridgeCaptureLimits        `json:"captureLimits"`
	SourceAccess                 BridgeSourceAccess         `json:"sourceAccess"`
	ExtensionOrigin              string                     `json:"extensionOrigin,omitempty"`
	ReceivedAt                   string                     `json:"receivedAt,omitempty"`
}

// BridgeCaptureSurfacePolicy identifies imported feed and lifecycle policy in
// the executing worker. It contains no browser, account, or session data.
type BridgeCaptureSurfacePolicy struct {
	Schema      string `json:"schema"`
	Fingerprint string `json:"fingerprint"`
}

type SoftwareUpdateMetadata struct {
	Component             string                       `json:"component"`
	CurrentVersion        string                       `json:"currentVersion"`
	ProtocolVersion       string                       `json:"protocolVersion"`
	DatabaseSchemaVersion int                          `json:"databaseSchemaVersion"`
	BridgeProtocol        SoftwareUpdateBridgeProtocol `json:"bridgeProtocol"`
	UpdateCapabilities    []string                     `json:"updateCapabilities"`
}

type SoftwareUpdateBridgeProtocol struct {
	Name       string `json:"name"`
	MinVersion int    `json:"minVersion"`
	MaxVersion int    `json:"maxVersion"`
}

func SidecarSoftwareUpdateMetadata(databaseSchemaVersion int) SoftwareUpdateMetadata {
	return SoftwareUpdateMetadata{
		Component:             "AkuSidecar",
		CurrentVersion:        ApplicationVersion,
		ProtocolVersion:       SidecarUpdateProtocolVersion,
		DatabaseSchemaVersion: databaseSchemaVersion,
		BridgeProtocol:        SoftwareUpdateBridgeProtocol{Name: "aku-browser.bridge", MinVersion: 2, MaxVersion: 2},
		UpdateCapabilities: []string{
			"runtime_update_readiness",
			"authorized_idle_shutdown",
			"instance_epoch_health",
		},
	}
}

type BridgeSourceAccess struct {
	GrantedSources []string                `json:"grantedSources"`
	Sources        []BridgeSourceReadiness `json:"sources,omitempty"`
	ObservedAt     string                  `json:"observedAt"`
}

type BridgeSourceReadiness struct {
	Source            string `json:"source"`
	PermissionGranted bool   `json:"permissionGranted"`
	ScriptRegistered  bool   `json:"scriptRegistered"`
	Ready             bool   `json:"ready"`
	Reason            string `json:"reason"`
}

type BridgeCaptureLimits struct {
	MaxScrolls           int `json:"maxScrolls"`
	MaxSnapshots         int `json:"maxSnapshots"`
	MaxBlocksPerSnapshot int `json:"maxBlocksPerSnapshot"`
	MaxMediaPerBlock     int `json:"maxMediaPerBlock"`
}

type Observation struct {
	Source     Source         `json:"source"`
	PageURL    string         `json:"pageUrl"`
	PageTitle  string         `json:"pageTitle"`
	CapturedAt string         `json:"capturedAt"`
	Snapshots  []Snapshot     `json:"snapshots"`
	Coverage   map[string]any `json:"coverage"`
}

type Snapshot struct {
	Index                    int                   `json:"index"`
	AdapterVersion           string                `json:"adapterVersion"`
	SelectorStrategy         string                `json:"selectorStrategy"`
	SelectorCounts           map[string]int        `json:"selectorCounts"`
	SelectorCandidateCount   int                   `json:"selectorCandidateCount"`
	StructuralCandidateCount int                   `json:"structuralCandidateCount"`
	VisibleContainerCount    int                   `json:"visibleContainerCount"`
	CandidateDiagnostics     *CandidateDiagnostics `json:"candidateDiagnostics,omitempty"`
	CapturedAt               string                `json:"capturedAt"`
	ScrollY                  int64                 `json:"scrollY"`
	ViewportHeight           int64                 `json:"viewportHeight"`
	NewCandidateCount        int                   `json:"newCandidateCount"`
	Blocks                   []Block               `json:"blocks"`
	QualityReports           []map[string]any      `json:"qualityReports"`
}

type CandidateDiagnostics struct {
	StructuralCandidates      int            `json:"structuralCandidates"`
	EligibleCandidates        int            `json:"eligibleCandidates"`
	VisibleEligibleCandidates int            `json:"visibleEligibleCandidates"`
	ActionAnchoredCandidates  int            `json:"actionAnchoredCandidates"`
	AdmittedReasons           map[string]int `json:"admittedReasons"`
	RejectedReasons           map[string]int `json:"rejectedReasons"`
}

type Attachment struct {
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle,omitempty"`
	Detail      string `json:"detail,omitempty"`
	ActionLabel string `json:"actionLabel,omitempty"`
	Footnote    string `json:"footnote,omitempty"`
	URL         string `json:"url"`
	Domain      string `json:"domain,omitempty"`
	ImageURL    string `json:"imageUrl,omitempty"`
	Verified    bool   `json:"verified,omitempty"`
}

func (a Attachment) Validate() error {
	if a.Kind != "job" && a.Kind != "link_preview" && a.Kind != "document" {
		return fmt.Errorf("unsupported attachment kind %q", a.Kind)
	}
	if strings.TrimSpace(a.Title) == "" || len([]rune(a.Title)) > 300 {
		return errors.New("attachment title must contain 1-300 characters")
	}
	for label, value := range map[string]string{
		"subtitle": a.Subtitle,
		"detail":   a.Detail,
		"footnote": a.Footnote,
		"domain":   a.Domain,
	} {
		if len([]rune(value)) > 300 {
			return fmt.Errorf("attachment %s cannot exceed 300 characters", label)
		}
	}
	if len([]rune(a.ActionLabel)) > 80 {
		return errors.New("attachment action label cannot exceed 80 characters")
	}
	target, err := url.Parse(a.URL)
	if err != nil || target.Scheme != "https" || target.Host == "" {
		return errors.New("attachment URL must use HTTPS")
	}
	if a.ImageURL != "" {
		image, err := url.Parse(a.ImageURL)
		if err != nil || image.Scheme != "https" || image.Host == "" {
			return errors.New("attachment image URL must use HTTPS")
		}
	}
	return nil
}

type Block struct {
	EvidenceKey      string           `json:"evidenceKey,omitempty"`
	Author           string           `json:"author"`
	AvatarURL        string           `json:"avatarUrl"`
	Text             string           `json:"text"`
	Permalink        string           `json:"permalink"`
	PublishedAt      *string          `json:"publishedAt"`
	PlatformID       string           `json:"platformId"`
	ContentKind      string           `json:"contentKind"`
	RelationshipType string           `json:"relationshipType"`
	ParentPermalink  string           `json:"parentPermalink"`
	QuotedPost       map[string]any   `json:"quotedPost"`
	DirectContext    []DirectContext  `json:"directContext,omitempty"`
	Engagement       map[string]any   `json:"engagement"`
	Presentation     map[string]any   `json:"presentation"`
	Attachments      []Attachment     `json:"attachments"`
	Media            []map[string]any `json:"media"`
	Links            []map[string]any `json:"links"`
	MediaRecovery    map[string]any   `json:"mediaRecovery"`
	CaptureQuality   map[string]any   `json:"captureQuality"`
	FeedPosition     int              `json:"feedPosition"`
}

type CandidateAssessment struct {
	EvidenceKey       string   `json:"evidenceKey"`
	TopicTags         []string `json:"topicTags"`
	TopicFacets       []string `json:"topicFacets"`
	ContentType       string   `json:"contentType"`
	Novelty           float64  `json:"novelty"`
	Urgency           float64  `json:"urgency"`
	Actionability     float64  `json:"actionability"`
	Materiality       float64  `json:"materiality"`
	EvidenceStrength  float64  `json:"evidenceStrength"`
	KnowledgeRelation string   `json:"knowledgeRelation"`
	Rationale         string   `json:"rationale"`
}

type ContentContinuityDecision struct {
	EvaluationPending bool   `json:"evaluationPending,omitempty"`
	EvidenceKey       string `json:"evidenceKey"`
	Status            string `json:"status"`
	Action            string `json:"action"`
	PreviousSeenAt    string `json:"previousSeenAt,omitempty"`
	ObservedAt        string `json:"observedAt"`
	Reason            string `json:"reason"`
}

type ReasonedItem struct {
	ID             string  `json:"id"`
	WhatChanged    string  `json:"whatChanged"`
	WhyItMatters   string  `json:"whyItMatters"`
	Source         Source  `json:"source"`
	SourceURL      string  `json:"sourceUrl,omitempty"`
	SourceURLKind  string  `json:"sourceUrlKind,omitempty"`
	EvidenceKey    string  `json:"evidenceKey"`
	EventKey       string  `json:"eventKey"`
	KnowledgeDelta string  `json:"knowledgeDelta"`
	Author         string  `json:"author"`
	PublishedAt    *string `json:"publishedAt"`
	Confidence     float64 `json:"confidence"`
	EvidenceState  string  `json:"evidenceState"`
}

type ReasoningResult struct {
	Summary                 string                `json:"summary"`
	Items                   []ReasonedItem        `json:"items"`
	CandidateAssessments    []CandidateAssessment `json:"candidateAssessments"`
	RepeatedClaimsCollapsed int                   `json:"repeatedClaimsCollapsed"`
	DeferredByBudget        int                   `json:"deferredByBudget"`
	Limitations             []string              `json:"limitations"`
}

type ReasoningTelemetry struct {
	ID                     string `json:"id"`
	RunID                  string `json:"runId"`
	Phase                  string `json:"phase"`
	Provider               string `json:"provider"`
	Model                  string `json:"model"`
	Effort                 string `json:"effort"`
	ModelDescriptorVersion string `json:"modelDescriptorVersion,omitempty"`
	ModelMaturity          string `json:"modelMaturity,omitempty"`
	DurationMS             int64  `json:"durationMs"`
	CallerLatencyMS        int64  `json:"callerLatencyMs,omitempty"`
	QueueWaitMS            int64  `json:"queueWaitMs,omitempty"`
	ProviderExecutionMS    int64  `json:"providerExecutionMs,omitempty"`
	ResponseTotalMS        int64  `json:"responseTotalMs,omitempty"`
	Status                 string `json:"status"`
	InputTokens            *int64 `json:"inputTokens"`
	CachedInputTokens      *int64 `json:"cachedInputTokens"`
	OutputTokens           *int64 `json:"outputTokens"`
	ReasoningOutputTokens  *int64 `json:"reasoningOutputTokens"`
	CreatedAt              string `json:"createdAt"`
}

type TimelineItem struct {
	SelectionReason  SelectionReason `json:"selectionReason,omitempty"`
	SelectedByReader bool            `json:"selectedByReader,omitempty"`
	// IDs are historical provenance; availability reports whether operational
	// detail can still be loaded, independently of this durable product row.
	OriginSessionAvailable bool                      `json:"originSessionAvailable"`
	OriginRunAvailable     bool                      `json:"originRunAvailable"`
	ID                     string                    `json:"id"`
	SessionID              string                    `json:"sessionId"`
	RunID                  string                    `json:"runId"`
	Source                 Source                    `json:"source"`
	EvidenceKey            string                    `json:"evidenceKey"`
	Rank                   int                       `json:"rank"`
	Item                   ReasonedItem              `json:"item"`
	Assessment             CandidateAssessment       `json:"assessment"`
	Evidence               *Block                    `json:"evidence,omitempty"`
	SemanticEvent          *TimelineSemanticEvent    `json:"semanticEvent,omitempty"`
	AIDetection            *TimelineAIDetection      `json:"aiDetection,omitempty"`
	Feedback               *Feedback                 `json:"feedback,omitempty"`
	PersonalMemory         *TimelineMemoryProjection `json:"personalMemory,omitempty"`
	Conversation           *TimelineConversation     `json:"conversation,omitempty"`
	Coverage               map[string]any            `json:"coverage"`
	CreatedAt              string                    `json:"createdAt"`
}

// TimelineConversation is a page-local projection of a captured reply edge.
// It contains no captured body or additional context payload.
type TimelineConversation struct {
	Kind             string `json:"kind"`
	TargetTimelineID string `json:"targetTimelineId,omitempty"`
	Status           string `json:"status"`
	Provenance       string `json:"provenance"`
}

// TimelineMemoryProjection is a deliberately small read projection. It lets
// the Timeline restore whether the user has kept a full copy without exposing
// memory ids, provenance, audit rows, or retained text through the Timeline
// response.
type TimelineMemoryProjection struct {
	RetentionTier MemoryTier `json:"retentionTier"`
	Saved         bool       `json:"saved"`
	PermanentKeep bool       `json:"permanentKeep"`
}

type AIAssessment struct {
	ID                 string   `json:"id"`
	TimelineID         string   `json:"timelineId"`
	SessionID          string   `json:"sessionId"`
	Stage              string   `json:"stage"`
	Status             string   `json:"status"`
	ConfidenceBand     string   `json:"confidenceBand"`
	EvidenceCodes      []string `json:"evidenceCodes"`
	AssessedObject     string   `json:"assessedObject"`
	SignalScope        string   `json:"signalScope"`
	Provider           string   `json:"provider"`
	DetectorVersion    string   `json:"detectorVersion"`
	ContentFingerprint string   `json:"contentFingerprint"`
	Rationale          string   `json:"rationale"`
	SupersedesID       string   `json:"supersedesId,omitempty"`
	CreatedAt          string   `json:"createdAt"`
	UndoneAt           *string  `json:"undoneAt,omitempty"`
}

func (a AIAssessment) Validate() error {
	if a.TimelineID == "" || a.SessionID == "" {
		return errors.New("AI assessment requires timelineId and sessionId")
	}
	if a.Stage != "fast" && a.Stage != "deep" {
		return fmt.Errorf("unsupported AI assessment stage %q", a.Stage)
	}
	validStatus := map[string]bool{
		"strong_signals":        true,
		"insufficient_evidence": true,
		"no_signal_detected":    true,
		"conflicting_evidence":  true,
	}
	if !validStatus[a.Status] {
		return fmt.Errorf("unsupported AI assessment status %q", a.Status)
	}
	if a.ConfidenceBand != "low" && a.ConfidenceBand != "medium" && a.ConfidenceBand != "high" {
		return fmt.Errorf("unsupported AI confidence band %q", a.ConfidenceBand)
	}
	if len(a.EvidenceCodes) > 3 {
		return errors.New("AI assessment evidenceCodes cannot exceed three entries")
	}
	if a.AssessedObject != "social_post" {
		return fmt.Errorf("unsupported AI assessed object %q", a.AssessedObject)
	}
	validScope := map[string]bool{
		"social_post": true, "quoted_post": true, "external_artifact": true,
		"attached_media": true, "none": true, "mixed": true,
	}
	if !validScope[a.SignalScope] {
		return fmt.Errorf("unsupported AI signal scope %q", a.SignalScope)
	}
	if a.Status == "strong_signals" && a.SignalScope != "social_post" {
		return errors.New("a strong social-post assessment requires social_post signal scope")
	}
	return nil
}

type AIFeedbackInput struct {
	Verdict     string `json:"verdict"`
	TargetType  string `json:"targetType"`
	SignalScope string `json:"signalScope"`
	Reason      string `json:"reason,omitempty"`
}

func (value AIFeedbackInput) Validate() error {
	if value.Verdict != "ai" && value.Verdict != "not_ai" && value.Verdict != "unsure" {
		return fmt.Errorf("unsupported AI feedback verdict %q", value.Verdict)
	}
	validTargets := map[string]string{
		"post": "social_post", "media": "attached_media",
		"quote": "quoted_post", "account": "author_account",
	}
	scope, ok := validTargets[value.TargetType]
	if !ok {
		return fmt.Errorf("unsupported AI feedback targetType %q", value.TargetType)
	}
	if value.SignalScope != scope {
		return fmt.Errorf("AI feedback targetType %q requires signalScope %q", value.TargetType, scope)
	}
	validReasons := map[string]bool{
		"": true, "author_disclosed_ai": true, "platform_label": true,
		"content_credentials": true, "account_identifies_as_agent": true,
		"repeated_automated_pattern": true, "signal_applies_to_another_object": true,
		"known_human_authored": true, "insufficient_evidence": true,
	}
	if !validReasons[value.Reason] {
		return fmt.Errorf("unsupported AI feedback reason %q", value.Reason)
	}
	return nil
}

type AIFeedbackEvent struct {
	ID           string `json:"id"`
	TimelineID   string `json:"timelineId"`
	SessionID    string `json:"sessionId"`
	Source       Source `json:"source"`
	TargetType   string `json:"targetType"`
	TargetKey    string `json:"targetKey"`
	Verdict      string `json:"verdict"`
	SignalScope  string `json:"signalScope"`
	Reason       string `json:"reason,omitempty"`
	SupersedesID string `json:"supersedesId,omitempty"`
	CreatedAt    string `json:"createdAt"`
}

type PersonalAIPolicy struct {
	Applied         bool   `json:"applied"`
	Source          string `json:"source,omitempty"`
	Verdict         string `json:"verdict,omitempty"`
	TargetType      string `json:"targetType,omitempty"`
	SignalScope     string `json:"signalScope,omitempty"`
	Reason          string `json:"reason,omitempty"`
	ReviewRequested bool   `json:"reviewRequested"`
	AccountRule     bool   `json:"accountRule"`
	FeedbackEventID string `json:"feedbackEventId,omitempty"`
	RequestedAt     string `json:"requestedAt,omitempty"`
}

type TimelineAIDetection struct {
	AssessmentID          string                 `json:"assessmentId"`
	Stage                 string                 `json:"stage"`
	Status                string                 `json:"status"`
	ConfidenceBand        string                 `json:"confidenceBand"`
	EvidenceCodes         []string               `json:"evidenceCodes"`
	AssessedObject        string                 `json:"assessedObject,omitempty"`
	SignalScope           string                 `json:"signalScope,omitempty"`
	BadgeLabel            string                 `json:"badgeLabel,omitempty"`
	Detail                string                 `json:"detail,omitempty"`
	RouteToSignals        bool                   `json:"routeToSignals"`
	HideEligible          bool                   `json:"hideEligible"`
	PendingDeep           bool                   `json:"pendingDeep"`
	DeepStatus            string                 `json:"deepStatus,omitempty"`
	HistoryCount          int                    `json:"historyCount"`
	Corrected             bool                   `json:"corrected"`
	UserOverride          bool                   `json:"userOverride"`
	CorrectionID          string                 `json:"correctionId,omitempty"`
	DetectorVersion       string                 `json:"detectorVersion,omitempty"`
	LatestAssessedAt      string                 `json:"latestAssessedAt,omitempty"`
	MediaSignals          []MediaAISignal        `json:"mediaSignals,omitempty"`
	PlatformSignals       []PlatformOriginSignal `json:"platformSignals,omitempty"`
	PendingMedia          bool                   `json:"pendingMedia"`
	DirectMediaProvenance bool                   `json:"directMediaProvenance"`
	DirectOriginEvidence  bool                   `json:"directOriginEvidence"`
	PersonalPolicy        *PersonalAIPolicy      `json:"personalPolicy,omitempty"`
	FeedbackHistoryCount  int                    `json:"feedbackHistoryCount"`
}

type PlatformOriginSignal struct {
	Kind      string `json:"kind"`
	Scope     string `json:"scope"`
	Authority string `json:"authority"`
	Label     string `json:"label"`
	Source    string `json:"source,omitempty"`
}

func PlatformOriginSignals(presentation map[string]any) []PlatformOriginSignal {
	raw, ok := presentation["originSignals"]
	if !ok {
		return nil
	}
	values, ok := raw.([]any)
	if !ok {
		if typed, valid := raw.([]map[string]any); valid {
			values = make([]any, 0, len(typed))
			for _, value := range typed {
				values = append(values, value)
			}
		} else {
			return nil
		}
	}
	result := make([]PlatformOriginSignal, 0, len(values))
	seen := map[string]bool{}
	for _, rawValue := range values {
		value, ok := rawValue.(map[string]any)
		if !ok {
			continue
		}
		signal := PlatformOriginSignal{
			Kind:      strings.TrimSpace(stringMapValue(value, "kind")),
			Scope:     strings.TrimSpace(stringMapValue(value, "scope")),
			Authority: strings.TrimSpace(stringMapValue(value, "authority")),
			Label:     strings.TrimSpace(stringMapValue(value, "label")),
			Source:    strings.TrimSpace(stringMapValue(value, "source")),
		}
		if signal.Authority != "platform" ||
			(signal.Kind != "platform_ai_label" && signal.Kind != "content_credentials") ||
			(signal.Scope != "social_post" && signal.Scope != "attached_media" && signal.Scope != "author_account") ||
			signal.Label == "" {
			continue
		}
		if len([]rune(signal.Label)) > 120 {
			signal.Label = string([]rune(signal.Label)[:120])
		}
		key := signal.Kind + "\x00" + signal.Scope + "\x00" + strings.ToLower(signal.Label)
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, signal)
		if len(result) == 8 {
			break
		}
	}
	return result
}

func stringMapValue(value map[string]any, key string) string {
	result, _ := value[key].(string)
	return result
}

type MediaProvenanceRuntime struct {
	Provider  string `json:"provider"`
	Version   string `json:"version"`
	Available bool   `json:"available"`
}

type MediaAISignal struct {
	MediaIndex      int      `json:"mediaIndex"`
	Origin          string   `json:"origin"`
	ManifestState   string   `json:"manifestState"`
	TrustState      string   `json:"trustState"`
	EvidenceCodes   []string `json:"evidenceCodes,omitempty"`
	Label           string   `json:"label"`
	Detail          string   `json:"detail"`
	VerifierVersion string   `json:"verifierVersion"`
	AssessedAt      string   `json:"assessedAt,omitempty"`
}

type MediaProvenanceAssessment struct {
	ID              string   `json:"id"`
	TimelineID      string   `json:"timelineId"`
	SessionID       string   `json:"sessionId"`
	Source          Source   `json:"source"`
	MediaIndex      int      `json:"mediaIndex"`
	MediaKind       string   `json:"mediaKind"`
	TargetURL       string   `json:"-"`
	TargetURLHash   string   `json:"targetUrlHash"`
	Status          string   `json:"status"`
	ManifestState   string   `json:"manifestState"`
	TrustState      string   `json:"trustState"`
	AIOrigin        string   `json:"aiOrigin"`
	EvidenceCodes   []string `json:"evidenceCodes"`
	AssetSHA256     string   `json:"assetSha256,omitempty"`
	Provider        string   `json:"provider"`
	VerifierVersion string   `json:"verifierVersion"`
	Rationale       string   `json:"rationale"`
	DurationMS      int64    `json:"durationMs"`
	Error           string   `json:"error,omitempty"`
	CreatedAt       string   `json:"createdAt"`
	StartedAt       string   `json:"startedAt,omitempty"`
	CompletedAt     string   `json:"completedAt,omitempty"`
}

func (a MediaProvenanceAssessment) Validate() error {
	if a.TimelineID == "" || a.SessionID == "" || a.Source == "" {
		return errors.New("media provenance assessment requires timeline, session, and source")
	}
	if a.MediaIndex < 0 || a.MediaKind != "image" || a.TargetURLHash == "" {
		return errors.New("media provenance assessment requires a bounded image identity")
	}
	validStatus := map[string]bool{"queued": true, "running": true, "completed": true, "failed": true, "cancelled": true}
	if !validStatus[a.Status] {
		return fmt.Errorf("unsupported media provenance status %q", a.Status)
	}
	validManifest := map[string]bool{"pending": true, "no_manifest": true, "valid": true, "invalid": true, "unsupported": true, "unavailable": true}
	if !validManifest[a.ManifestState] {
		return fmt.Errorf("unsupported media provenance manifest state %q", a.ManifestState)
	}
	validTrust := map[string]bool{"pending": true, "not_applicable": true, "not_evaluated": true, "trusted": true, "untrusted": true}
	if !validTrust[a.TrustState] {
		return fmt.Errorf("unsupported media provenance trust state %q", a.TrustState)
	}
	validOrigin := map[string]bool{"unknown": true, "none": true, "generated": true, "edited": true}
	if !validOrigin[a.AIOrigin] {
		return fmt.Errorf("unsupported media AI origin %q", a.AIOrigin)
	}
	if len(a.EvidenceCodes) > 8 {
		return errors.New("media provenance evidence cannot exceed eight entries")
	}
	return nil
}

type AIDetectionJob struct {
	ID                     string `json:"id"`
	SessionID              string `json:"sessionId"`
	Status                 string `json:"status"`
	Provider               string `json:"provider"`
	Model                  string `json:"model"`
	Effort                 string `json:"effort"`
	ModelDescriptorVersion string `json:"modelDescriptorVersion,omitempty"`
	ModelMaturity          string `json:"modelMaturity,omitempty"`
	CandidateCount         int    `json:"candidateCount"`
	DurationMS             int64  `json:"durationMs"`
	CallerLatencyMS        int64  `json:"callerLatencyMs,omitempty"`
	QueueWaitMS            int64  `json:"queueWaitMs,omitempty"`
	ProviderExecutionMS    int64  `json:"providerExecutionMs,omitempty"`
	ResponseTotalMS        int64  `json:"responseTotalMs,omitempty"`
	InputTokens            *int64 `json:"inputTokens,omitempty"`
	CachedInputTokens      *int64 `json:"cachedInputTokens,omitempty"`
	OutputTokens           *int64 `json:"outputTokens,omitempty"`
	ReasoningOutputTokens  *int64 `json:"reasoningOutputTokens,omitempty"`
	Error                  string `json:"error,omitempty"`
	CreatedAt              string `json:"createdAt"`
	StartedAt              string `json:"startedAt,omitempty"`
	CompletedAt            string `json:"completedAt,omitempty"`
}

type DeepAIAssessment struct {
	Status         string   `json:"status"`
	ConfidenceBand string   `json:"confidenceBand"`
	EvidenceCodes  []string `json:"evidenceCodes"`
	AssessedObject string   `json:"assessedObject"`
	SignalScope    string   `json:"signalScope"`
	Rationale      string   `json:"rationale"`
}

type DeepAIResult struct {
	Assessments []DeepAIAssessment `json:"assessments"`
}

type SemanticEvent struct {
	ID             string               `json:"id"`
	CanonicalClaim string               `json:"canonicalClaim"`
	Actor          string               `json:"actor"`
	Action         string               `json:"action"`
	Object         string               `json:"object"`
	EventKind      string               `json:"eventKind"`
	EventStart     *string              `json:"eventStart"`
	EventEnd       *string              `json:"eventEnd"`
	Aliases        []string             `json:"aliases"`
	KnownDeltas    []SemanticEventDelta `json:"knownDeltas,omitempty"`
	ReportCount    int                  `json:"reportCount"`
	FirstSeenAt    string               `json:"firstSeenAt"`
	LastSeenAt     string               `json:"lastSeenAt"`
}

type SemanticEventDelta struct {
	ID          string  `json:"id"`
	EventID     string  `json:"eventId"`
	Claim       string  `json:"claim"`
	Kind        string  `json:"kind"`
	Source      Source  `json:"source"`
	EvidenceKey string  `json:"evidenceKey"`
	Confidence  float64 `json:"confidence"`
	FirstSeenAt string  `json:"firstSeenAt"`
	LastSeenAt  string  `json:"lastSeenAt"`
}

type SemanticCandidate struct {
	Alias       string       `json:"alias"`
	TimelineID  string       `json:"timelineId"`
	SessionID   string       `json:"sessionId"`
	RunID       string       `json:"runId"`
	EvidenceKey string       `json:"evidenceKey"`
	Source      Source       `json:"source"`
	Author      string       `json:"author"`
	PublishedAt *string      `json:"publishedAt"`
	Text        string       `json:"text"`
	WhatChanged string       `json:"whatChanged"`
	EventKey    string       `json:"eventKey"`
	TopicTags   []string     `json:"topicTags"`
	Item        ReasonedItem `json:"-"`
}

type SemanticDecision struct {
	CandidateAlias string        `json:"candidateAlias"`
	Relation       string        `json:"relation"`
	TargetAlias    *string       `json:"targetAlias"`
	Confidence     float64       `json:"confidence"`
	Reason         string        `json:"reason"`
	Event          SemanticEvent `json:"event"`
}

type SemanticResolution struct {
	Decisions []SemanticDecision `json:"decisions"`
}

type ResolvedSemanticReport struct {
	Candidate  SemanticCandidate `json:"candidate"`
	Event      SemanticEvent     `json:"event"`
	Relation   string            `json:"relation"`
	Confidence float64           `json:"confidence"`
	Reason     string            `json:"reason"`
	Corrected  bool              `json:"corrected"`
}

const UnresolvedOverlapReason = "Event overlap could not be verified."

type TimelineSemanticEvent struct {
	Unresolved     bool    `json:"unresolved,omitempty"`
	EventID        string  `json:"eventId"`
	CanonicalClaim string  `json:"canonicalClaim"`
	Relation       string  `json:"relation"`
	Confidence     float64 `json:"confidence"`
	Reason         string  `json:"reason"`
	ReportCount    int     `json:"reportCount"`
	Corrected      bool    `json:"corrected"`
	CorrectionID   string  `json:"correctionId,omitempty"`
}

type EventResolutionSummary struct {
	SessionID              string                 `json:"sessionId"`
	Status                 string                 `json:"status"`
	Provider               string                 `json:"provider"`
	Model                  string                 `json:"model"`
	Effort                 string                 `json:"effort"`
	ModelDescriptorVersion string                 `json:"modelDescriptorVersion,omitempty"`
	ModelMaturity          string                 `json:"modelMaturity,omitempty"`
	CandidateCount         int                    `json:"candidateCount"`
	HistoricalEventCount   int                    `json:"historicalEventCount"`
	ShortlistCount         int                    `json:"shortlistCount"`
	UniqueItems            int                    `json:"uniqueItems"`
	DuplicateReports       int                    `json:"duplicateReports"`
	UserSplitCorrections   int                    `json:"userSplitCorrections"`
	UserMergeCorrections   int                    `json:"userMergeCorrections"`
	ResolverInvoked        bool                   `json:"resolverInvoked"`
	TriggerReason          string                 `json:"triggerReason"`
	StrongestOverlap       int                    `json:"strongestOverlap"`
	TriggerTokens          []string               `json:"triggerTokens"`
	SignalReceipt          *SemanticSignalReceipt `json:"signalReceipt,omitempty"`
	DurationMS             int64                  `json:"durationMs"`
	CallerLatencyMS        int64                  `json:"callerLatencyMs,omitempty"`
	QueueWaitMS            int64                  `json:"queueWaitMs,omitempty"`
	ProviderExecutionMS    int64                  `json:"providerExecutionMs,omitempty"`
	ResponseTotalMS        int64                  `json:"responseTotalMs,omitempty"`
	Usage                  ModelUsage             `json:"usage"`
	Error                  *Failure               `json:"error,omitempty"`
	CreatedAt              string                 `json:"createdAt"`
}

// SemanticSignalReceipt contains only bounded aggregate signals computed at
// shortlist construction time. It intentionally has no token strings, names,
// event keys, URLs, claims, excerpts, aliases, or prompt fragments.
type SemanticSignalReceipt struct {
	Version                                string `json:"version"`
	CandidateCount                         int    `json:"candidateCount"`
	ShortlistedEventCount                  int    `json:"shortlistedEventCount"`
	TopOverlap                             int    `json:"topOverlap"`
	TriggerTokenTotal                      int    `json:"triggerTokenTotal"`
	TriggerRareTokenCount                  int    `json:"triggerRareTokenCount"`
	TriggerCommonTokenCount                int    `json:"triggerCommonTokenCount"`
	TriggerUnknownTokenCount               int    `json:"triggerUnknownTokenCount"`
	CandidateActorOverlapCount             int    `json:"candidateActorOverlapCount"`
	CandidateActorUnavailableCount         int    `json:"candidateActorUnavailableCount"`
	CandidateObjectOverlapCount            int    `json:"candidateObjectOverlapCount"`
	CandidateObjectUnavailableCount        int    `json:"candidateObjectUnavailableCount"`
	CandidateTimeWithin24HoursCount        int    `json:"candidateTimeWithin24HoursCount"`
	CandidateTimeWithin7DaysCount          int    `json:"candidateTimeWithin7DaysCount"`
	CandidateTimeBeyond7DaysCount          int    `json:"candidateTimeBeyond7DaysCount"`
	CandidateTimeUnavailableCount          int    `json:"candidateTimeUnavailableCount"`
	CandidateExactEventKeyMatchCount       int    `json:"candidateExactEventKeyMatchCount"`
	CandidateExactEventKeyUnavailableCount int    `json:"candidateExactEventKeyUnavailableCount"`
}

type EventSuggestion struct {
	EventID        string `json:"eventId"`
	CanonicalClaim string `json:"canonicalClaim"`
	Actor          string `json:"actor"`
	Object         string `json:"object"`
	ReportCount    int    `json:"reportCount"`
	LastSeenAt     string `json:"lastSeenAt"`
}

type EventCorrection struct {
	ID          string  `json:"id"`
	TimelineID  string  `json:"timelineId"`
	Action      string  `json:"action"`
	FromEventID string  `json:"fromEventId"`
	ToEventID   string  `json:"toEventId"`
	ToRelation  string  `json:"toRelation"`
	CreatedAt   string  `json:"createdAt"`
	UndoneAt    *string `json:"undoneAt,omitempty"`
}

type RetentionResult struct {
	StoragePressure bool                  `json:"storagePressure"`
	RemovedSessions int                   `json:"removedSessions"`
	RemovedEvents   int                   `json:"removedEvents"`
	DatabaseBytes   int64                 `json:"databaseBytes"`
	LimitBytes      int64                 `json:"limitBytes"`
	Timeline        TimelineStorageStatus `json:"timeline"`
}

type TimelineRetentionPolicy struct {
	ProtectionDays    int   `json:"protectionDays"`
	RoutineExpiryDays int   `json:"routineExpiryDays"`
	MaxItems          int   `json:"maxItems"`
	MaxLogicalBytes   int64 `json:"maxLogicalBytes"`
}

// TimelineStorageStatus is aggregate-only. It never exposes card ids or
// content. Totals describe the remaining projection; removed counts describe this operation.
type TimelineStorageStatus struct {
	ProcessingProtectedItems int                     `json:"processingProtectedItems"`
	RemovedItems             int                     `json:"removedItems"`
	RemovedBytes             int64                   `json:"removedBytes"`
	Mode                     string                  `json:"mode"`
	EvaluatedAt              string                  `json:"evaluatedAt"`
	ReceiptID                string                  `json:"receiptId,omitempty"`
	Policy                   TimelineRetentionPolicy `json:"policy"`
	DatabaseEffectiveBytes   int64                   `json:"databaseEffectiveBytes"`
	DatabaseAllocatedBytes   int64                   `json:"databaseAllocatedBytes"`
	TotalItems               int                     `json:"totalItems"`
	LogicalBytes             int64                   `json:"logicalBytes"`
	ProtectedItems           int                     `json:"protectedItems"`
	EligibleItems            int                     `json:"eligibleItems"`
	RoutineExpiredItems      int                     `json:"routineExpiredItems"`
	HiddenItems              int                     `json:"hiddenItems"`
	MissingPresentationItems int                     `json:"missingPresentationItems"`
	OverItemLimit            bool                    `json:"overItemLimit"`
	OverByteLimit            bool                    `json:"overByteLimit"`
	ReclaimableItems         int                     `json:"reclaimableItems"`
	ReclaimableBytes         int64                   `json:"reclaimableBytes"`
	WouldRemoveItems         int                     `json:"wouldRemoveItems"`
	WouldRemoveBytes         int64                   `json:"wouldRemoveBytes"`
	NeedsAttention           bool                    `json:"needsAttention"`
}

type Feedback struct {
	ID          string  `json:"id"`
	TimelineID  string  `json:"timelineId"`
	SessionID   string  `json:"sessionId"`
	RunID       string  `json:"runId"`
	EvidenceKey string  `json:"evidenceKey"`
	Direction   string  `json:"direction"`
	Reason      *string `json:"reason"`
	Origin      string  `json:"origin,omitempty"`
	CreatedAt   string  `json:"createdAt"`
}

type CalibrationCandidate struct {
	RunID        string              `json:"runId"`
	EvidenceKey  string              `json:"evidenceKey"`
	Source       Source              `json:"source"`
	FeedPosition int                 `json:"feedPosition"`
	Author       string              `json:"author"`
	AvatarURL    string              `json:"avatarUrl"`
	Text         string              `json:"text"`
	SourceURL    string              `json:"sourceUrl"`
	PublishedAt  *string             `json:"publishedAt"`
	ContentKind  string              `json:"contentKind"`
	QuotedPost   map[string]any      `json:"quotedPost"`
	Engagement   map[string]any      `json:"engagement"`
	Presentation map[string]any      `json:"presentation"`
	Attachments  []Attachment        `json:"attachments"`
	Media        []map[string]any    `json:"media"`
	Links        []map[string]any    `json:"links"`
	Assessment   CandidateAssessment `json:"assessment"`
}

type CalibrationSample struct {
	Ordinal     int                  `json:"ordinal"`
	RunID       string               `json:"runId"`
	EvidenceKey string               `json:"evidenceKey"`
	Source      Source               `json:"source"`
	Candidate   CalibrationCandidate `json:"candidate"`
	Label       *string              `json:"label"`
	IssueCode   *string              `json:"issueCode"`
	LabeledAt   *string              `json:"labeledAt"`
}

type CalibrationSnapshot struct {
	Version              int            `json:"version"`
	Origin               string         `json:"origin"`
	CalibrationSessionID string         `json:"calibrationSessionId"`
	CreatedAt            string         `json:"createdAt"`
	Labels               map[string]int `json:"labels"`
	Sources              []Source       `json:"sources"`
	LiveInfluence        bool           `json:"liveInfluence"`
	ActivationState      string         `json:"activationState"`
}

type CalibrationSession struct {
	ID               string               `json:"id"`
	UnifiedSessionID string               `json:"unifiedSessionId"`
	TriggerKind      string               `json:"triggerKind"`
	Status           string               `json:"status"`
	MaxItems         int                  `json:"maxItems"`
	SampleCount      int                  `json:"sampleCount"`
	ResolvedCount    int                  `json:"resolvedCount"`
	CurrentOrdinal   *int                 `json:"currentOrdinal"`
	CreatedAt        string               `json:"createdAt"`
	UpdatedAt        string               `json:"updatedAt"`
	CompletedAt      *string              `json:"completedAt"`
	Samples          []CalibrationSample  `json:"samples"`
	Snapshot         *CalibrationSnapshot `json:"snapshot"`
	LiveInfluence    bool                 `json:"liveInfluence"`
}

type CalibrationDecision struct {
	Label     *string `json:"label"`
	IssueCode *string `json:"issueCode"`
}

func (d CalibrationDecision) Validate() error {
	labels := map[string]bool{"more_like_this": true, "neutral": true, "less_like_this": true}
	issues := map[string]bool{"capture_incomplete": true, "wrong_source": true, "duplicate": true, "formatting": true}
	if d.Label != nil && d.IssueCode == nil && labels[*d.Label] {
		return nil
	}
	if d.IssueCode != nil && d.Label == nil && issues[*d.IssueCode] {
		return nil
	}
	return errors.New("calibration decision requires More, Neutral, Less, or a supported capture issue")
}

type CalibrationOverview struct {
	FirstRunStatus string              `json:"firstRunStatus"`
	Active         *CalibrationSession `json:"active"`
	Enabled        bool                `json:"enabled"`
	TriggerPolicy  string              `json:"triggerPolicy"`
	BatchSize      int                 `json:"batchSize"`
	LiveInfluence  bool                `json:"liveInfluence"`
}

func (f Feedback) Validate() error {
	if f.Direction != "more" && f.Direction != "less" {
		return errors.New("direction must be more or less")
	}
	if f.Direction == "more" && f.Reason == nil {
		return nil
	}
	if f.Direction == "more" {
		return errors.New("More like this does not accept a reason")
	}
	if f.Reason == nil || *f.Reason != "not_interested" {
		return errors.New("Less like this requires the not_interested reason")
	}
	return nil
}

func NewID(prefix string) string {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		panic(fmt.Sprintf("secure random ID: %v", err))
	}
	return prefix + "_" + hex.EncodeToString(value[:])
}

func Now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

// DiagnosticsExport is a comprehensive diagnostic bundle for troubleshooting.
type DiagnosticsExport struct {
	Metadata    DiagnosticsMetadata  `json:"metadata"`
	Config      RedactedConfig       `json:"config"`
	Sessions    []SessionExport      `json:"sessions"`
	ModelUsage  ModelUsageExport     `json:"modelUsage"`
	Reasoning   []ReasoningTelemetry `json:"reasoning"`
	Bridge      BridgeStatus         `json:"bridge"`
	Errors      []ErrorEvent         `json:"errors"`
	GeneratedAt string               `json:"generatedAt"`
}

type DiagnosticsMetadata struct {
	Version       string    `json:"version"`
	InstanceEpoch string    `json:"instanceEpoch"`
	TimeRange     TimeRange `json:"timeRange"`
	PIIRedacted   bool      `json:"piiRedacted"`
	SessionID     string    `json:"sessionId,omitempty"`
}

type TimeRange struct {
	Since string `json:"since,omitempty"`
	Until string `json:"until,omitempty"`
}

type RedactedConfig struct {
	ReasoningProvider       string                 `json:"reasoningProvider"`
	ReasoningProcesses      []ReasoningProcessInfo `json:"reasoningProcesses"`
	ActiveSources           []Source               `json:"activeSources"`
	TimelineCapacity        int                    `json:"timelineCapacity"`
	AutoUpdateEnabled       bool                   `json:"autoUpdateEnabled"`
	AutoUpdateMode          string                 `json:"autoUpdateMode"`
	LoadProfile             string                 `json:"loadProfile"`
	AIDetectionEnabled      bool                   `json:"aiDetectionEnabled"`
	ResurfaceMode           string                 `json:"resurfaceMode"`
	BridgeContractVersion   string                 `json:"bridgeContractVersion"`
	DatabaseSchemaVersion   int                    `json:"databaseSchemaVersion"`
	ReasoningExecutablePath string                 `json:"reasoningExecutablePath"`
}

type ReasoningProcessInfo struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	Effort    string `json:"effort"`
	Execution string `json:"execution"`
	ProfileID string `json:"profileId"`
}

type SessionExport struct {
	ID            string         `json:"id"`
	Intent        string         `json:"intent"`
	Status        string         `json:"status"`
	CreatedAt     string         `json:"createdAt"`
	CompletedAt   *string        `json:"completedAt,omitempty"`
	Runs          []RunExport    `json:"runs"`
	Coverage      map[string]any `json:"coverage"`
	PipelineStage string         `json:"pipelineStage"`
}

type RunExport struct {
	ID            string              `json:"id"`
	Source        Source              `json:"source"`
	Status        string              `json:"status"`
	Stage         string              `json:"stage"`
	Provider      string              `json:"provider"`
	Model         string              `json:"model"`
	Effort        string              `json:"effort"`
	ElapsedMillis int64               `json:"elapsedMillis"`
	Error         *RunError           `json:"error,omitempty"`
	Telemetry     *ReasoningTelemetry `json:"telemetry,omitempty"`
}

type RunError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Stage   string `json:"stage"`
}

type ModelUsageExport struct {
	WindowDays      int                  `json:"windowDays"`
	SessionCount    int                  `json:"sessionCount"`
	GeneratedAt     string               `json:"generatedAt"`
	Status          string               `json:"status"`
	AggregateTokens TokenUsage           `json:"aggregateTokens"`
	Categories      []ModelUsageCategory `json:"categories"`
}

type TokenUsage struct {
	InputTokens           int64 `json:"inputTokens"`
	CachedInputTokens     int64 `json:"cachedInputTokens"`
	OutputTokens          int64 `json:"outputTokens"`
	ReasoningOutputTokens int64 `json:"reasoningOutputTokens"`
}

type BridgeStatus struct {
	State              string   `json:"state"`
	Compatible         bool     `json:"compatible"`
	Reasons            []string `json:"reasons"`
	Warnings           []string `json:"warnings"`
	Expected           string   `json:"expected"`
	Actual             string   `json:"actual"`
	NegotiatedProtocol string   `json:"negotiatedProtocol"`
}

type ErrorEvent struct {
	Timestamp string `json:"timestamp"`
	Source    string `json:"source"`
	Code      string `json:"code"`
	Message   string `json:"message"`
	Context   string `json:"context,omitempty"`
}

func ValidateIntent(value string) error {
	value = strings.TrimSpace(value)
	if len(value) < 1 || len(value) > 500 {
		return errors.New("intent must contain 1 to 500 characters")
	}
	return nil
}
