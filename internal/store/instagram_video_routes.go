package store

import (
	"strings"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Provenance describes how a locator was obtained. It never authorizes a merge.
func instagramRouteSource(b domain.Block) string {
	switch stringValue(b.Presentation, "permalinkSource") {
	case "native_post_anchor", "time_anchor":
		return "dom_anchor"
	case "instagram_structured_feed_json":
		switch src := stringValue(b.Presentation, "instagramRouteSource"); src {
		case "structured_link", "product_type", "default_p":
			return src
		}
		return "structured_unknown"
	}
	return "unknown"
}

// Record categories only. Reject contradictory claims even when another
// snapshot contains a matching asset. Never equate posts by shortcode.
func inspectInstagramRoutes(slot videoSlot, observation domain.Observation) (map[string]any, string) {
	source := domain.SourceInstagram
	owner := strings.Split(videoOwner(source, slot.owner), ":")
	info := map[string]any{"savedSource": instagramRouteSource(slot.owner), "strength": slot.strength}
	if len(owner) != 3 {
		return info, "target_mismatch"
	}
	info["savedRoute"] = owner[1]
	saved := stringValue(slot.owner.Media[slot.index], "videoBinding")
	exact, unproven, hasBinding, hasAsset := false, false, false, false
	for _, snapshot := range observation.Snapshots {
		for _, b := range snapshot.Blocks {
			candidate := strings.Split(directPostIdentity(source, b.Permalink), ":")
			if len(candidate) != 3 || owner[2] != candidate[2] {
				continue
			}
			alias := owner[1] != candidate[1]
			if alias && !(owner[1] == "p" && candidate[1] == "reel" || owner[1] == "reel" && candidate[1] == "p") {
				continue
			}
			if prior, ok := info["observedRoute"]; ok && prior != candidate[1] {
				info["observedRoute"] = "mixed"
			} else {
				info["observedRoute"] = candidate[1]
			}
			src := instagramRouteSource(b)
			if prior, ok := info["observedSource"]; ok && prior != src {
				src = "mixed"
			}
			info["observedSource"] = src
			next := videoOwner(source, b)
			if next == "" {
				return info, "route_conflict"
			}
			ids, valid := instagramBindings(b, next)
			if !valid {
				return info, "ambiguous_asset"
			}
			if !alias {
				exact = true
			}
			if alias && (saved == "" || len(ids) == 0) {
				unproven = true
				continue
			}
			if saved != "" {
				for _, incoming := range ids {
					hasBinding = true
					if incoming == saved {
						hasAsset = true
					}
					before, after := igBinding.FindStringSubmatch(saved), igBinding.FindStringSubmatch(incoming)
					if before == nil || after == nil || before[2] != after[2] || before[3] != after[3] {
						return info, "owner_conflict"
					}
				}
			}
		}
	}
	if hasBinding && !hasAsset {
		return info, "asset_mismatch"
	}
	if unproven && !exact && !hasAsset {
		return info, "alias_unproven"
	}
	return info, ""
}
