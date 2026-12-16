package domain

import (
	"regexp"
	"strings"
)

var xAdFooter = regexp.MustCompile("(?i)^Ad from [a-z0-9-]+([.][a-z0-9-]+)+$")

// Keep the accepted disclosure vocabulary in sync with both capture adapters.
// Never infer a paid placement from post text, a partnership or the legacy flag.
func ConfirmedAd(source Source, b Block) bool {
	evidence, ok := b.Presentation["adEvidence"].(map[string]any)
	if !ok || evidence["kind"] != "platform_ad_label" || evidence["source"] != string(source) {
		return false
	}
	label, _ := evidence["label"].(string)
	label = strings.TrimSpace(label)
	switch source {
	case SourceLinkedIn:
		return strings.EqualFold(label, "Promoted") || strings.EqualFold(label, "Sponsored") || strings.EqualFold(label, "Dipromosikan")
	case SourceX:
		return strings.EqualFold(label, "Ad") || strings.EqualFold(label, "Promoted") || strings.EqualFold(label, "Iklan") || xAdFooter.MatchString(label)
	}
	return false
}

var (
	legacyFollowers = regexp.MustCompile("(?i)^[0-9][0-9,. \u00a0\u202f]*[\\s\u00a0\u202f]+(followers?|pengikut)$")
	legacyPost      = regexp.MustCompile("(?i)^https://www[.]linkedin[.]com/feed/update/urn:li:(share|ugcpost):[0-9]+/?$")
	promotedInBody  = regexp.MustCompile("(?i)\\bpromoted\\b")
)

// TimelineAd mirrors the historical presentation policy. The attribution-only
// fallback must never promote a new capture into the separate capture lane.
func TimelineAd(source Source, b Block) bool {
	p := b.Presentation
	if _, explicit := p["adEvidence"]; explicit {
		return ConfirmedAd(source, b)
	}
	if _, versioned := p["adLabelVersion"]; versioned || source != SourceLinkedIn {
		return false
	}
	attr, _ := p["attributionText"].(string)
	headline, _ := p["headline"].(string)
	empty := func(v any) bool { return v == nil || v == "" }
	return p["promoted"] == false && strings.EqualFold(attr, "Promoted") && legacyFollowers.MatchString(headline) &&
		empty(p["socialContext"]) && empty(p["connectionDegree"]) && empty(p["timestampText"]) &&
		p["timestampAvailability"] == "unavailable" && p["timestampSource"] == "unavailable" &&
		(b.PublishedAt == nil || *b.PublishedAt == "") && p["permalinkSource"] == "embed_urn" && legacyPost.MatchString(b.Permalink) &&
		b.ContentKind == "post" && b.RelationshipType == "original" && b.ParentPermalink == "" && b.QuotedPost == nil &&
		strings.TrimSpace(b.Author) != "" && strings.TrimSpace(b.Text) != "" && !promotedInBody.MatchString(b.Text)
}
