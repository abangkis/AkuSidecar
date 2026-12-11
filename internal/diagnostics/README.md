# AkuBrowser internal diagnostics

AkuBrowser's diagnostic packages use shared AI4UDiagnostics primitives while
owning the product contracts, collection authority, transport, and presentation.

| Package | Responsibility | Reuse boundary |
| --- | --- | --- |
| AI4UDiagnostics `pkg/recording` | Concurrent progress snapshots, first observed cause, independent cleanup/delivery, explicit completeness | Published Go package from `v0.2.0`. AkuSidecar adapters supply vocabulary and observations. |
| `snapshot` | Single latest value with copy-on-save/copy-on-read and concurrency control | Reusable candidate; the value supplies its deep-clone operation |
| `observability` | AkuSidecar instrumentation vocabulary and adapter over the published telemetry runtime | Product adapter; composition-root lifecycle and explicit export configuration |
| `operational` | One JSON observation per application, engine or HTTP log site | Product-owned projection with AI4UDiagnostics operation, phase and duration types |
| `eventstream` | Bounded line framing, nonblocking queue submission and per-stream output budgets | Consumers supply the decoder, budget and sink. The Node stream accepts the shared recorder factory. |
| `resourcelifecycle` | Validate resource IDs and reuse or resumption evidence | Shared by capture RPC decoding, worker stderr and activity logging. |
| `capturestartup` | First split-owner launch, navigation, bootstrap, heartbeat and two document samples | Development supervisor log using `recording` and AI4UDiagnostics elapsed-time projection |
| `captureactivity` | Chrome process launches, owner transition timing and individual HTTP polls | Local supervisor log using the same recorder and elapsed-time projection |
| `timeline` | Closed browser-performance report schema, numeric/shape validation, cloning, and latest-report composition | AkuBrowser adapter; stage names, bounds, UTC receipt time and privacy policy stay here |
| `instagram` | Existing IG catalogs, attempt ownership, wire/public projection and validation | AkuBrowser adapter; does not grant capture, retry or mutation authority |
| `xreply` | Closed candidate outcomes and exact-observation binding using the AI4UDiagnostics count policy | AkuBrowser adapter; persisted with source observations |
| `linkedinrecovery` | Closed projection of LinkedIn surface inspection using the AI4UDiagnostics count policy | Optional observation coverage; independent of capture admission |
| `nativecapture` | Existing bounded platform-specific native-window observations and classification | AkuBrowser/Windows adapter; process classification and capture lifecycle stay here |

The standalone worker bundles both shared Node modules and the collection-owned reason catalog. Edit their canonical sources in `eventstream`, `resourcelifecycle` or `internal/collection` and sync the corresponding worker copies. The shared diagnostic recorder parity test checks their bytes.

`recording` uses the generic values from AI4UDiagnostics. The internal `snapshot`
package depends only on Go synchronization and its clone contract. AkuSidecar
adapters own timing, catalog validation, output projection, and storage.

## Application, engine and HTTP logs

Parse the JSON following the literal `sidecar_activity ` marker in Sidecar output.
Filter by `operation`, `phase` and `outcome`. Where present, `reason` is a stable
error category (a known CLI startup guard can also supply a fixed operator hint), `id` is an opaque application ID, and `detail` contains the
owner's measurements or catalog values. An unclassified error has reason
`unavailable`. Private error messages, credential references and paths are omitted.

| Previous log family | Operation and fields to inspect | Emitter (Go package / file) |
| --- | --- | --- |
| Startup, shutdown, app shell, discovery | `app_startup`, `app_shutdown`, `app_shell`; shutdown completion includes `detail.duration_ms` | cmd/akusidecar; appshell/capture_zorder_windows |
| Provider lifecycle, Auto Update | `reasoning_provider`, `auto_update`; switch reports previous/current provider families | engine/provider_swap, auto_update, scheduler_lifecycle, process_recovery |
| Capture recovery, daily source, native worker | `capture_recovery`, `source_daily`, `main_transport_worker`; use the source and generation when available | engine/capture_runtime, source_daily_runtime; cmd/akusidecar |
| Capture window positioning | `capture_zorder`, phases `counters` and `hook`; counters remain aggregated | appshell/capture_zorder_windows |
| Living Topics, AI detection and feedback | `living_topics`, `ai_detection`, `ai_feedback`; phase identifies the affected queue, resolver or store operation | engine/living_topics, ai_detection, ai_feedback |
| Media, selection, planning, finalization | `media_recapture`, `media_provenance`, `selection_correction`, `planning_shadow`, `session_finalization`; planning comparisons include usage and agreement | engine/media_recapture, media_provenance, selection_corrections, acquisition_planning_shadow, session_finalization |
| HTTP failures, calibration, credential storage | `http/request`, `calibration/append_ledger`, `configuration/write_credential` (operation/phase) | httpapi/server, calibration, reasoning_configuration |
| Collector routing and failure classification | `collector_routing/select_backend` reports the selected backend and pin reuse. `collector_failure/classify` reports the retry decision, bounded code, and HTTP status when available. | engine/capture_runtime |
| First-round acquisition | `acquisition/first_round` reports the proposed action, mode and continuation availability before queueing or model execution. | engine/acquisition_execution |
| Content identity | `content_identity/resolve_observation` summarizes identity matches and ambiguity while evaluating the observation. Transaction commit is separate. | store/observations |
| Personal memory | `memory_normalization` reports accepted input counts or rejection at write entry points. Timeline reads aggregate rejections per page. | store/personal_memory, timeline_read_model |
| Adaptive scheduling | `adaptive_update/scheduler` and `adaptive_update/retry` explain plan eligibility before admission. Status polling emits no plan event. | engine/adaptive_update |
| Timeline feedback request trace | `timeline_feedback/request`; match `detail.trace` to the response header and inspect timing and pool counters under `detail` | httpapi/timeline_feedback |

Configuration loading and validation return errors to `cmd/akusidecar`, where
startup failures carry the owning phase. Other engine worker failures use
`run_lifecycle`. HTTP failures to append a split-action audit or record native
capture telemetry use `split_action/persist_audit` or `native_capture/record_telemetry`.

The independent `capture_startup` and `capture_activity` streams keep their
existing filters, including split-action, reader-broker and native-reader IDs.

## Browser boundary

For a development restart, filter the Sidecar stdout log for `capture_startup`.
The host document itself samples at window load and again after a 12-second
timer. Chrome can delay that timer. The first eight served documents receive
distinct ordinals, each with independent early and late receipts. A missing sample means
the document observation is unknown. On a loaded document, `script_started` records the
Bridge entry marker and `worker_receipt` records a best-effort acknowledgment
from the validated CONNECT receiver. A missing acknowledgment alone cannot
prove the worker never received CONNECT. Bootstrap and heartbeat receipts are
recorded separately at Sidecar. Sequence and elapsed time reflect observation
order in this process. A new capture owner retires this startup trace.

`connect_results` lists completed CONNECT attempts in document order.
For example, `timeout,accepted` means the host timed out on the first
attempt and received a positive reply on the second. `bootstrap_rejected`
requires a non-success HTTP response from the worker's bootstrap request.
`unobserved` means no completed attempt was reported at sampling time.
The development probe also sends one `connect_complete` sample when it sees
the first accepted reply or six failed attempts, even after the late sample.
Use `heartbeat_recorded` to verify receipt at Sidecar.

Filter Sidecar stdout for `capture_activity` to inspect activity across owner
changes. Each entry carries a JSON record. The `browser_launch` operation
identifies each process by PID, executable basename and version. Each
`capture_transition` observation includes the measured duration and, when
reported by the owner, its success flag. For `capture_poll`, match start and
end by `poll`; the end includes the outcome, queue counts and available action
and broker request IDs. An absent `elapsed_ms` means the duration is unknown.
The worker console uses the same filter and reports `capture_worker` events.
Match a claimed action across the two logs by its Sidecar-generated action ID.

For an admitted `open_native_post`, filter `capture_activity` by
`operation=split_action` and the issued `action`. The `queued` phase records
the admission queue snapshot and starts elapsed time at zero. The matching
`capture_poll` end names the claimed action. In the Bridge worker console the
same ID appears as `actionId` on `capture_worker` / `action_claimed`. A direct
reader can settle without a Bridge claim. Only an observed, well-formed broker
ID appears as `request_id`.

The Sidecar `result` phase records the first committed accepted or rejected
result. A `wait_ended` phase records a timeout, client cancellation or stopped
transport. A claimed action can still produce a later result. Use the local
sequence within each action and `elapsed_ms` since admission. Queue totals are
under `queue` on the admission record. These JSON fields replace the previous
`split_action action=...` text filter for queued and terminal lines. Durable
`split_action_audit` rows keep their existing phases.

For a reader-broker invocation, filter `capture_activity` by
`operation=reader_broker` and `request_id`. The `received` event starts the
local clock. After the broker matches the request ID, source and URL,
`attached` adds the issued `action` and the measured `queue_wait_ms` when
available. A refused duplicate or conflicting registration uses the separate
`reader_broker_admission` operation so the original invocation remains
traceable.

`activation_started` marks the helper call. `helper_reply` reports the
exchange duration, expiry/context observations and allowlisted helper fields.
`activation` records the local verification or manual foreground fallback.
The terminal outcome distinguishes accepted, manual_required, rejected,
cancelled, timed_out and stopped. Missing verification or helper fields mean
the observation is unavailable. The HTTP relay's prepare and foreground
samples use `operation=reader_relay` and the issued action ID.

Native-reader observations use `operation=native_reader`. Each scope owns its
sequence and elapsed clock. Each phase reports its own duration in milliseconds.
Cold launch and local reader initialization carry the runtime generation. The
request, profile handoff, direct preparation, tab selection, window verification
and navigation paths use the issued action ID when available. An ownership or
expiry rejection during `navigation_guard` ends navigation before dispatch.
A successful `post_navigation_dispatch` records Chrome accepting the command.
Remote page readiness requires a separate observation. The canonical
`split_action` result carries the foreground state (`verified`, `manual_required`
or `unverified`). The HTTP request total measures time until its handler exits.

For a Bridge-assisted claim, filter by the same `action` and
`producer=bridge`, `operation=native_reader`, `scope=navigation`.
The worker times the Chrome tab API call. `navigate_marker_tab` sends the post
URL to the bound marker tab, `create_post_tab` opens a tab in an existing
reader window, and `reuse_post_tab` activates an exact URL match. Sidecar
projects the optional sample on result delivery. Log arrival can therefore
follow foreground verification. Older workers omit this sample.

The reusable browser sampler lives in
`internal/httpapi/web/diagnostics/browser-performance.js`, because it runs in the
browser rather than in Go. It owns opt-in observations, bounds, timers, cleanup
and inactive behavior. Callers supply approved stage and stop vocabularies.

The established `scroll-performance-trace.js` entry point is the Timeline
adapter. It supplies the five existing Timeline stages and existing stop reasons.
`diagnostics-ui.js` still owns recording controls, upload and download, while
`ui_performance.go` retains HTTP admission, body limits, status/error mapping and
the development-only gate. No diagnostic starts just because a module is loaded.

Native-post UI diagnostics remain a separate tab-local product boundary. Their
allowlists, session storage and bridge readiness behavior are not merged with the
browser performance sampler. Diagnostic export/redaction remains with its
existing Engine/HTTP owners; operational export is not a generic recorder.

## Preserved contracts

- Existing diagnostic JSON shapes and unknown/null behavior remain unchanged.
- Existing IG catalogs and PowerShell decoding consume the moved catalog.
- Window hooks, bounded emission, cancellation and platform build tags remain
  in the native adapter; no browser or capture action is added.
- HTTP report admission remains bounded and strict, and the latest report
  remains in memory only. New modules do not change endpoint paths or error text.
- Runtime activation and additional telemetry coverage are separately verified
  changes; diagnostic records remain independent of best-effort telemetry.

AG now imports the published AI4UDiagnostics `telemetry` package from alpha.4.
AkuSidecar now adopts the same published alpha.4 module without a local replace.
The existing generic diagnostics values remain in `pkg/diagnostics`; the new
adapter delegates provider/export construction to `telemetry`. The application
composition creates and closes one runtime. HTTP borrows it for the selected
Timeline performance, IG diagnostic and split-host startup sample operations.

The composition passes an empty exporter endpoint. No CLI/Settings switch or
environment-based exporter activation is added. The adapter accepts an explicit
loopback endpoint for deliberate consumers/tests, with the library enforcing its
transport policy. Operations/outcomes are closed enums; spans and metrics contain
no post content, source URLs/IDs, diagnostic bodies, credentials, raw errors or
per-scroll observations. Existing response headers and JSON receive no new trace
fields. Native capture and browser sampling retain their existing contracts.

## First capture document in development

To trace one startup of the Windows split capture browser, create an empty
`aku-first-capture-trace.once` beside the testing executable before starting
Sidecar. The first owner consumes the marker. Chrome records six seconds of
extension and navigation events. Sidecar correlates the first host navigation,
main-frame commit and renderer with Chrome's static content-script checks.

In the centralized `capture_startup` recording, read `phase=first_static_check`
for document 1. `observed` means Chrome checked AkuBridge. To see whether the
script ran and reached its worker, read `script_started` and `worker_receipt`
on the same document's `late_sample`. `not_observed_in_scope` means another
extension was checked in the identified scope and AkuBridge was absent from
those checks. Missing identity, incomplete evidence or an ambiguous document
produces `unverified` with a bounded reason.

Only the classification is logged. Chrome's raw trace can contain URLs. It is
created in a unique `aku-first-document-*` directory under the capture profile
and removed after observation. A forced process exit can leave that directory
behind. The reader stops at 8 MiB and the observer times out after 18 seconds.

## X daily account comparison

For a live check of the reader alone, development testing exposes
`POST /api/diagnostics/x-reader-home` on the held, idle concurrent/main
runtime. Send the current `X-Aku-Split-Epoch` and `{"checkReaderHome":true}`.
The probe opens its own background X Home tab on the existing reader, polls
the daily account-controls visibility check for 45 seconds, and verifies tab
closure separately. The result contains the readiness outcome, last stage,
last sampled page category, sample count, and elapsed polling time.
`homeSamples` counts samples on X Home. `accountSwitcherVisibleSamples` and
`profileLinkVisibleSamples` count Home samples with each control visible.
Zero Home samples leaves control visibility unknown. Only both controls in
one sample on X Home produce `ready`. The worker recognizes the legacy
test IDs and the current English account menu button and profile navigation
link. This checks page readiness only. On timeout, `timeoutSurface` describes a single
read of the rendered tab immediately before cleanup. It records a fixed label
such as `timeline_post`, `sign_in_prompt`, or `loading_indicator`. A sign-in
link alone does not establish logout. `unobserved` means no usable snapshot.
These counts and labels do not identify the account. The probe starts no
collector and does not compare accounts.

For a main-profile batch, Sidecar logs a `source_daily/batch_begin_rpc`
observation when the call finishes. Use the worker PID and request ID to
correlate the local write completion, receipt observed from the worker, and
terminal outcome. All timestamps use the Sidecar clock. A receipt proves that
the worker read the request; admission and execution require separate evidence.
A missing receipt is inconclusive. A rejection is a reply. Connection closure,
write failure, deadline, and cancellation have separate outcomes. Worker exit is
reported independently when observed by the time the call finishes.
On a rejected reply, `workerReason=reader_home_timeout` records that the
reader Home readiness loop reached its deadline. Other rejections omit this
field. The marker identifies where the wait ended; it does not identify why
the page was unready or establish an account comparison.

After a native daily X batch finishes cleanup, read `xDailyAccountCheck` in
`GET /api/inbox/runs/{runId}/trace?view=outcome`. The reader source is
`main`, `dedicated`, or `unknown`. A `matched` startup result requires
validated evidence for both the reader and the collector. A `mismatched`
result means the reader passed and the collector presented a different account.
Missing, expired, or offline evidence yields `unverified`. Historical daily
runs without a recorded comparison also yield `unverified`. Correlate the
check with `storedObservations` on the same run to assess capture separately.
