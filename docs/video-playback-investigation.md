# Timeline video playback investigation

**17 December 2026 · AkuBrowser dev · All dates and times in WIB (UTC+7)**

Readers want to play the right video in Timeline without visiting the original
post. Two problems can leave them with **Open native post**. Some assets never
get an inline stream. Others have a stream that fails later, and recovery may
not return a usable replacement. A general link to the original post can also
coexist with a working player.

**First priority:** explain why five Instagram recovery jobs could not match
the requested post. All five targeted `/p/` URLs. Investigate the separate
empty Reel capture in parallel with that comparison. A fallback for empty
captures alone would leave the five mismatches unexplained.

## Where Timeline offered Play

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

## Instagram recovery audit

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

1. Compare the five mismatches against the six recovered jobs. Collect missing
   diagnostics before changing identity rules. Keep empty capture separate.
2. Trace missing Play for X quotes, LinkedIn and X primary video in that order.
   Preserve exact ownership and report sample sizes.
3. Compare the same asset in desktop Timeline, browser Timeline and the original
   site. For MP4 and HLS, record navigation, Play, time progression, completion,
   audible audio and fallback separately. Compare automatic recovery with
   explicit **Recapture video** from equivalent starting conditions.

Use this page for cross-platform findings. Keep implementation details in
[Timeline video recapture](timeline-video-recapture.md) and
[Instagram video recovery](instagram-video-recovery.md).

- SI AkuBrowser, roadmap revision 1032, track
  `81205ba8-5204-48d7-b7c7-985597021546`, stages 01–04 and the closed queue
  and DOM investigations. Stage 03 remains active.
- Dev table `media_recaptures`, filtered by creation time in WIB, source
  `instagram`, payload reason `playback_error` and collector backend `bridge`.
  Recount each dated sample independently as retained history changes.
- AkuBridge `017011d` — `service-worker.js`, `instagram-main-world-feed-resolver.js`,
  `adapters/instagram-adapter.js` and `capture-quality-policy.js`.
- AkuSidecar `b006c18` — [player](../internal/httpapi/web/timeline-media.js),
  [queue](../internal/httpapi/web/playback-recovery-queue.js) and
  [card status](../internal/httpapi/web/instagram-recovery-status.js).
