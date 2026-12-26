# Timeline video ownership

Sidecar reprojects videoIdentity from stored evidence. A URL is not a persistent asset identifier.

| Source | Owner and role | Strength and scope |
|---|---|---|
| X | Native status. A quote must prove a distinct quoted status. | native for a verified poster family and numeric asset ID. Primary and quoted roles never share a reference. |
| Instagram | Case-sensitive shortcode, user, parent and child in videoBinding. | native for a valid, unique binding with consistent siblings. An approved p/reel alias keeps that identity. |
| LinkedIn | Native post identity and corresponding player evidence. | single for exactly one video without durable child identity. A conflicting activity ID cannot authorize a replacement. |
| Facebook | Canonical post or video route with matching native ID when supplied. | single for one video. Existing facebook:video IDs remain supported. No Headless enablement. |

For a single legacy entry a trusted stream can play, but a poster, array position, or signed URL alone cannot grant a replacement. assetRef is scoped to the card, source, role, owner and asset. generation tracks committed replacements. candidateRef binds the admitted URL and generation, so a different signature or generation invalidates the old candidate even when assetRef is unchanged. Projection removes provider bindings and recomputes references rather than accepting client-supplied identity. See internal/store/video_identity_test.go and video_recovery_test.go.
