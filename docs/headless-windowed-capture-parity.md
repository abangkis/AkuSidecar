# Headless and windowed capture comparison

Source audit: 5 October 2026. Windowed refers to AkuBridge's visible-browser capture pipeline; native reader display alone is not a capture pipeline. Quiet/hidden browser is a separate backend. This comparison focuses on the X text incident and the shared capture boundaries, not a live parity certification for every source.

## A1: shared X HLS acquisition, 12 November 2026

The source-local A1 increment uses `AkuBoundedCapturePolicy.xPlaybackUrl` in
Windowed extraction and the Headless X extractor. It reuses the existing
poster/master-playlist asset binding and MP4 preference; there is no second HLS
parser. The X worker stages the same provenance-hashed
`AkuBridge/bounded-capture-policy.js` asset. Its current SHA-256 is
`4c6de5951fdde2a72d32c70013d46a919c34b63fc4065fda57875ae2f7d4a32a`.

Headless retains an internal poster until structured/passive enrichment has had
its opportunity to supply an owned MP4. Observation then reapplies the shared
policy and projects a valid poster/playback pair as inline video. An observed
URL is reported as `owned_playback_url_observed` with
`video_playback_unverified`; it does not establish successful playback or
complete capture quality. Primary and quoted media retain separate DOM scopes
and separate poster/stream pairs. Failed, foreign, variant-only and unmatched
playlist evidence leaves the original poster available.

This increment performs no source navigation, playback, permission expansion,
session transfer or runtime activation. Native X's expansion, freshness,
quote-navigation and temporary-page restrictions remain unchanged. CSS media
extraction and full-text authority remain separate later increments.

The new `x-hls-acquisition-parity.test.mjs` compares actual Windowed `findMedia`
with the actual Headless extractor and Observation JSON. Controlled seams cover
identity/discovery/text and page transport. Cases include owned HLS, direct and
structured MP4 precedence, quote isolation, unsafe URLs/posters, failed or
variant-only playlists, shared-asset provenance and native-capability capture
composition. A missing-helper negative control reproduces the previous
acquisition mismatch in memory. These are offline fixtures, not real-source or
rendered-playback qualification.

Final validation: Bridge's canonical `npm test` passed 599/599; the serial
worker suite passed 277 with two existing opt-in skips (279 total). The A1
fixture file passed 23/23, including the missing-helper negative control and
native-capability composition. The existing Go HTTP HLS recapture/Timeline
projection regression passed. Extension package verification and diff checks
passed. An earlier parallel worker run hit the 30 ms text-recovery timing
assertion; its log is retained beside the final passing serial log.

Ignored project-local evidence is under `build/a1-x-hls-20261112/` in Sidecar
and Bridge. Sidecar's `source-and-package-provenance.json` records both consumer
source hashes and the daily/main package manifests; both include the policy
hash above. Package construction is not bootstrap acceptance. At the A1
checkpoint, the native-owner bootstrap test failed because the sealed loader treated
`navigation-catalog.json` as JavaScript. A diagnostic package with A1's embedded
modules reverted to HEAD reproduces the same syntax failure; see
`native-owner/baseline-bootstrap-proof.json`. No loader fix or package/runtime
activation is included in A1.

### Native JSON loader follow-up, 12 November 2026

The package loader now returns Node's `json` module format for an embedded
`.json` entry and `module` for JavaScript. It still resolves only the package's
pinned module table; it does not read mutable sibling source or fall back to
external files. The manifest schema and source-byte hashes are unchanged.

`scripts/native-json-package-bootstrap.test.mjs` reproduces the original failure
for manual, daily and main transport packages before the fix. With the fix,
all three packages pass their actual bootstrap protocol after relocation into
a directory without the embedded source tree. Each package builds reproducibly
and its manifest pins the original navigation-catalog JSON bytes. The main
transport check uses an isolated Windows named pipe and confirms zero CDP
output. No initialize, seed, source or capture operation is sent.

Validation passed: three new bootstrap cases, eleven existing owner/package
checks and 41 daily-package/provenance/rollback checks, with no failures or
skips on Windows. Syntax and diff checks also pass. The earlier bootstrap
blocker is resolved in source and offline package testing; runtime activation,
browser/session access and live capture remain unperformed. Evidence and
retained package manifests are under `build/native-json-loader-20261112/`.

## A2: shared X DOM and CSS media extraction, 12 November 2026

Windowed `findMedia` and the Headless X extractor now call the same
`AkuBoundedCapturePolicy.extractXDOMMedia` implementation. Selectors, trusted
roots, background groups and image exclusions come from the X adapter; URL,
geometry, deduplication and playback ranking use the existing shared policy.
Headless no longer maintains a separate DOM media collector.

The collector observes DOM images, video posters and `source[src]`, inline and
computed CSS backgrounds, and image alternatives in `srcset`, `data-src` and
`data-original`. It excludes avatars, unsupported URLs and quoted descendants
from the primary scope. Quoted media is collected separately. Each selector
result and the accumulated candidate list are limited to 128 entries; normalized
output retains the existing 20-media ceiling. Truncation is exposed on the
collector result as `bounded`, not as a complete-capture claim.

Headless hydration metadata follows the selected candidate after deduplication.
An image is decoded only when its selected URL matches the observed current
image source and complete/natural geometry confirms decode. CSS backgrounds are
reported as `css_background_observed` with `loaded: false`; geometry alone does
not prove decode. Video ready-state metadata remains distinct from successful
playback. A1's owned HLS acquisition and MP4 precedence remain shared, and
structured/passive enrichment retains its opportunity to provide an owned MP4.

The policy asset SHA-256 for this increment is
`2e7a145e6dd74dc3957cf05d32f271910b90046e18ded9179f040464733e5a3d`.
The offline daily and main package manifests pin those same bytes. Consumer
source hashes, package manifests and retained logs are recorded under
`build/a2-x-dom-css-20261112/` in Sidecar; Bridge's final suite log uses the same
project-local evidence directory name. These packages include the existing
working-tree inputs and are evidence artifacts, not activation candidates.

Validation: the new `x-dom-css-media-parity.test.mjs` passes 26 tests through the
actual Windowed function, Headless extractor and Observation JSON, including a
negative control for a missing collector. Cases cover legacy/wrapped media,
CSS/DOM alternatives, ownership, provenance, deduplication, geometry, URL
rejection, collection limits and shared-asset identity. Bridge passes 599 tests;
the serial worker suite passes 303 with two existing opt-in skips (305 total).
All 55 native package/bootstrap regressions pass, including the JSON loader
checks. Extension package verification also passes. Synthetic DOM fixtures do
not certify current live X markup or rendered playback.

This increment performs no runtime activation, browser/session access, live
capture, source mutation, text expansion or new navigation. A3 text mutation and
live qualification remain separate work. Roadmap closure is not implied by
source implementation or offline verification.

## A3: shared X full-text semantics, 15 November 2026

This source-local increment verifies the actual X adapter against the same
reconstructed wrapped post in Windowed, Headless and native detect-only modes.
It reuses the inline-control discovery, authored-text/root reader and quote
exclusion already present in the local source baseline. Those earlier local
changes were not included in the A2 publication pair (Bridge `ec93594`, Sidecar
`f499d53`); the complete A3 publication package includes them with this increment.

Windowed expansion now uses the X adapter's authored-text reader, as Headless
already does. An actual inline control is excluded, while authored words ending
in “Show more” remain text. Collapse detection uses the shared expansion-control
helper. No worker-specific selector list or second text parser is introduced.

The shared expansion primitive pins the X post's canonical identity before the
click and checks it during polling. Windowed can expand an identified feed post;
on a detail route it must match that post. Headless additionally requires an
exact detail permalink. Missing/conflicting identity, a different or quoted post
route, owner replacement, route change, and unsuccessful expansion cannot be
reported as successful full-text recovery. Other adapters retain their existing
expansion contract.

Native X capability flags are unchanged: expansion, freshness mutation, quote
navigation and temporary detail pages remain disabled. Recognized collapsed
text stays partial with `permalink_capture_unavailable`, even when a caller
supplies permissive mutation options and a temporary-page function. This does
not deliver native full-text expansion or complete the whole A3 roadmap scope.

Validation uses `test/x-full-text-parity.test.mjs` under the Headless worker.
It loads the actual X adapter, shared assets, Windowed `expandSourceContent`
and Headless extractor in an isolated offline Chrome DOM. Ten scenarios run in
each of three modes, covering inline controls, quote isolation, authored labels,
feed/detail distinction, wrong/quote routes, missing identity, changed owner or
route, and stalled expansion. Native capture orchestration also consumes its
real-DOM snapshot with synthetic transport and verifies zero temporary pages.
The browser test is opt-in through `AKU_OFFLINE_CHROME`; the explicit run passed.
The fixture reconstructs markup and controls the route; it is not captured live
X DOM and does not execute the surrounding Windowed pipeline or daily-owner RPC.

Final offline validation: Bridge 636 passed; serial worker suite 306 passed and
three opt-in tests skipped (309 total); native package/bootstrap suites 55
passed. The new browser test was run separately with no skip. Extension package
verification and diff checks passed. Logs and generated fixture profiles/results
are under each project's `build/a3-shared-text-20261115/` directory. No production
activation, live capture, native capability expansion, commit or push is part of
this implementation checkpoint.

### A3 publication review, 15 November 2026

The isolated publication pair is based on Bridge `f5064f7` and Sidecar
`f499d53`. Review includes the previously unpublished inline detection and
authored reader, shared owner guards, Headless composition, unit tests, and both
real-DOM fixtures. Only four files per repository belong to this package;
development-package retention changes and experiments are excluded.

The exact publication pair passes 636 Bridge tests, 306 worker tests (three
opt-in skips), 55 native package/bootstrap tests, the separately enabled
30-scenario full-text browser fixture, and the shared-DOM X baseline. Extension
package verification and diff checks pass. The baseline fixture now keeps its
temporary profiles under the Sidecar build directory. Review found no blocker
within this bounded source/offline scope. Runtime activation and live capture
remain unperformed, and native capabilities remain unchanged.

## A4: shared X candidate-quality assessment, 15 November 2026

The baseline comparison used equivalent normalized candidates and facts with
the actual X adapter evidence profile. Windowed already evaluated these facts;
Headless projected `unverified` metadata without an equivalent assessment.

| Fixture | Existing Windowed assessment | Independent boundary retained |
| --- | --- | --- |
| Ready authored text or media-only evidence | `complete` | This is evidence assessment, not live verification. |
| Missing owned media with available text | `usable_degraded` | Existing owned-media policy does not trigger a quality retry when text provides usable evidence. |
| Unresolved video poster | Generic evidence can be `complete` | Playback remains unresolved/unverified. |
| Collapsed text | Generic evidence can be `complete` | Text completeness remains partial. |
| Empty detected evidence | `retryable` with budget, `invalid` when exhausted | Recovery authority belongs to the controller. |
| Ambiguous native identity | Evaluator alone is not an identity verifier | Existing extractor/admission guards reject the candidate. |

The selected change reuses the existing evaluator rather than changing verdict
semantics. Windowed X and the Headless extractor use one DOM-fact observer with
the adapter's selectors and media ownership rules. Only a versioned, allowlisted
boolean fact record crosses the observation boundary. The actual shared policy
and X adapter are loaded from provenance-hashed assets for terminal assessment
after Headless text/media normalization. Page-provided verdicts and profiles
are not authoritative.

Headless adds a nested `captureQuality.assessment`; its outer `status` stays
`unverified`, and text/playback limitations remain independent. Terminal
assessment has zero quality retries remaining. No aggregate quality verdict is
added to coverage, so this change does not enable complete-quality follow-up
planning, extra retries, source mutation, temporary pages or stronger admission.
Native capabilities and existing per-source recovery controllers are unchanged.

Baseline evidence is retained in `build/a4-x-quality-20261115/before.json`.
This increment is offline implementation and comparison, not live source,
playback, daily-owner acceptance or roadmap closure.

Validation: the new `x-candidate-quality-parity.test.mjs` passes 10 cases with
the explicit offline Chrome opt-in. It compares the actual Windowed quality
function with final Headless projection and uses the actual X adapter plus
Windowed media observer in a reconstructed browser DOM. Cases cover owned,
foreign and quoted media, collapsed text, unresolved video, empty evidence,
remaining/exhausted retry budget, final recovered text/media, rejected supplied
verdicts, and missing policy contracts. Native capture composition records zero
temporary pages, quote clicks and mutation grants; daily-owner RPC is not run.
Deadline and retry execution remain controller responsibilities; the terminal
assessment does not claim a new recovery allowance.

Final suites: Bridge 636 passed; worker 315 passed with four opt-in skips
(319 total); native package/bootstrap 55 passed. The A4 browser fixture was
run separately with no skip. Extension package verification and diff checks
pass. Two old hand-built asset fixtures now include the required quality policy;
the initial failing worker log and passing corrected log are retained under
`build/a4-x-quality-20261115/`. No activation, live capture, commit or push is
included in this implementation checkpoint.

### A4 publication review, 15 November 2026

The isolated publication pair starts from Bridge `7a3ce93` and Sidecar
`815c1e3`. Only two Bridge and nine Sidecar files are included: shared policy,
consumer wiring, parity/regression fixtures and this documentation. Local
development-package retention work and experiments are excluded.

The exact publication pair passes 636 Bridge tests, 315 worker tests with four
opt-in skips, 55 native package/bootstrap tests, and all 10 A4 parity tests with
the explicit offline browser opt-in. Extension package verification and diff
checks pass. Review found no blocker within this scope. Assessment remains
nested, with unverified status and controller authority unchanged. Activation,
live source capture and daily-owner end-to-end acceptance are not part of this
publication.

## X wrapped feed markup, 8 November 2026

In the Windowed capture profile, DevTools confirmed that X rendered complete
posts with status routes on `role="link"` wrappers around `main article`.
The legacy tweet, author, and body markers were missing. AkuBridge `x-dom-v24`
recognizes this layout alongside the legacy layout and preserves primary and
quoted evidence separately. Offline checks included a wrapped placeholder and
verified that its URL alone does not make it ready.

The development Windowed trial (`session_c5bbfbb40dcd77f96f1a375b74de4c38`)
reached `feed_ready` and saved one X item to Timeline from four evaluated
candidates. SQLite confirmed the observation and item. Smart dedup stayed
enabled and both Native collectors stayed disabled. The development Bridge
heartbeat remained compatible with Sidecar and reported an adapter-version
warning against its `x-dom-v23` release reference.

The Headless X collector still requires an own timestamp anchor for primary
identity. Loading the updated shared adapter alone leaves wrapped posts without
that anchor ineligible. Headless needs to consume the shared identity evidence
and retain its existing ambiguity and continuation guards before this layout can
be qualified in that backend.

## Five approved source parity improvements, 12 October 2026

The follow-up implementation closes all five source gaps identified below.
Shared parsers and source contracts remain in AkuBridge; owned headless uses
its existing controller, page authority, deadlines and continuation frontier.
This is offline source validation, not a live parity certification.

| Capability | Implemented headless behavior | Guard or remaining limit |
| --- | --- | --- |
| Passive X response evidence | Installs the original shared response observer and media runtime before navigation on owned source and text-recovery pages. The shared reply parser can use exact response-only parent IDs; media/avatar fallback reuses shared validators. | Never installs hooks on borrowed Quiet pages. Cache is bounded, memory-only and worker-scoped, with the shared media/avatar TTL and count limits. No raw response body leaves the page. |
| Collapsed Instagram/LinkedIn text | Uses shared expansion primitives and each adapter's expansion policy before capture. | Requires explicit first-round mutation authority, a live deadline, an owned text control and matching route/post identity. LinkedIn restores through the shared helper when safe; Instagram retains its existing `restorable: false` policy. |
| X/Facebook authored links | Extracts source-owned content links and forwards them through Observation. | HTTPS-only, bounded URL/text lengths, deduplicated and capped at 20. Quote, comment and nested-post links are excluded by source ownership. |
| X AI-origin presentation | Calls the existing X `extractPresentation` parser and preserves the result in Observation. | Platform/media labels remain presentation evidence, separate from authored text and model judgments. |
| LinkedIn pending-feed reveal | Enables a pure headless capability contract for the canonical LinkedIn feed and exact native ID/permalink agreement, using the existing generic freshness controller. | First round only, with reveal and same-tab mutation authority. New primary identity or normalized primary text must qualify; reorder, engagement and quote-only changes do not. Round two, explicit targets and borrowed pages do not reveal. Facebook/Instagram freshness contracts remain disabled. |

Passive X playback fallback upgrades only an existing unresolved DOM poster for
the same native post and matching poster path. Progressive MP4 admission uses
the existing resolver; a generic poster additionally needs the shared
same-media-entity tuple proof. Foreign, duplicate, ambiguous, unsafe and adaptive
URL evidence cannot upgrade it. Existing inline media is not attributed to a
different poster's recovery. An observed URL remains playback-unverified.

Regression fixtures cover the real X response observer/runtime through shared
reply extraction and Observation, passive cache isolation and deadlines, actual
adapter expansion and guarded restoration, link/presentation forwarding, and
LinkedIn freshness qualification and continuation. Freshness collection phases
also propagate their shorter deadline into in-page expansion. Activation needs
Sidecar worker and Bridge asset staging/rebuild followed by a separately
authorized restart; this pass performs no live capture, installation/upgrade
test, stored-record rewrite or runtime change.

## X reply forwarding and initial gap audit, 12 October 2026

The headless X collector now invokes the same `extractDirectContext` method
from `AkuBridge/adapters/x-adapter.js` used by windowed capture. The observation
converter retains and clones X relations with the domain's eight-relation
ceiling. No new reply parser or inference from authored text was introduced.
Exact DOM reply links can identify the parent; a unique visible parent supplies
captured text, while absent or ambiguous parent evidence remains reference-only.
Quote and reply relations remain separate. The existing Related Context
projection still excludes X quotes and can resolve an exact reply parent from
retained local Timeline evidence or a full Memory copy independently of lexical
suggestion eligibility.

Source regression fixtures exercise the real X adapter, headless collector,
Observation conversion and Related Context UI cue. They cover explicit DOM
identity, an available shared-runtime response lookup, self/ambiguous rejection,
quote/reply separation, cloning and bounds. The response-lookup fixture does not
claim that owned headless installs the windowed passive observer. The separate
passive-observer fixture added in the follow-up implementation exercises that
installation and response-only reply path. Runtime
activation requires rebuilding/staging and restarting Sidecar; no existing
stored records are rewritten by this change.

The initial source comparison found the following gaps before the five approved
improvements above. This table records the diagnosis at that point; its headless
gap column does not describe the current implemented source:

| Capability | Windowed path | Headless gap and impact | Suggested priority |
| --- | --- | --- | --- |
| Passive X response evidence | `source-access-policy.js` installs `x-response-evidence-adapter.js` and `x-media-evidence-runtime.js` at document start. The shared X parser consults its exact reply-target lookup. | The owned headless X asset list does not install those scripts. Reply forwarding now works with available DOM evidence, but response-only parent IDs still cannot be recovered. Passive media/avatar caches are also absent; the separate structured media resolver remains available. Borrowed backends must be assessed separately. | First: exact reply identity; later: media/avatar fallback. |
| Collapsed Instagram/LinkedIn text | `content-script.js` uses the shared bounded expansion/restoration contract before extracting each post. | `vendor/adapter-extract.js` detects collapsed text without executing the expansion contract. DOM captions/bodies may remain partial, although structured Instagram caption recovery can fill some cases. | High: reuse the expansion contract within backend authority and deadlines. |
| X/Facebook post links | `content-script.js` extracts deduplicated links from the source content root. | The custom X/Facebook extractors do not emit primary post links, and `observation.mjs` retains links only for Instagram/LinkedIn. URLs present in authored text do not become structured link evidence. | Medium: retain source-owned content links without borrowing quote/comment links. |
| X AI-origin presentation signals | The X adapter's `extractPresentation` supplies media-scoped platform AI labels to windowed blocks. | `vendor/x-extract.js` does not call that method or emit presentation, so those X origin signals are lost before conversion. | Medium: reuse the existing presentation parser. |
| LinkedIn pending-feed reveal | Its shared adapter declares `revealSupported: true` for the windowed freshness controller. | Its headless freshness contract is explicitly disabled, so headless cannot use the bounded reveal/qualification path available for X. This is a deliberate capability gate awaiting LinkedIn-specific route/identity rules and validation, rather than a serialization bug. | Medium: define and verify that contract before enabling it. |

Core identity, source adapters, quoted content, expected media, structured media
resolvers, text primitives and local Related Context projection are shared or
already supported. Backend-specific page ownership, navigation, freshness,
frontier, leases and retry controllers remain intentional differences; this
audit does not propose collapsing them. This is a source assessment, not live
capture or install/upgrade acceptance.

## LinkedIn video readiness and recovery, 10 October 2026

Two headless recaptures of Peter Gould's LinkedIn post
`ugcPost:7514519298036576256` found the correct authenticated post but returned
only its poster, with `no_match` from the shared Video.js reader. Both finished
in about two seconds. A poster marked as video had satisfied the collector's
missing-media check despite having no playback URL.

For LinkedIn and Instagram, the headless DOM collector now keeps video unresolved
until a playback URL is observed. Readiness also checks poster-only evidence when
the old missing-media flag is empty. Hydration remains within the existing
three-second media settle ceiling and enclosing source/capture deadline. X's
poster hydration behavior remains separate.

LinkedIn reuses `AkuBridge/linkedin-main-world-media-resolver.js`, with one retry
after 150 ms only for expected video without playback and an empty `no_match`.
At most four posts per snapshot may retry, within one shared three-second retry
window, with 100 ms reserved before the enclosing deadline. Each resolver probe
remains bounded to 1,200 ms, 16 players and 3,000 traversal nodes. Foreign or
ambiguous candidates, rejected media, invalid results and evaluation errors do
not authorize a retry. No player is started, and no user window is activated.

The common additional-media wrapper and observation coverage retain bounded
counts for player roots, resolved players, direct/adaptive URL evidence, native
URN association and traversal, plus attempt/skip/retry outcomes. Missing counts
remain null. Diagnostic records contain no signed CDN URLs, player IDs, raw
HTML or exception text. Exact native identity and the existing progressive URL
allowlist stay required; adaptive streams remain unsupported.

Fixtures exercise the actual shared reader through delayed hydration, identity
and URL rejection, retry/deadline limits, privacy-safe serialization and source
readiness. An observed playback URL remains `video_playback_unverified`. A live
recapture after a separately requested rebuild/restart is still needed to assess
the reported post; existing evidence and the running service are not rewritten
by this source change.

## Bounded Instagram native video recovery, 9 October 2026

Feed video that remains unresolved after the existing structured-media pass can
now use an owned temporary headless page. The capture controller keeps its feed
page and continuation frontier intact. Quiet/borrowed browser mode, explicit
native-target capture, image-only posts and posts with an inline video URL do
not use this fallback.

The recovery ceiling is two distinct post identities per capture, six seconds
per target and ten seconds total, within the enclosing deadline with 500 ms
reserved for capture completion. A target receives at most three hydration
probes. Outcomes are cached across scroll snapshots, and the temporary page is
closed in the controller's `finally` path, including failure. Cleanup failure
is surfaced; no user windows are closed.

Both existing Bridge MAIN-world readers are reused: the structured feed reader
provides the native shortcode, author and caption, and the structured media
reader resolves owned playback URLs. Requested ID/permalink, actual native
route, author and a matching original poster path (when one exists) must agree.
Native carousel order is preserved, with a poster upgraded to video only once.
Failed recovery retains the feed evidence and records an outcome without raw
HTML or signed CDN URLs in the diagnostic fields.

The shared Instagram adapter excludes standalone English/Indonesian interface
labels such as "Suggested for you" from DOM caption candidates. Native
structured caption enrichment may fill an empty caption only for the same
post/author; an existing substantive caption still requires a compatible prefix.
This extraction fix applies to headless and windowed capture.

`mediaEvidence.nativeVideoFallback` and bounded coverage counters distinguish
attempts, recovered URLs and skipped targets. Success is
`owned_playback_url_observed`, with `video_playback_unverified`; it is not proof
of full playback. Regression fixtures exercise the real shared readers on a
mixed image/video carousel, identity failures, limits, cleanup, caption guards
and the capture/frontier integration. Existing stored posts are not rewritten.

## Shared contracts and separate controllers

Headless injects AkuBridge's source-adapter runtime and adapters, including
shared X selectors, text and quote parsing, expansion policy (12 attempts at
40 ms), and expected-media rules. Its worker owns admission, hydration,
navigation, recovery, and serialization separately from the Windowed
`AkuBridge/content-script.js` controller. The X wrapped-markup update above
identifies a remaining identity admission difference.

| Capability | Windowed AkuBridge | Headless worker | Difference / reuse boundary |
| --- | --- | --- | --- |
| Text extraction and expansion | `content-script.js` uses shared primitives before extracting each block and records expansion state; restorable adapters restore their controls. | X expands only on the matching native detail route; Instagram/LinkedIn use shared expansion on an authorized first-round own content root. Unresolved collapse remains partial. | Expansion rules are shared; backend authority, deadline and recovery navigation remain separate. |
| Full X text recovery | The examined Bridge path expands the visible block. Its `recoverPermalinks` hook recovers identity URLs, not full text through a second page. | `x-text-recovery.mjs` navigates an owned temporary page, checks exact identity and accepts only longer, resolved text. | This is an additional headless capability with its own latency budget and failure modes. |
| Primary and quoted identity | X adapter extracts legacy timestamp permalinks or the wrapped post route, quoted fields, and reply semantics. | Adds exactly-one-own-permalink admission and `XHeadlessQuoteIdentity` evidence/probing. Primary admission still reads timestamp anchors. | Use shared identity evidence while preserving Headless identity safeguards. |
| Media | Adapter media rules plus Bridge's media/quality recovery and persistent evidence integrations. | Shared selectors/expected kinds, worker DOM observations, structured-media resolution and bounded passive X response fallback. | Headless response caches stay in worker memory; this does not establish identical recovery, persistence or playback verification. |
| Quality and retry | `content-script.js` evaluates per-block quality and retries within `qualityRetryBudget` and operation deadline. | Observation keeps explicit limitations; X text recovery has its own bounded retry and outcome cache. | Quality pipelines and diagnostic schemas differ. |
| Freshness | Source adapter wake/reveal policies are executed by Bridge, including wake/reveal observations. | X and LinkedIn initial headless feed capture probe the shared pending control, activate it once when allowed, and qualify primary identity/content changes. Facebook/Instagram remain unverified. | Qualification covers supported controls and within-capture changes; it does not establish global feed freshness or full Bridge wake parity. |
| Feed continuation | Bridge tracks frontier and anchor matching in its tab. | Worker tracks per-source frontier, validates continuation anchors and bounds scroll rounds. Temporary text recovery leaves retained feed navigation alone. | Similar concepts, separate state and controllers. |
| User window ownership | Captures the existing browser surface under Bridge permissions. | Owns headless pages; native-reader ownership can block profile access until explicit user closure. | Browser lifecycle must remain backend-specific; no silent closure of user windows. |

Evidence: `AkuBridge/adapters/x-adapter.js` (`contentExpansion`, quote/identity/media/freshness contracts); `AkuBridge/content-script.js` (`recoverPermalinks`, `expandSourceContent`, `evaluateBlockQuality`, continuation); `internal/collection/headless/worker/vendor/x-extract.js`; `capture.mjs`; `observation.mjs`; `x-text-recovery.mjs`.

## Reported truncated post and scoped fix

The Darek Gusto post `2106867448746021278` was stored with 276 characters, `requires_permalink_capture`, `text_may_be_collapsed` and `permalink_capture_timeout`. Timeline rendered all stored text. Its Show more threshold (420 characters / 6 logical lines) did not apply; UI expansion cannot recover missing source text.

Before this fix, recovery allowed 3 targets, 3 seconds per target and 6 seconds total, caching the first failure. It did poll for hydration within that attempt, but did not retry navigation after a transient failure. The recorded timeout alone does not identify the failed stage.

The fix retains 3 distinct targets and caching, permits at most two attempts per target only for timeout or capture failure, and uses an 8-second per-target / 18-second shared recovery ceiling. The first attempt gets at most half the target budget. Neither attempt can exceed the enclosing capture deadline. Identity mismatch, login/challenge/unavailable and unresolved collapse are not retried. A settled temporary-page setup rejection can be retried; a still-pending setup is reused to avoid leaking owned pages.

`captureQuality.textRecovery` now records each attempt's stage (`target_setup`, `navigation`, `document_ready`, `asset_injection`, `text_collection` or `deadline`), outcome, limitation, duration and total elapsed time. Original feed media/quotes/engagement remain unchanged. Incomplete text remains explicitly partial if recovery fails. The observation cap of 4,000 code points remains unchanged.

The increased ceiling can add up to 12 seconds to recovery compared with the old shared ceiling, subject to the existing capture deadline. It does not retroactively change stored posts. Activation and recapture of the reported post are separate runtime validation steps.

## Implemented shared boundary

`AkuBridge/capture-primitives.js` is the single implementation for structured text, strict X permalink canonicalization, expansion-label normalization, quote-safe content expansion/restoration, text completeness, text-replacement acceptance, and primary/quote identity decisions. Bridge loads it before its source scripts; the headless worker injects the same hashed asset before its adapters. `capture-primitives.mjs` evaluates that asset in an isolated Node VM for pure recovery rules; it does not maintain a second copy.

Expansion re-resolves the text root after DOM replacement, ignores quote controls, and aborts on route changes or the host deadline. Windowed retains inline expansion and restoration policy; headless X retains its matching-detail-route restriction, while Instagram/LinkedIn require explicit first-round expansion authority. Detect-only policy is preserved. Headless recovery continues to use an owned temporary page without changing the retained feed.

The additive `textCompleteness` contract is `unknown`, `no_collapse_observed`, `expanded`, `recovery_verified`, `truncated`, or `partial`. No collapse control is an observation, not a universal completeness guarantee. Legacy `textStatus` and presentation expansion labels are projected for compatibility. Text replacement still requires exact identity, a resolved candidate, and more code points than the stored excerpt. Failed recovery preserves the original feed evidence.

Primary identity is evaluated through the shared helper, with `identityComparison` recording the legacy/shared decision and agreement. This is comparison metadata; windowed admission is not switched to the worker's exactly-one-permalink gate. Quote decisions share explicit relation/conflict handling, but worker MAIN-world traversal and host-specific evidence acquisition stay separate. Bridge initially compares its observed quote identity without adding MAIN-world traversal or navigation.

Selectors, adapters and structured-media resolvers were already shared. This consolidation does not merge media transport/hydration, quality retry controllers, frontier ownership, profile leases, lifecycle, or scheduler. Headless quality remains `unverified`. The later X freshness phase below reuses pending-control discovery while retaining a separate headless qualification controller.

Both updated components must be staged together: the worker now requires the shared Bridge asset. Deploy/reload/restart and paired authenticated runtime validation remain separate from source-level tests. Old captured posts require recapture; these helpers cannot reconstruct absent text retroactively.

The extension version remains `0.9.2`; runtime revision/build identity moves to `source-adapters-v112` in Bridge and Sidecar's expected identity. This also changes the content-script reinjection guard so an already-injected v111 controller is replaced rather than silently reused.

## Deferred UX consideration: manually opened reader tabs

Incident reported and clarified by the user on 6 October 2026 (Asia/Jakarta): the native reader window contained a tab the user opened manually. Clicking "Tutup jendela post & lanjutkan auto update" caused a brief UI refresh but left the window open. The banner displayed `native reader window contains an unverified page; close it manually`, which was easy to overlook.

The user expected the button to close the entire reader window, including manually opened tabs. Current behavior instead rejects closure when any page in that window is absent from `readerTargets`. This guard already existed in commit `7aeb7c7`; the v112 consolidation did not change the closure path. Collection remains blocked until the reader is released.

User decision: leave current behavior unchanged for now and retain this incident for future consideration. Potential future work, not yet approved: make the blocking page and error more visible, clarify the button's scope, or offer an explicit confirmation to close all tabs in an ownership-verified native reader window. Any such flow must preserve unrelated user windows and verify profile release before resuming headless collection.

## Native post navigation when Windows rejects foreground activation

On 6 October 2026, a trusted native-post click completed profile handoff and reader preparation but the helper reported `windows_activation_rejected`, with the UI still foreground and the reader visible and not minimized. The previous completion path waited for successful foreground activation before dispatching post navigation, leaving the prepared reader at its local marker and blocking headless profile access.

The authorized fix separates foreground verification from one-shot navigation. Only the authenticated direct-reader path can fall back after that exact Windows rejection, with explicit matching focus/visibility diagnostics, a live context, an unexpired binding, and a revalidated marker tab in the original owned window. Changed pages/windows, cancelled or expired requests, missing diagnostics, transport failures and other rejection reasons remain rejected. Normal activation still verifies foreground before navigation.

Fallback navigation reports `foreground: manual_required` and asks the user to select the reader window manually. It does not report successful foreground verification or release the reader's profile ownership. Runtime restart/reload and real Windows activation validation remain separate from source-level regression tests.

## Bounded Darek text validation, 7 October 2026

The user authorized updating the parity QA harness to accept an idle, ready
headless coordinator without a windowed Bridge heartbeat. Browser mode retains
its heartbeat and source-access checks. Both modes still require a healthy
Supervisor, exactly one owner matching the registered Chromium executable,
zero active leases, no native-reader ownership and no pending transition.
Restoration verifies the original effective backend rather than treating an
absent MV3 heartbeat as failed headless restoration.

At 14:24 WIB, the current source worker captured X post
`x:status:2106867448746021278` at its stored canonical Darek permalink. One exact
identity matched; its 431-character primary text matched the user's native-post
screenshot after whitespace normalization, including the final Claude paragraph.
This is a supplementary comparison against the historical screenshot, not a
fresh paired windowed/headless parity claim. The older Timeline record was not
rewritten. The worker explicitly shut down, released the profile, and Supervisor
restored a healthy headless owner. The receipt is
`build/darek-validation-20261007-receipt.json` (local QA artifact).

The owner subsequently opened two native posts and confirmed closing them with
the close-and-resume button. Logs show both navigation requests completing at
14:25:51 and 14:26:00 WIB, with reuse on the second request, followed by profile
release at 14:26:04. The coordinator returned to ready headless with zero leases
and `nativeReaderBlocked: false`.

Immediate batch preparation remained guarded by the existing generation
allowance. No allowance or scheduling setting was changed. After the allowance
became available, scheduler session `session_d9968e0ef48fe6f1e2c966ea398e4ae0`
started at 14:34:11 and completed at 14:35:00 WIB, with X, Instagram and LinkedIn
runs completed without errors. Headless remained ready with zero active leases.
The read-only observer receipt is `build/reader-close-resume-live-20261007.json`.
The deferred manual-tab closure policy remains unchanged.

## X headless freshness phase 1, 7 October 2026

Initial X feed capture already navigates to `/home`; this change does not add
another reload. After hydration, the worker executes the hashed Bridge
`source-freshness-runtime.js` probe. Its additive `activatePending` helper
reuses the adapter's label, visibility and feed/quote exclusion rules and checks
the exact page URL and mutation deadline immediately before clicking.

Only round 1 on an owned `headless_worker` X home page can reveal, and only with
`reveal_if_present`, `wake_and_reveal` and `sameTabMutationAllowed: true`.
Activation is attempted at most once. The phase has a five-second ceiling and
reserves one second of the enclosing capture budget plus time for a final route
check. Explicit native targets, round 2 and Quiet browser mode do not activate
the control. Round 2 retains its original frontier and anchor contract.

After activation, `worker-freshness.mjs` compares direct primary posts with matching
native status IDs and canonical permalinks against the initial snapshot. A new
primary ID or changed normalized primary text qualifies; reordered posts,
engagement counts, author/relative-time labels and quote-only changes do not.
Qualification is scoped to this capture, not historical novelty, chronological
newestness or a guarantee that X exposed all available content.

`coverage.freshness` retains `requestedPolicy` and `workerStatus`, adds `status`,
probe outcome, pending label, bounded added/changed primary counts and elapsed
time. `checked_no_pending` means no supported visible pending control was found.
`verified` means qualifying primary evidence was observed after activation.
`pending_not_revealed`, `preserved`, `not_applicable`, `unavailable`,
`reveal_failed` and `reveal_unverified` preserve the reason rather than claiming
success. `activationAttempts` counts requests; `activationCount` is zero or one
for known outcomes and null when a transport failure leaves the click unknown.
Unverified reveals retain the original snapshot. Route changes, login,
challenges and unavailable-source states fail the capture instead of admitting
the old feed as a successful reveal.

Scheduler cadence, generation allowance, profile leases, user-window ownership,
cross-session deduplication and reasoning cooldown remain unchanged. Instagram,
Facebook and LinkedIn still report freshness as `not_verified` in this worker.
The controller and shared asset are included in runtime provenance and normal
worker staging. Controller, shared DOM-helper and capture/frontier integration
fixtures verify the implemented contract. The runtime qualification below
additionally covers actual feed probes; activation of a naturally appearing
pending control has not yet been observed on the authenticated account.

Validation: 137 worker tests and 395 Bridge tests passed, including the worker's
isolated real-Chromium playback regression. Bridge package verification passed.
Canonical staging produced `build/freshness-x-phase1-20261007/headless-worker`
with the new controller's SHA-256 matching source. This initial source validation
preceded the runtime activation described below.

## Adapter-driven generic headless controller

The headless orchestration now lives in `worker-freshness.mjs` for every source.
There is no X host, status-ID parser or source branch in that controller. Its
deadline, one-attempt activation, route checks, polling, primary-content
comparison and diagnostic outcomes are reused through one implementation.

The optional `feedIdentity` contract supplies `matchesFeedURL(url)` and
`primaryIdentity(post)` independently of freshness activation. The separate
`freshness.verification` policy controls opt-in, mode and version. X owns the `/home`
restriction and exact native-ID/permalink agreement in its adapter. The registry
requires route and identity methods plus reveal support before accepting an
enabled contract. Windowed wake/reveal policy and controller remain unchanged.

`source-freshness-contract.mjs` evaluates the actual provenance-hashed Bridge
adapter asset in a bounded Node VM and exposes only its pure contract methods.
It does not keep a second copy of platform URL or identity rules. The browser
activation helper checks the same adapter's feed-route policy and capability,
plus exact current URL and deadline before the click. Worker staging includes
the shared runtime after each source adapter and hashes both generic modules.

| Source | Headless freshness contract | Existing windowed reveal support |
| --- | --- | --- |
| X | Enabled; same initial-feed behavior as phase 1 | Supported |
| LinkedIn | Explicitly disabled pending source validation | Supported |
| Instagram | Explicitly disabled | Unsupported |
| Facebook | Explicitly disabled | Unsupported |

A disabled, missing, malformed or source-mismatched contract reports
`not_verified` / `source_contract_unsupported` before freshness page evaluation
or mutation. For supported sources, explicit native targets remain
`not_applicable`, later rounds remain `preserved`, and Quiet browser mode remains
`not_applicable`. The generic diagnostic schema is
`aku.headless-source-freshness.v1`; legacy `workerStatus` remains available, with
`source` and `adapterFreshnessVersion` recording the chosen contract.

Adding headless reveal support for another source requires its own verified
route/identity contract and QA; a windowed `revealSupported: true` alone does not
enable it. No additional source was enabled by this refactor. Scheduler,
allowance, leases and user-window ownership retain their existing behavior.

Refactor validation: 148 worker tests and 397 Bridge tests passed, including
explicit-target, frontier, disabled-source capture and synthetic non-X contract
regressions. Bridge package verification passed. Canonical staging produced
`build/freshness-generic-20261007/headless-worker`; its controller and contract
loader hashes match source. Importing the staged worker confirmed X enabled and
the other three adapters disabled. Runtime qualification is recorded below.

## Runtime activation and authenticated qualification

On 7 October 2026, the user authorized restart, extension reload, commit/push
and live testing. The development worker was rebuilt and promoted through
Supervisor at idle. Bridge reload used the product maintenance action with a
temporary Browser transition, verified heartbeat build
`aku-bridge-0.9.2-source-adapters-v112` at 16:02:26 WIB, and restored Headless
ready with zero leases. No persistent collection-mode change was retained.

The first authenticated worker test exposed missing backend identity on the
owned Chromium adapter: capture succeeded, but X freshness was skipped as
`backend_unsupported`. `chrome.mjs` now declares `headless_worker` on its owned
browser handle. A real-Chromium regression verifies that the controller reaches
its probe through that handle. The worker was rebuilt and restarted before
repeating account qualification; 149 worker tests and 397 Bridge tests pass.

The repeat, 16:06:58-16:07:53 WIB, used the running staged worker and production X
round-1 reveal policy. X feed capture returned `checked_no_pending` with an
observed probe and three unique native IDs. No supported pending control was
visible, so no click was attempted. Round 2 returned `preserved`, continued
from scroll 675 to 1350 and captured five unique IDs. The explicit Darek target
returned `not_applicable` / `explicit_target`, exactly one matching primary
identity and 431 characters. It did not rewrite the existing Timeline record.

LinkedIn and Instagram feed captures succeeded with two unique native IDs each
and freshness `not_verified`, as required by their disabled contracts. Facebook
succeeded initially, returned `empty_unverified` on the repeat, then succeeded
in one bounded source-only recheck with one native ID and freshness
`not_verified`. That observation alone does not establish the cause of the
intermittent empty capture; no Facebook adapter recovery was changed.

Each operator test explicitly shut down its worker, confirmed zero owners of
the test profile before restoration, and restored Supervisor-owned Headless
ready with zero leases. QA did not invoke reasoning or write feed observations
into Timeline. Local, ignored receipts are
`build/freshness-reload-20261007-receipt.json`,
`build/freshness-live-20261007-receipt.json` and
`build/freshness-facebook-recheck-20261007-receipt.json`.
Real-account reveal-click qualification remains pending natural availability of
the supported control; fixture activation/identity regressions remain the
evidence for that branch.

## Acquisition telemetry handoff

The engine combines candidate evidence across acquisition rounds but exposes
only the latest round's capture telemetry at the top of `coverage`. Raw round
coverage remains in `coverage.rounds`. Durable pipeline receipts, including
follow-up yield, are retained without overwriting current capture fields or
filling missing latest fields from an earlier round.

Headless now emits the existing windowed keys `performedScrolls` and
`scrollStopReason`, while retaining its legacy `stopReason`. Scroll counts
describe observed movement, using the windowed two-pixel threshold. No movement
ends bounded collection; unavailable position leaves the count unknown. The
normal stop reasons are `not_requested`, `budget_exhausted`, `no_movement` and
`deadline`, with explicit reasons for evidence limits and unavailable position.
A deadline already reached between snapshots retains accepted partial evidence;
an in-flight collection deadline retains the existing failure path.

Planning telemetry is nullable: absent or malformed counts, frontier signals,
and readiness are JSON `null`, rather than false or zero. Native anchor values
remain private; only a validated count reaches the planner. The optional
`frontier.continuationReady` takes precedence over deriving readiness from a
legacy anchor array. Explicit false or unknown readiness prevents continuation
dispatch. Headless retains a frontier only with observed position and native
anchors, and reports missing height or viewport as an unknown candidate signal.
Its overall quality remains partial/unverified; this change does not assert
windowed quality parity or enable the complete-quality local follow-up gate.

Regression coverage follows capture acceptance through the model planner,
persisted continuation, adjacent capture and final evaluation for both backend
telemetry shapes. It checks that both rounds' candidates survive, latest
telemetry is retained, acquisition remains bounded to two rounds, and round two
uses `preserve_frontier` / `detect_only` without further freshness activation.
There is no scheduler, allowance, source-enablement or user-window policy change.

Validation: 149 worker tests pass (one real-Chromium test skipped without its
explicit executable setting). Engine and reasoning suites pass except
`TestHybridFacebookRecaptureAdmitsBrowserDispatchesBridgeAndCleansSurface`, whose
cleanup-generation mismatch also reproduces against pre-change HEAD through an
isolated Go overlay. Authenticated account qualification of the telemetry patch
remains pending runtime activation and subsequent user updates.

## LinkedIn comment parser activation and recapture gap

The development runtime now expects Bridge `source-adapters-v113` and LinkedIn
`linkedin-dom-v21`. The ordinary, untagged `restart-dev.ps1` build was activated
through AkuSupervisor after idle readiness. The restarted service is healthy,
retains Headless mode, and has no session-reuse startup argument or
`auth_session_dev` / `auth_session_fixture` build tag. No login flow was changed.
The canonical runtime identity check and its five regression cases pass.

This activates the SDUI parser support, but does not establish an end-to-end
comment refresh. For the reported UltraBERT post, the live Related Context API
still returns the previously captured `feed_comment` as `reference_only`.

There is currently no item-scoped context recapture operation. The existing
Timeline recapture endpoint admits only missing-media, playback-error, or
unresolved-video jobs; this post already has valid image evidence. Normal
updates capture feeds rather than a nominated item, and the headless collector
does not accept an explicit LinkedIn detail URL. The observed detail page also
has no feed interaction banner, and its comments are siblings of the post root.
Do not fabricate a media reason or write a database override to qualify this
case. A dedicated context-only operation must validate the exact native post,
establish comment ownership from the observed profile URL and comment ID, and
merge only direct context while preserving the post's existing text and media.

## LinkedIn account-matched comment context (prepared, not activated)

The prepared `source-adapters-v114` / `linkedin-dom-v22` contract records all
visible comments whose observed author profile URL exactly matches the linked
account in the feed label. Each relation has `matchBasis: actor_profile`; this
is account association, not evidence of which comment caused feed placement.
Top-level comments and nested replies follow observed DOM ancestry, regardless
of the wording in the feed label. Mentions and similar display names do not
establish ownership. Identical copies of one comment ID are deduplicated;
conflicting positive evidence retains only a reference with an explicit reason.
Missing clone text and display-name variation alone do not contradict an exact
profile match. Empty body candidates are ignored; identical nonempty text is
deduplicated. Distinct nonempty bodies, known author URLs or incompatible parent
identities remain conflicts. A body is never borrowed from an unverified author.

The existing bound remains eight direct relations. `omittedCommentCount` on
the first matched relation discloses additional matching comments beyond that
capture bound. Usable bodies take precedence over empty references when choosing
the bounded set; selected rows keep their relative DOM order. Store merges and
resolves duplicate evidence before applying the same body-preserving capacity
rule across retained observations. This is a count for that observation, not a claim about every
comment on LinkedIn or a count of currently unretained historical evidence.

Reference-only comment objects may carry `captureReason`:

- `actor_identity_unresolved`: the linked label account could not be established.
- `comments_not_observed`: no comment root was observed in the capture scope.
- `comments_not_visible`: roots existed but none were visible.
- `matching_comments_not_observed`: visible authors did not match the label account.
- `comment_author_unresolved`: some authors were unresolved and no match was established.
- `comment_body_not_observed`: the comment was identified but no visible text was observed.
- `comment_body_ambiguous`: separate body regions prevented reliable extraction.
- `comment_identity_ambiguous`: copies of the same ID conflicted.
- `comment_read_failed`: comment elements could not be read reliably.

Failures are isolated per comment. `commentReadErrorCount` on the first relation
counts unreadable observed comment elements, without claiming those elements
matched the banner account. It contains no raw error or page content. If optional
context extraction fails as a whole, both collectors retain the independently
captured post and set `presentation.directContextStatus: extraction_failed`.

Missing reasons on old captures remain unknown in the UI. A missing DOM root
does not prove that comments failed to load. Store preserves already captured
body evidence and its original capture time when a later observation contains
only a reference. No schema migration, external lookup, targeted recapture,
login change, session-reuse activation, or runtime restart accompanies this
source implementation. Verify and activate the compatible Bridge/Sidecar pair
together before allowing the new payload into main dev.

### X image-only source content (prepared v115)

The `source-adapters-v115` / `x-dom-v23` parser reads only authored tweet text
or an X Article read-view. The same roots can be passed directly by the
headless collector. A missing authored text root produces an empty body;
author labels, media accessibility labels and engagement counters are never
used as a whole-card text fallback. Quoted content remains nested, including
when the parent has no authored text.

Source-layout rendering treats captured empty text as valid evidence and does
not replace it with the AI brief. Images and media-only quotes remain visible;
captions preserve their original paragraphs and numbers. The legacy summary
fallback remains available when source content is unavailable altogether.

Regression coverage exercises the actual adapter, headless collector and
source-card renderer for image-only posts, captions, quote ownership and
direct tweet/article roots. This source-only change does not rewrite existing
captures or activate the runtime. Already polluted captures require a later,
separately authorized recapture or evidence-backed repair; the renderer does
not guess which words in historical text are UI labels.

### Additive X absolute date anchors (offline, 15 November 2026)

The shared X adapter now has a detail-page fallback for a text-only absolute
date anchor. Existing native datetime and relative-text decisions retain their
precedence, including conflict detection. The fallback requires an identified
primary post, the exact primary detail route, and an owned anchor to that post.
Quote descendants, authored body links, nested articles and media routes cannot
provide the primary timestamp.

Supported text has the form `9:30 PM · Nov 14, 2026 GMT+07:00`, with optional
seconds and an explicit `UTC`, `GMT`, `Z` or numeric offset. Calendar, clock and
offset values are validated without locale-dependent date parsing. Browser or
machine timezone is never inferred. A recognized date without timezone keeps
its display text while `publishedAt` remains null and the source remains
`unavailable`. Ambiguous timezone abbreviations and conflicting dates do not
produce a timestamp. Windowed forwards the same precision as Headless.

Offline real-DOM fixtures cover both production in-page paths, including the
unwrapped detail-date identity path, quote isolation, legacy/native precedence,
all existing relative units, invalid dates and timezone uncertainty. Evidence:
`build/x-absolute-date-detail-offline.json`. No historical backfill, activation
or live capture is part of this increment.
