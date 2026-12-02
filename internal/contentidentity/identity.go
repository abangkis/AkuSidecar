package contentidentity

import (
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

const FallbackWindow = 30 * time.Minute

type Metadata struct {
	ContentKind string
	PublishedAt string
}

type Native struct {
	PlatformID string
	Permalink  string
	conflicted bool
}

func NativeFromBlock(source domain.Source, block domain.Block) Native {
	result := Native{
		PlatformID: domain.NormalizeNativeIdentity(source, block.PlatformID),
	}
	if permalink, ok := domain.CanonicalSourceURL(source, block.Permalink); ok {
		result.Permalink = permalink
		if derived := domain.NativeIdentityFromPermalink(source, permalink); derived != "" {
			if result.PlatformID != "" && result.PlatformID != derived {
				result.conflicted = true
			} else {
				result.PlatformID = derived
			}
		}
	}
	return result
}

func (value Native) Empty() bool {
	return value.PlatformID == "" && value.Permalink == ""
}

type Relation string

const (
	MissingIdentity Relation = "empty"
	Conflict        Relation = "conflict"
	Match           Relation = "match"
	Incomparable    Relation = "incomparable"
)

func Compare(previous, current Native) Relation {
	if previous.conflicted || current.conflicted {
		return Conflict
	}
	if previous.Empty() || current.Empty() {
		return MissingIdentity
	}
	if previous.PlatformID != "" && current.PlatformID != "" {
		if previous.PlatformID != current.PlatformID {
			return Conflict
		}
		// A source-proven platform identity outranks harmless permalink
		// spelling differences such as trailing slashes or tracking queries.
		return Match
	}
	if previous.Permalink != "" && current.Permalink != "" {
		if previous.Permalink != current.Permalink {
			return Conflict
		}
		return Match
	}
	return Incomparable
}

func MergeNative(previous, current Native) Native {
	result := previous
	result.conflicted = result.conflicted || current.conflicted
	if result.PlatformID == "" {
		result.PlatformID = current.PlatformID
	}
	if result.Permalink == "" {
		result.Permalink = current.Permalink
	}
	return result
}

func MetadataFromBlock(block domain.Block) Metadata {
	result := Metadata{
		ContentKind: strings.ToLower(strings.TrimSpace(block.ContentKind)),
	}
	estimated, _ := block.Presentation["timestampEstimated"].(bool)
	if block.PublishedAt != nil && !estimated {
		result.PublishedAt = normalizeContentIdentityTimestamp(*block.PublishedAt)
	}
	return result
}

func normalizeContentIdentityTimestamp(value string) string {
	value = strings.TrimSpace(value)
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed.UTC().Format(time.RFC3339Nano)
	}
	return value
}

func MergeMetadata(previous, current Metadata) (Metadata, bool) {
	result := previous
	conflict := false
	if result.ContentKind == "" {
		result.ContentKind = current.ContentKind
	} else if current.ContentKind != "" && result.ContentKind != current.ContentKind {
		conflict = true
	}
	if result.PublishedAt == "" {
		result.PublishedAt = current.PublishedAt
	} else if current.PublishedAt != "" && result.PublishedAt != current.PublishedAt {
		conflict = true
	}
	return result, conflict
}

func MetadataCompatible(previous, current Metadata, firstSeenAt, observedAt string) bool {
	if previous.ContentKind != "" && current.ContentKind != "" && previous.ContentKind != current.ContentKind {
		return false
	}
	if previous.PublishedAt != "" && current.PublishedAt != "" {
		return previous.PublishedAt == current.PublishedAt
	}
	firstSeen, firstErr := time.Parse(time.RFC3339Nano, firstSeenAt)
	observed, observedErr := time.Parse(time.RFC3339Nano, observedAt)
	if firstErr != nil || observedErr != nil {
		return false
	}
	return !observed.Before(firstSeen) && observed.Sub(firstSeen) <= FallbackWindow
}
