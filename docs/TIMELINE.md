# Timeline and storage

[AkuSidecar](../README.md) / [Capture](CAPTURE.md) / [Recommendation](RECOMMENDATION.md) / Reading

A post can leave the visible Timeline while a saved copy, an event
correction or an earlier topic summary survives. Start with the action
the reader took and identify which record owns the result.

## Reveal a batch once

Use one queue snapshot for the count, button and batch ID. Counts refer to
batches. **Check for updates** starts a check. When a prepared batch is
available, **Load next batch** places it above the current list and
**Continue below** appends it at the end. Keep explicit presentation order
independent of session completion time. Respect expiry. A terminal batch
can be revealed during a refill. If rendering fails after commit, read
back the state without a second reveal or collection. Optional auto-load
is limited to batches present when this reading session began.

The [refresh coordinator](../internal/httpapi/web/timeline-refresh-coordinator.js)
serializes requests and stages only the latest result in the same context.
Navigation, foreground requests and settings changes invalidate stale work.
An [unchanged presentation](../internal/httpapi/web/timeline-background-refresh.js)
keeps cards, event handlers, scroll and players mounted while status, detection
polling and passive media work continue.

**Apply updates** waits for scroll idle, playback, selection, unfinished
edits and focus guards across the Timeline and AI Signals drawer. Keep the
stage on failure. Invalidate the old checkpoint before rebuilding and commit
a new one only on success. Restore a surviving visible anchor or the prior
scroll position. Applying can replace paused media. See the
[UI guards](../internal/httpapi/web/timeline-refresh-ui.js).

## Read a card

**Source** starts with captured author, text, time, available media,
warnings, quotes and attachments. Keep source links and feedback reachable
at narrow widths. Avoid stealing focus. Escape closes the foremost panel.
Restore focus after closing an investigation or undoing a hide. **Hide
post** lasts only in this tab until reload, Undo or eviction. It cannot
free a selection slot.

**Brief** uses [local evidence](../internal/httpapi/web/brief-evidence.js)
and [presentation rules](../internal/httpapi/web/brief-patterns.js) for
organic posts. Apply reader corrections before the final event relation.
Preserve an unresolved warning. An initial observation cannot prove a
recent event. Suppress unsupported comparisons on partial captures. A
summary can help locate a passage. Keep dates, qualifications, stage,
speaker and amounts attached to their own evidence. Prefer a verbatim
passage to filling a gap. Structured extraction is bounded to 12,000
characters and 100 passages. A layout switch preserves the Source subtree
and expansion. No persistent Brief cache or new provider request is needed.
Ads have a separate AI brief action.

Two [optional reads](../internal/httpapi/brief.go) use visible, non-ad
evidence in a transaction with no-store responses.

- `GET /api/timeline/{id}/brief-history` returns at most one supported
  earlier report. Respect order, current correction and retention. A
  supporting quote expires after at most five minutes.
- `GET /api/timeline/{id}/brief-topics?scope=this-post` requires a
  specific disclosure action and returns up to three exact active topic
  names. Clear private names on close, loss of focus or access, leaving
  the card or one minute. Reject late replies. Reopen to recheck.

### Conversation and context

The [conversation projection](../internal/store/timeline_relations.go)
uses a validated `replies_to` edge targeting a post, currently supplied
by X. The LinkedIn contract fixture exercises this path with synthetic
posts. Resolve only within the already loaded source and native IDs.
A shared author, quote, similar wording or LinkedIn comment cannot create
this edge. Ignore invalid provenance and self-links. Ambiguous and
out-of-view parents keep neutral cues.

[Group](../internal/httpapi/web/timeline-conversations.js) at the highest
ranked member's position. Show parent first, siblings at the same depth
and each card once. Preserve **From another check**, stored rank, dates,
batch membership and AI routing. Never fetch a missing parent to complete
a visual group.

[Related Context](../internal/contentcontext/) uses `content-context-v6`.
Search locally, then require the same concrete issue bound to the same
owner in each source field. A licensing issue for one product and a reset
for another cannot prove the first product had a reset. Preserve model
versions, qualifiers and proof spans. Broader deliberate Library search is
independent. Return no automatic match on weak overlap. A separately gated
LinkedIn comment lookup can observe a source page. Keep it distinct from
local retrieval and from provider analysis.

## Saved, Library and deletion

[Memory](../internal/store/personal_memory.go) separates identity,
retention claims, text versions, provenance and actions. Test membership
using active claims. A recall stub alone is invisible to both collections.
Routine feedback, inference and topic membership do not grant either claim.

| Action and route | Required result |
| --- | --- |
| Confirm **Read later** · `POST /api/timeline/{id}/read-later` | Read final persisted evidence. Save the available bounded text or an honest pointer. Idempotent while active. Never fetch missing text, download media or accept supplied post content. |
| **Keep in Library** · `POST /api/library/items/{id}/keep-in-library` | Convert Saved to permanent Keep and reuse a copy. Fail if text is unavailable. A later Read later can add Saved again. |
| **Done** · `POST …/done` | End Saved. Release temporary text unless Keep owns it. |
| **Release full copy** · `POST …/release-full-copy` | Remove permanent text and Keep. Retain recall metadata and independent Saved status. |
| **Remove** · `DELETE /api/library/items/{id}` | Remove the item, memberships and linked topic evidence. A later save may recreate it. |
| **Forget permanently** · `POST …/forget-permanently` | Remove it and keep opaque keyed identity blocks against matching ingestion until reset. Never return those keys in search. |

Past summaries may still mention removed material. A source post and an
operational observation have separate owners. `keep-full-copy` is a
legacy API, outside the current Timeline card actions.

[Library search](../internal/store/memory_search.go) reads Keep through
`/api/library/items` and Saved through `/api/library/saved`. Require active
membership for detail. Use a 1–50 limit (default 24), at most 200 query
characters, bounded cursors, source, tier and publication range. A date-only
end includes the UTC day. `/api/library/storage` estimates logical usage.
A cleanup suggestion cannot delete or release content by itself.

## Investigate and follow

1. **Investigate** searches retained evidence through local discovery.
   Keep dates, citations, companion reports and limits visible. Opening,
   filtering and closing create no topic, retention claim or AI request.
2. **Analyze once** uses `POST /api/living-topics/discover/analysis`.
   [Validate](../internal/engine/discovery.go) explicit consent, active
   provider, a nonempty question of at most 3,000 bytes and 1–12 reviewed
   hits. Recheck distinct positions, references, titles and sources.
   Send only the question and selected titles and platforms. Require complete
   coverage, preserve the 45-second limit and reject changed evidence.
   A preview cannot commit a topic.
3. **Follow topic** or **Update existing topic** submits the approved
   evidence and criteria through `POST /api/living-topics/investigation`.
   Bind request ID and expected revision. Retry an uncertain response with
   the same unchanged request. Do not conflate topic retention with Saved.
4. [Routing](../internal/store/living_topic_routing.go) evaluates purpose,
   aliases, include and exclude criteria and feedback. A changed criterion
   advances the revision. Scope current suggestions to it. Clear decisions
   can stay local. Ambiguity can use the configured provider. A provider
   error alone cannot attach evidence or block the Timeline.
5. **Accept**, **Reject** and **Undo** affect candidate-owned membership
   and append examples or a clear event. Preserve independent manual and
   automatic claims. **Move** refreshes both topics and can be undone.
   Explicit moves create no automatic New badge. Opening the surface alone
   never acknowledges evidence. Acknowledge only through the seen generation
   when explicitly selecting a topic.

### What is current?

[Understanding](../internal/engine/living_topics.go) coalesces evidence
changes. Unchanged digests can skip synthesis. Explicit refresh can request
reevaluation. Material history tracks normalized claim changes, including
temporal transitions. Extra corroboration alone need not produce a delta.

`current-projection-v5` separates current, historical or unknown time from
announced, ongoing, completed, cancelled or unknown event status. A completed
event can still be the latest known fact. Require a checked excerpt from
retained source text and its evidence ID for a terminal state. A passed
deadline, missing claim, generated title or neighboring event cannot prove
completion. Keep unsupported conclusions uncertain in prose as well as
labels. A matching quote proves attribution only.

Only supported current claims from a current projection can inform current
Library or related-context matches. Older snapshots stay immutable and may
show **Refresh needed**. A new projection cannot make old evidence newer.
See the [temporal rules](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/living-topics-current-projection-v4.md) and [proof cases](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/living-topics-lifecycle-proof-v5.md).

## Play and recover media

Start with a poster and explicit Play. Keep one player active. Pause when
it leaves the viewport and never resume just because it returned. Preserve
the native post fallback. A captured URL alone proves neither decoding nor
future availability.

[Video identity](../internal/store/video_identity.go) derives from stored
evidence. Bind `assetRef` to card, source, role, owner and asset. Bind
`candidateRef` to the admitted URL and replacement generation. A different
signature or generation invalidates it. Never replace a stream by array
position, poster or caller-supplied identity.

| Source | Required match |
| --- | --- |
| X | Exact status and matching numeric asset. A quoted post needs its own distinct owner. A generic image poster needs same-video-entity proof for MP4 recovery. |
| Instagram | Case-sensitive shortcode, account, parent and child with consistent siblings. Reject ambiguous or duplicate bindings. |
| LinkedIn | Matching native post and player. A single video without a durable child ID still cannot override a conflicting activity. |
| Facebook | Canonical post or video route with matching identity. Use single-video authority only where unambiguous. |

### Streaming and recovery limits

The [HLS player](../internal/httpapi/web/timeline-hls-player.js) uses
[local hls.js](../internal/httpapi/web/vendor/README.md), with workers off.
[Policies](../internal/httpapi/web/timeline-hls-policies.js) authorize every
request and validate every playlist before use. Reject redirects, omit
credentials and referrers. Bound requests to 15 seconds, playlists to
64 KiB, resources to 12 MiB and the full session to 64 MiB including
audio, retries, quality changes and seeks. Required audio failure stops
video. Manual quality applies to future fragments. Dispose cancels work
and ignores late events.

The [UHD pilot](../internal/httpapi/web/timeline-hls-uhd.js) requires a
lower fallback, verified smooth supported AVC/AAC, SDR 3840×2160 at
up to 30 fps and 35 Mbps, plus short validated video and audio playlists.
Only an admitted UHD video segment can raise the resource limit to 32 MiB
and the total once to 128 MiB without resetting consumed bytes. See
[preflight cases](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/timeline-hls-player.md).

Distinguish `missing_media`, `unresolved_video` (poster or metadata only)
and `playback_error`. **Recapture video** requires an explicit request
for unresolved video on a supported native post. No capture on render.
Try the same post in the background. Keep the saved poster if unavailable.
An explicit foreground attempt requires the matching unavailable
background result. A [playback repair](../internal/store/video_recovery.go)
must replace the failed URL. Keep evidence for unrelated assets intact.

After an Instagram Play request, prefer an alternate candidate. A visible
current player can try one [same-slot range](../internal/httpapi/instagram_video.go)
on a supported pre-metadata failure. Recheck the exact unexpired binding,
single range, public host and matching 206 MP4 response. No caller-chosen
destination, credentials, proxy or redirect. Limit to 8 MiB, three
concurrent ranges and 60 seconds per request. Cancel on pause or visibility
loss. The page-local recovery queue deduplicates up to 64 failed post/URL
pairs and waits for idle. Resume only a current visible request within two
minutes. See [recovery conditions](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/instagram-video-recovery.md).

### Export a post

**Copy original URL** writes only the validated link. **Screenshot full
post** calls [the compositor](../internal/httpapi/post_screenshot.go) with
`timelineId` and light or dark theme. Render stored evidence including
quotes, ordered media, posters and unavailable placeholders. Exclude
controls, private context, memory and AI assessments. The resulting PNG shows
the stored capture in AkuBrowser's layout.

Use a fresh isolated renderer with no account, cookies or extensions.
Allow one export at a time. Fetch only approved public raster assets.
Verify process exit before cleanup. Preserve a root with uncertain cleanup.
At 800 pixels wide, split above 8,192 pixels of height into contiguous
parts. The 90-second, 262,144-pixel height and 40 MiB base64 limits fail
the entire output. [Export checks](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/post-screenshot-export.md)
describe asset bounds and clipboard fallback.

## Retention and repair

[Schema 31](../internal/store/schema.go) is the current source boundary.
Use [the migration registry](../internal/store/migration_registry.go) and
the intended binary's database inspection for compatibility. Do not infer
an installed schema from this page.

- **Operational history.** Only expired terminal sessions qualify. Respect
  the 30, 60 or 90 day selection. Protect live prepared work and in-flight
  topic routing. Storage pressure cannot evict a young session. Preserve
  learning, origin status, presentation and bounded evidence before deleting
  eligible parents. Missing historical diagnostics can be legitimate.
- **Visible Timeline.** [Retention](../internal/store/timeline_retention.go)
  uses presentation time, including the reveal time of prepared cards.
  Protect the first 14 days. From 14 to 30 days remove only as needed
  above 500 cards or 10 MiB logical payload. At 30 days remove eligible
  cards routinely, oldest first. Protect hidden or undated cards and
  pending routing, recapture and provenance jobs.
- **Durable records.** Semantic reports retain evidence independently
  of the original card. Corrections, feedback and memory have separate
  owners. A historical ID does not guarantee an operational parent.
  Never synthesize a successful legacy status.

`GET /api/timeline/storage` distinguishes planned `wouldRemove*` from
actual `removed*` in [active receipts](../internal/store/timeline_retention_active.go).
Keep at most 128 aggregate receipts. `needsAttention` can mean too little
eligible material. Logical card bytes, allocated database space and
physical disk use differ.

[Database health](../internal/store/database_health.go) checks SQLite
integrity, foreign-key enforcement and current application references.
Check `GET /api/database/health`. A problem pauses new updates and retention
while keeping inspection available. Show the decision once per issue
fingerprint. **Later** preserves the block. Reopen Settings → Database.

Prefer **Back up and clean**. An explicit cleanup requires current
fingerprint, confirmation and backup choice, with no active session or
recapture. Reopen the backup read-only and verify the same preexisting
issue. Reject a changed fingerprint. Hold the writer across preflight,
learning projection, allowlisted operational cleanup and postflight.
Roll back on any failure. Unknown damage or durable Memory issues require
manual repair. Cleanup cannot promise a smaller file. **Full reset** is
a separate operation with [its own safeguards](https://github.com/abangkis/AkuBrowser/blob/main/PRIVACY.md).

## Check a change

Run offline UI tests from AkuSidecar. These use controlled data and cannot
verify a real browser, live media host or installed application.

```powershell
node --test --test-isolation=none test/timeline-background-refresh.test.mjs test/timeline-refresh-coordinator.test.mjs test/timeline-refresh-ui.test.mjs test/timeline-conversations.test.mjs
node --test --test-isolation=none test/brief.test.mjs test/discovery.test.mjs test/library-state.test.mjs test/library-review.test.mjs test/living-topics-state.test.mjs
```

One conversation case needs a synthetic LinkedIn fixture. Set
`AKU_REPLY_FIXTURE_OBSERVATION` and `AKU_REPLY_FIXTURE_TIMELINE` to two
distinct, unused JSON paths in a disposable project build directory.
Run the [adapter test](../internal/collection/workerassets/shared/test/adapter-extract.test.mjs)
with Node first, then `go test -count=1 -run '^TestLinkedInReplyContractStoresAndProjectsPostParent$' ./internal/store`.
The [Store test](../internal/store/timeline_relations_test.go) turns the
observation into the [UI test](../test/timeline-conversations.test.mjs)
input. Run the first command above with those paths still set, then clear
them. Without the Timeline file setting the cross-component case is skipped.

**Back** · [Troubleshooting](../README.md#diagnose-a-run) · [Database procedures](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/database-maintenance.md)
