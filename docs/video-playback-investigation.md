# Timeline video playback investigation

**Audit through 19 December 2026 · AkuBrowser dev · All dates and times in WIB (UTC+7)**

Readers want to play the right video in Timeline without visiting the original
post. Two problems can leave them with **Open native post**. Some assets never
get an inline stream. Others have a stream that fails later, and recovery may
not return a usable replacement. A general link to the original post can also
coexist with a working player.

## P0 playback redesign

**Decision for review.** Keep the HTML video element, MP4 and HLS players,
quality controls, collector leases and native links. Change how a click identifies
a video, chooses a stream and recovers that same video. This is a design.
The proposed API, states and rollout gates below have not shipped.

Implementation order follows the dependency chain. Establish the asset binding
first, apply the same stream rules before and after recovery, then switch queue
and write behavior together. The earlier Instagram P0-A/B/C proposals below
are adapter and diagnostic work within this design.

### Why these three components

The dev audit used AkuSidecar `f22bd34`, AkuBridge `aa7aeb4` and AkuBrowser
`a7927a0`. Five served UI modules matched the checkout. The Timeline API returned
675 cards created on 5–19 December 2026, including 156 video cards. Applying
the UI's URL policies and per-card deduplication gave these counts.

| Video location | Displayed video entries | Play offered | Missing stream | Past Instagram expiry hint |
| --- | ---: | ---: | ---: | ---: |
| Instagram | 75 | 75 | 0 | 58 |
| X primary | 87 | 82 | 5 | — |
| X quote | 6 | 1 | 5 | — |
| LinkedIn | 9 | 0 | 9 | — |
| Total | 177 | 158 | 19 | 58 |

All 19 entries without Play lacked a playback URL. The Instagram `oe` hint
had elapsed on 58 entries at audit time. A hint cannot establish an HTTP
failure. These groups describe exposure before playback. Different retained
cards and counting units prevent a trend comparison with the earlier baseline.

The 14–19 December Bridge sample extends the 12 jobs below to 14. It adds
one more single-video `/p/` mismatch (`489c05db`) and one successful `/p/`
carousel recovery (`ed27326e`). Seven jobs recovered, six missed the target
and one produced no usable block. All six mismatches started from single-video
DOM cards. The successful carousel held four videos and three images. All seven
successes returned structured JSON. No retained mismatch snapshot proves which
post the collector actually returned. The original playback failures also
remain unexplained for the six mismatches, whose expiry hints were still in
the future when the jobs were created.

Across retained Instagram observations and successful recapture results, 23
shortcodes appeared under both routes. For 19, the compared entries shared an
asset ID hint in CDN metadata despite different evidence keys. Treat this as
a diagnostic lead only. It does not prove any of the six failures was a redirect.

### Contract from click to playback

```text
Capture evidence -> Sidecar identity -> Timeline asset reference
Play(reference) -> resolve -> admitted stream -> existing player -> progress
                         |                         |
                         | missing / stale         | source failure
                         v                         v
                  recovery coordinator -> recapture the owner
                         -> verify asset -> conditional update -> resolve again
```

**Example.** A post contains A and B. The reader clicks B. A fresh capture
returns B and A in reverse order with a new URL for A only. The job must leave
A untouched and report B unchanged. If a later capture proves a new stream
for B, update only B. Resume B only while the original play intent is current.
If the user has moved to A, make B ready for a later click.

### P0.1 — Video asset identity

Sidecar owns the binding between a displayed video and capture evidence.
The adapter supplies source facts. The UI carries opaque references.

| Field | Meaning and lifetime |
| --- | --- |
| `owner` | Source and verified native post identity. Retain requested and observed route separately. |
| `role` | Primary or quote. A quote requires its own owner and a verified relationship to the containing card. |
| `assetKey` | Owner-scoped, source-proven media ID shared by variants. Preserve child IDs in carousels. |
| `assetRef` | Opaque Sidecar handle scoped to the Timeline item, role, owner and asset. Stable across URL refresh and reordering while binding is proven. |
| `generation` | Per-asset revision of current evidence. Changes when its binding or candidate set changes. |
| `candidateRef` | Opaque reference to one admitted stream in one generation. A URL refresh invalidates the old reference. |
| `intent` | Page-local Play sequence and deadline. Never grants authority to capture or write. |

- Keep existing evidence keys for storage and lookup. Recheck owner and asset
  even after an evidence-key match. URL, poster, route, array position and
  shortcode alone cannot prove a replacement.
- Instagram adapters should retain the native media or carousel child ID
  alongside its parent identity. Accept a `/p/` ↔ `/reel/` alias only for
  matching trusted Instagram origins, identical case-sensitive shortcode,
  corroborating stable native owner and media IDs, and no conflicting claim.
  A CDN metadata hint never authorizes a merge. Preserve the original locator.
- For X, keep the owning status and media entity or verified asset-family/ID
  pair. A quote never borrows the primary stream. For LinkedIn and Facebook
  require provider-specific post and media ownership before rebinding.
- Legacy cards may play an existing trusted stream. For a legacy single video,
  allow recovery only with the same verified native post and route, exactly one video on
  both sides, the same role and no conflicting media evidence. Require stronger
  proof for route changes, multi-video posts and quotes. If ambiguous, preserve
  the last evidence and offer the native link. Never guess the first video.

**Storage boundary.** Add an optional versioned playback record beside each
media entry, including quoted media. Keep existing poster and inline fields as
the compatible projection. Store the binding, generation and bounded candidate
list in the existing evidence/override transaction. Preserve references on
readback and restart. Keep dispatch and completion tied to the same record
via the durable job payload. The API exposes only admitted stream URLs and
opaque references. Never use a signed URL as a durable key.

### P0.2 — Playback resolver

Use one decision table for rendering, explicit Play and post-refresh selection.
Sidecar supplies eligible candidates and rejection reasons. The client repeats
URL and player capability checks using the same policy fixtures. Never expand
the allowlist to make a fixture pass. Rendering reads stored data only.

| Condition, in evaluation order | Decision |
| --- | --- |
| Binding is stale or conflicts | Reload current evidence once. Reject an unresolved conflict without playback or mutation. |
| Candidate belongs to another asset, violates policy, has an elapsed expiry hint or already failed in this intent | Exclude it and continue with other candidates. Record a distinct reason. |
| Eligible progressive MP4 exists | Choose it first. Keep an admitted same-asset HLS alternative when available. |
| Only supported HLS remains | Use the existing X poster/master checks, loader budgets and quality controls. |
| Known video has no stream | Offer explicit Recapture video where supported and the verified native link. Rendering never dispatches a job. |
| Explicit Play exhausts stale or failed streams | Request bounded recovery if permitted. Otherwise show the reason and native option. |
| Media is absent or ownership cannot be established | Keep the existing missing-media path or native option. Do not manufacture a video target. |

A stale-only card should label its action **Refresh and play**. Re-evaluate
time on click. A near-expiry URL can still play. Never prefetch a signed URL
or launch a collector merely because a card is visible. A user click on Refresh
and play uses the same intent and limits as Play. Try at most one other
admitted variant on network, source or decode failure. Dispose the prior player
first. An autoplay policy rejection offers manual Play. User pause, navigation
and superseded attempts end the intent without recapture. Repeated unsupported
codec errors should lead to a native option, not repeated URL refreshes.

### P0.3 — Recovery per asset

Today the [queue](../internal/httpapi/web/playback-recovery-queue.js) replaces
a pending request with another for the same card. The [caller](../internal/httpapi/web/timeline-actions.js)
sends mode and reason only. The [API](../internal/httpapi/media_recapture.go)
cannot identify slide B. The [store](../internal/store/recapture.go) selects
the first inline URL and can count a different slide's URL as recovery.
A two-video queue fixture reproduced the displaced first request. No live
wrong-video playback was established.

Extend the existing endpoint behind a capability advertised by Sidecar.
Example proposed request for a failed stream:

```http
POST /api/timeline/{timelineId}/recapture
Content-Type: application/json

{
  "captureMode": "background",
  "reason": "playback_error",
  "assetRef": "asset-B",
  "generation": 7,
  "candidateRef": "stream-B7"
}
```

For `unresolved_video`, omit the candidate reference when no stream exists.
Sidecar resolves the target from stored evidence, validates that the candidate
belongs to it and derives the native URL itself. Reject a stale generation
with HTTP 409 and reload the item. Reject invalid bindings without enqueueing.
Never accept a client-supplied media URL or use a card-level fallback for an
ambiguous request. Keep the job ID and existing transport status. Return an
asset result with the reference, resulting generation and reason code.
A successful example is `{ "assetRef": "asset-B", "generation": 8, "outcome": "recovered" }`.

1. **Queue.** Deduplicate pending and active work by Timeline item, asset
   reference and generation. Join equivalent requests. Keep A and B independent.
   Revalidate before dispatch. Preserve serial dispatch, 64 pending entries,
   existing session/lease gates and Instagram's two dispatches per card per
   ten minutes. Share that budget across slides. Count only dispatched jobs.
   Surface limits and retry time. Reload clears page intent, not a claimed job.
2. **Capture.** Preserve Bridge and headless admission, worker timeouts and
   explicit foreground consent. Target the verified owner. For Instagram,
   prefer a usable same-owner DOM container. After eligible empty extraction,
   try one bounded structured lookup within the original deadline. Check for the
   requested owner before truncating unrelated candidates. Stop on login,
   challenge, wrong document or lost lease. Separate empty capture, target
   mismatch, ambiguous asset and scan limits.
3. **Commit.** In one transaction re-read the latest override, check the
   reference, generation and failed candidate, and merge only the proven
   media entry. Preserve siblings, quotes, order, text and poster. A stale
   response cannot overwrite a newer success. A replacement must pass the
   resolver and differ from the failed candidate. Unchanged or unmatched
   results retain the prior evidence and return a reason. Do not strip other
   inline streams on failure. Persist terminal job state even on rejection.
4. **Resume.** Reload the card and resolve by reference, never by slide index.
   Verify the new generation is present. Allow one automatic resume within
   120 seconds of the original Play while the same intent, visible page and
   selected in-view asset remain current and policy permits. Respect autoplay
   Never. Timeout leaves the job running and explains manual Play. Background
   completion after timeout shows Ready to play. A failed resume offers Retry
   within limits or the native link. Never loop into automatic recapture.

### Rollout and acceptance

Introduce additive optional evidence and job fields first. Readers keep
rendering old records. An old client can request unambiguous single-video
recovery only. An updated UI must suppress ambiguous recovery on an older
Sidecar. Start with Instagram in comparison mode using stored evidence and no
extra requests. Enable writes only after identity checks pass. Roll back by
disabling new dispatch and resume, draining or safely retiring existing jobs
and preserving old evidence. Never replay an asset job as a card-only request.

| Gate | Required evidence before expanding |
| --- | --- |
| Identity | Exact post, corroborated alias and reordered B select the right asset. Conflicting IDs, unrelated recommendations, sibling A, quote/primary swaps and shortcode-only aliases produce zero wrong writes or plays. |
| Resolver | Fixtures cover fresh, expired, malformed and foreign URLs, MP4/HLS choice, unsupported codec, autoplay Never, policy rejection and native navigation. Zero passive requests on render. |
| Recovery | Duplicate clicks dispatch once. Different slides retain separate requests. Stale completion, unchanged B, concurrent A update and restart preserve siblings. Limits, 119/121-second boundary, hidden page and Retry produce the expected controls. |
| End to end | Compare the same assets before and after on desktop and browser. Verify owner, elapsed time to first progress, completion, audible audio and native-site behavior separately. Include one real multi-video case and one delayed recovery when authorized. |

Record bounded reason codes at Play, resolution, dispatch, match, commit and
player progress. Use a short-lived attempt ID. Exclude signed URLs, raw post
IDs, page content and exception text. Count each user intent once, including
its automatic retries. An explicit Retry starts a new linked intent.
Report Play availability per displayed entry, first progress per
Play intent, replacement per dispatched job, verified progress after replacement
and time to first progress. Break down by platform, role and format. A changed
URL is a recovery result. Only an advancing played range verifies playback.
Compare against the same cohort and keep unknown outcomes visible. Block
expansion on any wrong-asset playback, sibling overwrite or unrequested capture.

## Historical baseline — where Timeline offered Play

From 29 November through 13 December, 730 visible cards included 139 video
posts with 147 unique video assets. All video cards came through AkuBridge.
The counts below reconstruct the control offered from stored evidence.
Actual clicks, playback progress and audio were not recorded for every asset.

| Asset | Play available | No inline Play | Next comparison |
| --- | ---: | ---: | --- |
| X quoted video | 1/15 | 14 | Trace the quoted post's own stream through capture, storage and rendering. |
| LinkedIn | 1/8 | 7 | Compare ownership, MP4 candidates and retry decisions with the one asset offering Play. |
| X primary video | 60/71 | 11 | Compare Home and permalink capture, autoplay settings, MP4 and HLS availability. |
| Instagram | 53/53 | 0 | Check URL expiry and recovery after Play. |
| **Total** | **115/147** | **32** | **Facebook had no sample.** |

For X, two poster URL forms previously produced both Play and a native-only
control for the same asset on 51 of 82 cards. AkuBridge and AkuSidecar now
merge those variants. Replaying all 51 pairs produced one inline control each
without changing the unique asset count. The 11 missing primary streams remain
a separate question. BytePlus eventually yielded an HLS playlist after 14
unavailable results. That case does not establish reliable automatic capture.
Verify quote isolation and carousel order in the app.

## Where the failure occurs

| Symptom | Evidence to check | Interpretation |
| --- | --- | --- |
| Poster or native link only | Video evidence, owner, saved URL, playlist and renderer decision | `unresolved_video` means video is known but no trusted inline stream is available. `missing_media` means no media was captured. |
| Play appears but video stalls | Expiry hint, HTTP status, media type, MediaError, time and decoded frames | `playback_error` can occur after a valid capture. A signed URL may expire. |
| Refresh waits or fails | UI queue, worker claim, returned blocks, target match and replacement URL | A queued request, completed capture and successful playback are distinct events. |
| Native page is blank | Navigation status and original-site player state | Track navigation separately from playback. See the [native navigation incident](https://github.com/abangkis/AkuBrowser/blob/main/docs/open-native-post-incident-2026-11-12.md). |

## Instagram recovery audit — original 14–17 December sample

The 14–17 December dev snapshot contains 12 distinct cards and 12 distinct
targets for Instagram `playback_error` via Bridge. These are recovery jobs
only. They cannot be divided by the earlier 53 assets to estimate playback
success. Each ID below is the first eight characters after `recapture_`.

| Target | Result | Jobs | Evidence |
| --- | --- | ---: | --- |
| `/reel/` | `recovered` | 6 | All six used `instagram_structured_feed_json` and contained the requested permalink path. |
| `/p/` | `bridge_failure` | 5 | Sidecar reported “recapture did not return the requested native post”. No returned snapshot was retained in these rows. |
| `/reel/` | `capture_empty` | 1 | One visible candidate passed readiness. Extraction produced zero usable blocks. |

- Recovered — `2f4d13ce`, `4c3058bf`, `35ced4db`, `f837b42a`, `90102bca`, `10221f6b`.
- Target mismatch — `512209ae`, `7753fb6b`, `87bff39e`, `5002ef27`, `3a8e142f`.
- Empty capture — `dcb2eeaf`, card `09704372`.

### Target mismatch

The route split is a lead. The failed rows cannot establish whether navigation
redirected, extraction selected a different post, or identity changed during
normalization. In [recapture.go](../internal/store/recapture.go),
`recapturedBlock` looks for a matching evidence key or native URL.
`sameNativeURL` ignores query, fragment and a trailing slash. It retains the
route. Compare requested route, final route, candidate identities, evidence-key
match and Sidecar decision in that order. Record the first divergence.
Never treat a matching shortcode alone as proof that two routes own the same
video. Reject unrelated recommendations, quotes and ambiguous matches.

### Empty capture

For `dcb2eeaf`, navigation returned HTTP 200. The adapter reported
`feed_ready` after 34 ms, no article and one visible
`native_permalink_ancestor`. Both author and evidence were `detected_empty`
after one quality retry. A permalink can satisfy a broad detection selector
without providing a usable author. A local fixture reproduced selection of
a nearer wrapper missing the author and video when two wrappers scored equally.
The failing page's exact DOM remains unknown.

AkuBridge currently checks structured feed fallback before capture when the
source is not ready and candidate counts are zero. This ready page skipped
that path. Whether usable JSON existed for this Reel is unknown.

**Proposed changes, pending implementation**

1. **P0-A** — Try one bounded JSON lookup after an eligible empty Instagram
   capture. Preserve login, challenge, document, ownership and time limits.
2. **P0-B** — Prefer a container with usable author and media evidence within
   the same unambiguous post. Test nested wrappers and conflicting identities.
3. **P0-C** — Record route categories, candidate counts, match decisions and
   rejection reasons across Bridge and Sidecar. Require a trusted replacement
   belonging to the requested post. Keep signed URLs and raw page data out of logs.

## What was verified in dev

| Case | Observed result | Remaining check |
| --- | --- | --- |
| Busy collector, `90102bca` | Playback resumed automatically about 108 seconds after Play and finished. | Repeat across desktop and browser. |
| Delayed readiness, `10221f6b` | Old URL returned HTTP 403. Replacement arrived around 153 seconds. A second Play returned HTTP 206 and ran for 50.39 seconds, 1,255 frames, without MediaError. | Audio decoded. Audible output was not checked. |
| Updated status UI, `dcb2eeaf` | At 120.16 seconds the card explained the autoplay timeout. One job was sent at 131.08 seconds. The card reported failure at 143.85 seconds. The card showed “Video refresh failed.” and retained the native link and old URL. | Verify Ready to play, manual Play and Retry on the updated UI. |

The two long waits held readiness for 130 seconds in an isolated Chrome test
profile. Both used real recapture requests. The shared collector was not held.
The earlier successful delayed run predates the status UI change. The updated
UI passed 137 automated checks and its seven served assets matched the build
at `da8c098`. Those checks do not close the live playback gap.

Three different timers matter. The UI's two-minute limit ends automatic
resume while the refresh can continue. The 90-second worker limit applies to
ordinary unclaimed Bridge jobs after submission. Instagram DOM readiness can
wait up to 15 seconds before the configured recovery path. A previous stale
job was retired on startup with `capture_runtime_changed` and update readiness
returned. The HTTP 204 claim retry and worker timeout were tested with fixtures.
Separate managed-window tests also captured posts through native DOM after a
window move. Feed capture success does not guarantee recovery of a specific Reel.

## Verification order and sources

1. Compare the six mismatches against the seven recovered jobs in the extended
   sample. Collect missing diagnostics before changing identity rules. Keep empty capture separate.
2. Trace missing Play for X quotes, LinkedIn and X primary video in that order.
   Preserve exact ownership and report sample sizes.
3. Compare the same asset in desktop Timeline, browser Timeline and the original
   site. For MP4 and HLS, record navigation, Play, time progression, completion,
   audible audio and fallback separately. Compare automatic recovery with
   explicit **Recapture video** from equivalent starting conditions.

Use this page for cross-platform findings. Keep implementation details in
[Timeline video recapture](timeline-video-recapture.md) and
[Instagram video recovery](instagram-video-recovery.md).

- SI AkuBrowser, roadmap revision 1078, track
  `81205ba8-5204-48d7-b7c7-985597021546`, stages 01–04 and the closed queue
  and DOM investigations. Stage 03 remains active.
- Dev table `media_recaptures`, filtered by creation time in WIB, source
  `instagram`, payload reason `playback_error` and collector backend `bridge`.
  Recount each dated sample independently as retained history changes.
- Original review, AkuBridge `017011d` — `service-worker.js`, `instagram-main-world-feed-resolver.js`,
  `adapters/instagram-adapter.js` and `capture-quality-policy.js`.
- Original review, AkuSidecar `b006c18` — [player](../internal/httpapi/web/timeline-media.js),
  [queue](../internal/httpapi/web/playback-recovery-queue.js) and
  [card status](../internal/httpapi/web/instagram-recovery-status.js).
