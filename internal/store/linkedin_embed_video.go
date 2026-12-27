package store

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"golang.org/x/text/unicode/norm"
)

const linkedInEmbedPolicy = "linkedin-embed-video-v1"

var (
	linkedInUGC       = regexp.MustCompile("^linkedin:ugcpost:([1-9][0-9]{4,29})$")
	linkedInActivity  = regexp.MustCompile("^linkedin:activity:([1-9][0-9]{4,29})$")
	linkedInEmbedKey  = regexp.MustCompile("^[a-zA-Z0-9_-]{1,192}$")
	linkedInRendition = regexp.MustCompile("^/playlist/vid/v[0-9]+/([a-zA-Z0-9_-]{1,192})/mp4-([1-9][0-9]{1,3})p(?:-[a-zA-Z0-9_-]+)?/[^/]+/.+$")
)

func linkedInEmbedText(value string) string {
	value = strings.NewReplacer("\u200b", "", "\ufeff", "").Replace(value)
	return strings.Join(strings.Fields(norm.NFC.String(value)), " ")
}

// The browser gets one comparison value instead of the reader's text or URLs.
// Scope the digest to this card, generation, original UGC owner and cover.
func linkedInEmbedFingerprint(target domain.VideoTarget, owner, key, author, text string) string {
	author, text = linkedInEmbedText(author), linkedInEmbedText(text)
	if author == "" || utf8.RuneCountInString(author) > 300 || utf8.RuneCountInString(text) < 80 || utf8.RuneCountInString(text) > 4000 ||
		strings.ContainsRune(author, 0) || strings.ContainsRune(text, 0) || !linkedInEmbedKey.MatchString(key) {
		return ""
	}
	fields := []string{linkedInEmbedPolicy, target.AssetRef, fmt.Sprint(target.Generation), owner, key, author, text}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(fields, "\x00"))))
}

func linkedInEmbedCover(m map[string]any) string {
	raw := stringValue(m, "posterUrl")
	if raw == "" {
		raw = stringValue(m, "url")
	}
	if other := stringValue(m, "url"); other != "" && other != raw {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || u.RawPath != "" || path.Clean(u.Path) != u.Path {
		return ""
	}
	if !(u.Host == "dms.licdn.com" && linkedInCoverThumbnail.MatchString(u.EscapedPath()) ||
		u.Host == "media.licdn.com" && linkedInCoverImage.MatchString(u.EscapedPath())) {
		return ""
	}
	key, ok := linkedInVideoHint(m)
	if !ok || !linkedInEmbedKey.MatchString(key) {
		return ""
	}
	return key
}

func linkedInCoverFingerprint(block domain.Block, target domain.VideoTarget) string {
	id := linkedInUGC.FindStringSubmatch(block.PlatformID)
	if id == nil || block.Permalink != "https://www.linkedin.com/feed/update/urn:li:ugcPost:"+id[1]+"/" ||
		target.Generation != 1 || target.CandidateRef != "" || target.AssetRef == "" ||
		block.RelationshipType != "original" || block.ParentPermalink != "" || len(block.QuotedPost) > 0 || block.ContentKind != "video" ||
		block.Presentation["permalinkSource"] != "embed_urn" || block.Presentation["textCompleteness"] != "no_collapse_observed" ||
		len(block.Media) != 1 || videoCount(linkedInCoverMedia(block)) != 1 || stringValue(block.Media[0], "playbackUrl") != "" ||
		block.Media[0]["videoConflict"] == true || strings.HasSuffix(strings.TrimSpace(block.Text), "…") || strings.HasSuffix(strings.TrimSpace(block.Text), "...") {
		return ""
	}
	return linkedInEmbedFingerprint(target, block.PlatformID, linkedInEmbedCover(block.Media[0]), block.Author, block.Text)
}

func hasLinkedInEmbedEvidence(o domain.Observation) bool {
	for _, s := range o.Snapshots {
		for _, b := range s.Blocks {
			if _, ok := b.MediaRecovery["linkedInEmbedVideo"]; ok || b.MediaRecovery["method"] == linkedInEmbedPolicy {
				return true
			}
			for _, media := range b.Media {
				if media["provenance"] == linkedInEmbedPolicy {
					return true
				}
			}
		}
	}
	return false
}

// A public Embed reports a separate activity. Keep its identity intact.
// Verify only the issued slot. Feed deduplication and native identity
// matching never receive this association.
func verifiedLinkedInEmbed(job domain.MediaRecapture, target domain.VideoTarget, slot videoSlot, observation domain.Observation) string {
	original := slot.owner
	issued := stringValue(job.Payload, "linkedInCoverFingerprint")
	if issued == "" || issued != linkedInCoverFingerprint(original, target) {
		return ""
	}
	page, err := url.Parse(observation.PageURL)
	if err != nil || page.Scheme != "https" || page.Host != "www.linkedin.com" || page.User != nil ||
		strings.TrimSuffix(page.Path, "/") != strings.TrimSuffix(strings.TrimPrefix(original.Permalink, "https://www.linkedin.com"), "/") {
		return ""
	}
	backend, err := CaptureCollector(job.Payload)
	if err != nil || job.Payload["captureCollector"] == nil || backend != "bridge" || job.Source != domain.SourceLinkedIn || observation.Source != job.Source ||
		job.TargetURL != original.Permalink || slot.role != "primary" || slot.strength != "single" || slot.index != 0 ||
		job.Payload["foregroundAuthorized"] != false || mediaRecaptureReason(job.Payload) != domain.MediaRecaptureUnresolvedVideo ||
		len(observation.Snapshots) != 1 || len(observation.Snapshots[0].Blocks) != 1 {
		return ""
	}
	b := observation.Snapshots[0].Blocks[0]
	proof, _ := b.MediaRecovery["linkedInEmbedVideo"].(map[string]any)
	id := linkedInActivity.FindStringSubmatch(b.PlatformID)
	if id == nil || b.Permalink != "https://www.linkedin.com/feed/update/urn:li:activity:"+id[1]+"/" ||
		proof["policy"] != linkedInEmbedPolicy || proof["meta"] != b.PlatformID || proof["article"] != b.PlatformID ||
		proof["link"] != b.PlatformID || proof["requestedPost"] != original.PlatformID ||
		b.ContentKind != "video" || b.RelationshipType != "original" || b.ParentPermalink != "" || len(b.QuotedPost) > 0 ||
		b.MediaRecovery["method"] != linkedInEmbedPolicy || b.MediaRecovery["outcome"] != "recovered" ||
		len(b.Media) != 1 || b.Media[0]["kind"] != "video" || b.Media[0]["playbackMode"] != "inline" || b.Media[0]["videoConflict"] == true {
		return ""
	}
	m := b.Media[0]
	key := linkedInEmbedCover(m)
	if key == "" || linkedInEmbedFingerprint(target, original.PlatformID, key, b.Author, b.Text) != issued {
		return ""
	}
	stream := videoStream(domain.SourceLinkedIn, m)
	parsed, err := url.Parse(stream)
	if err != nil || stream == "" || parsed.Host != "dms.licdn.com" || parsed.User != nil || parsed.Scheme != "https" ||
		parsed.Fragment != "" || parsed.RawPath != "" || path.Clean(parsed.Path) != parsed.Path || stream != stringValue(m, "playbackUrl") {
		return ""
	}
	parts := linkedInRendition.FindStringSubmatch(parsed.EscapedPath())
	if parts == nil || parts[1] != key {
		return ""
	}
	height, err := strconv.Atoi(parts[2])
	if err != nil || height < 90 || height > 4320 {
		return ""
	}
	return stream
}
