// Package personalmemory normalizes Personal Memory inputs before persistence.
package personalmemory

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

const (
	MaxTitleRunes      = 300
	MaxSummaryRunes    = 4000
	MaxAuthorRunes     = 300
	MaxReasonRunes     = 500
	MaxIdentityRunes   = 2000
	MaxTagRunes        = 120
	MaxTagCount        = 32
	MaxMediaReferences = 16
	MaxMediaFieldRunes = 300
	MaxMediaURLRunes   = 2048
)

type NormalizedInput struct {
	ID             string
	Identity       domain.MemoryIdentity
	Title          string
	Summary        string
	Author         string
	PublishedAt    *string
	Tags           []string
	Facets         []string
	Media          []domain.MemoryMediaReference
	TagsProvided   bool
	FacetsProvided bool
	MediaProvided  bool
	Reason         string
	Provenance     []domain.MemoryProvenance
}

func NormalizeInput(input domain.MemoryItemInput) (NormalizedInput, error) {
	identity := MergeIdentity(input.Identity, domain.MemoryIdentity{
		Source:               input.Source,
		CanonicalEvidenceKey: input.CanonicalEvidenceKey,
		CanonicalPermalink:   input.CanonicalPermalink,
		CanonicalURL:         input.CanonicalURL,
		CanonicalPlatformID:  input.CanonicalPlatformID,
		ContentFingerprint:   input.ContentFingerprint,
	})
	if identity.Source == "" || !identity.Source.Valid() {
		return NormalizedInput{}, fmt.Errorf("memory identity requires a supported source")
	}
	identity.CanonicalEvidenceKey = strings.TrimSpace(identity.CanonicalEvidenceKey)
	identity.CanonicalPermalink = strings.TrimSpace(identity.CanonicalPermalink)
	if identity.CanonicalPermalink == "" {
		identity.CanonicalPermalink = strings.TrimSpace(identity.CanonicalURL)
	}
	if identity.CanonicalPermalink != "" {
		canonical, ok := domain.CanonicalSourceURL(identity.Source, identity.CanonicalPermalink)
		if !ok {
			return NormalizedInput{}, fmt.Errorf("memory canonical permalink is not a valid %s native URL", identity.Source)
		}
		identity.CanonicalPermalink = canonical
	}
	identity.CanonicalPlatformID = domain.NormalizeNativeIdentity(identity.Source, identity.CanonicalPlatformID)
	if identity.CanonicalPlatformID == "" && identity.CanonicalPermalink != "" {
		identity.CanonicalPlatformID = domain.NativeIdentityFromPermalink(identity.Source, identity.CanonicalPermalink)
	}
	identity.ContentFingerprint = strings.TrimSpace(identity.ContentFingerprint)
	if identity.CanonicalEvidenceKey == "" && identity.CanonicalPermalink == "" && identity.CanonicalPlatformID == "" && identity.ContentFingerprint == "" {
		return NormalizedInput{}, errors.New("memory identity requires an evidence key, permalink, platform id, or content fingerprint")
	}
	for name, value := range map[string]string{
		"canonical evidence key": identity.CanonicalEvidenceKey,
		"canonical permalink":    identity.CanonicalPermalink,
		"canonical platform id":  identity.CanonicalPlatformID,
		"content fingerprint":    identity.ContentFingerprint,
	} {
		if len([]rune(value)) > MaxIdentityRunes {
			return NormalizedInput{}, fmt.Errorf("memory %s cannot exceed %d characters", name, MaxIdentityRunes)
		}
	}

	tags, err := normalizeLabels(input.Tags, "tags")
	if err != nil {
		return NormalizedInput{}, err
	}
	facets, err := normalizeLabels(input.Facets, "facets")
	if err != nil {
		return NormalizedInput{}, err
	}
	media, err := NormalizeMedia(input.Media)
	if err != nil {
		return NormalizedInput{}, err
	}
	if len([]rune(input.Title)) > MaxTitleRunes {
		return NormalizedInput{}, fmt.Errorf("memory title cannot exceed %d characters", MaxTitleRunes)
	}
	if len([]rune(input.Summary)) > MaxSummaryRunes {
		return NormalizedInput{}, fmt.Errorf("memory summary cannot exceed %d characters", MaxSummaryRunes)
	}
	if len([]rune(input.Author)) > MaxAuthorRunes {
		return NormalizedInput{}, fmt.Errorf("memory author cannot exceed %d characters", MaxAuthorRunes)
	}
	if len([]rune(input.Reason)) > MaxReasonRunes {
		return NormalizedInput{}, fmt.Errorf("memory reason cannot exceed %d characters", MaxReasonRunes)
	}
	var publishedAt *string
	if input.PublishedAt != nil && strings.TrimSpace(*input.PublishedAt) != "" {
		value := strings.TrimSpace(*input.PublishedAt)
		if len([]rune(value)) > 100 {
			return NormalizedInput{}, errors.New("memory publishedAt cannot exceed 100 characters")
		}
		publishedAt = &value
	}
	return NormalizedInput{
		ID: input.ID, Identity: identity,
		Title: strings.TrimSpace(input.Title), Summary: strings.TrimSpace(input.Summary),
		Author: strings.TrimSpace(input.Author), PublishedAt: publishedAt,
		Tags: tags, Facets: facets, Media: media,
		TagsProvided: input.Tags != nil, FacetsProvided: input.Facets != nil, MediaProvided: input.Media != nil,
		Reason: strings.TrimSpace(input.Reason), Provenance: input.Provenance,
	}, nil
}

func MergeIdentity(primary, fallback domain.MemoryIdentity) domain.MemoryIdentity {
	result := primary
	if result.Source == "" {
		result.Source = fallback.Source
	}
	if result.CanonicalEvidenceKey == "" {
		result.CanonicalEvidenceKey = fallback.CanonicalEvidenceKey
	}
	if result.CanonicalPermalink == "" {
		result.CanonicalPermalink = fallback.CanonicalPermalink
	}
	if result.CanonicalURL == "" {
		result.CanonicalURL = fallback.CanonicalURL
	}
	if result.CanonicalPlatformID == "" {
		result.CanonicalPlatformID = fallback.CanonicalPlatformID
	}
	if result.ContentFingerprint == "" {
		result.ContentFingerprint = fallback.ContentFingerprint
	}
	return result
}

func normalizeLabels(values []string, label string) ([]string, error) {
	if values == nil {
		return nil, nil
	}
	if len(values) > MaxTagCount {
		return nil, fmt.Errorf("memory %s cannot contain more than %d values", label, MaxTagCount)
	}
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, raw := range values {
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}
		if len([]rune(value)) > MaxTagRunes {
			return nil, fmt.Errorf("memory %s value cannot exceed %d characters", label, MaxTagRunes)
		}
		key := strings.ToLower(value)
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, value)
	}
	return result, nil
}

func NormalizeMedia(values []domain.MemoryMediaReference) ([]domain.MemoryMediaReference, error) {
	if len(values) > MaxMediaReferences {
		return nil, fmt.Errorf("memory media metadata cannot contain more than %d references", MaxMediaReferences)
	}
	result := make([]domain.MemoryMediaReference, 0, len(values))
	for _, value := range values {
		value.Kind = strings.TrimSpace(value.Kind)
		value.URL = strings.TrimSpace(value.URL)
		value.Title = strings.TrimSpace(value.Title)
		value.AltText = strings.TrimSpace(value.AltText)
		if value.Kind == "" {
			return nil, errors.New("memory media metadata kind is required")
		}
		if len([]rune(value.Kind)) > MaxMediaFieldRunes || len([]rune(value.Title)) > MaxMediaFieldRunes || len([]rune(value.AltText)) > MaxMediaFieldRunes {
			return nil, fmt.Errorf("memory media metadata fields cannot exceed %d characters", MaxMediaFieldRunes)
		}
		if len([]rune(value.URL)) > MaxMediaURLRunes {
			return nil, fmt.Errorf("memory media URL cannot exceed %d characters", MaxMediaURLRunes)
		}
		if value.URL != "" {
			parsed, err := url.Parse(value.URL)
			if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
				return nil, errors.New("memory media URL must be an HTTPS metadata reference")
			}
		}
		result = append(result, value)
	}
	return result, nil
}
