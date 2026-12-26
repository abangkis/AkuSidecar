package store

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"regexp"
	"strings"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// A reference identifies a binding, never a signed URL or a position. Rebuild
// it from persisted evidence on every read. A reference alone grants no access.
func videoRef(item string, source domain.Source, role, owner, asset string) string {
	digest := sha256.Sum256([]byte(strings.Join([]string{"video-v1", item, string(source), role, owner, asset}, "\x00")))
	return "va1_" + hex.EncodeToString(digest[:16])
}

var igBinding = regexp.MustCompile(`^ig1:([A-Za-z0-9_-]{3,80}):([1-9][0-9]{0,29}):([1-9][0-9]{0,29}):([1-9][0-9]{0,29})$`)

func videoOwner(source domain.Source, b domain.Block) string {
	owner := directPostIdentity(source, b.Permalink)
	if owner == "" {
		return ""
	}
	switch source {
	case domain.SourceX:
		id, err := authoritativeXCandidateID(b, b.EvidenceKey, b.Permalink)
		if err != nil || id != "x:status:"+owner {
			return ""
		}
		return id
	case domain.SourceFacebook:
		// Older video cards use facebook:video:<id>. Compare the ID with
		// the post route but keep the existing owner key for stored jobs.
		id := strings.Replace(b.PlatformID, "facebook:video:", "facebook:post:", 1)
		if strings.HasPrefix(id, "facebook:post:") && domain.ReplyPostIdentity(source, id, b.Permalink) == "" {
			return ""
		}
	case domain.SourceLinkedIn:
		if b.PlatformID != "" && strings.HasPrefix(owner, "linkedin:") && domain.NormalizeNativeIdentity(source, b.PlatformID) != owner {
			return ""
		}
	case domain.SourceInstagram:
		if b.PlatformID != "" && domain.NormalizeNativeIdentity(source, b.PlatformID) != owner {
			return ""
		}
	}
	return owner
}

func videoEntry(m map[string]any) bool { return m["kind"] == "video" || m["kind"] == "video_poster" }

func videoCount(b domain.Block) int {
	n := 0
	for _, m := range b.Media {
		if videoEntry(m) {
			n++
		}
	}
	return n
}

// The binding contains the case-sensitive shortcode, account, parent and
// child IDs. All bound siblings must agree on the parent. Never promote
// malformed or duplicate claims to legacy single-video evidence.
func instagramBindings(b domain.Block, owner string) (map[int]string, bool) {
	ids := map[int]string{}
	seen := map[string]bool{}
	parent := ""
	for i, m := range b.Media {
		raw, present := m["videoBinding"]
		if !present {
			continue
		}
		key, _ := raw.(string)
		parts := igBinding.FindStringSubmatch(key)
		if parts == nil || !videoEntry(m) || !strings.HasSuffix(owner, ":"+parts[1]) || seen[key] {
			return nil, false
		}
		claim := parts[2] + ":" + parts[3]
		if parent != "" && parent != claim {
			return nil, false
		}
		parent = claim
		ids[i] = key
		seen[key] = true
	}
	return ids, true
}

// Only the first captured alternative is in contract. Recheck ownership
// against the displayed poster after JSON round trips and before recovery.
func xAlternateMaster(m map[string]any) string {
	var raw string
	switch variants := m["playbackAlternatives"].(type) {
	case []string:
		if len(variants) == 1 {
			raw = variants[0]
		}
	case []any:
		if len(variants) == 1 {
			raw, _ = variants[0].(string)
		}
	}
	if raw == "" || raw == stringValue(m, "playbackUrl") || !timelineQuotePlaybackValid(m, timelineQuoteVideoAsset(m)) {
		return ""
	}
	alternate := maps.Clone(m)
	alternate["playbackUrl"] = raw
	if !hasInlineXHLSPlayback(domain.Block{Media: []map[string]any{alternate}}) {
		return ""
	}
	return raw
}

func projectVideoMedia(item domain.TimelineItem, role string, b domain.Block, owner string) []map[string]any {
	if item.Source == domain.SourceLinkedIn && role == "primary" {
		b = linkedInCoverMedia(b)
	}
	media := make([]map[string]any, len(b.Media))
	single := videoCount(b) == 1
	var ids map[int]string
	if item.Source == domain.SourceInstagram {
		var valid bool
		ids, valid = instagramBindings(b, owner)
		if !valid {
			owner = ""
		}
	}
	for i, raw := range b.Media {
		m := maps.Clone(raw)
		media[i] = m
		delete(m, "videoGeneration")
		delete(m, "videoBinding")
		delete(m, "videoIdentity")
		delete(m, "playbackAlternatives")
		if owner == "" && videoEntry(m) && (role == "quote" || (item.Source == domain.SourceInstagram && raw["videoBinding"] != nil) ||
			(b.PlatformID != "" && directPostIdentity(item.Source, b.Permalink) != "")) {
			delete(m, "playbackUrl")
			delete(m, "playbackMode")
			m["videoConflict"] = true
		}
		if item.Source == domain.SourceLinkedIn && videoEntry(m) {
			if _, consistent := linkedInVideoHint(raw); !consistent || !single {
				delete(m, "playbackUrl")
				delete(m, "playbackMode")
				m["videoConflict"] = true
				continue
			}
		}
		if !videoEntry(m) || owner == "" || item.ID == "" {
			continue
		}
		asset, scope := ids[i], owner
		if asset != "" && !strings.HasPrefix(owner, "instagram:tv:") {
			// The proven asset already contains both native owner IDs and shortcode.
			scope = "instagram:post"
		}
		if item.Source == domain.SourceX {
			asset = timelineQuoteVideoAsset(m)
			if asset != "" && stringValue(m, "playbackUrl") != "" && !timelineQuotePlaybackValid(m, asset) {
				delete(m, "playbackUrl")
				delete(m, "playbackMode")
				m["videoConflict"] = true
				continue
			}
		}
		strength := "native"
		if asset == "" {
			if !single || role == "quote" {
				continue
			}
			asset, strength = "single", "single"
		}
		ref := videoRef(item.ID, item.Source, role, scope, asset)
		identity := map[string]any{"version": 1, "assetRef": ref, "role": role, "strength": strength}
		if item.Source == domain.SourceInstagram {
			identity["routeSource"] = instagramRouteSource(b)
		}
		if domain.SupportsPlaybackErrorRecapture(item.Source) {
			identity["recoveryVersion"] = 1
			identity["generation"] = videoGeneration(raw)
			if stream := videoStream(item.Source, m); stream != "" {
				candidateScope := role + fmt.Sprint(identity["generation"])
				identity["candidateRef"] = videoRef(ref, item.Source, "candidate", candidateScope, stream)
				if item.Source == domain.SourceX && asset != "single" {
					if master := xAlternateMaster(raw); master != "" {
						identity["alternative"] = map[string]any{"playbackUrl": master, "candidateRef": videoRef(ref, item.Source, "candidate", candidateScope, master)}
					}
				}
				if expiredVideo(item.Source, stream) {
					identity["rejection"] = "expired"
				}
			} else if stringValue(m, "playbackUrl") != "" {
				identity["rejection"] = "invalid_stream"
				delete(m, "playbackUrl")
				delete(m, "playbackMode")
			}
		}
		m["videoIdentity"] = identity
	}
	return media
}

func projectVideoIdentity(item *domain.TimelineItem) {
	b := item.Evidence
	if b == nil {
		return
	}
	if len(b.Media) == 0 && b.QuotedPost == nil {
		return
	}
	owner := videoOwner(item.Source, *b)
	if len(b.Media) > 0 {
		b.Media = projectVideoMedia(*item, "primary", *b, owner)
	}
	if b.QuotedPost == nil {
		return
	}
	quote := domain.Block{Permalink: stringValue(b.QuotedPost, "permalink"), PlatformID: stringValue(b.QuotedPost, "platformId"), Media: timelineQuoteMedia(b.QuotedPost["media"])}
	if len(quote.Media) == 0 {
		return
	}
	quotedOwner := videoOwner(item.Source, quote)
	if owner == "" || owner == quotedOwner || b.RelationshipType != "quote" || stringValue(b.QuotedPost, "identityConflictReason") != "" {
		quotedOwner = ""
	}
	b.QuotedPost = maps.Clone(b.QuotedPost)
	b.QuotedPost["media"] = projectVideoMedia(*item, "quote", quote, quotedOwner)
}

// A legacy playback_error request has no child selector. It can only
// address one asset. Identical X poster variants represent the same asset.
func singlePlaybackTarget(source domain.Source, b domain.Block) (string, bool) {
	if videoOwner(source, b) == "" {
		return "", false
	}
	if source == domain.SourceInstagram {
		_, valid := instagramBindings(b, videoOwner(source, b))
		return "", valid && videoCount(b) == 1
	}
	if source == domain.SourceLinkedIn {
		b = linkedInCoverMedia(b)
		if videoCount(b) != 1 {
			return "", false
		}
		for _, m := range b.Media {
			if videoEntry(m) {
				return linkedInVideoHint(m)
			}
		}
	}
	if source != domain.SourceX {
		return "", videoCount(b) == 1
	}
	key := ""
	for _, m := range b.Media {
		if !videoEntry(m) {
			continue
		}
		asset := timelineQuoteVideoAsset(m)
		if asset == "" {
			return "", videoCount(b) == 1
		}
		if key != "" && key != asset || stringValue(m, "playbackUrl") != "" && !timelineQuotePlaybackValid(m, asset) {
			return "", false
		}
		key = asset
	}
	return key, key != ""
}

func samePlaybackTarget(source domain.Source, old, next domain.Block) bool {
	if videoOwner(source, old) != videoOwner(source, next) {
		return false
	}
	before, ok := singlePlaybackTarget(source, old)
	after, valid := singlePlaybackTarget(source, next)
	if !ok || !valid || before != "" && before != after {
		return false
	}
	if source == domain.SourceX {
		return true
	}
	return sameNativeURL(old.Permalink, next.Permalink) &&
		(old.PlatformID == "" || next.PlatformID == "" || old.PlatformID == next.PlatformID)
}

// The current card-only API cannot safely address a particular carousel video.
// Accept exactly one video on both sides and keep the original post locator.
func instagramVideoMatch(original domain.Block, observation domain.Observation, job domain.MediaRecapture) (domain.Block, bool) {
	source := domain.SourceInstagram
	owner := videoOwner(source, original)
	ids, valid := instagramBindings(original, owner)
	if !valid || owner == "" || owner != directPostIdentity(source, job.TargetURL) || videoCount(original) != 1 {
		return domain.Block{}, false
	}
	var saved string
	for _, id := range ids {
		saved = id
	}
	var match domain.Block
	found := false
	for _, snapshot := range observation.Snapshots {
		for _, candidate := range snapshot.Blocks {
			next := videoOwner(source, candidate)
			exact := next == owner
			alias := strings.HasPrefix(owner, "instagram:p:") && strings.HasPrefix(next, "instagram:reel:") ||
				strings.HasPrefix(owner, "instagram:reel:") && strings.HasPrefix(next, "instagram:p:")
			if !exact && (!alias || saved == "" || !strings.HasSuffix(next, ":"+strings.Split(saved, ":")[1])) {
				continue
			}
			keys, ok := instagramBindings(candidate, next)
			if !ok || videoCount(candidate) != 1 {
				return domain.Block{}, false
			}
			var incoming string
			for _, id := range keys {
				incoming = id
			}
			if (saved != "" && saved != incoming) || (!exact && incoming == "") {
				return domain.Block{}, false
			}
			if found {
				// Successive snapshots may repeat the same proven asset.
				if saved == "" {
					return domain.Block{}, false
				}
				continue
			}
			match = candidate
			match.Permalink, match.PlatformID, match.EvidenceKey = original.Permalink, original.PlatformID, original.EvidenceKey
			found = true
		}
	}
	return match, found
}
