# Browser and headless collection roadmap

**Status synchronized: 2026-11-01. Current evidence index:** [roadmap status](roadmap-status.md).
Detailed daily-X evidence remains in [X concurrency dev readiness](concurrency-dev-readiness.md).
The dated entries below preserve experiment history. Their old blocker/next-step
wording must not override the current checkpoint.

| Workstream | Implemented | Tested | Activated | Acceptance |
| --- | --- | --- | --- | --- |
| Selected daily native X | Existing daily route and later diagnostic improvements | Historical MVP evidence and completed 2026-11-01 X-only repeat | Dated receipts only; current runtime not inspected | Selected main-dev MVP accepted; renewal/rotation/hot switching remain deferred |
| Shared X/IG foundation | Existing lifecycle/Store integration; cleanup extractions through `ae1a535` | Offline conformance plus Go/Windows regression evidence | No activation of the later cleanup commits recorded | Full repeated real mixed-source acceptance pending |
| Native IG | Bootstrap verifier and History caller diagnostic in `32b8552` | Offline contracts and accountless History fixture | One recorded IG-only diagnostic artifact, dirty-source provenance | Failed document continuity; reader/historyApi/readiness; recipe unqualified |
| General headless/Quiet parity | Driver/ownership/Settings foundations present | Historical component and selected source proofs | Historical selected modes, not a new rollout | Broader integrated handoff, login/media/package acceptance remains partial |
| Shared capture reservation | Proposal only | No reservation acceptance established | Not recorded | Deferred; preserve the existing predecessor guard |

The original phase ledger below is historical and does not reopen the accepted
X MVP. IG's latest gate is document continuity/missing caller attribution, not
the former HTTP 400 endpoint. No code, runtime, configuration or trial change is
part of this synchronization.

### Native Instagram provider implementation (2026-10-29)

The shared source core now has a native IG candidate provider and private
main-browser transport composition, with reusable attempt/cleanup, Store capture
and per-source packaging helpers. Existing native X routing remains compatible.
Implementation and offline tests do not qualify the live IG recipe or activate
it. The next native acceptance must explicitly qualify its bounded account/login
projection and minimal session manifest; main-dev IG retains Browser meanwhile.
See [the native provider contract](native-source-provider-contract.md).

### Shared-core source expansion: X and Instagram (2026-10-29)

The accepted Headless MVP is the selected daily X route, tagged `headless-mvp`.
Source expansion reuses that mechanism rather than introducing a parallel IG
pipeline. The approved offline increment extracts source-bound orchestration and
Store guards, keeps X compatibility wrappers, and adds an injected IG adapter
that reuses the existing collector/media pipeline. `capture.instagramMode`
defaults to `browser`; concurrent selection alone is not native readiness.

Schema 31 is the approved semantic compatibility barrier for source-scoped
permits; the older X-only guard must not open a newer database. Migration and
cross-source receipt/claim/recovery checks use synthetic databases only. Runtime
and user-database migration remain separate operational work.

The remaining IG delta is qualification of its bounded native proof source and
session manifest, followed by specifically authorized native integration. The X
lifecycle/ownership/cleanup experiments remain inherited evidence, not a new
multi-stage MVP to repeat. Full rotation, hot switching and shared reservations
remain deferred. [Implementation boundary](source-concurrency-core.md).

### Accepted main-dev path and next daily-use increment (2026-10-28)

The ordinary `runtime/dev` deployment of `0991fa2` passed two explicitly
authorized mixed-source updates in one process. Both X captures completed
with the reader preserved; process evidence observed headless/reader overlap.
Stop revoked derivation and left no headless collector, while login, settings,
Supervisor and Auto Update were preserved. See the [acceptance scope and receipt](concurrency-dev-readiness.md#main-dev-two-batch-acceptance-passed-2026-10-28).

The capture/Store predecessor blocker is closed for that bounded main-dev path.
Existing-UI process consent and Start/Stop/status controls are now implemented
and activated in ordinary main dev. Manual restart was subsequently confirmed
working by the operator after the compatibility/graceful-close corrections.
See the [delivery checkpoint and evidence scope](concurrency-dev-readiness.md#daily-use-delivery-checkpoint-2026-10-28).
Next: grant process permission through the real Settings controls and use normal
manual/Auto Update capture, observing the X result in Inbox/Timeline while the
reader stays open. Stop remains terminal for that process; restart
requires new consent. The UI does not restart or grant permission automatically.
This is not a reset to another isolated QA-package MVP.
Long-running stability and complete rotation qualification remain follow-up
work, and shared reservation remains the deferred architecture increment below.

### Deferred architecture follow-up: shared capture reservation

The conservative daily-X predecessor correction retains the existing Store
exclusion and waits before collector startup/seed. It also waits for predecessor
reasoning. A future atomic reservation shared by ordinary, manual and daily
capture paths can restore safe capture/reasoning overlap and close admission
races across entry points. See the [implementation and acceptance plan](shared-capture-reservation-plan.md).
This is deferred architecture work, not an additional gate for the current MVP
acceptance; live/runtime operations remain separately authorized.

## Current MVP: daily X capture in main dev (2026-10-27)

### Current integration order: stable development lifecycle first (2026-10-28)

Keep the established development entry points and `runtime/dev` executable.
Adapt concurrency to that lifecycle rather than making each daily rebuild
another sealed-package/service/native-host migration. Earlier package and
native QA evidence is retained; its old delivery instructions are superseded
by the [ordinary procedure](x-daily-development-activation.md).

1. **Build/restart compatibility (current offline increment):** capability-tagged
   dev build; complete isolated candidate bundle; real service argument/cwd
   validation; diagnostics independent of optional capture startup; graceful
   release, file-hash proof and complete code rollback. Test the actual ordinary
   helper chain in synthetic checkouts, not just component fixtures.
2. **Optional ownership and X-only routing:** preserve the ordinary non-X
   Browser path and existing scheduler/parser/reasoning/Store/Timeline; adapt
   persistent transport/reader ownership only where the old exclusive flow has
   no equivalent. Keep exclusive as default and test both selected modes.
   The current offline correction separates ordinary X Open source/reader
   actions from batch consent in concurrent/main, using the exact retained
   Browser owner and existing Bridge/broker. Synthetic checks pass; capture
   authority remains separate. See the [current action checkpoint](concurrency-dev-readiness.md#ordinary-x-window-actions-offline-not-activated-2026-10-28).
3. **One-time approved handoff and daily acceptance:** establish the stable
   service/native-host paths once, then use ordinary dev rebuilds. Separately
   authorize process derivation and verify repeated <=60-second X batches,
   reader overlap, Stop and config rollback.

No new feasibility/refresh investigation is added. These are remaining delivery
increments, not a reset of MVP-1. Source/tests do not authorize runtime, login,
user database, Auto Update or session-transfer changes. Current scope stops at
offline/synthetic toolchain validation.

Main-profile connection is now the approved next integration: retain one headed
main owner, delegate the sole private eventful transport to Node, borrow X
reader capabilities and create disposable X collectors. Preserve ordinary
Browser/AkuBridge sources; reject conflicting non-X headless replacement.
Delivery gates are transport/lifecycle, borrowed Engine/Store wiring, then local
synthetic Chrome ownership acceptance. No real-profile activation is implied.
See [main-profile responsibilities and acceptance](x-main-profile-connection-design.md).

Implementation is present and default-off. The offline gate passed 30 Node
checks, seven scoped Go packages and all four build modes, including actual
Windows IPC with synthetic Chrome endpoints. Main reader and collector Job
attestation remain independent. One explicitly authorized empty-profile Chrome
fixture passed real transport, exact Job/subprofile checks, Chrome/window
survival after fixture Node exit and verified cleanup/profile removal. Physical
foreground and signed-in capture remain pending; no daily main-profile activation
is claimed. See the local receipt in the main-profile design for evidence.

Main-profile delivery now has an explicit preparation path:
`prepare-x-daily-development.mjs --reader-source=main` produces a v2 package
with the sealed main transport, original-root config/service proposals and an
exact-presence rollback plan. Synthetic verification includes the real sealed
bundle; it does not activate the package or establish signed-in capture. Keep
the historical dedicated v1 package separate. See the
[activation/rollback contract](x-daily-development-activation.md).

The approved backend choice for that handoff is Browser for the common backend
and independent headless concurrency for X. Keep all active sources, provider
and Auto Update. This is an approved plan, not a live settings write or runtime
activation. Follow the [current handoff/rollback supplement](x-main-dev-handoff.md)
to record the actual settings before value and handle partial handoff failure.

1. Add the restart-required `capture.xMode` selection and ordinary main-dev
   composition, preserving normal Store/settings/provider/UI. Until the batch
   adapter is attached, report not-ready and prohibit legacy X fallback.
2. Route ordinary repeated X batches through the concurrent reader/collector
   mechanism. Process-lifetime derivation authorization is user-approved;
   every batch has separate account/ownership/Store authority and a 60-second
   ceiling. Preserve the reader across batches and keep Auto Update unchanged.
3. Prove two daily batches, reader overlap, normal Timeline persistence, Stop
   and graceful config rollback; then activate only with operational approval.

QA is supporting validation, not the MVP endpoint. Full rotation/renewal
qualification and hot switching stay deferred. The normal source scheduler and
existing capture/Store machinery are reused. See the
[daily design and explicit increment boundaries](x-daily-development-design.md).

Increment 1 is published at `7f495c6`. Increment 2 now has offline implementation
and synthetic repeated-batch/Store/ownership evidence: process-scoped consent,
persistent dedicated reader, fresh collectors, 60-second per-batch authority and
verified Stop/drain. It is not activated. The remaining MVP acceptance is daily
use in ordinary main dev after explicit resource/activation approval, not another
one-shot QA package as the final product. Initial native X capture is one round
per batch; full continuation and hot switching stay deferred.

### Unified QA-to-application ownership increment (2026-10-26)

The working tree closes the retained-reader composition as one bounded change:
shared legacy/application lease, owner-finalized release, deferred fixed reader
source, runtime-plan materialization, backend-execution overlap and terminal
first-failure diagnostics. Synthetic tests exercise actual main through both
profile sources, with isolated SQLite persistence and reader-preserving Stop.
Legacy fixtures remain specialized reference tests using the same lease; they
are not a second application acceptance journey. See
[current readiness](concurrency-dev-readiness.md) and the
[native operator plan](x-application-native-qa-run-plan.md). Native QA execution
and main-dev activation remain separate explicit boundaries. No renewal, Store
policy, user runtime or Auto Update change is added.

### Isolated pilot entry: offline acceptance (2026-10-26)

The [application QA entry](x-application-qa-entry.md) now connects explicit opt-in,
pinned QA profiles/database, owned post preparation and the existing Engine/Store
path. Only the combined-tag synthetic selector was executed; eight Engine/post
groups, three actual-main groups, four builds and four ordinary Store regression
groups passed. The native selector was authorized for source implementation only
and remains unexecuted/default-off. Next is native QA plan/operator review and a
separately authorized bounded run, not ordinary runtime activation. No login,
user database/runtime or Auto Update change was made.

### Native X capture composition: offline first (2026-10-25)

The private native collector now composes the existing X parser/worker with the
same startup owner ports, Engine and guarded Store path. Its capture target and
transport capability are separate from startup account evidence. The initial
capture is explicitly round-one-only; unsupported continuation is rejected.
Use `scripts/test-x-manual-native-capture.ps1` for VM-backed parser/Node/Store
validation without a browser, profile or X request. Prepared manifests now pin
the worker and sibling AkuBridge parser assets. See the
[native capture contract](x-manual-pilot-store-contract.md#prepared-native-x-capture-through-the-existing-worker-2026-10-25).
Actual native capture QA, its separately authorized one-shot session transfer,
and explicit main-dev opt-in remain acceptance boundaries. The helper does not
activate any of them or reopen deferred renewal/rotation work.

### Chrome capture through Engine/Store (2026-10-25)

The private dual-tag Chrome adapter now passes actual DOM evidence through the
confirmed Store claim, guarded result commit and deterministic Engine reasoning
path. Synthetic acceptance `3a894c544d154329862cd0a778c05c92` verifies reader
overlap during a held capture, fixed collector ownership, exactly-once persistence,
late-result rejection and owned cleanup. Five Node checks, four tag gates and
the disabled-entry check passed. See the
[Chrome/Store checkpoint](x-manual-pilot-store-contract.md#actual-chrome-capture-with-synthetic-store-admission-2026-10-25).
The factory, login, posts and database remain fixture-only; offline evidence
cannot become native X authority. Native source capture/provider composition and
separately authorized X QA/dev activation remain before use in main dev. No
renewal/rotation qualification is added to the MVP gate.

### Store claim/result increment (2026-10-24)

The [manual pilot Store contract](x-manual-pilot-store-contract.md) implements
opaque process-local permits, persistent session fencing, idempotent operation
receipts and atomic result ingestion behind the schema-30 compatibility barrier.
The trusted startup issuance connection remains private and development-only,
with synthetic-only execution validation. The approved 60-second limit is
checked immediately before COMMIT, measured from the original attempt start;
COMMIT completion latency is not guaranteed. Synthetic migration/downgrade tests
use a real schema-29 binary and the same test database. Native enrollment,
native qualification of Engine dispatch/result wiring to these permits and
explicit main-dev activation remain integration work. No user database, login or
runtime is opened here. See `scripts/test-manual-pilot-engine-store.ps1` for the
bounded accountless connector checks.

### Historical MVP gate: manual startup pilot (2026-10-21)

Historical attempt `c4d12c8` rejected startup at a declared redirect. The
[per-hop correlation investigation](x-native-manual-pilot.md#per-hop-resource-redirect-correlation-2026-10-23)
records that earlier blocker; it is not the current capture acceptance gate.

The user explicitly selected [`aku.x.dev-pilot.manual-startup.v2`](x-native-manual-pilot.md):
one manually initiated attempt of at most 60 seconds, with strict initial
account/login verification for both roles. Initial samples remain at most five
seconds old and their joint acquisition/publication must finish in less than two
seconds. Identity renewal is deferred; initial sample expiry does not truncate the
selected manual window. Observed invalidations still revoke use. Account/session
changes after the checkpoint can remain undetected until observation or expiry.

The private default-off, dev-tagged receipt adapter and offline checks are now
implemented: 11 tests/63 subcases, four tag gates and two Engine builds passed in
run `8c439688d6f64d95be8f6ee85cb9a917`. Offline vectors cannot become native
eligibility or Store authority. Startup producer/controller registration remains
unfinished; no browser, retained profile, transfer, Store or user runtime ran.
The startup producer/manual controller connection was published as `ebc061e`.
The next owner/broker connection now binds actual startup documents before
identity acquisition: both roles prepare at a held normal pause, Go freezes the
inspected pair, and random-challenge acquisition releases the same handles without
reloading. Accountless acceptance passed 44 Node tests, 7 Go tests/20 subcases,
four tag gates and two Engine builds. Partial/late cleanup and changed documents
fail closed. That initial binding acceptance used invented OS ownership;
the subsequent actual Windows/Chrome synthetic check is recorded below.
The private driver hook remains default-off; no main provider is registered.
Native X QA acceptance remains before dev activation; the private owner-port
composition update is recorded below. Do not
reopen the deferred no-reload identity/parser investigation. See the
[owner/broker checkpoint](x-native-manual-pilot.md#ownerbroker-startup-binding-2026-10-21).
The owner/broker increment is now published as `80b73a6`. Subsequent fresh-profile
Windows/Chrome synthetic acceptance passed in run
`881a30d5861441589ed3ad981adb3819`: actual process/Job/physical-directory and
paused-document ownership, preserved collector during a second reader window,
bootstrap/last-window handling, exactly-once in-memory completion, context-loss
rejection and verified owned-tree cleanup. Three Node boundary tests and four
tag checks also passed. An adapter regression fixes process-scoped CDP context
IDs without relaxing complete owner/receipt binding (12 tests/67 subcases,
four tag checks and two compilation modes). See the
[Windows/Chrome checkpoint](x-native-manual-pilot.md#windowschrome-synthetic-ownership-checkpoint-2026-10-22).
This closes synthetic OS ownership only. Native X acceptance and its separate
QA authorization remain before main-dev activation; all authority flags
stay false, with no main provider, Store or user-runtime change.
The next private X owner-port composition is implemented and remains default-off:
actual Windows handles bind the fixed startup recipe to the existing broker and
controller, with concurrent role RPCs on a shared Node and separate lifecycle
observer sessions. Its accountless helper is
`scripts/test-x-manual-pilot-owner.ps1`; it includes a real Node stdio roundtrip
and Windows-backend compilation without Engine/Store initialization. No retained
profile, X request or session transfer is executed by that helper. Native X QA
acceptance and main-dev activation remain separate boundaries; this connection
does not reopen deferred renewal/rotation qualification. See the
[X owner-port checkpoint](x-native-manual-pilot.md#private-x-owner-port-composition-2026-10-22).
Canonical run `915ed92f84984779a7bc03704f386617` passed 30 Node tests, eight Go
tests plus ten subcases, four tag gates and the staged Windows compilation.
No Chrome/native X acceptance is claimed by that accountless run.
The owner-port composition is now published as `3847d4a`. A single retained-X
integrated QA test is prepared in run `5d87b8f06d9b46f2be3540998d0904bf`:
14 Node checks, four tag gates, standalone compilation and disabled-entry skip
passed without accessing any retained profile. The source/binary-pinned plan
remains unapproved for execution; a fresh one-transfer approval is required before
its separate run mode. That test uses existing-only retained ownership, the same
60-second attempt and strict startup evidence, a reserved HOME reader action and
one in-memory result. Native execution/main-dev activation are still unproven.
See the [prepared test checkpoint](x-native-manual-pilot.md#prepared-retained-qa-integrated-test-2026-10-22).
The published synthetic integration is `6320295`; its snapshot V1 policy remains
unchanged and is not silently reinterpreted as manual V2.

### MVP-2 Chrome-backed synthetic routing (2026-10-21)

The 12-file synthetic wiring was reviewed and published as `dfbb08d`, with
origin/main verified. Its subsequent default-off Chrome adapter now qualifies
eight actual-main synthetic scenarios using two fresh profiles, separate owned
Jobs, one loopback login and one invented-cookie seed. Protected overlap,
collector invariants, reader window retention, fresh/denied continuation,
opt-out, collector loss, mismatch, expiry, parent cancellation and actual
Sidecar QA process death are covered. The
[Chrome checkpoint](x-concurrency-mvp2-integration-design.md#chrome-ownership-adapter-increment-authorized-2026-10-21)
records the three accepted runs, retained failed artifacts and exact limits.

No native session, Store, user login or dev-runtime activation is included.
Native provider/profile/revision compatibility and Store-backed integration
remain a separate decision before a narrowly authorized real-source pilot.
These are remaining work inside MVP-2/MVP-3, not a new macro roadmap.

### MVP-2 synthetic main/broker/Coordinator wiring (2026-10-21)

The offline controller was reviewed and published as `e87c1b2`, with remote main
verified. The next user-authorized increment wires it through actual main's early
dual-tag fixture dispatch, bounded framed broker routing and Coordinator with
two real Managers backed by fake Processes. The collector remains headless and
fixed while reader leases come from the other Manager. Use
`scripts/test-concurrency-integration.ps1` and the
[wiring checkpoint](x-concurrency-mvp2-integration-design.md#main-broker-and-coordinator-synthetic-wiring-2026-10-21)
for the integrated synthetic evidence and limits. No Store interaction, native
session transfer or user-runtime activation is included. Actual Chrome behavior
on this new wiring, native provider/profile/revision compatibility and eventual
explicit pilot activation remain separate acceptance work inside MVP-2/MVP-3.

Integrated run `e7e4f5da31f442a59fcf09ce3c00a2a0` passed four actual-main build
modes, 11 rejection cases, 11 synthetic scenarios, absent-config/database
sentinels and three ordinary Coordinator regressions; owned QA cleanup passed.

### MVP-2 offline controller increment (2026-10-21)

The first private synthetic controller and regression tests are implemented;
offline validation passed four build-tag gates, 14 top-level tests and 34 subtests.
It is isolated behind both fixture/development build tags, with fake owner and
verifier ports and in-memory admission/work/result state. Follow the
[implementation checkpoint](x-concurrency-mvp2-integration-design.md#offline-controller-implementation-checkpoint-2026-10-21)
for validation and limits. This advances the controller subtask inside MVP-2;
main/broker/Coordinator wiring and integrated synthetic acceptance remain next.
It does not authorize Store access, a native transfer or runtime activation.

### MVP-2 default-off integration design (2026-10-20)

The synchronized 16-file delta was reviewed and published as
`2fbf338bf0258140f56cb1da567a1145834c5fd8`, with remote main verified. Existing
184 Node/14 Go and native overlap/cleanup evidence was reused; publication did
not repeat session transfer or activate main dev.

The [MVP-2 design](x-concurrency-mvp2-integration-design.md) selects a private
pair controller with a separate reader owner/router. Engine and Coordinator
retain the collector manager; a reader open does not take its lease, pause its
batch or replace its driver. The next proposed implementation is an offline
synthetic controller and in-memory admission/sink harness, outside Store. Normal
builds and startup stay default-off, and native permit creation is unsupported.
Do not relabel the two physical profiles as one `ProfileID` or mint a lineage
revision from the accepted QA sample. Exact provider/profile/revision compatibility
and subsequent integrated acceptance remain required before separately approved
main-dev activation. No implementation, Store access or runtime operation is
authorized by this documentation update. These are remaining items inside MVP-2,
not a new macro roadmap or a reopening of accepted MVP-1 short feasibility.

### Immediate concurrency feasibility milestone (2026-10-20)

The three macro steps remain unchanged. Within MVP-1, prioritize one short
concurrency feasibility attempt rather than require complete cookie setter and
continuity qualification first. The user approved that deferral; do not restart
the macro checklist or describe this experiment as completed durable MVP-1.
Four fresh reader/collector account/login checkpoints, private account equality,
actual request overlap, the exact two-cookie transfer ceiling and owned-process
cleanup remain required. Continuity/refresh stay unknown and Store admission
stays unauthorized. Implement/offline-test the adapter, perform no-transfer
preparation, then request specific approval for the real QA export/import.
Main login, Store and user-runtime operations remain excluded. The exact plan and
limits are in [the short-QA milestone](x-concurrency-mvp-experiment.md#short-feasibility-milestone-approved-deferral-2026-10-20).

Execution checkpoint: 180 Node and 13 Go offline tests passed. One specifically
approved QA transfer (`45f648c0cfd348239ac95a07b79ec192`) seeded exactly two cookies
and passed four fresh private same-account/login checkpoints without another login.
Both separate Chrome processes remained available through the sampled activity;
the parallel after pair's actual request intervals did not intersect. Preserve
`overlap_not_observed` as partial acceptance, not a native authentication failure
or completed durable MVP-1. Context/root/whole-Job cleanup and retained-lease release
passed. No automatic retry, main-login, Store or user-runtime operation occurred.

The subsequent explicitly approved synchronized run
`90f3e12182b2494ba7933511ac3150a5` closes the short native feasibility milestone:
184 Node/14 Go preflight tests passed, four same-account/login checkpoints passed,
the reader target/window was preserved, and natural protected request lifetimes
overlapped for 447.682861328125 ms. No second login was needed. The 11.48-second
experiment and complete context/root/Job cleanup passed. The two-cookie ceiling
did not change. Continuity, refresh and wider coverage remain unknown/deferred,
and production provider/revision enrollment remains unauthorized. Next is scoped
MVP-2 integration design; do not reopen the completed short experiment or make
deferred cookie-writer qualification a prerequisite for that design work.

### Explicit reader closure and Auto Update recovery (2026-10-05)

The Timeline shows a persistent reader notice while Auto Update is enabled and
owned native-post reader windows hold the collection profile. The action
**Tutup jendela post & lanjutkan update** is explicit permission to close only
AkuBrowser's tracked native-post reader windows. It does not target personal
Chrome windows, source login windows, or arbitrary browser processes.

Closure uses the normal window-close path, never force termination. Failure to
verify ownership, natural process/profile release, or headless readiness keeps
recovery blocked and visible. New native-post requests are fenced while the
explicit action runs. A successful close retries one prepared batch immediately
without waiting for the next cadence tick, while preserving enabled, capacity,
active-session, onboarding, adaptive allowance and token/provider quota guards.
If a guard still blocks a batch, the UI reports that authoritative reason rather
than claiming collection started. No window is closed by a timer or notification.

The UI uses `POST /api/collection/native-reader/close-and-resume`. Responses
separate verified closure (`closed`) from scheduler outcomes (`resumeOutcome`,
`resumeReason`, optional `session`) and include refreshed `collectionRuntime`
and `autoUpdate`. A stale notice with no owned reader returns `no_reader` without
starting a batch. `AutoUpdateStatus.nativeReaderBlocked` and
`nativeReaderBlockedSince` supply the banner's authoritative state and timestamp.

Activation and a real owner click trial remain separately authorized; unit tests
and isolated UI rendering do not prove live Windows reader closure.

Status: architecture approved; phase 1 committed; runtime/session/media ownership
and reader guard committed as `b376438`; split-action leases committed as
`86cd0c3`. Source/login-window tracking is implemented in the paired Sidecar and
Bridge checkpoint. Local candidate implementations for phases 2c-5 now exist,
but acceptance is incomplete. Do not install or release this candidate yet.
Owner: AkuSidecar integration, with source extraction shared with AkuBridge.

### Native reader visibility and timing follow-up (2026-10-04)

Open-native-post investigation (2026-10-05, owner trial): the 12:13:21 Jakarta
attempt attached its helper and prepared the reader, then failed the foreground
eligibility check (`ui_foreground_changed`) before requesting activation. Logs
do not identify which window took focus. A separate helper received at 12:13:34
and API action queued at 12:13:39 have different broker request IDs; neither
attached to its counterpart and both timed out around 30 seconds. Later attempts
at 12:14:31 and 12:16:20 completed successfully. These are distinct failure
stages, not evidence of an unavailable social post or of ID rewriting within
one click. Astra identified a possible orphan-helper/single-pipe blockage path:
the trusted capture listener can launch a helper before the application rejects
the click or routing fails. Stable transport rotation rules out an obsolete
transport object. The approved follow-up aligns click admission and cancellation
and adds categorical foreground evidence while preserving activation guards.

The cancellation patch uses the existing authenticated UI relay and an exact
broker request ID/source/URL tuple. It retires unmatched helper waits and queued
actions before helper attachment; an already attached reader action keeps its
existing verification and completion path. Canceled request tombstones last
30 seconds, are capped at 256 entries without eviction of live records, and are
checked both before and after native-reader profile borrowing. The UI consumes
the helper ID only after trusted-click admission; the content listener checks
for explicit consumption acknowledgement in a later task, after the whole click
dispatch. An isolated-world installation guard prevents duplicate listeners
after content-script reinjection. Route,
helper, and relay failures request cleanup; cancellation networking is bounded
to three seconds and reports failure instead of silently extending UI waiting.
Helper replies and Sidecar activation timing logs include only allowlisted focus
categories and reader visibility/minimized booleans; activation guards remain
unchanged. Candidate Sidecar and Windows helper builds passed. All 163 frontend
tests passed, including orphan cleanup, exact consumed-ID acknowledgement,
reinjection protection, early routing failure and sanitized focus diagnostics.
Go API, readerbroker and appshell packages passed; cancellation tests cover
unmatched waiter release, authentication/epoch/tuple rejection, late-helper
tombstones, exact queued lease cleanup, attached-action preservation and bounded
capacity. A Go runner cleanup warning after package success was resolved by
using the workspace test temporary directory; final verification exited 0.
Owner activation at 13:07 WIB exposed a regression: three clicks around 13:11
started helpers but received `context canceled` before queue admission. Native
profile borrowing rotates the capture owner before launching the reader. The
new rotation cleanup canceled the same UI-origin helper waiting for that
handoff. This is separate from the earlier foreground eligibility failure.

The correction preserves UI broker conversations and explicit cancellation
tombstones during normal owner rotation. True shutdown still cancels waiting
helpers; explicit tuple cancellation, expiry, stale-owner fencing and foreground
verification remain required. Regression coverage must span helper registration,
owner rotation during borrowing, matching queue admission and activation, rather
than testing each component independently.

Development build/restart defaults to no regression tests. The owner-approved
`-Verify` mode runs `scripts/test-native-reader-regression.ps1` before writing
any runtime binary or broker asset. This uncached gate runs the complete
HTTP API, readerbroker, collection and appshell Go packages plus all frontend
tests, with a 90-second Go timeout and workspace-owned temporary paths. Restart
configuration changes occur only after the build (and optional gate) succeeds. A green gate
does not certify real Windows foreground behavior; owner click validation after
activation remains necessary. The corrected lifecycle regression failed on the
old cancellation behavior and passes after the fix. The real Engine/Coordinator
borrow enters `native_reader`, rotates the owner and completes one correlated
direct-reader preparation, activation and verification. Separate tests preserve
explicit cancellation tombstones across rotation and release waiters at true
shutdown. The complete gate passes four Go packages and all 164 frontend tests;
candidate Sidecar and Windows helper builds pass. Owner-authorized restart at
14:16 WIB completed cooperatively; health is `ok`, Headless is `ready` with zero
leases, and the active binary hash matches the validated candidate. A real owner
Open native post click remains pending.

Test cleanup removed the obsolete no-op context statement and corrected the
uncorrelated-request test name, which previously claimed replay coverage it did
not exercise. Existing Browser/host tests remain relevant to the Facebook fallback
and are retained. No live smoke-test approval is inherited by the build gate.

Approved follow-up (2026-10-05): normal native reader reuses one Chrome window
and creates a new tab per subsequent post instead of requesting a new window.
Browser window identity is verified before marker/foreground preparation; a tab
placed in another window fails admission without navigating to the social URL.
Each action renews its HWND foreground capability, invalidating the previous
request even when the window is shared. Existing user post tabs are neither
overwritten nor closed. The profile remains held until the reader window closes.
Unit tests and an isolated real headless Chrome fixture verify three owned local
post tabs in one window. The separately authorized normal-Chrome local fixture
also passes: three tabs share one HWND, each action renews its binding, old
capabilities are rejected, the profile stays held until the last tab closes,
and the process naturally exits. CIM verifies zero surviving test-profile
processes; the user's runtime remains healthy. This local fixture does not
establish the authenticated UI broker journey after activation.

X short-feed excerpts now receive an explicit incomplete-text notice based on
capture evidence, independently of local Show more thresholds. The Theo example
has 280 characters and six logical lines, so the local 420-character/six-line
folding rule correctly has no additional stored text to expose. Owned headless
permalink recovery now uses a separately owned temporary page without navigating
the retained feed. Each capture attempts at most three unique statuses, with
three seconds per status and six seconds overall plus bounded target cleanup.
Only matching post IDs/routes and resolved detail text can replace the excerpt;
later longer or complete feed evidence is preserved. The 4,000-codepoint limit
retains an explicit partial marker. Unsupported Quiet contexts and failed or
timed-out recovery retain the incomplete-text notice. Historical saved excerpts
are not silently backfilled by this UI change.

Validation: 19 focused worker tests and two source-card completeness tests pass.
Go tests for headless collection, app shell and HTTP API and Windows Sidecar/
reader-helper builds pass. The staged worker includes the recovery module with
a matching source hash. A real empty-profile headless Chrome fixture verifies
that the source page survives temporary-target closure, closure is idempotent,
and Chrome exits. The packaged Node cache is reused without archive expansion.
Runtime activation and authenticated X recovery remain pending; local evidence
does not establish live social-site behavior.

Timeline scroll follow-up: background refresh now waits for 350 ms of scroll
idle both before acquisition and before applying a response. Explicit user
refresh/reveal stays immediate. Back-to-top collisions use predicted candidate
rectangles from one read phase rather than moving the button to test positions;
Related Context reuses the same card measurements. Side-pane position variables
are scoped to the pane/toggle instead of inherited from the document root.
Targeted tests cover rapid scroll, in-flight acquisition, geometry read/write
ordering, gutter fallbacks and scoped CSS writes. These changes still require
restart and live user scroll acceptance; no FPS improvement is yet measured.

The subsequent owner trial reported jumps rather than frame stutter. Astra's
isolated CfT 152 fixture reproduced two preexisting mechanisms: an unreserved
lazy image shifted following content by 375 px, and `behavior: auto` inherited
global smooth scrolling during restoration to an older coordinate. Product
follow-up now applies valid captured width/height to images, video posters and
inline-video/fallback surfaces, with natural `height: auto` outside the fixed
carousel. Missing or invalid dimensions do not receive an invented aspect ratio.
Continue/auto-reveal and background refresh snapshot current scroll immediately
before the synchronous render and restore it with `behavior: instant`. The old
coordinate saved before network waits and deferred restoration callback are
removed. Explicit latest-batch navigation remains intentional. All 153 frontend
tests, HTTP API Go tests and the Windows Sidecar build pass. Real user acceptance
after restart remains pending; the isolated diagnosis is not proof that every
observed jump has this cause.

Changed-source browser proof (CfT 152.0.7977.54, fresh empty profile, HTTP/HTTPS
blocked) now measures zero following-content shift for delayed landscape image,
portrait image and video poster. Reserved heights remain 400, 480 and 337.5 px;
carousel stage/image remain 480 px before/after loading. Unknown dimensions leave
width/height attributes unset. A simulated network wait with user movement from
900 to 1800 preserves scrollY 1800 immediately after rendering and 350 ms later,
even under global smooth CSS. Evidence is local/ignored under
`build/timeline-scroll-fix-proof/probe-result.json`. Fixture initially stalled on
decoding offscreen lazy images; moving each tested image into view corrected
the harness. Actual authenticated Timeline acceptance after restart is pending.

Owner manually restarted and reports smoother scrolling with remaining jank.
Live readback confirms headless ready, health OK, served media dimension
reservation/current-position instant restoration active, and the stale restore
option absent. All 153 frontend tests pass again; the changed-source Chrome
fixture repeats zero media-content shift and retained scrollY 1800. This closes
activation verification, not scroll-performance acceptance. Residual jank needs
a browser frame trace separating script, style/layout, image decode and paint;
these tests do not measure the user's frame rate or identify that remaining cause.

Owner approved an opt-in development trace. Settings → Diagnostics starts a
30-second Timeline recording, with manual stop and stop-on-hidden behavior.
Only bounded numeric timing and allowlisted stage names are retained; no post
content, resource URLs or DOM attribution is collected. The latest report stays
in runtime memory and can also be downloaded manually. See
`timeline-performance-trace.md` for the trial steps and limitations.
An empty-profile, network-blocked Chrome smoke records an intentionally injected
110 ms task as stage cost, frame gap, long task and long animation frame. This
validates instrumentation, not the real remaining Timeline jank. Activation and
the owner's real scroll recording remain pending. GPU/paint/decode costs are
not established by these main-thread APIs.
Validation: all 159 frontend tests, HTTP API Go tests (including development-only
access, privacy field rejection, bounds, trailing JSON and latest-report
replacement), and the Windows Sidecar build pass. Runtime has not been restarted
for this trace yet.

Latest owner click after activation: API total 490 ms, broker total 958 ms,
profile handoff 400 ms, owner release 74 ms, Chrome launch 4 ms, reader readiness
247 ms, coordinator wait 0 ms, target preparation 34 ms and accepted HWND
activation 18 ms. Post navigation dispatch after activation took 28 ms. This is
one successful sample, not full social-content load or universal latency proof.

A subsequent reader-close trial exposed automatic Browser probes queued against
the hostless reader. Pending leases delayed auto-return and produced the generic
capture-runtime error. The runtime later recovered without intervention. The
follow-up blocks UI ping/source probes and passive media lookup outside a ready
Browser collector, checks admission again on the server, and retires only
read-only ping/source probes belonging to an exited reader generation. Actual
user actions retain completion and lease guards. A generation-scoped owner-exit
observer runs outside manager locks; structured skipped probe results are quiet
in the UI while unrelated errors remain visible. The misleading source-access
review button is hidden while reader-only ownership is active. This follow-up
was activated and passed the owner's subsequent real close/auto-return trial:
runtime returned to headless ready, pending false, active leases zero. This
readback verifies recovery, not the absence of every possible UI banner.
Validation: HTTP API, capture-runtime and coordinator Go suites pass; 35 targeted
frontend tests and the Windows Sidecar build pass. Tests cover admission without
leases, natural owner-exit cleanup, generation fencing, retained user-action
leases, actual UI probe guards and structured passive-skip handling.

The same trial exposed collection contention: two native-reader requests timed
out after 30 seconds waiting for profile handoff; a later request completed in
5104 ms (5000 ms handoff). The new UI wait guard displays “Menunggu koleksi
selesai” on native links while a hybrid session or collection profile lease is
active, and restores access after cleanup. A single in-flight opening displays
“Membuka native post…” and prevents extra helper/action launches. Poster/label
children are preserved. The isolated trusted-click broker ignores guarded links;
live runtime routing also refuses a busy collection owner before dispatch.
There is deliberately no deferred replay of an old trusted click: the user
clicks again after collection finishes. Browser-only collection retains its
existing native route; an existing hostless reader remains usable. These new
wait controls require a runtime restart and real UI validation.

Owner approved option 1 optimization after the real click measured API 4754 ms,
broker 5208 ms, profile handoff 3800 ms (release 2529 ms, launch 15 ms, readiness
254 ms), target preparation 918 ms (post navigation dispatch 833 ms), and rejected
activation. Those are pre-optimization measurements, not a passing reader trial.
Intent changes now wake the single coordinator loop immediately, retaining its
one-second lifecycle fallback and all profile/active-lease guards. Coordinator
wait is logged separately. Chrome shutdown cancels its losing exit timeout so
the timeout cannot keep Node alive after verified Chrome exit; shutdown deadlines
and full tree cleanup remain intact. The local marker is bound and activated
before dispatching social navigation; rejected activation never dispatches the
post, and the completion callback cannot replay navigation. Fixed activation
reason categories distinguish UI foreground change, binding changes, Windows
rejection and exchange failure without logging arbitrary peer text. Real
before/after click timings and foreground acceptance still require activation.
Validation: five affected Go packages and Sidecar/helper Windows builds pass;
30 routing/broker frontend tests pass; the full worker suite reports 71 passed,
one opt-in smoke skipped, zero failures. A subprocess regression proves the
losing shutdown timer cannot hold Node open. The immediate-wake regression
passes ten runs, and failed activation cannot navigate a social URL or replay it.

The deeper Astra consultation is recorded in `auth-session-reuse-design.md`.
It is a research proposal only; no credentials/state/profile have been copied.

The two-profile collector/reader session-copy proposal is deferred by the owner.
It must prove login reuse, restart persistence and token/session refresh before
adoption; no profile or authentication-state duplication is implemented.

2026-10-13 update: the owner authorized a bounded local-fixture PoC, now recorded
in `auth-session-reuse-design.md` and `scripts/auth-session-fixture/README.md`.
Its two isolated browsers can share one synthetic login concurrently; production
integration and real authentication-state transfer remain deferred pending
explicit owner confirmation. The fixture also demonstrates the refresh-conflict
and last-owner-window-exit gates, so local success is not source acceptance.

The subsequent central-vault local alternative passed one-login reader/collector
concurrency plus coordinated refresh while the reader process was absent. It
uses a volatile coordinator-owned snapshot and the collector as refresh executor.
Unexpected response rotation safely stops admission; production-wide network
observation and durable vault recovery remain open. See the dated central-vault
section in `auth-session-reuse-design.md`; no real-auth testing was authorized.

The two local alternatives now share a switchable strategy controller, selected
as `reader-owned` or `central-vault`. The owner explicitly prohibited touching
real authentication. At 09:58 WIB, both initial choices passed 20 Chrome fixture
checks each with one invented login per run, including switching during work
and switching back; 50 combined unit tests passed. Selection remains local to
the PoC harness. Production integration, persistent vault storage and real-site
testing are not part of this implementation. See the dated strategy section in
`auth-session-reuse-design.md` for handoff gates and remaining limits.

The next authorized fixture extension (2026-10-13, 10:26 WIB) passed 72 unit
tests and 26 Chrome/DPAPI integration checks. It adds attached-page network
observation with a per-request refresh exemption, bounded read-job retry after
switch/refresh, and an explicit encrypted synthetic-ticket checkpoint recovered
by a fresh coordinator process/profile pair. The entire integration run retained
one invented login. New tabs/service workers, durable capture-job persistence,
automatic vault updating/revocation and actual production integration remain
outside this proof. Real authentication is still prohibited; all fixture profiles
and ciphertext checkpoints were cleaned up. See the dated resilience section in
`auth-session-reuse-design.md` before proposing the next scope.

The owned-browser target extension (2026-10-13, 11:36 WIB) passed 143 unit tests
and 38 Chrome checks across five scenarios. New pages and dedicated workers now
qualify for local synthetic-session mutation detection. Shared workers lack
sufficient cookie evidence, and HTTP service-worker setup could not be qualified;
both explicitly deny session admission. Service-worker discovery during refresh
invalidates the pending result. These negative capability checks must not be
reported as positive worker authentication support. Confirmed target retirement
and browser-disconnect fencing also passed. Cross-target evidence remains bounded
and requires a flush boundary; arbitrary real-site identity/instant fencing is
not proven. All profiles/processes were cleaned up, with no real auth or runtime
change. Reproduction and limitations are in the fixture README.

The isolated worker follow-up (2026-10-13, 14:05 WIB) passed 11 new unit tests
and 28 Chrome checks. A service worker activated and exposed rotation cookie
evidence with one exact fixture attachment; the recursive observer stall was not
reproduced, with its precise cause still unresolved. Shared-worker rotation
remains worker-Network-invisible but is verifiable at a direct Storage checkpoint.
Both paths verified stale derived-session rejection, same-account reseeding and
an explicit synthetic account switch. Initial script-fetch coverage is unqualified.
The existing observer gates and production strategy remain intact; capability-based
fallback and actual Sidecar integration are separate next phases. All fresh
profiles/processes were cleaned up. See `run-worker-capabilities.mjs` and the
fixture README for reproduction; real authentication remains prohibited.

The native-reader launcher no longer requests minimized startup. Private CDP
remains an inherited pipe under process-tree ownership, with normal readers now
eligible for the existing scoped binding/retirement guard. Timing logs contain
only generated action IDs, generation, stage, duration and success, never URLs
or post content. Measurements distinguish owner readiness/release, Chrome launch,
reader readiness, aggregate profile handoff, broker attachment, target attachment,
marker navigation, HWND binding, post navigation dispatch and activation wait.
Aggregate timings include their child stages and must not be summed with them.
Navigation dispatch is not proof that social content finished rendering.
Real click timing and foreground acceptance remain pending activation/trial.
Five affected Go packages, 30 broker/routing frontend tests and the standalone
Windows Sidecar build pass. The owner-approved opt-in Chrome 154 local fixture
passes: process launch 9 ms, marker/HWND binding 300 ms; the owned reader is not
minimized, holds profile ownership while open, and naturally exits after its
only local page closes, with process-tree cleanup verified. These are empty-profile
local timings, not real social-post or headless-handoff timings. The approved
Supervisor restart completed cooperatively, and the runtime is Headless ready
with a healthy database. A real owner click is pending to measure the full path.

### Scroll/render performance follow-up (2026-10-04)

Scroll requests now share one animation-frame queue for context tabs, back-to-top,
side-pane placement and automatic batch reveal. Related Context reads all card
geometry before updating tab attributes/classes and measures each anchor once;
non-Timeline views skip those card reads. Unchanged position styles, context
attributes, status pills and runner text no longer rewrite the same DOM values.
The 70 focused frontend tests pass, including burst coalescing, requests during
flush, geometry-before-write ordering, tab visibility and unchanged-value writes.
HTTP API tests and the standalone Windows Sidecar build pass. This additional
source delta is not yet activated; actual scroll/frame profiling and owner trial
remain pending. Database-health contention remains a separate follow-up.

### Timeline hydration performance follow-up (2026-10-04)

User approved fixing the 12-card/1000-item detail-loading path. Collapse/hide
now select page IDs and duplicate relations before hydrating only selected
items. Existing ordering, unique offsets, trailing duplicate reports, prepared
visibility, corrections and the 1000-candidate horizon are retained; show_all
is unchanged. The lightweight selector can still inspect up to 1000 identities,
but no longer hydrates their full evidence/AI/preference/memory projections.

Read-only comparison against the current database verified deep equality of
the complete 13-item response for a 12-unique-item request in three runs:
old Store read 518/492/485 ms, new 18/19/25 ms. These are Store timings, not
endpoint, rendered-frame or installed-runtime acceptance. Regression fixtures
cover pagination/duplicate boundaries and ensure unselected history evidence
is not decoded while selected evidence errors remain visible. User-approved
Supervisor restart completed cooperatively (forced=false); runtime is Headless
ready with X/Instagram/LinkedIn selected and Auto Update off. Three GET Timeline
requests measured 144/189/123 ms versus the earlier 1070-1179 ms endpoint
baseline. Hostless reader assets are served, but the real native-post click
journey has not been exercised. Global scroll/layout and database-health contention
remain separate follow-ups; this change does not certify whole-app smoothness.

### Combined headless trial and remaining reader host gap (2026-10-04)

Owner ran X/Instagram/LinkedIn together at 19:36-19:37 Jakarta time. Session
`session_368c6567a06f8f722ec4fd6f42c32077` completed; all three commands carry
Headless collector/driver stamps in the same epoch and generation 2.
Instagram captured 2/added 0, LinkedIn captured 4/added 2, X captured 5/added 3.
All runs completed without errors. This validates combined acquisition, not
Facebook mixed routing, matched-content parity, or every media format.

Owner reports native-post trouble and the Experimental capture host still
appearing. The previous modularization only changed the UI route: the active
Browser factory still launches `/split-capture-host`. A separate hostless
reader role is now implemented in source, pending runtime activation and
trusted-click trial. Native reader foreground/result receipts at 19:38-19:39 were
accepted, but those do not certify first-click reliability or page-content
readiness. The screenshot's `browser_handoff_required` error comes from the
passive ping/probe or explicit reload branch, not native-post dispatch. The
new relay treats only passive ping/probe requests receiving that exact 409 as
skipped after auto-return; reader/reload and other failures remain visible.

The user approved correcting repeated Node extraction. The shared stager now
caches only node.exe/LICENSE by pinned archive hash and version. It validates
the archive and derives entry hashes from it before trusting extracted files;
worker source files are copied fresh on every stage. Cold/warm/fresh-source/
corrupt-cache cases passed in project-only fixtures. Production restart is not
needed to use this script change; the next development rebuild invokes it.

A separately authorized local Chrome test passed: an empty profile, exactly
one local reader page, owned HWND binding through private CDP, profile retained
while the reader remained open, then natural process-tree exit after closing
only that fixture page. Receipt is under
`build/hostless-reader-smoke-*/receipt.json`. Production runtime was not stopped.
This does not certify authenticated URLs or a real trusted UI click.

The new `native_reader` factory role launches normal Chrome using the same
configured executable/profile, without Bridge or `/split-capture-host`.
Extensions are disabled only for this process, not removed or reconfigured.
The exact broker request must attach before native URL navigation. Private CDP
reuses only the unchanged local placeholder for the first post and creates a
separate window for subsequent posts. Retirement closes only an untouched
placeholder; post/source windows must close naturally before profile reuse.
Reader-only generations reject source/Browser-collection borrows and expose
`nativeReaderOnly`; Browser/Facebook use the existing Bridge route. Native
reader natural exit permits verified recovery into Headless using retained
source authorization. No new public collection setting is introduced.

Fake protocol, coordinator and broker tests cover page ownership, URL/request
correlation, independent repeated windows, denied activation, cancellation,
Bridge exclusion, live-reader retention and auto-return after natural exit.
Validation: seven affected Go package suites passed, 62 frontend tests passed,
and standalone Windows Sidecar/helper builds passed without touching runtime.
One existing Settings-storage wording assertion was already stale in HEAD;
it now checks the actual preview/active-retention messages without changing
retention behavior or adding cleanup controls.
Activation still needs a separately approved development restart, followed by
owner first-click/repeated-click and close-to-auto-return trials. No extension
preferences, logged-in profile data, database, defaults, commit or push changed.

### Current-profile trial follow-up: Settings and native reader (2026-10-04)

User approved fixing Settings scrolling and modularizing native-post opening
by the live Chrome mode. The served old UI deliberately spent the first
Headless click preparing Browser and requested another click; this was not a
completed URL-open attempt. The new router reads current runtime status and
selects a Headless handoff route or an already-interactive Browser route,
including Browser temporarily borrowed under a Headless preference. Both
retain the existing authenticated profile, typed reader transport, trusted
click broker and native lifetime tracking. No second click or full bootstrap
rerender is needed. Headless collection remains headless; this is an explicit
interactive reader action. The existing Bridge control host is still used.

Cold preparation is bounded to 30 seconds for the helper and native action;
the HWND activation capability remains 5 seconds and OS identity/foreground
checks remain in force. Early broker failure cancels routing before a delayed
status response can dispatch the URL. Settings uses an opaque sticky header
instead of backdrop blur and preserves unchanged polling text/classes.

Validation: 44 focused Node tests passed, including both single-click routes,
temporary Browser ownership, failed/unknown runtime, early broker rejection,
unchanged DOM writes, existing broker permissions and Timeline contracts.
Go readerbroker/httpapi/collection/appshell suites passed; the protocol test
rejects extended activation expiry despite the longer preparation window.
One explicitly approved Supervisor restart completed cooperatively (no force).
Read-only checks confirmed health OK and byte-identical served app/CSS/router/
render modules. Runtime returned to Headless ready with all four authorized
sources, LinkedIn selected, Adaptive Fidelity and Auto Update disabled. No
native post or Update was issued. Rendered scrolling and the real trusted-click
cold reader journey remain pending owner trial. Mixed
Update step 5 remains deferred by the user; no social action, mode/default
change, database reset, commit or push is part of this follow-up.

### Approved hybrid default direction (2026-10-04)

The user approves headless as the intended default for X, Instagram and
LinkedIn, with Facebook explicitly routed through the existing Browser/Bridge
collector until its headless gap is resolved. This supersedes the earlier
all-four-headless default gate and the global-only execution assumption below.
Facebook headless research remains parked. Facebook's fallback must use the
existing collector, not experimental hidden Quiet. Retain Browser selection
as a rollback path for all sources.

Implementation proceeds in three acceptance stages:

1. Source-aware routing and sequential batch ownership. Preserve one Chrome
   profile owner; never run headless and Browser simultaneously on that profile.
   Assign collector/driver before admission and keep claimed-command authority
   immutable. A mixed Update must drain its headless batch before borrowing
   Browser for Facebook, then return to the requested mode. Session progress,
   cancellation, recapture, permission retention and auto-update must remain
   truthful across driver generations. Separate collection borrowing from
   interactive login/reader lifetime; neither may retire the other's live work.
2. Product validation: mixed-source Update, Facebook fallback behavior, rendered
   Settings and actual trusted reader click, and complete package/runtime
   identity. Existing LinkedIn/Instagram lifecycle receipts are reusable within
   their documented development-Bridge scope, not complete package acceptance.
3. Default migration only after those gates pass, with rollback and preserved
   authentication. No current runtime default change, installation or release
   publication is authorized by this implementation stage. Broader fresh source
   media/text qualification remains required for a production readiness claim.

The initial implementation is committed and pushed as `6fedd47`, with the remote
`main` SHA verified, but is not yet accepted end to end. Changing
the Settings default alone cannot implement this policy. Validate the
ownership/admission boundary first; do not select a Facebook Bridge command
while the profile is pinned to a headless session.

The collection coordinator now distinguishes Facebook collection borrowing
from interactive login/reader borrowing. A nonblocking collection intent allows
the old session lease to drain before Browser acquisition, avoiding a
same-profile handoff deadlock. Collection package tests pass, including
independent interactive lifetime, idempotent release, source routing, and
waiting for the old lease before replacing the owner.

Settings now explains the Facebook exception and keeps its existing capture
visibility selector usable when headless is selected. Four collection-mode
Node tests pass. The actual isolated Settings card and renderer were inspected
with a fresh empty system-Chrome profile; labels and the Facebook batch status
render correctly. Receipt: `build/hybrid-settings-render-eedb64e2-abac-4d22-8668-a300b88db937/`.
This is rendered component evidence, not a full authenticated Settings journey.

Terminal Browser collection needs an explicit lease-bound Bridge surface
cleanup acknowledgement before releasing its ownership intent. The existing
background cleanup is asynchronous, and source-only release can retain a
managed placeholder window. Host-only retirement deliberately preserves
ordinary tabs. A cleanup acknowledgement may close Bridge-owned surfaces;
it never authorizes closing adopted user tabs or killing the profile owner.
At that initial checkpoint the mixed-session cleanup and auto-return gate
remained open; the successful scoped receipt below supersedes it.

New headless sessions now persist `hybrid_headless_v1` with source driver
assignments and stable execution ordinals: X/Instagram/LinkedIn first, Facebook
last. Browser sessions retain the legacy plan. Follow-up collector stamps remain
immutable even if visibility settings change. Focused store/engine regressions
pass for the persisted plan, predecessor reasoning drain, fresh Facebook source
access, wrong-driver/collector claim rejection, cancellation and partial-session
cleanup, and mismatched recovery. Three HTTP cleanup tests pass for exact owner
binding, late acknowledgement without replay, and rejected cleanup outcomes.

Commit `6fedd47` used the interim `facebook_browser_recapture_required` guard
under saved headless selection. The local continuation replaces that guard with
asynchronous Browser borrowing for Facebook Recapture, as detailed below.
Authenticated live Recapture qualification remains open and blocks default
migration. This does not retire explicit Facebook headless PoC fixtures or
claim Facebook headless readiness.

The operator fixture now offers `--mixed-update`: one real four-source Update,
deterministic local reasoning, Facebook Adaptive Fidelity in an isolated DB,
explicit terminal cleanup, and natural return to headless. It requires separate
mixed-Update, profile and foreground acknowledgements. Compilation and four
wrapper guard tests pass; the live test was skipped without authorization.
Read-only preflight confirms healthy registered runtime/Bridge, one exact
profile owner and existing grants for all four sources. It needs no old post
baseline and cannot establish media/text parity. At this initial fixture
checkpoint no live mixed Update had run; later receipts below supersede that
status.

The full Go collection/store/engine/HTTP suites pass after integration
(`go test ./internal/collection ./internal/store ./internal/engine ./internal/httpapi -count=1 -timeout=180s`).
Recovery regressions additionally cover the no-adopted-lease predecessor drain
fence and restoration of active and terminal-but-unfinalized Facebook Browser
holds. The staged worker package tuple is reverified; the Go fixture exercises
the current working-tree engine with that unchanged worker and registered
development Bridge. This is not a newly rebuilt complete installed package.
Cleanup rejection or an invalid acknowledgement keeps Browser ownership pinned.
The continuation adds a per-lease cleanup failure projection; Settings displays
the reason and keeps collection paused. A focused coordinator regression verifies
that one successful cleanup cannot hide another pending failure, and Settings
requests cannot erase it. Five collection-mode Node tests pass. The failure state
was rendered and inspected at
`build/hybrid-settings-render-438e2045-e10b-4081-bc62-87e09e4573d8/settings.png`.
This remains component evidence; the integrated live failure journey is open.
The same release action is not silently replayed.

Automatic Facebook Recapture borrowing is implemented in the local continuation.
Its waiting/admitted marker lets the frontend poll the existing job while the
engine owns Browser admission and dispatch. Waiting jobs are unclaimable and
receive their immutable runtime stamp only after fresh Facebook access and the
Browser owner are ready. The HTTP dispatch helper pins the exact generation,
retains pending actions through caller cancellation, and accepts only a matching
completed-job receipt without replay. Two focused HTTP tests and six Recapture
transport/UI Node tests pass, including preservation of the explicit foreground
retry offer. Full Collection and HTTP suites pass after callback integration.

Three focused engine lifecycle tests pass: admission/dispatch with cleanup-gated
auto-return, fresh permission revocation before admission, and terminal cleanup
recovery after restart. Cleanup remains durable as `pending` until acknowledged
and saved as `released`; failed cleanup keeps the Browser hold and exposes its
reason. The pump excludes historical jobs whose cleanup is already released.
These use controlled process/Bridge fixtures; they do not establish authenticated
Recapture parity, a live mixed Update, or a complete package/product journey.

Final local validation passes across all four changed Go packages:
`go test ./internal/collection ./internal/httpapi -count=1 -timeout=180s` and
`go test ./internal/store ./internal/engine -count=1 -timeout=300s`.
The Store regression also verifies that `released` cannot regress to `pending`
when a late pump write races with acknowledgement persistence. Eleven combined
collection-mode and Recapture transport/UI Node tests pass. `git diff --check`
is clean. This checkpoint contains the continuation after pushed `6fedd47`;
the installed default remains Browser. The continuation was committed and pushed
as `9be120f`; remote `main` matched its full SHA.

One explicitly authorized live mixed-Update attempt stopped during admission:
the new isolated DB had not completed onboarding, so the normal Update API
rejected it before collection qualification. The fixture's combined error/run
count assertion hid the rejection reason. The original runtime was restored,
the test profile owner released, and original settings verified unchanged.
Receipt: `build/authenticated-source-handoff-dd7428fe-f3e1-4d30-99cf-f8ff26543f91/`.

The local fixture correction completes isolated onboarding through the engine,
disables fixture calibration for deterministic batch qualification, and reports
admission rejection separately from a missing-source count. The full HTTP suite
passes after this correction; the operator test compiles and stays opt-in.
The user separately approved one retry. All four source runs completed with
persisted collector/driver authority and real captured blocks: X/headless 12,
Instagram/headless 6, LinkedIn/headless 11, Facebook/Browser/Bridge 10. The Browser
was generation 3 after initial headless generation 2. Auto-return remained pinned
until the six-minute bound because the cleanup ACK parser rejected the receipt.
Receipt: `build/authenticated-source-handoff-bac0a43b-2308-41ae-95e4-5cc8f7dc08c1/`.
The original runtime was restored, the test profile owner released, and original
settings verified unchanged. Read-only post-restore preflight confirms healthy
runtime/Bridge, one exact profile owner, four grants and no active session.

The cleanup contract defect is identified: the existing Bridge release handler
returns `{outcome: ...}` and the split client preserves that object under
`result`; the Sidecar parser and its mock tests incorrectly expected flattened
fields. The local parser correction reads `result.outcome` and still rejects
missing, mismatched, unverified or unsupported cleanup outcomes. Timeout/late-ACK
tests now use the real nested envelope. Focused cleanup tests and the full HTTP
suite pass. No Bridge code, user settings or permissions changed in this fix.
The user approved one further attempt. The corrected candidate passes the real
mixed Update: X/headless 12 blocks, Instagram/headless 6, LinkedIn/headless 14,
Facebook/Browser/Bridge 2. All runs completed with persisted collector/driver
authority and nonempty observations. Initial headless generation 2 drained before
Facebook Browser generation 3; acknowledged cleanup returned naturally to
headless generation 4 with no remaining collection ownership. The configured
source order and headless selection in the isolated DB were preserved.
Receipt: `build/authenticated-source-handoff-8354db7d-0196-4a76-9e87-64a57fe8bba9/`;
the Go operator test passed in 127.64 seconds. The wrapper confirms original
runtime restoration, profile release and unchanged original settings.

This closes the scoped authenticated mixed-session routing/cleanup/auto-return
gate with the registered development Bridge and staged headless worker. It does
not establish matched media/text parity, trusted reader click, actual login,
automatic Facebook Recapture, or a complete installed-package identity journey.
Next: build and verify the current complete local candidate, then qualify those
remaining product gates before default migration. No installation, publication
or current runtime default migration is authorized by this candidate build.

The complete local candidate was rebuilt at
`AkuBrowser/build/headless-hybrid-collection-20261004-8354db7d/AkuBrowser-0.9.0-windows-x64-installed-app`.
The canonical builder and `test-windows-installed-app-builder.ps1` both pass:
417 declared payload files, 589,081,749 bytes, exact production-app Bridge
identity, pinned Chrome for Testing 152.0.7977.54, worker/Node hashes and licenses,
DB schema and binary candidate probe. The Sidecar executable SHA-256 is
`7701d405672d2b9f31b8cdbb493419a111233e56ffd01899d6a123207ac45101`.
This is a working-tree candidate on Sidecar `9be120f`, explicitly marked dirty;
the local fixture/ACK corrections are included. Untracked experiments remain
outside the payload. The builder used the prior staged c2patool executable after
verifying its release-pinned hash/version because the default SharedTemp source
was absent; no download or installation was needed.

The existing isolated acceptance launcher passes PlanOnly for this candidate.
No full candidate UI has been launched. Next preparation is a bounded operator
bootstrap fixture with isolated empty profile/credential namespace, exact
production Bridge identity, paired runtime-stop/foreground opt-ins and verified
original-runtime restoration. This will establish bootstrap identity rather than
authenticated parity or a trusted reader click. Never run packaged CfT152 against
the registered Chrome154 authenticated profile; retain separate empty package
test data. Browser remains the installed default.

The cleanup correction and mixed-Update evidence are checkpointed as
`c938f433a4bf98a3a6eb616f118ca6ebd3aff642`; remote `main` is verified at that
SHA. The package above retains its original dirty-on-`9be120f` provenance;
committing the source does not rewrite or requalify that artifact.

Current acceptance summary (later evidence supersedes historical statuses):

| Gate | Current result | Remaining boundary |
| --- | --- | --- |
| Mixed-source routing, cleanup and auto-return | Passed authenticated development-Bridge fixture | Complete-package journey |
| Complete candidate payload and identity | Canonical build/static validation and isolated live bootstrap passed | Authenticated product journey |
| Settings | Rendered component and controlled tests passed | Integrated product journey |
| Login/source window lifetime | LinkedIn/Instagram scoped lifecycle receipts available | Actual login and trusted reader click |
| Automatic Facebook Recapture borrowing | Controlled lifecycle/transport tests passed | Authenticated end-to-end Recapture |
| Headless default migration | Not applied | Close product gates and qualify fresh media/text evidence |

User-led trial preparation (2026-10-04): the user requests a guided trial.
A new canonical package is built from clean detached source checkouts under
`AkuBrowser/build/hybrid-trial-20261004-clean/`, without copying untracked
experiments. Source commits are AkuBrowser `036d839`, AkuSidecar `e2de038`, and
AkuBridge `8dd4d6d`; the install manifest records an empty sourceDirty list.
Artifact: `AkuBrowser/build/hybrid-trial-20261004-clean/AkuBrowser/build/trial-package/AkuBrowser-0.9.0-windows-x64-installed-app`.
Canonical builder validation passes with 417 payload files (589110406 bytes);
Sidecar SHA-256 is `5bacefae3598742b4a2de1ae9f598c2575ac1172432212432d6196cd43bafef1`.
This is a new artifact, not a relabeling of the earlier dirty candidate.

The bootstrap operator helper now offers `--manual-trial`: read-only unless
the existing paired runtime-stop/foreground flags are supplied. After exact
package health/Bridge validation with zero initial grants, it permits up to
30 minutes of user-led interaction. A local `finish-trial` marker or candidate
exit ends the wait; timeout follows the same cooperative shutdown and verified
restore fences. Twelve guards pass outside the Windows inspection sandbox.
Read-only preflight passes with healthy original runtime, four grants and no
active session. No new candidate has been launched, no login/grant performed,
and no installation/default migration applied. Fresh foreground/runtime-stop
permission is pending for this user-led cycle. Login is required only because
this complete-package trial intentionally uses a new isolated profile; mode
switching within that trial continues to use its same authenticated profile.

The user deferred that isolated-profile opening and instead approved a trial
with the existing signed-in profile and current database after a backup. No
database reset is authorized or performed. `scripts/activate-current-profile-hybrid-trial.mjs`
validates the candidate tuple and the executing candidate's read-only database
inspection (current schema 29 equals target 29), defaults to preflight-only,
and requires paired runtime-stop/foreground flags for activation. It uses the
existing Supervisor registration, configuration, Bridge and capture Chrome
154.0.8037.93. The separate UI keeps its already-pinned CfT152 UI profile;
CfT152 never opens the authenticated capture profile.

Live activation passes: after verified Supervisor stop, zero capture/UI profile
owners and no port listener, the database and existing companions are copied
and hash-verified. Original selected dev runtime components are retained;
the verified candidate executable, adjacent headless worker and reader broker
are staged into the existing registered dev output. Supervisor starts normally
without registration/configuration/Settings edits. The candidate reports healthy
compatible Bridge with all four original grants, unchanged Settings, no active
collection session and `headlessAvailable=true` with all four supported sources.
Requested/effective mode remains Browser, generation 1, with no active leases.
Backup/receipt: `build/current-profile-hybrid-trial-dc170dfa-e0b1-4105-984a-6178092b3427/`.
The SQLite backup is 156540928 bytes; DB schema remains 29. The supervised dev
candidate stays active for user-led Settings trials, with no automatic trial
timer, no installation and no default migration. This establishes activation,
not a completed manual Update, trusted reader click or collection parity.

User-led X trial checkpoint (2026-10-04): the user ran a Browser baseline,
then selected Headless through Settings and ran another manual Update. The
persisted Browser command for `run_ea6260081df8bd102089d813aedc3acc` is stamped
bridge/browser generation 1; the Headless command for
`run_92c65aeb16b565514c72bd407f4fe0c0` is stamped headless/headless generation 2
in the same epoch. Both sessions complete without a run error. Browser captured
5 candidates in a 55.783-second total session and added 4 items. Headless captured
4 candidates in 12.344 seconds: 3 unchanged native resurfaces skipped, one
evaluated but not selected because of prior knowledge overlap, and 0 added.
The four unique Headless blocks contain text; two contain image media. These
are unaligned feed windows with zero shared native post IDs, not matched parity
or a controlled speed comparison. Both expose partial bounded-viewport coverage
and degraded capture-performance summaries. Video quality remains untested.

The user reported sluggish Settings scrolling and authorized the first focused
fix. Global scroll work now gates Timeline side-pane/content-context work to
the Timeline view; the layout scheduler, its queued callback and tab-layout
function independently return before reading hidden Timeline DOM on other
views. Automatic next-batch scroll detection is also Timeline-only. Four
inactive-view behavior probes prove no Timeline DOM/window work, and a queued
frame followed by a view change exits safely. Fourteen existing related-context
tests and syntax/diff checks pass. The blur CSS is unchanged. Canonical dev
restart activates the embedded frontend; served app.js equals the updated source.
Saved mode remains Headless, X-only, Auto Update off, generation 2 ready with
zero active leases and all four source permissions retained. No fresh login,
database reset or default migration occurred. The user-visible improvement
still needs operator feedback; no measured frame-rate improvement is claimed.

The next operator fixture is `scripts/test-installed-hybrid-bootstrap.mjs`.
It defaults to a read-only plan and requires paired `--allow-runtime-stop` and
`--allow-foreground` flags for a live run. Its isolated LOCALAPPDATA, capture/UI
profiles and credential namespace are newly allocated under AkuBrowser/build;
it copies no authentication or grants. Candidate readiness is bounded to 120
seconds. Cleanup uses only the verified candidate Sidecar's cooperative shutdown
endpoint, with no forced-stop fallback; both profiles, launcher/Sidecar and TCP
port ownership must clear before original-runtime restoration. Original settings
are compared by digest. Controlled guards cover approval pairing, restore order,
blocked restoration, failed stop issuance and settings mismatch. No live package
bootstrap has been run.

Detailed preparation identified an origin-format difference: the server
canonicalizes heartbeat origins without a trailing slash, while package/config
origins include it. The fixture now normalizes these two exact-origin forms and
still rejects another extension ID, a path or query. Nine guard tests pass.
If an older heartbeat omits origin, original-runtime comparison explicitly
records limited configured-only evidence; the new candidate still requires an
actual production origin match.

Default read-only preflight passes after the causal correction: the registered
runtime/Bridge are healthy and compatible, one exact authenticated profile owner
matches the registered Chrome executable, four source grants remain, and no
session is active. Heartbeat and configured identity match. Both stop/launch
flags remain false; no test profile or acceptance directory is created. The live
package bootstrap now needs a fresh, separately scoped foreground/runtime-stop
approval because the preceding mixed-Update permission covered one completed run.

The user then authorized one package bootstrap cycle. Initial preflight paused
for an active original collection session; after it completed, one actual
stop/test/restore cycle launched the candidate with an empty isolated profile.
The helper returned `candidate_shutdown_unverified` / drain timeout and held
restoration. Follow-up inspection found no candidate process/profile owner or
port listener remaining. Original Supervisor runtime was restored and verified:
healthy compatible Bridge, one registered Chrome profile owner, four source
grants, no active sessions and unchanged original settings digest.
Receipt: `build/hybrid-package-bootstrap-20261004-attempt1-receipt.json`.

The causal fixture defect is Windows listener-query semantics: filtered
`Get-NetTCPConnection -LocalPort ... -State Listen -ErrorAction Stop` throws on
an empty match, so a free port was treated as unavailable inspection. Successful
unfiltered enumeration followed by filtering now distinguishes empty results
from failure. Ten guards pass, including a real local TCP listener followed by
empty-listener verification. No forced-stop fallback was added. The helper also
retains the bootstrap projection/failure separately before cleanup; the previous
run lost that primary result, so package bootstrap acceptance remains unknown.
One fresh live retry requires separate authorization; no installation, login,
grant, posting or default change occurred.

The user separately authorized one retry after the listener correction. That
retry passes (`status=complete`, exit 0): actual candidate health is healthy
production-installed-app 0.9.0, the Bridge reports the exact production-app
origin `chrome-extension://piijgldhnhknddmiljookikjpheiiddn/`, compatibility is
true, and the fresh isolated profile has zero grants. Settings projection is
valid. Cooperative runtime shutdown completes, both candidate profiles and its
process/listener ownership clear, and original runtime restoration is verified
with unchanged settings digest, healthy compatible Bridge, one registered Chrome
profile owner, four source grants and zero active sessions.
Receipt: `build/hybrid-package-bootstrap-20261004-attempt2-receipt.json`;
isolated package data is under
`AkuBrowser/build/headless-hybrid-bootstrap-1791106215158-ada9a1e1-f6fc-4f2d-9500-f0a949ba92fb`.

This closes complete-package bootstrap/production identity and cooperative
stop/restore qualification for the frozen candidate. It does not close an
authenticated package capture, integrated trusted reader/login, Facebook
Recapture, or fresh media/text parity. No install, grant, login, publication or
default migration occurred. Next product qualification should exercise automatic
Facebook Browser Recapture and the reader/source-window journey while retaining
the headless selection; use scoped operator approval for any new foreground
cycle and never reuse packaged CfT152 on the Chrome154 authenticated profile.

Next preparation: an opt-in authenticated Facebook Recapture fixture. Acquire
one fresh eligible Facebook media item through the existing Browser fallback
with the isolated DB still configured as headless; wait for cleanup and return
to headless, then call the normal timeline Recapture HTTP route for that exact
item. Verify the job's immutable Browser/Bridge stamp, target identity, terminal
media evidence, cleanup and a second return to headless. No old target baseline
is required. If fresh acquisition yields no supported media target, report that
limitation rather than inventing a target or accepting an empty result. Keep
the original registered profile/runtime/settings restoration fence and scoped
foreground opt-ins. This is fixture preparation, not live qualification.

Preparation is implemented as `--facebook-recapture` in the existing operator
wrapper, with a new opt-in Windows test. Five Node guards, the focused Go fresh
target/identity/media guard, Windows compile-only build and diff checks pass.
The target must match its newly created timeline session/run and that run's raw
observation EvidenceKey, permalink and opaque Facebook platform ID. Watch and
photo-only routes are excluded from this scoped test. A video poster cannot
pass the direct media/playback URL check. Saved mode remains headless; the
isolated acquisition uses Facebook-only Adaptive Fidelity with bounded budgets.
There is no video playback or CDN HEAD request in this fixture.

Read-only preflight passes after an active original session finished: healthy
registered runtime/Bridge, one exact Chrome154 profile owner, retained Facebook
grant and no active session. Bounds are explicit: acquisition 360 seconds,
Recapture status wait 75 seconds, overall Go fixture 480 seconds (setup and
cleanup included). The wrapper retains a separate restore allowance. Runtime
testing has not run. A new live cycle needs scoped approval for one fresh
Facebook Update plus one eligible Recapture, temporary runtime stop, possible
foreground windows and verified restore; the package bootstrap permission was
limited to its completed cycle.

The user approved one authenticated Facebook fixture cycle. One fresh Facebook
Update completed through Browser/Bridge with durable route evidence and returned
to headless generation 4. The fixture then found no newly acquired target that
met all eligibility fences (same session/run and raw observation identity,
unavailable media, supported route); it did not request Recapture. The operator
test therefore fails as unqualified sample coverage, not as an observed Recapture
failure. The test ran for 87.65 seconds. Receipt:
`build/authenticated-source-handoff-75adc8c4-dcc9-4c24-8729-d1de428601ca/`.
The wrapper verifies original runtime restoration, profile release and unchanged
original settings. Automatic Recapture's live gate remains untested.

Next decision: keep requiring a naturally unavailable fresh item (which needs a
new suitable sample), or qualify ownership/dispatch with a controlled missing
media state on a freshly acquired item in the isolated fixture DB. The latter
would retain the real target, source observation and native identity, modify only
the copied test media state, and exercise the actual authenticated Bridge/API
Recapture path. It would prove live borrowing/dispatch/cleanup, not a naturally
occurring media-recovery symptom; report those scopes separately. No controlled
state mode or second live cycle has been authorized or implemented yet.

### Current priority amendment (2026-10-03): defer Facebook

The user changes tactics after the accumulated Facebook investigation effort:
finish headless for the other sources first. This supersedes the execution
order below that required X/Facebook acceptance before Instagram/LinkedIn.

1. Close the remaining X gates: repeat multi-image evidence, continuation and
   reliability, usable media in AkuBrowser, and the authenticated interactive
   handoff/auto-return journey.
2. Implement and qualify Instagram and LinkedIn headless collection against
   their existing Browser collectors, preserving authentication, post/media
   ownership and truthful unsupported/partial states.
3. Park Facebook investigation and new Facebook qualification runs. Preserve
   the implemented optional path, diagnostics, tests and existing evidence;
   do not silently declare parity or remove the Browser fallback. Resume only
   when the user chooses to return to it.

Shared worker packaging, profile ownership, Settings, reader/login and
auto-return work remains relevant to all sources. A Facebook-specific gap
does not block progress or qualification of X/Instagram/LinkedIn.

Browser remains the default. This change authorizes the new implementation
priority and checkpoint commit/push, not installation or default migration.
The earlier all-four-source default gate remains until separately revised;
Use Browser mode when Facebook collection is needed while the other sources
are being qualified. Collection mode is still global; this amendment does not
introduce simultaneous per-source Browser/headless operation on the same profile.
Historical Facebook next-step proposals later in this ledger are parked.

### Instagram/LinkedIn implementation boundary (2026-10-03)

The user now authorizes implementing both additional headless sources. Reuse
the existing source adapters and keep native source identity, author/body,
media ownership and permission gates. Enable owned headless source contexts,
source asset loading, capture homes/targets, observation URL/ID validation,
backend capability/authority, Settings messaging and read-only QA selection.
Borrowed hidden Quiet remains limited to X/Facebook; do not expand that parked
mechanism. Source capability is not parity certification. Browser stays default.

Initial DOM extraction must preserve owned visible media, presentation and
LinkedIn attachments while marking unresolved video streams/partial text as
unknown. No social action, sustained playback, login reset or blanket media
attribution is authorized. Real profile QA uses the existing guarded headless
stop/test/restore route; a new foreground baseline requires scoped approval.
Saved Browser observations older than 30 minutes are supplementary evidence,
not fresh paired qualification. Only source acceptance evidence can close the
new Instagram/LinkedIn gates.

First implementation checkpoint: backend supported-source/retained-authority
gates now admit IG/LinkedIn only with source readiness, permission and registered
script. Owned Chrome source contexts and default feed URLs are extended; hidden
Quiet remains unchanged. Observation validation requires exact shortcode or
LinkedIn native URN agreement, and retains new-source attachments/links/direct
context. The authenticated QA tool adds explicit additional-source qualification
scope and selection without requiring a Facebook baseline; historical X/FB
baseline requirements remain intact. Settings labels all implemented collectors
experimental rather than claiming source acceptance.

Focused Node contract tests and full Go collection/engine/HTTP tests pass.
Privacy-safe saved Browser baseline from session_b907b90c39264916712362639d810c6a
contains two IG and three LinkedIn blocks. It is now over 30 minutes old and can
only support initial regression evidence, not fresh paired parity.

Canonical worker staging inspection also found the dev helper previously
passed runtime/dev to a release stager that only permits build/artifact roots.
Dev build now stages in a unique project build directory, promotes the staged
assets with retained previous directories, and restores previous candidate
assets if promotion fails. Isolated tests execute both actual filesystem
promotion blocks; both pass. No live dev build/restart or installation has
been performed for this amendment.

Initial packaged authenticated evidence (2026-10-03): the canonical candidate
build and payload verifier pass. Worker tests pass 59 with one optional skip;
the new-source asset test now executes the actual Bridge scripts, rather than
only checking their filenames. This exposed and fixes the mandatory bounded
capture policy dependency before media-post-processor initialization.

Guarded headless target and feed runs used registered Chrome 154 with the same
logged-in profile, not packaged Chrome 152 against that newer profile. Every
run released the worker/profile and restored one original Chrome owner with
healthy compatible Bridge. Instagram feed captured one native post with text
and image (repeated across two snapshots); its saved native target was empty
with authenticated UI present and no discovered candidates. LinkedIn target
captured the matching native ID and 613-character body; expected video remains
unresolved. LinkedIn feed rejected two visible candidates lacking identity;
the existing adapter has bounded menu/embed permalink recovery that the initial
headless wrapper does not yet invoke. Native target binding and reuse of that
read-only recovery are the concrete next fixes. No source parity gate is closed.

Private receipts remain ignored under build/authenticated-parity-1e6b7634-e369-
490d-bc5d-0593590d8af7 and build/authenticated-parity-d79d4b93-e98e-4c24-bdb1-
1e55afeabdd6. They are supplementary saved-target/feed evidence; not fresh
paired Browser/headless acceptance. The operator harness now supports feed-only
qualification to avoid repeating unrelated target failures, rejects conflicting
feed-only/targets-only flags, and reports privacy-safe failure-stage labels.

Combined causal fixes and final target evidence: headless now reuses LinkedIn's
bounded own-post menu/embed permalink recovery and dedicated main-world media
reader. Instagram uses its dedicated media reader, plus exact native-shortcode
structured target fallback when no article is rendered. The latter requires
the actual navigated URL, one matching candidate, canonical native ID, bounded
author/caption and source-safe media. It is explicitly labeled structured
target evidence rather than visible-DOM extraction. Post identity conflicts,
foreign CDN URLs and duplicate structured candidate bindings remain rejected.

Authenticated combined receipt build/authenticated-parity-77957cc2-aa4b-438c-
a255-b2ef59d8615d captures both feeds, including LinkedIn owned playback URLs.
Final target receipt build/authenticated-parity-15f7024c-97a5-41d3-8092-
12ad96bab916 captures both saved targets: IG exact native ID with 563-character
caption and image; LinkedIn exact native ID with 613-character body and video
playback URL. Capture resamples missing expected media for up to three seconds
within the source/deadline budget; no intentional video playback is performed.
All runs release the worker/profile and restore one original owner and healthy
compatible Bridge. Worker tests pass 63 with one optional skip; comparison tests
pass 20. Full Go collection/engine/HTTP evidence remains valid (Go unchanged).

The saved-target runs above remain supplementary. The fresh qualification
checkpoint below supersedes their pending baseline/continuation status, without
closing overall source parity or integrated product acceptance.

### Fresh Instagram/LinkedIn qualification checkpoint (2026-10-04)

One explicitly approved Browser Update selected Instagram/LinkedIn and Adaptive
Fidelity temporarily. Session session_fcfcbb732c7d7dce9bb884b0eba0c7b6 completed;
Quiet and the original four-source selection were restored. Browser remains
the default. One LinkedIn observation without native identity was excluded from
target comparison rather than assigned a fabricated ID.

The current packaged worker fixes source-container scrolling and frontier
restoration, reuses bounded LinkedIn own-post permalink recovery, preserves
owned DOM images independently of legacy recovery selectors, and excludes UI
expansion-button text from the post body. Instagram caption enrichment requires
the same native shortcode, canonical URL, author and compatible visible prefix;
foreign, ambiguous or conflicting structured candidates remain rejected.

Fresh paired receipts build/authenticated-parity-3d832183-0b97-43fd-8e80-
c879f8ee2dbf and build/authenticated-parity-844aa04e-2207-43d5-a8f0-
5712d643c1fb used the same baseline and candidate within 30 minutes. Both sources
passed feed, eligible continuation and native-target capture; the additional
LinkedIn long-text target also passed. Three native targets match identity,
author and normalized text: Instagram 576 characters, LinkedIn image post 430,
and LinkedIn long text 2257. Repeated snapshots are not unique-post/media counts.

Instagram's compared image has the same CDN host/path with different signed
query values. LinkedIn's compared image retains the same underlying asset
identifier but uses an observed 800 rendition versus Browser's 1280 rendition;
exact URL/path and image-quality parity remain unverified. Do not synthesize a
larger URL or relax comparisons to conceal this difference.

Owned video URLs were extracted for both sources without intentional playback.
After explicit approval for two CDN HEAD requests, both returned HTTP 200 and
video/mp4 metadata. Instagram uses the fresh receipt; LinkedIn video remains
supplementary saved-target evidence. HEAD metadata is not playback or rendered
player verification. Private signed URLs and receipts remain ignored under build/.

Worker tests pass 67 with one optional skip. The canonical quality-20261004
candidate package verifies 417 payload files. Authenticated QA used registered
Chrome 154 and the existing logged-in profile; packaged Chrome 152 was not
opened against that newer profile. Every guarded run released worker/profile
ownership and restored one original Chrome owner with healthy compatible Bridge.

Remaining gates: broader fresh content/media diversity, rendition quality,
timestamp fidelity, repeatability and the integrated reader/login/auto-return
journey. No installation, default migration or new commit/push occurred here.
Budget remains the authorized one-million cap with only partial measurement;
the last native cutoff was 326381 tokens and subsequent usage is unmetered.

### Resolution diagnostics after checkpoint 5500cb4 (2026-10-04)

The Instagram/LinkedIn implementation checkpoint was committed and pushed to
AkuSidecar main as 5500cb4266d467bf369cb22c5bf5e8dcc4543a3b; remote SHA matches.
Existing experiments and private build receipts were not included.

Static inspection finds both collectors prefer browser-selected currentSrc.
Bridge also parses srcset as a fallback after currentSrc/src; neither collector
ranks LinkedIn rendition tokens or synthesizes a larger URL. Headless uses a
1280 by 900 viewport at device scale 1. Viewport/layout/source state remain
possible causes; static inspection alone cannot establish their causal effect.

The worker now records bounded admitted-image diagnostics: rendered dimensions,
browser density-adjusted intrinsic dimensions, device pixel ratio, whether
currentSrc differs from src, and whether srcset exists. Extra signed URLs are
not copied to these diagnostics; foreign, profile and comment media remain
excluded. The packaged resolution-20261004 candidate passes 68 worker tests
with one optional skip. Receipt build/authenticated-parity-7e12e714-8272-4a64-
b6cb-a97d8dacdc6c captures the LinkedIn image target and restores runtime/Bridge.
It reports rendered 550 by 551, intrinsic 640 by 640, device pixel ratio 1,
srcset present and currentSrc different from src, despite URL rendition token
800. The token alone is therefore not an actual image-resolution measurement.
This receipt uses a baseline over six hours old and is supplementary only.

Comparison output now derives each target's baseline freshness from actual
observation and capture times rather than trusting a saved freshness label.
Missing times remain unknown, backwards time is invalid, and captures beyond
30 minutes are supplementary. Focused comparison tests pass 21.

One further explicitly approved Browser Update completed as
session_e4ea962f4034b3a95681fadf44d28b28 and restored Quiet plus the original
source selection. Its fresh baseline contains one Instagram image post and
two LinkedIn native targets, including a five-image promoted post. No targets
needed exclusion. Receipt build/authenticated-parity-21dac70c-37cc-476f-9ebe-
5246cac7cdf1 passes six feed/continuation/target captures; Instagram and the
LinkedIn text target match native identity, author and text within two minutes.
The promoted five-image post was not observed in the bounded feed; this is
feed-selection variation, not proof that the source lacks it.

Direct receipt build/authenticated-parity-cd924d35-0513-4b57-a68a-6c291f4d361f
binds that five-image post and matches author/text, but initially retains three
images versus Browser's five. Inspection identifies a scope mismatch: headless
requires each image to intersect the viewport while Browser reads rendered
images throughout the owned post. The new worker keeps the native post visibility
gate but admits its rendered own images below/outside the viewport. Hidden,
profile, comment and foreign media stay excluded; video handling is unchanged.
Boundary tests explicitly reject an entirely offscreen post and hidden/comment
images. The owned-images-20261004 candidate builds; worker tests pass 69 with
one optional skip. Receipt build/authenticated-parity-6304ad30-43a4-48b7-
89cf-f83ea18ee7ad confirms the correction on that same fresh target: five of
five images, exact media URL sets equal, native identity/author/text equal,
approximately four minutes after Browser observation. Runtime was restored.
This closes the demonstrated viewport-related missing-image regression for
this sample, not broad rendition quality or overall source acceptance.

Final same-candidate regression receipt build/authenticated-parity-b19fb1ca-
4492-40ca-b4d6-e108876dee64 passes six feed/continuation/target captures across
Instagram and LinkedIn. The Instagram target and LinkedIn text target match
native identity, author and normalized text within six minutes of the same
Browser baseline. Together with the preceding five-image target run, these
provide three fresh matched targets on the owned-images candidate. Instagram's
signed image URL differs, while the LinkedIn five-image target has exact media
URL equality. Do not aggregate repeated snapshots as unique assets or combine
this with earlier candidate receipts as a single immutable payload proof.
Each run confirms worker exit and runtime restoration; final read-only preflight
confirms Browser/Quiet, original four sources and compatible granted Bridge.
The diagnostics/fix/freshness checkpoint was subsequently committed and pushed
as 05d2e3c8f931f4c49285586346b6fe70410f61fe; remote main SHA matches. No
candidate installation or default migration occurred.

### Authenticated source-window journey fixture (2026-10-04)

The next gate is a real-source interactive lifetime journey rather than another
static popup smoke. The new operator wrapper reuses the authenticated parity
harness's registered-profile, permission, owner-drain, package and restoration
guards. Its default is read-only preflight. Execution requires separate explicit
runtime-stop and source-window foreground flags; both acknowledgements are also
required by the opt-in Go fixture. The registered Chrome executable and selected
subprofile are reused; packaged Chrome 152 is never substituted for the newer
authenticated profile. The fixture's database is project-local and separate.

The fixture requests headless through the isolated Settings API, requires actual
Bridge Ready/PermissionGranted/ScriptRegistered evidence without substituting
source readiness, captures a native target, and dispatches real Bridge
open_source through the product HTTP action route. Successful actual HWND
preparation must hold auto-return after dispatch leases drain. Closure is limited
to one new single-page source window distinct from the capture host; old,
foreign, changed or ambiguous targets are rejected. After closure, headless must
return and capture the same native target again. No source login submission,
social action, extension API invocation by CDP or production settings write is
part of this fixture. Internal private CDP stays within app-shell host bootstrap
and the owned fixture's window inventory/close operations.

Compile/default-skip, source-window discovery/close and retirement-capability
guards pass. Three Node operator approval/identity/scope tests plus the existing
21 comparison tests pass. The user approved one LinkedIn cycle. Initial receipt
`authenticated-source-handoff-827aaadd-036b-4b62-a8d9-898504939f68` stopped at
missing compatible heartbeat, before headless or opening a source window.
Diagnosis verified registered Google Chrome, whose branded build ignores
`--load-extension`, and distinct candidate/development Bridge manifest IDs.
The profile has the development ID installed; the fixture originally trusted
the candidate ID. The wrapper now verifies the registered manifest origin/path
and installed unpacked-profile identity before stopping anything. This qualifies
registered development Bridge plus staged candidate worker, not full packaged
Bridge identity/parity. The candidate payload verification remains separate.

The causal identity correction passed preflight. Receipt
`authenticated-source-handoff-cd396299-e565-4cf7-8217-3c2e33d9c96f` then established
healthy compatible Bridge and persisted isolated headless Settings, but the
runtime correctly held generation 1 Browser: host-only retirement was not
negotiated. No source window or auto-return capture ran. Both receipts verify
profile release, restored healthy runtime/Bridge, and unchanged original Settings.
This is a transport capability gate failure, not source media/auto-return failure.
Stale loaded Bridge code is a hypothesis; a compatible heartbeat alone cannot
prove fresh capture-host bootstrap. The fixture now checks negotiated host-only
retirement before changing isolated Settings and reports safe capability booleans
after a bounded wait instead of spending the whole journey timeout there.

An optional `--allow-bridge-reload` flag requires both runtime/source-window approvals,
clears inherited reload opt-ins, and permits exactly one product `reload_self`
control action only when initial host capabilities are absent. It then requires
fresh negotiation; it does not force takeover, downgrade Chrome, install an
extension, grant source access, or inject an extension API through CDP. The native reader
trusted-click, actual login, rendered Settings and installed-product gates remain
open; no acceptance gate is closed by these failed lifecycle attempts.

Authorized reload cycle continuation (2026-10-04): receipt
`authenticated-source-handoff-6c1df501-0896-4cd9-90f7-98244825162d` rejected the
fixture's synthetic reload action ID. No extension reload or source window
completed. The helper was corrected to create and claim the existing product
maintenance action, relay its exact ID, and verify the expected post-reload
heartbeat. A browser-free integration test against the real maintenance and
split HTTP routes now exercises action acceptance and result completion.

One causal retry, receipt
`authenticated-source-handoff-c1ec7dfa-e5ac-42e6-a151-b08007830b9b`, completed the
authorized single reload. It then passed initial headless generation 2 and
same-native-ID LinkedIn capture, Settings requested headless, actual Bridge
source-window preparation and borrowed Browser generation 3. It stopped at
source-window target discovery before the scoped close/auto-return assertions.
Both receipts verify original profile release, runtime/Bridge restoration and
unchanged original Settings. No post-close capture, reader click, fresh paired
parity or installed-package gate is claimed. This consumes the one source-window
cycle; no further foreground cycle has run.

Inspection shows Bridge acknowledges `tabs.update` before navigation commits;
the fixture's immediate source-host inventory could still see its loopback
intent page. The receipt's old generic failure did not retain the exact guard
reason, so this is a plausible timing cause, not a confirmed live diagnosis.
The fixture now binds the exact action's intent target during actual native
preparation, waits at most eight seconds for source navigation, and requires the
same target ID. Only absent source navigation is retried; ambiguity, unexpected
targets or shared windows remain terminal. Browser-free tests cover delayed
commit, mismatched prepared identity and no accidental closure. Five focused Go
guard/integration tests pass, with the opt-in live test skipped. A new one-cycle
source-window approval is needed to validate this correction; another automatic
reload is not planned.

LinkedIn authenticated lifecycle gate passed (2026-10-04): receipt
`authenticated-source-handoff-2443de01-1322-4a60-8aa6-3a2bd51710d5` ran the new
explicitly approved cycle without Bridge reload. Generation 2 headless captured
the exact native target ID; real Bridge open_source borrowed generation 3 and
prepared its native source-window lifetime. The exact action-bound target
committed its source navigation, occupied a unique single-page window separate
from the capture host, and was revalidated before close. Its live HWND blocked
auto-return after action leases drained. Closing only that target permitted
natural generation 4 headless return; the second capture preserved the same
native post ID. The opt-in live Go test passed in 24.51 seconds; wrapper exited
successfully and verified profile release, healthy runtime/compatible Bridge
restoration, and unchanged original Settings.

This closes the bounded LinkedIn source-window API lifetime/auto-return gate
for registered development Bridge plus staged candidate worker. It is not
trusted reader-click, credential login, rendered Settings, complete packaged
Bridge, or fresh paired media/text parity evidence. The old native target is a
lifecycle identity fixture, not a fresh Browser parity baseline. Browser remains
default; no installation occurred. Instagram read-only preflight passes on the
same fixture and selected logged-in profile. A separate single-cycle Instagram
foreground approval is required before exercising its source window.

Instagram authenticated lifecycle gate passed (2026-10-04): the user separately
approved its single cycle. Receipt
`authenticated-source-handoff-b4d8b025-b753-42f4-9667-fbafbc9f795b` passed without
Bridge reload. The same fixture verified generation 2 headless capture of the
exact native target ID, generation 3 real Bridge source-window preparation,
the action-bound source target's unique single-page window, the live HWND hold
after action leases drained, scoped close, natural generation 4 headless return,
and same-native-ID capture afterwards. The wrapper exited successfully and
verified profile release, restored healthy runtime/compatible Bridge, and
unchanged original Settings. This separately closes the bounded Instagram
source-window API lifetime/auto-return gate in the same registered-development
Bridge/staged-worker scope as LinkedIn. Neither test submitted credentials,
posted social content, installed a candidate, or changed the Browser default.

Both new sources now have authenticated source-window lifetime evidence.
Remaining integrated acceptance is actual trusted reader click, rendered
Settings switching, and the complete packaged Bridge identity/runtime journey.
Broader fresh media/text parity and reliability remain separate qualification
work; these old-target lifecycle receipts must not be relabeled as fresh paired
Browser acquisition evidence. Facebook stays parked. The new fixture/guard and
ledger changes are local; no new checkpoint commit/push is claimed here.

## Product contract

The user selects browser or headless collection in Settings and can switch back.
Browser remains the default, including when older settings omit the new field.
Headless remains opt-in in the current runtime during the transition. The
approved hybrid direction above makes it the intended default for X, Instagram
and LinkedIn, with the existing Browser collector retained for Facebook.
Default migration requires source and integrated hybrid product acceptance;
Facebook headless parity is no longer a prerequisite.

### Approved transition direction (2026-10-02)

This amendment supersedes the earlier assumption of permanent equal investment
in Browser and Headless, and the earlier Quiet productization completion gate.

1. Finish X and Facebook first, with source quality at least equivalent to the
   existing Bridge collector and a complete collection/interactive/auto-return
   journey. Compare against the existing collector, not only hidden Quiet.
2. Then implement and qualify Instagram and LinkedIn. Do not remove their current
   browser support or silently route them to an unsupported headless driver.
3. Only after all four sources pass, propose the default migration with explicit
   rollback and preserved authentication. Sunset the legacy collector after the
   replacement is proven; retain browser interaction for login/challenge/readers.

Freeze hidden Quiet as an independent feature. Its media parity and standalone
recovery are no longer prerequisites for headless acceptance. Preserve needed
process/target ownership and handoff components; isolate the experimental Quiet
collector from the legacy fallback before shipping the transition candidate.
During an interactive browser lease, headless acquisition waits and resumes after
verified auto-return; it need not run hidden Quiet concurrently.

Immediate priorities: align production and QA profile selection, bound worker
pipe writes and cleanup, validate the actual product journey, and resolve X/FB
media gaps with causal evidence. Existing receipts below retain their original
scope and do not establish parity with the complete legacy Bridge pipeline.

Owned headless Chrome must use ordinary background page targets with CDP focus
emulation for each source. A separate
`hidden:true` target suppresses animation-frame callbacks in the tested Chrome
154 even while DOM visibility is `visible`; focus emulation does not restore
them. Ordinary background tabs also need focus emulation so both sources keep
rendering after navigation. Headless process mode supplies window isolation. This correction is scoped
to owned headless Chrome; it does not alter the borrowed Quiet broker or permit
foreground activation. Require two-source rendering and passive native-window
verification before accepting the corrected packaged worker.

### Approved fresh-data replacement validation (2026-10-02)

The user requests practical quality at least equal to the existing mechanism,
not perfection. Prioritize X and Facebook on newly collected data. Park the old
unavailable Facebook URL as a regression fixture; it fails in both headless and
foreground and is not, by itself, a headless replacement blocker.

- Use the latest completed browser/Bridge acquisition as the reference and
  record its actual driver, adapter revision, profile, acquisition time and
  surface. Prefer raw acquisition observations over AI-selected Timeline items
  so downstream selection does not distort extraction quality comparisons.
- Target a paired collection gap of at most 30 minutes. Record the actual gap;
  older saved examples remain supplementary evidence. Freshly acquired is not
  necessarily newly published: report publication time separately when known.
- Compare the same posts wherever identity can be established. Keep a separate
  feed-yield comparison: personalization and changing feed order mean unequal
  feed IDs alone cannot establish a regression. Do not rewrite identity or
  accept unrelated recommendations to inflate successful matching.
- Begin with a bounded pilot, then repeat across at least two fresh acquisition
  windows and observed text, single-image, multi-image and video cases for each
  source. Missing content types remain untested, not failed or silently passed.
- Judge text completeness, author/post ownership, usable image count and video
  evidence/playback, continuation, capture reliability/duration, login retention,
  and focus interruption. Permit harmless formatting, relative-time labels and
  signed-CDN query differences when the underlying evidence is equivalent.
- A limitation shared by both mechanisms is recorded but does not automatically
  block replacement. Reproducible loss of usable text/media that the current
  mechanism obtains, wrong-post attribution, failed authentication/cleanup or
  broken handoff does block the affected gate. A visible post with unverified
  identity is not yet a verified successful capture.
- Report four outcomes explicitly: equivalent or better, headless regression,
  shared limitation, and unverified. No arbitrary success percentage or perfect
  field-equality target replaces the paired evidence and user-visible quality.

After X/Facebook source evidence, finish the integrated collection/reader/login/
auto-return journey. Instagram and LinkedIn remain next; only qualify a default
change after all four sources pass. No default migration, installation, release
or foreground activation is implied by this validation amendment.

### Current acceptance status (2026-10-03)

This table is the current execution order. The phase history below records
earlier checkpoints and must not be read as release acceptance.

| Gate | Current evidence | Remaining work |
| --- | --- | --- |
| Profile ownership and selected subprofile | Profile selection is pinned across replacements; blocked worker writes retire their owned tree; disposable Profile 2 launch passes | Integrated authenticated login/reader/auto-return journey |
| X collection | Fresh native-ID targets match text/media; avatar attribution fix verified in packaged worker; latest paired target matches text and both image assets/formats in a quote post | Repeat multi-image coverage, AkuBrowser player journey, continuation/reliability and full legacy Bridge comparison |
| Facebook collection — parked | Some fresh post/photo targets pass; another parent target has zero discovered posts while media-only recovery succeeds; no overall parity claim | Defer further investigation and qualification until the user resumes Facebook; keep existing Browser fallback |
| Browser fallback | Existing collector retained; unavailable Quiet readiness now excluded in source and a local candidate build; installed runtime unchanged | Validate integrated fallback and isolate experimental hidden Quiet routing without regressing safe handoff |
| Product journey | Settings/handoff fixtures and actual rendered in-app UI-to-worker/store single-photo recapture pass with preserved identity; served UI displays recovery and loaded media | Combined installed-app Settings, reader/login, auto-return and auto-update acceptance; fresh source parity and multi-image recovery |
| Instagram / LinkedIn | Packaged feed, eligible continuation and native targets pass; three fresh targets match native identity, author and text; owned images/video URLs extracted, two video HEAD checks return 200 | Broader media/content diversity, LinkedIn 800 versus Browser 1280 rendition, timestamp fidelity, repeatability and integrated user journey remain open; full parity is unverified |
| Default migration | Browser remains default | All four sources and integrated journey must pass before migration |

An absent continuation is not a failed capture and is not a passed continuation
test. An admitted observation is not a media-playback or complete parity proof.

`collectionMode` will be `browser` or `headless`. Existing `captureVisibility`
remains a browser-only policy, with its value preserved while headless is active.
Quiet is not headless. Settings must show the requested mode, effective mode,
pending transition and actionable failure separately.

Historical amendment (superseded as an independent feature gate by the approved
transition above): Quiet browser collection may use hidden Chrome
targets created as machine collectors from the beginning. Explicit interactive
source/login/reader windows and Adaptive/foreground behavior remain separate and
preserved. Update Quiet's single/multiple-window promises with the implementation;
do not silently reinterpret existing ordinary tabs as disposable hidden targets.
This amendment does not establish source parity or authorize installation/release.

Both drivers submit `domain.Observation` through the existing engine acceptance,
quality validation, reconciliation, reasoning and storage pipeline. A driver must
not write Timeline records directly or bypass durable command admission.

## Invariants and scope boundaries

- Exactly one managed capture process may own the authenticated capture profile.
  Use the configured capture Chrome executable in both modes; retain the separate
  UI Chrome for Testing profile. Do not clone profiles or synchronize cookies.
- A run pins its driver and runtime generation. Switching modes never changes a
  run halfway through acquisition or its follow-up round. Fence late callbacks.
- Stop new acquisition admission before a transition; drain active capture and
  interactive ownership before releasing the profile. Coordinate manual updates,
  auto-update, queued work, cancellation, restart recovery and media recapture.
- Replacing capture must not shut down Sidecar or UI. Own only managed processes;
  never terminate arbitrary user Chrome windows or an active native reader.
- No silent visible-browser fallback when headless is selected. A failed
  transition may restore the previous healthy owner, but effective mode and the
  failure must be shown explicitly. Never claim the requested mode is active.
- Login/session expiry and explicit Open native post may need a visible window.
  Use an interactive profile lease and resume the selected mode after release.
  Switching modes alone must not require a new login.
- Source support is explicit and gated by evidence. X and Facebook are initial
  candidates, not blanket production-ready claims. Unsupported sources fail with
  a clear capability status before a partial session is accidentally created.
- Findings from a production extractor run inside the headless PoC do not prove
  a defect in the installed browser collector. Shared extractor changes require
  browser-mode regression evidence; retain headless-specific fixes in that path
  until their common contract is proven.
- Hidden collectors must use the managed profile's default browser context and
  an immutable allowlist of created machine targets. Never adopt an interactive
  target into that list. Retire collector targets/sessions before the static host;
  preserve legacy ordinary tabs whose interactive ownership cannot be fenced.
- A headed capture's private CDP transport belongs to the persistent process
  owner, not to an extraction worker. Worker timeout/cancellation must not close
  the root pipe, invoke Browser.close or kill the Job while interactive windows
  survive. Pipe disconnection can close Chrome; retain it through natural exit.

## Code ownership

| Area | Responsibility |
| --- | --- |
| `internal/collection/request.go` | Acquisition intent and command-preparation contract; no browser execution |
| `internal/collection/bridge/` | Existing Bridge payload preparation; asynchronous transport remains intact |
| `internal/collection/coordinator.go` | Local candidate for driver routing, capability/readiness checks, admission and pinned run ownership |
| `internal/collection/headless/` | Packaged Node/CDP worker and common observation submission; production continuation fixtures pass, authenticated parity remains open |
| `internal/captureruntime/` | Managed Chrome lifecycle, profile ownership, generation and leases; local handoff/recovery implementation awaits final acceptance |
| `internal/engine/`, `internal/store/` | Durable commands/runs, result validation, reasoning and common data persistence |
| `internal/httpapi/` and embedded UI | Settings contract, transition status, source capabilities and error presentation |
| AkuBridge source runtime | Reusable extraction logic with separate Bridge/CDP host facilities |
| Former X and Facebook experiment | Historical fixtures and comparison harness removed after collector retirement. See AkuSidecar commit 84902d5 for the original files. |

Do not add an unused driver registry or a Settings toggle ahead of a working
runtime owner. Phase 1 deliberately defines only preparation: the existing
collector is asynchronous, so a synchronous `Collect()` wrapper would hide its
durable ownership boundary. The complete driver execution interface belongs in
phase 2. `internal/capture` already handles reconciliation and remains separate
from Chrome process lifecycle.

## Phases and acceptance gates

### 1. Preserve the existing collection contract

Scope: introduce typed acquisition intent and a Bridge command builder; route
the existing engine payload helper through it. Keep all payload fields and their
JSON meaning, including null continuation and first-round mutation policies.

Gate: first and follow-up wire fixtures pass; existing engine acquisition,
follow-up and observation tests pass; application compiles. No settings/schema,
Chrome lifecycle, extractor, transport protocol or mode-default change.

### 2. Introduce coordinated runtime ownership

Scope: separate capture lifetime from UI/application lifetime; define the
execution driver boundary around persisted commands and accepted observations.
Add admission/drain, pinned driver/generation and ownership checks. Route
readiness through the selected driver's capabilities instead of assuming Bridge
readiness universally. Keep only browser active while proving this boundary.
Headless requires independent UI/capture ownership. For launches without the
existing split-profile architecture, define a supported transition or report the
mode as unavailable; do not close a combined UI/capture process or copy its
signed-in profile as an implicit migration.

Gate: intentional capture replacement preserves UI; a second profile owner is
rejected; queued/follow-up commands cannot be claimed by another driver; stale
results are rejected; active work and readers delay transition; cancellation,
shutdown and restart preserve accepted observations. Define timeout and failed
handoff recovery before adding headless. Any persisted ownership changes require
an explicit backward-compatible schema migration and restart tests.

Implementation checkpoints (all are required to complete phase 2):

- **2a: process-owner foundation.** Adopt the current split capture process in
  `captureruntime.Manager`. Distinguish intentional replacement from unexpected
  exit; wait for owned-tree cleanup, block replacements while leases exist, and
  expose a process-local generation fence. No replacement endpoint is exposed.
- **2b: collection admission and durable fencing.** Attach leases to actual runs,
  including follow-up rounds and media recapture. Pin driver/generation in durable
  command ownership; integrate claim/result rejection, cancellation, restart
  recovery, readiness and automatic updates. A local generation counter alone is
  not sufficient to authenticate or fence a persisted command.
- **2c: interactive ownership and replacement integration.** Hold leases through
  native-reader lifetime, not merely through dispatch of an open action. Rebind
  split transport, containment and reader callbacks to the new process. Define
  bounded transition contexts, failure presentation and verified-owner recovery.
  Do not call Replace from product code before 2b and 2c gates pass.
- **2d: approved Quiet machine surfaces.** First prove hidden-target support and
  private owner-held transport in the pinned Chrome, with disposable static
  fixtures. Then separate collector backend from browser/headless presentation,
  preserving durable admission, generation fencing and source capabilities.
  Require hidden default-context/cookie continuity, no tab/window promotion,
  independent interactive-window survival, worker-failure containment, natural
  owner/Job drain and automatic same-profile return. Update Quiet UI wording and
  browser regressions together. Experimental protocol support is a capability
  gate, not an assumed guarantee or an excuse to drop Adaptive/source parity.

### 3. Productize the headless driver behind an internal gate

Scope: use the configured capture Chrome through CDP; adapt the common source
core to host facilities for navigation, delay, hover and media resolution. Return
the existing Observation schema through authenticated/fenced ingestion.

Decide and record the CDP implementation first: native Go or a bounded packaged
Node worker. Reusing the PoC's Node worker requires versioned distribution,
provenance and cleanup; never depend on a user's PATH Node. Do not add another
Chromium distribution. The PoC wrapper that stops the entire Sidecar is excluded.

Gate: same-profile authentication, owned-process cleanup and timeout/cancellation
work; headless commands cannot be claimed by Bridge; extractor identity and media
evidence preserve unknown/unresolved states. Use the existing X/Facebook evidence
as the baseline, then close missing cases rather than rerunning all experiments.
Facebook native-ID aliases and unresolved video evidence remain open gates.

### 4. Expose opt-in Settings and interactive handoff

Scope: persist `collectionMode`, migrate old settings to browser, implement
validation and requested/effective/pending/error status across API and UI. Apply
at a documented safe boundary. Preserve captureVisibility selection. Implement
explicit login/Open native post leases and resume the selected mode afterward.

Gate: old settings behave identically; browser -> headless -> browser succeeds
without restarting UI or losing authentication; changing Settings during capture
does not mix drivers; unsupported source/mode combinations are explained; failed
startup reports actual effective mode; auto-update and media recapture respect
ownership. Session-expiry interaction resumes safely without unsolicited visible
collection. Do not offer a selectable mode that cannot complete its handoff.

### 5. Validate opt-in parity and package readiness

Scope: bounded read-only comparison on supported sources and release/runtime
verification. Compare explicit native identity, text, timestamps, media ownership,
pagination/coverage and duplicate behavior. Identical text/author is insufficient
to establish native-ID equivalence.

Gate: validate empty and media-only posts, long text, multiple images, video,
shared posts, follow-up capture, authentication challenge, worker failure and
mode-switch recovery. Distinguish fixture, live-headless and live-browser evidence.
Record remaining gaps and supported capabilities. Confirm background collection
visibility through live Windows observation; do not promise zero blinking merely
because DOM capture passed. Browser remains default after this gate.

## Progress ledger

Historical ledger from the original browser/headless candidate. The dated
2026-11-01 matrix above and the linked status index distinguish subsequent
implementation, testing, activation and acceptance; old pending wording is not
a new prerequisite for the accepted selected daily-X route.

| Phase | Status | Evidence / next action |
| --- | --- | --- |
| 1 | Complete; committed as `a263bcc` | Typed Request, Bridge Builder, engine integration and two wire fixtures; full engine tests and application build pass |
| 2a-2b | Foundation complete and committed; final integrated validation pending | Process ownership, durable driver/generation fencing, session/media/action leases, cancellation drain and native-reader/source lifetime tracking; commits `b376438`, `86cd0c3`, `d9b735a` and paired Bridge `8541337` |
| 2c | Static packaged Bridge handoff and auto-return pass; live-source acceptance incomplete | Real host-only ACK, natural owner drain, interactive HWND retention and generation-4 auto-return pass on a disposable profile. Finish live authenticated reader/login and recovery |
| 2d | Hidden Quiet backend and bounded authenticated capture pass; integrated acceptance incomplete | Production Quiet driver plus packaged worker passes X/Facebook 6/6 and natural profile drain. X hidden-media parity, startup visibility and real interactive journeys remain |
| 3 | Packaged authenticated X/Facebook feed/follow-up/target pass; broader source parity incomplete | Same configured Chrome/profile authentication and cleanup proven. Native watch/video URL contract fixed in worker and Go admission. Full video metadata, native aliases, freshness qualification and broader content cases remain |
| 4 | Rendered Settings fixture passes; integrated acceptance incomplete | Real UI/API/coordinator with fake processes proves switching, reload persistence, visibility restoration and unsupported-source rejection. Native reader/login, auto-update and recapture journey remain |
| 5 | Local tuple and bounded headless source/visibility proofs pass; product validation incomplete | Native X/Facebook 6/6 capture passes and 19 blocks validate in Go without ingestion. Passive Windows trace sees no root-window visibility/activation during about 75s. Integrated reader/login, Quiet visibility and full media/content parity remain |

The table describes code availability separately from acceptance. Candidate
Settings/driver wiring was implemented before the 2c gate passed; this is an open
roadmap sequencing deviation, not evidence that phases 3-4 are accepted. Keep the
candidate out of installed/released runtimes until the ownership gate is closed.

### Resume order after the local candidate checkpoint

1. Build and verify complete local packages with the committed Bridge scoped
   retirement. Retain the passing payload/frontier, permissions, rendered
   Settings and isolated Windows ownership evidence.
2. Close authenticated end-to-end Bridge handoff/recovery under the approved
   live-switch and auto-return contract.
3. Validate native-reader/login journeys, then
   bounded authenticated X/Facebook parity and background-window visibility.
4. Record supported capabilities and
   remaining source limitations before declaring any phase complete.

Snapshot commits preserve unfinished candidate work; they do not authorize
installation, runtime restart, push or publication and do not imply green tests.

### Phase 1 validation (2026-10-01)

- `go test ./internal/collection/... ./internal/engine -count=1`: passed. Engine
  tests include the new first/follow-up wire fixtures and existing acquisition,
  observation, progressive wait and follow-up behavior. Collection packages
  compile and are exercised through the engine contract tests.
- `go build -buildvcs=false -o build/collection-contract-check.exe ./cmd/akusidecar`:
  passed; generated binary is a local verification artifact, not installed or run.
  The initial normal build exited successfully with a denied external module
  stat-cache write; the build without VCS metadata completed without that warning.
- `gofmt -l` on changed Go files: empty; tracked diff whitespace check: passed.
- Settings, storage schema, Bridge wire payload, extraction, command transport and
  Chrome startup behavior remain unchanged. Existing PoC files were preserved.
- No live capture, installed runtime restart, commit, push or deployment performed.

### Phase 2a implementation boundary (2026-10-01)

- Split startup returns a managed capture owner to main. Intentional replacement
  does not end that manager; unexpected capture exit preserves the existing
  application shutdown policy. Combined UI/capture launches are unchanged.
- Replacement uses the existing `appshell.Window.CloseForRetry` ownership drain,
  not root exit alone. Failed cleanup retains the old owner and blocks admission.
  Failed/cancelled launch blocks admission and further launch attempts because
  ownership may be unverified; there is no silent fallback.
- Manager leases are process-local building blocks. Current source dispatch and
  readers do not yet acquire them, and generation checks are not yet connected to
  persisted commands. Product code therefore does not call Replace yet.
- Tests cover first/second lease drain, idempotent release, intentional replacement,
  late-generation rejection, root exit before owned-tree drain, cleanup/launch
  failure, cancellation before/during cleanup and launch, unexpected exit and
  shutdown. These are controlled-process tests, not live Chrome handoff evidence.
- `go test ./internal/captureruntime ./internal/collection/... ./internal/engine
  ./internal/httpapi ./cmd/akusidecar -count=1`: passed, including all 11 manager
  tests and the existing engine/API/app-entrypoint suites.
- `go build -buildvcs=false -o build/capture-runtime-check.exe ./cmd/akusidecar`:
  passed. The binary was not installed or executed.
- Race-detector execution is unavailable here: CGO is disabled and no GCC is on
  PATH. No compiler installation is needed for this checkpoint.
- First-stage commit `a263bcc` was explicitly authorized after phase 1. Phase 2a
  remains local work; existing PoC files are preserved. No push, installation,
  installed runtime restart or live browser capture has been performed.

### Next implementation checkpoint: 2b and 2c

Baseline inspection confirmed `startNext` admits initial acquisition and
`AcceptObservation` can admit the next source before reasoning finishes. A lease
must therefore cover durable session/run ownership, not only a synchronous
capture callback. Follow-up commands are queued later by reasoning; release on
the first observation would permit a driver change between rounds.

The split action transport tracks action completion and reader foreground
preparation, not the full lifetime of a native reader window. Action completion
is not evidence that the reader released its profile. Add explicit reader
lifetime tracking before connecting any replacement trigger. Existing callback
closures also point to the original containment instance and must be rebound.

### Phase 2b and native-reader guard (2026-10-01)

- Managed split startup attaches capture ownership to the engine before starting
  automatic updates. Existing durable active session/recapture leases are adopted
  before the manager is published to callbacks. Combined UI/capture launches keep
  the legacy unowned payload behavior.
- Session admission acquires ownership before writing a session. It holds through
  queued acquisition, both follow-up rounds, progressive-source scheduling and
  reasoning. Only durable terminal state plus worker drain releases the lease.
  Cancellation alone does not release an active reasoning worker's ownership.
- Managed command payloads persist an additive `captureRuntime` object with
  driver, Sidecar epoch and generation. Claim rejects stale commands before
  dispatch; observation admission checks that persisted owner before saving.
  Stale queued work follows the existing failed-command/fallback path rather than
  replaying an accepted capture. Legacy unstamped commands are admitted only in
  the initial managed generation. No database schema version change is required.
- Media recapture acquires its own lease and atomically persists the owner stamp
  with job creation. Claim, acceptance and failure check ownership; terminal jobs
  release their lease, including passive enrichment that completes an active job.
- Replacement checks a process readiness guard before terminating the old owner.
  Windows containment remembers explicitly bound reader HWNDs independently of
  consumed/expired foreground capability. Native existence, not visibility or
  action completion, controls release. Reused live HWNDs conservatively block;
  tracked live readers are bounded to 32. No native foreground behavior changes.
- Passed full tests for captureruntime, collection, engine, store, HTTP API and
  app entrypoint; passed targeted appshell reader/containment tests and application
  build. Added controlled tests for session cancellation/worker drain, unchanged
  owner across real follow-up workflow, stale-epoch dispatch/result rejection,
  malformed generations, unavailable runtime admission, media ownership/duplicate
  admission and native reader existence. No live Chrome handoff was performed.
- At that checkpoint phase 2 remained incomplete: pending/claimed split actions
  still needed admission leases; sign-in windows need full-lifetime protection;
  replacement must rotate split instance credentials and rebind containment and
  reader callbacks. Recovery after failed startup also needs verified ownership
  cleanup. Do not wire a product replacement trigger until these gates pass.

Complete these remaining ownership boundaries with targeted tests before opening
a mode switch. Do not retrofit a settings-only change around them.

### Split-action lease checkpoint (2026-10-01)

- Previous runtime/session/recapture/reader foundation committed as `b376438`,
  excluding `experiments/`. No push or runtime installation performed.
- Split action admission acquires a manager lease before enqueue. Startup adopts
  existing queued/claimed actions before publishing the runtime to admission.
- An unclaimed cancelled/timed-out request removes its action and releases the
  lease. A claimed request remains detached in its original queue slot until a
  late result arrives or the transport closes. It cannot be claimed again.
- Late results, including failure results, release ownership and remove detached
  actions. Explicit completion state rejects duplicates even after a waiting UI
  consumes the result channel. Unknown claimed outcomes stay unknown and block
  replacement; expiry alone never proves browser work has stopped.
- Detached actions count toward the existing 32-slot limit. Transport closure
  releases pending leases; the native reader-lifetime guard separately protects
  reader windows after action completion. Login-window lifetime and rebinding
  still need implementation. No replacement endpoint or headless setting exists.
- Added controlled API tests for client cancellation before/after claim, request
  timeout, successful/failed late results, duplicate result after consumption,
  existing-action adoption, unavailable runtime admission and transport shutdown.
  Production action timeout remains 115 seconds; tests use a shorter internal
  transport timeout. This is not live authenticated browser handoff evidence.
- Validation: full `go test ./internal/httpapi ./internal/captureruntime
  ./internal/engine ./cmd/akusidecar -count=1` passed, including seven new action
  lease tests; application build and diff whitespace check passed. New split-action
  checkpoint committed as `86cd0c3`; installed runtime has not been restarted.

### Source/login-window lifetime checkpoint (2026-10-01)

- Scope: protect the explicitly opened split source/permission window before
  source navigation, using a paired optional Sidecar/Bridge handshake. Sidecar
  records a uniquely marked native HWND in the capture job without foreground
  writes or reader foreground privileges. Keep the original browser default.
- The next-action response advertises native source tracking only when a native
  callback exists. New Bridge creates a local marker window, requests one-use
  authenticated preparation for its claimed `open_source` action, then navigates
  the same tab to permission/feed. Binding failure closes only that new marker
  window; navigation failure after binding preserves its tracked lifetime.
- Source windows share the bounded native lifetime guard with readers and block
  replacement while their HWND still exists, including when minimized. Tracking
  does not expire when the action acknowledges or its HTTP request finishes.
- Legacy Bridge/Sidecar combinations preserve direct source opening. They do not
  prove login-window tracking and cannot qualify for safe runtime handoff.
  Site-created popup windows and transport credential/callback rebinding still
  require evidence before phase 2 can pass. No mode switch is exposed.
- This paired checkpoint is committed separately in AkuSidecar and AkuBridge.
  No live authenticated capture, installation, runtime restart or headless
  activation is part of this checkpoint.
- Validation: Sidecar API/runtime/engine/entrypoint suites and targeted native
  containment/lifetime tests passed; Sidecar application build passed. Bridge
  syntax checks and 16 targeted tests passed, including negotiated/legacy source
  handshake, ordering, failed-binding cleanup and post-binding navigation failure.
  Additional API cases cover native capability advertisement, marker access,
  claimed/type/instance fencing, consumed/completed intent and failed-binding replay.

### Capability and popup readiness checkpoint (2026-10-01)

- Source/login-window checkpoint committed as Sidecar `d9b735a` and Bridge
  `8541337`. This next checkpoint remains local and uncommitted.
- Bridge declares version 1 of source-window tracking at authenticated split
  bootstrap. Legacy/unknown versions keep browser operation compatible but do
  not pass transport readiness for replacement. An unprepared successful source
  result records an unverified outcome; a reconnect cannot erase that uncertainty.
- Main registers an immutable transport-readiness callback on the manager. Its
  refusal restores the prior state without terminating the owner or increasing
  its generation. No product replacement trigger is exposed.
- Windows replacement readiness enumerates owned top-level browser windows,
  including hidden/minimized windows, without foreground property writes. It
  requires one capture-host marker and rejects additional Chrome windows even
  after their parent closes. Other user Chrome processes are outside ownership;
  known non-browser native helper windows are ignored. Unknown owned classes,
  failed enumeration, missing/ambiguous host markers fail closed.
- This is a conservative preflight, not atomic popup protection. A popup can
  appear after enumeration; quiescence and the final cleanup/transition boundary
  still need integrated evidence. A missing marker may conservatively block a
  healthy runtime. This guard currently describes browser capture, not headless.
- Transport rotation/rebinding, selected-driver readiness and verified recovery
  remain pending. Installed Chrome has not been restarted or tested live.
- Validation: full API/runtime/engine/entrypoint suites, targeted appshell
  containment/lifetime/popup tests and the application build passed. Sixteen
  Bridge tests and its client syntax check passed. New cases cover legacy/unknown
  capability versions, downgrade on reconnect, persistent unverified outcomes,
  verified preparation, closed transport, immutable manager gate and hidden,
  orphaned, unowned, missing-host and ambiguous-host windows. This is fixture and
  controlled-process evidence; it is not a live native popup handoff test.

### Local integration candidate and stop checkpoint (2026-10-01)

- Uncommitted candidate adds requested/effective/pending Settings status,
  browser/headless coordination, generation-pinned execution, interactive
  browser borrowing, split credential rotation/rebinding and verified recovery.
  The engine submits worker observations through its existing acceptance path.
- Dependency-free Node/CDP worker supports bounded X/Facebook extraction and
  canonical Observation IDs with explicit partial quality/video uncertainty.
  AkuBrowser builders now stage a checksum-pinned official Node runtime,
  worker sources and licenses beside Sidecar. Packaging helper fixture tests
  passed; a full package build and installed-runtime validation have not run.
- Coordinator/domain tests and three Settings-state JavaScript tests passed.
  The earlier focused Go suites passed before the latest integration changes.
  Latest runtime and HTTP suites passed, but the new engine cross-driver test
  failed because rejection returns a plain error rather than the expected stale
  owner sentinel. The rejection itself occurred; final suites are not green.
- Real Node/Go-owned Chrome smoke used an isolated test profile, without source
  navigation. It failed at init because the worker omitted bridgePath from its
  validated options. That source fix exists, but staged assets still predate it;
  restage and rerun the profile-exclusivity/reuse smoke before claiming success.
- Important remaining implementation: production payload names/budgets and
  acquisition-round continuation/frontier handling. Current worker still reads
  PoC-style maxScrolls/waitMs and navigates home for every capture. Do not claim
  production follow-up parity until this is fixed and tested, including source
  interleaving and recapture invalidation.
- Remaining acceptance: finish scoped integration review; final Go/JS checks;
  full packaging; rendered Settings/native-reader journey; authenticated X/FB
  parity; live profile handoff/recovery and native popup protection. Window
  enumeration is still a conservative preflight with a known TOCTOU gap, not
  proof of atomic popup safety. The product handoff acceptance gate is open.
- No installation, installed-runtime restart, authenticated live collection,
  new commit or push occurred. Existing experiments remain excluded. Work was
  stopped because the active 1,000,000-token goal budget was exhausted; agents
  were interrupted. Preserve all local edits when resuming.

### Post-checkpoint continuation and required product decision (2026-10-01)

- Checkpoint commits: Sidecar `8967dff` preserves the unfinished integration and
  updated roadmap; AkuBrowser `479d11b` adds pinned worker packaging. Neither was
  pushed or installed. The following continuation remains local until committed.
- Worker now accepts production Bridge payload/budget fields; uses per-source
  CDP tabs; preserves source frontier across interleaved captures; verifies
  round-2 URL, scroll and anchors; invalidates continuation on fresh navigation
  or recapture; rejects unverifiable continuation explicitly. Freshness policy
  remains `not_verified` in coverage, not a claim of live browser parity.
- Worker fixtures pass 6/6 and all worker module syntax checks pass. Staging was
  refreshed. Real Node/CDP/Windows Job smoke passes with an isolated profile:
  concurrent owner rejection, verified tree cleanup and profile reuse. WMI
  enumeration was denied in sandbox; the smoke passed outside sandbox. It did
  not use the installed profile, navigate to social feeds or open visible Chrome.
- Cross-driver claim/recapture errors now wrap the common stale-owner sentinel.
  Fresh browser heartbeat refreshes retained headless source authorization and
  clears revoked/incompatible access; a new regression test passes. Login and
  challenge failures preserve their codes and are not automatic-retry promises.
- Final focused suites passed for runtime, collection, domain, engine, HTTP and
  app entrypoint after these changes. Three collection Settings-state JavaScript
  tests, app syntax and diff whitespace checks pass. Earlier application build
  passed; no full package or rendered/live UI/source validation is claimed.
- A scoped lifecycle review confirms the unresolved safety race. Replace checks
  readiness before CloseForRetry; CloseForRetry sends WM_CLOSE to all owned
  top-level windows and can kill the Job after eight seconds. New native popups
  are not fenced by Go admission mutexes. Recover also needs the same live-headed
  safety policy; extra snapshots or a successful smoke do not prove atomicity.
- Product decision required: either preserve live switching/automatic return to
  headless and extend the headed browser's cooperation/quiescence design, or
  approve a reduced contract: headless at cold startup, browser sticky after
  interactive promotion until the user closes the application. The latter
  changes the approved resume-after-interaction behavior and requires a startup
  and source-consent design; it is not implemented or silently selected here.
- Keep the candidate out of installed/released runtimes. Rendered journeys,
  authenticated X/Facebook parity, complete packaging and visibility evidence
  still follow closure of the handoff gate. No additional profile/runtime action
  is authorized merely by this documentation checkpoint.

### Approved live-switch contract and scoped retirement (2026-10-01)

- The user selected immediate browser/headless switching and automatic return
  to headless after interaction. Cold-start-only or sticky browser mode is not
  the approved contract. Continuation changes above were committed as `284bfcc`.
- CDP renderer freezing and new-target pause do not establish a native popup
  creation barrier. Destructive WM_CLOSE-all or Job termination therefore cannot
  implement a safe headed handoff. A fail-closed guard now protects that boundary.
- The implementation direction is scoped retirement: an authenticated Bridge
  command removes only verified background capture tabs and its exact host tab;
  source, login and reader windows are preserved. Sidecar waits for natural
  Chrome exit and verified zero owned processes before launching the next mode.
  A popup race or timeout retains the old owner and a pending mode request;
  it never authorizes a forced close or profile reuse. Explicit application quit
  remains separate from collection-mode handoff.
- This protocol and lifecycle change are under implementation. Its acceptance
  requires non-destructive timeout/retry tests, preservation of independent
  interactive windows, and integrated Windows handoff evidence. Settings,
  authenticated X/Facebook parity, full packaging and visibility gates remain
  open until their respective evidence is recorded.
- The pinned Windows c2patool binary exists at Sidecar's project-local
  `runtime/dev/c2patool.exe` with the manifest SHA-256. Full packaging can use
  that explicit input without provisioning a binary outside the workspace.
- Go lifecycle implementation now binds scoped retirement to initial and
  replacement capture windows. Recovery applies readiness before cleanup;
  retirement timeouts retain the owner and retry automatically. Natural root
  exit retains the Windows Job handle until zero active processes is verified;
  it does not kill surviving children or close a kill-on-close handle early.
- The internal HTTP action is negotiated explicitly, admitted only while the
  manager is replacing a browser owner with no active leases, and omitted from
  public UI action admission. Claimed requests survive cancellation without
  replay; late ACK and completed rejection behavior are covered by tests.
- Focused appshell/runtime/collection/domain/engine/HTTP/entrypoint suites pass.
  The full package attempt reached launcher verification and exposed strict
  decoding of the new `headlessWorkerPath` field. Launcher now recognizes the
  optional adjacent worker directory and requires declared worker payloads;
  its full Go suite passes. The package builder still needs a final rerun.
- Actual independent-popup Windows smoke has not run. Bridge tab-retirement
  integration is the current remaining implementation delta, followed by full
  packaging, rendered journeys and authenticated source parity. This checkpoint
  does not establish zero blinking, popup safety in live Chrome, or release
  readiness. Installed runtime/profile remain untouched.

### Isolated popup and rendered Settings checkpoint (2026-10-02)

- Sidecar `3511147`, AkuBrowser `036d839` and Bridge `b7d7340` preserve scoped
  Go retirement, launcher worker-manifest support and capability negotiation.
  The following tests add acceptance evidence without changing production code.
- Opt-in Windows smoke passes (12.88 seconds) with project-local pinned Node,
  configured Chrome and a disposable profile. An independent minimized popup
  is created after Manager readiness, inside the host-close callback. Exact host
  removal times out without killing the popup, root or Job. Coordinator retry
  subsequently starts real headless generation 2 on the same profile after the
  popup is closed separately and the old owner exits naturally.
- This smoke substitutes an exact CDP host-target close for the authenticated
  Bridge/server callback. It proves the native ownership boundary for this popup
  scenario; it does not prove all native dialogs or end-to-end Bridge handoff.
  The sandbox denied loopback CDP; the unchanged smoke passed outside sandbox.
- The real rendered Settings UI/API/coordinator fixture passes (100.63 seconds).
  The browser/headless/browser/headless journey, reload persistence, restored
  browser visibility controls and unsupported LinkedIn rejection were exercised.
  Final assertions verify headless, retained quiet visibility, X/Facebook source
  settings and at least four generations. Capture processes and source consent
  are simulated; native reader, authentication and live parity are not covered.
- Evidence screenshots are local artifacts under
  `build/collection-ui-fixture-20261002/`; the final assertion run uses
  `build/collection-ui-final-20261002/`. Opt-in fixtures skip in ordinary suites.
- Bridge implementation is committed as `19719a5`. Both bootstrap and action
  envelope must advertise the internal close capability. Host identity is checked
  before managed retirement and again after result ACK; close polling waits for
  completion to prevent a terminal next-action response preempting host removal.
  Only exact tracked feed/placeholder tabs in minimized unfocused windows are
  retired. Transient, reader, source and navigated tabs are preserved. Failed ACK
  or host removal does not establish profile release. Focused tests pass 74/74;
  service-worker/client/runtime syntax checks and diff whitespace checks pass.
- Chrome has no atomic conditional tab removal. Navigation or user promotion
  between the final re-read and `tabs.remove` remains a residual race; repeated
  checks are not an atomic safety guarantee. End-to-end acceptance stays open.
- Remaining gates: authenticated end-to-end Bridge retirement, full package rerun and
  verifier, integrated native reader/login and recovery, authenticated X/Facebook
  parity including native IDs/media/coverage, and Windows visibility evidence.
  No installed runtime/profile, push or release was changed.

### Complete local package checkpoint (2026-10-02)

- Full installed-app tuple builder and independent builder verifier both report
  `status: ok`. Candidate directory:
  `AkuBrowser/build/headless-handoff-20261002/AkuBrowser-0.9.0-windows-x64-installed-app`.
  Its exact source tuple is Browser `036d839`, Sidecar `a3a148a`, Bridge `19719a5`.
  Sidecar is recorded dirty because untracked experiments remain preserved;
  `-AllowDirty` was used only for this local candidate.
- The payload contains 411 files / 588,711,115 bytes. Verifier checks the complete
  declared payload hashes, adjacent pinned Node/worker and both licenses, Chrome
  executable pin, Bridge identity, schema 29 provenance and Sidecar candidate
  probe. Launcher verify-only also succeeds; it does not launch the application.
- SHA-256: launcher
  `3e1223555c51273206c0b9fb77d414d5e28f3dd26e920d46a67b5a47401aef0e`;
  Sidecar
  `34329997ff32cd3aef46c4472f2fe9f54eb4e160e84fcd16ec4b9d21c5ebcd05`.
- Isolated Windows popup smoke passes again (13.71 seconds) using this package's
  Chrome, Node, worker and Bridge paths. The changed binary inputs justify the
  rerun. It retains the existing smoke's CDP callback substitution and does not
  close the authenticated end-to-end Bridge gate.
- Package metadata inherits the existing 0.9.0 release tuple labels. Successful
  packaging does not establish headless feature release readiness. No installer,
  installed-runtime launch/restart, profile access, push or publication occurred.

### End-to-end preparation and runtime boundary (2026-10-02)

- Read-only preflight identifies the active listener as the registered dev runtime
  (`runtime/dev/aku-sidecar.exe`, PID 2704), not an installed candidate. Supervisor
  reports healthy/running, no operator hold; Inbox has no active sessions. The
  registered capture profile has exactly one Google Chrome owner (PID 8372), and
  Bridge is healthy/compatible. These are observations, not a stop authorization.
- An alternative listener on `127.0.0.2:11122` bound successfully. Scoped Chrome
  resolver mapping to preserve the localhost origin did not produce a matching
  fixture request within the bounded probe: the expected target URL was present
  with an empty title and the isolated listener observed zero matching requests.
  The cause remains unverified. No DNS, extension allowlist or running service was
  changed; failed probe code is retained only as an ignored build artifact.
- `scripts/test-bridge-headless-handoff.mjs` prepares a controlled operator-only
  test. Default invocation performs read-only preflight. That mode and its syntax
  check pass. The explicit `--allow-runtime-stop` branch requires authorization:
  it verifies the candidate, rechecks idle Inbox and original ownership, stops the
  registered service through Supervisor, runs a disposable-profile smoke on the
  original port, and restores/verifies the original service in `finally`.
- End-to-end fixture execution requires a user decision because it temporarily
  closes the active product UI/capture runtime. It does not install the candidate,
  alter registration/settings, copy cookies or select the user's profile for the
  static Bridge smoke. Authenticated source parity remains a separate evidence
  gate after the static protocol/lifecycle smoke.

### Authorized static Bridge smoke and startup diagnosis (2026-10-02)

- The user approved controlled stop/test/restore after the fixture was ready.
  The wrapper and Windows-only `TestBridgeHeadlessHandoffWindowsSmoke` fixture
  were reviewed; default-skip compilation passes with project-local caches and
  temporary directories. The fixture binds the original loopback port before
  creating Chrome, uses an isolated store/profile and trusts the exact packaged
  extension identity. It would verify the real close ACK before transport rotation
  and direct Manager replacement, not an automatic Coordinator trigger.
- First opt-in run failed after 60.17 seconds waiting for authenticated capability
  bootstrap. It did not reach host retirement or profile handoff. Receipt:
  `build/bridge-handoff-dec61495-5ee7-4319-9549-b57513660e94/receipt.json`.
- A single diagnostic repeat added a direct HTTP host-page preflight, request
  counters and safe CDP booleans. It failed after 48.71 seconds with
  `host_http_hits=0`, `host_target=true`, `host_title=false`,
  `host_fragment=true`, `bridge_worker=true`, `bootstrap_requests=0`,
  `bootstrap_status=0`, `bootstrap_accepted=false`, `cdp=ok`. The direct HTTP
  preflight returns the expected page; its hit is excluded from Chrome counters.
  Receipt: `build/bridge-handoff-853137c6-3cdd-43dd-9d84-71106585a3e6/receipt.json`.
- Both runs restored the original registered service and verified healthy runtime,
  compatible Bridge and exactly one original-profile Chrome owner. A separate
  read-only preflight after the first restoration also confirmed zero active
  Inbox sessions. No candidate installation, registration change or authenticated
  source capture was performed.
- The failure is narrowed to initial host navigation: the packaged Bridge worker
  exists, but Chrome never requests the host document, so the capability handshake
  cannot begin. The navigation cause remains unverified; neither the host-close
  protocol nor end-to-end handoff is accepted. Do not repeat without a causal
  startup correction or new diagnostic evidence. The earlier popup smoke covers
  native lifecycle only and cannot fill this gap.

### Renderer startup diagnostic checkpoint (2026-10-02)

- A bounded read-only CDP diagnostic attaches to the disposable capture-host
  target and reports sanitized document, frame and extension state. It neither
  navigates/reloads the target nor changes production launch flags. Default-skip
  compilation, JavaScript syntax and diff whitespace checks pass.
- One authorized stop/test/restore run fails at capability bootstrap after
  48.80 seconds. Receipt:
  `build/bridge-handoff-ea285e40-1901-4999-9549-1361c656231c/receipt.json`.
  The original runtime is restored and its health, compatible Bridge and single
  original-profile Chrome owner are verified by the wrapper.
- Diagnostic: host HTTP hits 0; target found and attached; renderer document
  state `complete`, expected frame/title/host marker false, error class
  `unexpected_document`, unreachable false. Packaged extension worker exists,
  but its isolated world/content-script marker is absent from this document.
  Bootstrap requests remain 0. Target URL presence therefore does not establish
  navigation to the expected document. No handoff acceptance is claimed.
- Network counters are explicitly late observations: zero events after diagnostic
  attachment cannot prove that no earlier request or network failure occurred.
- An upstream CEF Windows minimized-startup issue identifies native occlusion as
  a possible hypothesis, not a verified cause in this Chrome build:
  https://github.com/chromiumembedded/cef/issues/3638 . A separate disposable
  loopback navigation comparison completed in 13.04 seconds: baseline and
  `--disable-features=CalculateNativeWinOcclusion` both observed 0 page hits and
  `loaded=false`. The probe completed, but the occlusion flag did not resolve
  this failure. It did not stop the original runtime or change its profile/settings.
- The user subsequently approved hidden Quiet collectors while retaining
  interactive and Adaptive windows. Pinned-Chrome hidden-target and private-pipe
  capability probes are the next bounded steps; no production backend change has
  been accepted or shipped on the basis of upstream source alone.

### Pinned-Chrome hidden-target capability checkpoint (2026-10-02)

- The isolated random-port diagnostic completes in 1.64 seconds using the
  existing full package tuple and reports actual `Chrome/152.0.7977.54`.
  No original runtime stop, authenticated profile or production configuration
  change is involved. The fixture's PASS means its diagnostic completed.
- Hidden targets created in a dedicated child browser session are supported;
  the default browser context is retained. The hidden fixture receives one HTTP
  request and reaches the expected complete document. Its native-window lookup
  returns a protocol error, whose exact reason was not classified in this run.
- Explicit Page.navigate of the known disposable host receives one HTTP request
  and reaches the complete host document. Natural startup had zero requests,
  an expected target URL but empty frame/history URLs. Initial document evaluation
  failed, so its exact initial document class remains unverified. This establishes
  an effective explicit-navigation path, not the underlying Chromium cause or
  authenticated Bridge bootstrap.
- A harmless fixture cookie seeded by the host is visible in the hidden target:
  default-context sharing passes without copying cookies. This is not live
  X/Facebook authentication evidence. Exact hidden disposal and child-session
  detachment pass while the root test-only WebSocket remains connected.
- After the run, the helper makes opaque-document cookie reads exception-safe,
  classifies window errors without raw text, and labels extension presence as
  `anyExtensionWorker` rather than claiming exact Bridge identity. Syntax passes;
  these diagnostic refinements have not received another native run.
- Go-owned private-pipe lifetime, worker-failure containment, interactive-window
  preservation and production collection integration remain separate gates.
  The loopback debugging endpoint exists only in this disposable probe.

### Go-owned Windows pipe capability checkpoint (2026-10-02)

- The first disposable private-pipe probe establishes Browser.getVersion as
  `Chrome/152.0.7977.54`, but fails after 0.32 seconds because an exact
  `about:blank` app target is unavailable. It closes no ambiguous target and
  cleans up only its synthetic owned Job. Natural shutdown remains unproven
  by that first run.
- The corrected fixture uses its own random-port `/pipe-host` URL and a bounded
  two-second wait for one exact page target. The second native run passes in
  0.38 seconds: pipe roundtrip, exact target closure, clean natural root exit and
  whole-Job zero are verified while both Go parent pipe ends remain open.
- The Windows transport uses inherited child-only anonymous pipe handles and
  `--remote-debugging-io-pipes`; it exposes no HTTP debugging port. No signed-in
  profile, original runtime interruption or global configuration change occurs.
- This is a transport/lifecycle capability proof. It does not yet prove the
  production Window API, hidden-collector integration, independent interactive
  window retention, worker-failure recovery or authenticated Bridge handoff.

### Managed private transport and static Bridge handoff checkpoint (2026-10-02)

- The opt-in managed Window foundation now exposes `LaunchOptions.PrivateCDP`
  and `Window.CaptureProtocol().Call`. It requires minimized capture ownership,
  rejects caller debugging switches, and uses Windows inherited anonymous pipes
  without an HTTP debug port. Ordinary launches retain their previous behavior.
  Product main/Quiet routing does not enable this option yet.
- Transport calls have bounded frames/requests/pending work. Cancellation leaves
  the owner-held connection open; late responses cannot resolve a newer request.
  The extraction backend must review these bounds before large script/results
  are passed through this bootstrap-oriented foundation.
- Focused transport/options tests and Linux cross-compilation pass. The managed
  Window native smoke passes in 0.45 seconds with Chrome/152.0.7977.54: exact
  target closure, natural root exit and empty Job are verified while parent pipe
  endpoints remain held until drain. Exceptional startup cleanup remains
  fail-closed: package-owned quarantine retains pipe and Job references until
  application exit when startup cleanup cannot be verified. A retention unit test
  passes; these error paths have not received native fault injection.
- The real Bridge fixture now explicitly navigates only the uniquely identified
  static host after its bindings exist. A first corrected run passes bootstrap
  and host-close ACK but fails its final assertion after 68.07 seconds:
  `Manager.watch` had consumed the single Window.Done result. This was a fixture
  assertion defect, not evidence that ownership remained live. Receipt:
  `build/bridge-handoff-c41f9ec0-6cd4-4f0d-a7e0-f21d56105e95/receipt.json`.
- After changing the fixture to repeatable CloseForRetry ownership readback,
  the authorized stop/test/restore smoke passes in 9.38 seconds. Authenticated
  Bridge bootstrap, real close ACK, natural owner drain and headless generation
  2 Ready on the same disposable profile are verified. Receipt:
  `build/bridge-handoff-120669ea-5960-4dce-8724-af7265790fc2/receipt.json`.
  Both runs restore the original healthy runtime, compatible Bridge and exactly
  one original-profile Chrome owner. No installation or registration change.
- This closes the static Bridge bootstrap/direct-Manager handoff smoke gap.
  It does not close phase 2d: hidden collector routing, independent interactive
  survival, extraction-worker failure containment, automatic Coordinator return,
  Quiet UI/source parity and authenticated X/Facebook comparisons remain open.
  The existing full package tuple supplies Chrome/Bridge/Node to these source
  fixtures; it does not contain the new managed transport binary yet.

### Quiet hidden backend implementation checkpoint (2026-10-02)

- Local code now binds a generation-specific browser Quiet backend to the Go-owned
  private protocol. X/Facebook in both Quiet policies use hidden targets created
  from birth; Adaptive and other sources retain Bridge. Browser ownership and
  captureRuntime stamps remain unchanged; captureCollector is persisted separately.
- Initial and replacement headed hosts use exact-target explicit navigation after
  bindings exist. Hidden source targets have independent flattened sessions and
  fixed 1280x900 page metrics in the default authenticated context. The broker
  rejects worker browser/target-management commands and tracks only created IDs.
- A borrowed worker owns Node only and forwards source-scoped CDP requests to Go.
  Its RPC replies bypass the capture command queue. Worker timeout/protocol failure
  stops Node and retires only hidden targets; root pipe and capture Job stay owned.
  Transport bounds are now 16 MiB response frames and 8 MiB requests, covering
  bounded extractor injection/results without making the stream unbounded.
- Durable routes fence claims before mutation, filter each consumers pending work,
  pin followups/media, preserve legacy Bridge commands, and fail closed on unknown
  or corrupt stamps. Quiet source authorization is checked again before capture.
  Per-route split dispatch acknowledges the internal pump while other Bridge
  actions and browser source coverage remain intact.
- Required host-only retirement is newly negotiated by Bridge. Go retires hidden
  targets before requesting hostOnly:true; the Bridge client skips ordinary-tab
  cleanup and revalidates/closes only the authenticated static host. Older Bridge
  capabilities block handoff explicitly. Legacy unset retirement stays unchanged.
  Untracked/legacy ordinary windows can therefore keep profile release pending.
- Full store/engine/httpapi suites passed at the routing checkpoint (8.433s/3.841s/
  2.599s); later host-only and corrupt-route focused checks pass. Collection,
  appshell and main checks pass; Node worker/collection-mode tests pass 12/12.
  Bridge split-client negotiation/legacy tests pass 23/23. UI Quiet labels now
  describe hidden X/Facebook only when that backend is configured; rendered
  validation for these new labels remains open.
- The isolated native worker-failure smoke passes in 8.86s with pinned Chrome152:
  two hidden targets, shared fixture cookie, independent minimized interactive
  window survival, retained root pipe, exact hidden cleanup and natural owner
  drain after the last ordinary window closes. Actual pinned Node RPC extraction
  with fake CDP passes in 8.523s, preserving IDs, partial quality and unresolved
  media. Neither fixture establishes authenticated source parity.
- New full package validation and automatic native borrow/return smoke are next.
  End-to-end login/reader-close auto-return, source parity, focus measurements and
  release/install acceptance remain open. No installed runtime/settings changed.

### Packaged Quiet and native handoff checkpoint (2026-10-02)

- Implementation commits: Sidecar `f8b3f2a` and `266f33c`, Bridge `e8136f7`.
  Exact owned-target disposal now polls for up to three seconds before child
  session detachment. Delayed disappearance and cancellation/retry tests pass
  (`0.104s`). No ordinary target is adopted during polling.
- Full local candidate:
  `AkuBrowser/build/quiet-hidden-verified-20261002/AkuBrowser-0.9.0-windows-x64-installed-app`.
  Builder and tuple verifier pass: 412 files / 588,821,744 bytes, Chrome
  152.0.7977.54. Sidecar binary SHA-256:
  `cc4ac7513c0004c1f83b7dde199c1b4ddebcf039c5c741aa29c80466dea608ea`.
  Source identities: Sidecar `266f33c`, Bridge `e8136f7`, Browser `036d839`.
  Untracked experiments were excluded from commits. Later test/documentation
  changes do not alter this candidate payload.
- Rendered isolated Settings fixture passes in `82.23s`: hidden Quiet wording,
  browser -> headless -> browser -> headless, browser-only visibility control,
  and headless selection retained after reload. Fake process/collector owners
  do not establish native handoff or source parity.
- Real static Bridge smoke now proves the initial browser -> headless handoff:
  negotiated host-only retirement, successful close ACK, hidden target disposal
  and natural owned-tree/profile drain. The former one-shot target listing raced
  Chrome's asynchronous destruction; bounded polling corrected that cause.
- The extended generation-3 interactive-window/auto-return fixture still fails
  its safety assertion. CDP window lookup reports another `about:blank` page in
  the fixture window, both after CDP target creation and Bridge windows API
  creation. Its provenance and native association remain unverified. The fixture
  refuses WM_CLOSE on a window containing an unknown page; production retention
  rules are unchanged. Closing only the fixture tab did not clear the tracked
  HWND. This does not establish completed auto-return acceptance.
- Latest diagnostic:
  `AkuSidecar/build/bridge-handoff-8ca282de-7993-4dd9-adf8-d195db2ffdaa`.
  Smoke fails in `5.54s` after the first handoff proof, with original Supervisor
  runtime restored and Bridge compatible. Every controlled run restored the
  original runtime. No candidate installation or settings replacement occurred.
- Next: identify that blank target without adopting or closing an ordinary tab;
  prove an isolated native reader/source window lifetime and automatic return
  after closure. Then finish authenticated X/Facebook parity, integrated login/
  native reader journeys, visibility and release gates. Authenticated profile
  collection remains separate from approved disposable static stop/test/restore.
  The new one-million-token segment is nearing its ceiling; continued diagnosis
  requires a budget/scope decision.

### Bounded blank-target provenance diagnostic (2026-10-02)

- A fixture-only protocol recorder now records successful hidden-target creation
  responses directly; it never adopts IDs from target inventories.
- The additional `about:blank` page does not match any recorded machine target
  in the borrowed browser generation. Receipt:
  `AkuSidecar/build/bridge-handoff-89fdcdce-8e71-430c-9aaa-371d9fc7739d`.
  Diagnostic fails its safety assertion in `5.53s`, after initial real Bridge
  handoff succeeds; original runtime restoration is verified. This rules out
  treating the unknown page as a Quiet collector or excluding it from safety
  checks on that basis. Its origin remains open.
- Next investigation should distinguish pages already present after browser
  re-entry from pages created with the interactive window. Do not close/adopt
  the unknown target or weaken production native lifetime checks. No production
  code or candidate payload changed in this diagnostic continuation.
- A subsequent before/after inventory proves the unknown blank target was not
  present before interactive-window creation. Receipt:
  `AkuSidecar/build/bridge-handoff-1f2afc62-fbc1-4b2e-a763-68c5fbc0c7ae`;
  diagnostic fails safely in `5.49s`, original runtime restored. This narrows the
  next investigation to window creation/CDP target representation. Compare the
  exact newly created Chrome window's actual tabs against its CDP page targets
  before interpreting either inventory as permission to close a native window.
- Chrome windows API subsequently reports three tabs in that window, only one
  matching the fixture URL. Receipt:
  `AkuSidecar/build/bridge-handoff-b6f83bb5-e15e-48d3-84e5-2afe680f96c2`;
  diagnostic fails safely in `5.54s`, original runtime restored. Two additional
  tabs remain unidentified. The reported zero blank-tab URLs does not prove
  absence because URL permissions/availability may differ from CDP. Do not
  classify this as merely a CDP representation artifact or close the window.

### Headless startup/session carryover diagnosis (2026-10-02)

- User added one million tokens to the previously reset one-million task ceiling:
  the cumulative ceiling is now two million, with the saved default unchanged.
  The previous native goal is unavailable; its last measured 979,770 tokens remain
  recorded. A new native goal measures only the additional one-million segment.
  Aggregate coverage remains partial; this does not reset historical usage.
- Same-profile disposable A/B proves the first ordinary window has one tab before
  the headless cycle and three afterwards. Receipt:
  `build/bridge-handoff-31b9b6d9-32d9-49a0-821b-afd609cd95ea` (5.49s).
  Missing `session.restore_on_startup` is preserved separately from explicit zero;
  Local State reports `was_restarted=false`. Original runtime restoration passes.
  Extra target IDs are new and do not match broker-owned hidden targets.
- The old standalone headless worker launches an ordinary blank startup page and
  eagerly creates a second ordinary blank page. The observed carryover fits
  Chromium session restoration when the later first ordinary window opens.
  No profile preferences, session files or unknown targets were changed.
- A no-startup-window/lazy-hidden implementation encountered Chromium's initial
  frame prerequisite: hidden creation fails when no remote-debuggable frame exists.
  The loopback-only helper reports the exact failed stage; native acceptance is
  pending a bounded owned-bootstrap correction. This is not a pipe-access failure.
- HTTP API, collection drivers and capture-runtime suites pass after the fixture
  diagnostics update (HTTP API 2.400s). Authenticated parity and native auto-return
  remain open; the existing packaged payload is unchanged.
- The bounded correction now passes native Chrome 152 loopback smoke (4.49s):
  lazy hidden X/Facebook targets share the default-context cookie, and the cookie
  persists through a clean restart of the same disposable profile. Only the exact
  temporary bootstrap target is closed; its disappearance is verified before
  the source context is returned. Chrome starts without ordinary startup tabs.
  Fixture: `internal/collection/headless/worker/test/headless-machine-smoke.mjs`,
  profile evidence under `build/headless-machine-smoke-20261002-c`.
  Focused worker tests pass 6/6 and syntax checks pass.
- The first corrected Bridge wrapper attempt stopped at preflight because an
  original Inbox session was running; no Supervisor interruption occurred.
  Native auto-return and packaged-worker verification remain pending.

### Packaged native auto-return acceptance (2026-10-02)

- Implementation checkpoint: Sidecar `4530d31`, Bridge `e8136f7`, Browser
  `036d839`. New candidate:
  `AkuBrowser/build/headless-machine-20261002/AkuBrowser-0.9.0-windows-x64-installed-app`.
  Full builder and verifier pass: 412 files, 588,823,401 bytes, Chrome
  152.0.7977.54 and pinned Node 24.16.0. Sidecar binary remains
  `cc4ac7513c0004c1f83b7dde199c1b4ddebcf039c5c741aa29c80466dea608ea`;
  this correction is in the separately hashed worker payload.
- Default packaged-worker static Bridge smoke passes in 17.52s, without a source
  worker override. Before and after the headless cycle, Chrome's window API reports
  exactly one fixture tab. Host-only negotiation, hidden-target retirement, real
  close ACK and natural profile drain pass. Browser generation 3 remains retained
  while the fixture native reader HWND exists; exact window closure automatically
  returns to headless generation 4 Ready. Receipt:
  `build/bridge-handoff-1b80fb31-affb-4b4a-b106-dd5915b6cade/receipt.json`.
- Supervisor restores the original healthy runtime, compatible Bridge and one
  original-profile Chrome owner. No candidate installation, registration change,
  authenticated social collection or original-profile cookie change occurred.
- This closes the static native auto-return gap, not the live login/native-post
  journey or source parity gates. The fixture substitutes source readiness and
  uses a loopback reader page; authenticated X/Facebook QA remains separate.
- Compatibility smoke also passes in 4.47s with the currently configured Google
  Chrome 154.0.8037.93, using another disposable loopback profile. Same-context
  cookies and restart persistence pass. Live authenticated QA must retain this
  configured capture executable, rather than move its profile to packaged CfT.
- Concrete next authorized-scope decision: a bounded read-only comparison of X
  and Facebook using the registered authenticated capture profile and configured
  Google Chrome. Preflight must require no active Inbox session, one exact profile
  owner and healthy Bridge. Supervisor stop/test/restore remains mandatory; keep
  results under project build, use production extractors/worker, preserve unknown
  identity/media states and restore original health/Bridge/profile ownership.
  Do not install the candidate, change registration/settings, copy cookies or
  perform account writes. Disposable-profile approval does not authorize this
  authenticated-profile run; obtain that concrete approval before execution.
- After interruption, native goal readback is paused at 335,669 tokens for the
  additional segment; supported tools cannot resume it. Prior 979,770 tokens and
  the cumulative two-million ceiling remain preserved. Total measured coverage
  is partial; current post-resume accounting/enforcement is unavailable.

### Authenticated packaged-worker comparison (2026-10-02)

- User approved the original authenticated capture profile for bounded read-only
  X/Facebook QA with Supervisor stop/test/restore. The operator harness defaults
  to read-only preflight; explicit `--allow-runtime-stop` is required. It uses the
  registered Google Chrome executable and profile, with candidate pinned Node and
  worker. Reports remain under ignored project build; no observations are imported.
- First packaged-worker run completes in 44.13s with Chrome 154.0.8037.93:
  `build/authenticated-parity-cee75349-fc50-431b-8dd8-ff9bbfc93f88`.
  X feed/followup/target succeed (5 unique native IDs, 13 observed blocks, 4 media
  observations); no within-snapshot duplicate ID is observed. X target identity
  and author match its saved Timeline baseline, but text/media parity does not.
  The text difference is one rendered URL token; all other tokens match. The
  saved video is absent in this target observation; DOM/hydration cause is open.
- Facebook feed returns `empty_unverified`, with no claim of true empty source.
  Native recapture succeeds with authenticated UI, matching native ID, author and
  normalized text. One image is present in both captures; its CDN host/path match,
  while query strings differ. Exact URL equality and full media parity remain
  unverified. Native structured-story time is observed in this recapture only.
  A second saved numeric-ID/pfbid-URL alias remains explicitly unverified.
- Explicit worker shutdown, worker exit and zero profile owner before restore
  pass. Original runtime returns healthy, Bridge compatible and one registered
  Chrome owner. No login/cookie copy, installation, configuration replacement or
  account write occurs. This compares saved Timeline evidence with sequential live
  headless capture; it does not establish simultaneous headed/headless parity.
- Comparison guards reject text-only matches, ambiguous same-ID bindings and
  unverified native-ID/URL relationships; unavailable media remains separate from
  observed zero. Focused comparison tests pass. Native baseline/continuation
  harness fixtures and syntax checks pass.
- Next diagnostic delta: one X target DOM sample at first admission/+2s/+5s,
  and bounded structural counts on Facebook `empty_unverified`. The diagnostic
  wrapper is project-build-only and explicitly recorded as instrumented. Empty
  diagnostics exclude page text, URLs and native IDs; privacy/unknown-state test
  passes. This instrumentation is evidence gathering, not source acceptance.

### Authenticated source diagnosis and bounded readiness correction (2026-10-02)

- Instrumented X target receipt:
  `build/authenticated-parity-3cd18e8b-1014-4799-b7d8-055126973223/report.json`.
  The first admitted snapshot has text and an empty attachment shell. At +2s
  and +5s, the same native post has a ready video element and poster accepted by
  the existing selector. This proves a hydration timing gap; no shared vendor
  selector change is justified. Original runtime restoration passes.
- Headless capture now re-samples X missing expected media URLs for up to three
  additional seconds, bounded by the source hydration and capture deadlines.
  Video stream resolution remains explicitly unresolved. The focused fixture
  admits the hydrated poster and preserves that uncertainty. Native packaged
  verification of this correction is pending.
- The X text mismatch is one rendered link: baseline URL 54 characters, current
  visible URL 19 characters. All other word tokens match in all diagnostic
  samples. Keep exact text unequal and compare URL-normalized prose separately;
  do not reconstruct a destination from a saved baseline.
- Official packaged Facebook diagnostic receipt:
  `build/authenticated-parity-6683d3d5-fe5d-4abf-935e-008e89c38ced/report.json`.
  Feed now returns `invalid_observation`; native target still succeeds with one
  image. The old QA report discarded the validation message. The wrapper now
  retains its bounded message privately, and invalid-observation responses carry
  bounded structural diagnostics excluding body, URLs, author and native IDs.
  The focused invalid-permalink fixture verifies that privacy boundary. No
  Facebook extractor correction is claimed before the precise failure is known.
- Each authenticated diagnostic explicitly shuts down the worker, waits for
  profile release and restores original healthy runtime, compatible Bridge and
  one configured Chrome owner. Source acceptance, actual social reader/login
  journeys and final visibility gates remain open.

### Packaged media correction and Facebook URL-contract cause (2026-10-02)

- Sidecar `e3322be`, Bridge `e8136f7`, Browser `036d839` candidate:
  `AkuBrowser/build/headless-media-ready-20261002/AkuBrowser-0.9.0-windows-x64-installed-app`.
  Builder and operator tuple verifier pass: 412 files, 588,826,200 bytes;
  pinned UI Chrome 152.0.7977.54 and Node 24.16.0 are unchanged. Authenticated
  collection retains configured Google Chrome 154.0.8037.93.
- Official packaged-worker receipt:
  `build/authenticated-parity-437a0549-0d0b-4d5c-91e9-07d733e42752` (63.62s).
  X feed/follow-up/target all succeed: 5 unique native IDs, 13 blocks, 7 media
  observations. The target now contains one video poster. Native identity/author
  and URL-normalized prose match; exact text and saved resolved video media
  remain different, with `unknownVideo=unresolved`. A second X feed identity
  has an author-binding mismatch against its older saved baseline; do not admit
  it as a parity match. Facebook target succeeds; feed validation remains open.
- Private instrumented Facebook receipt:
  `build/authenticated-parity-90a90467-389b-4018-b966-cbfef52f2bc3`.
  Rejected native permalink is HTTPS on an allowed Facebook host, exact watch
  path with a numeric video query matching its native post ID; no credentials or
  port. The shared adapter supports this canonical form, but headless URL
  validation omitted it. Correct the headless-only contract and ID check, then
  verify official packaged feed/follow-up capture. No shared collector change.
- Original runtime/profile/Bridge restoration passes both runs. No source data
  import, installation, registration change, cookie copy or account write occurs.
- A passive operator-only Windows observer reuses `internal/nativetrace`, starts
  before candidate Chrome and stops before restoring the original UI. It records
  bounded window metadata, never titles, contents, input or screenshots. Exact
  init PID attribution is separate from unrelated Chrome windows. Native helper
  smoke outside the sandbox confirms available trace start/end and clean exit;
  aggregation guards preserve partial coverage and never promise zero blinking.
  Live source visibility verification with the helper is pending.
- Pipeline inspection identifies the same missing watch/video URL form in Go
  `domain.CanonicalSourceURL`, used by engine observation validation and recapture.
  The correction aligns this shared URL contract with the existing adapter;
  it does not change the production collector. Only exact watch/video.php paths,
  HTTPS trusted hosts and a single numeric video ID of at most 32 digits are
  admitted. Worker observations additionally bind this ID to their native post ID.
  Domain URL and engine media-only browser/headless fixtures pass; full domain,
  engine and store suites pass (0.017s/3.691s/8.656s). Worker/comparator/native
  observer focused checks pass 17/17. Official packaged source QA remains next.
- The second X author mismatch is isolated to a relative-time token inside the
  shared adapter's author header. Handle, remaining header, native permalink and
  text match. Keep the strict comparison mismatch visible; do not silently strip
  metadata or equate authors from text alone. The saved sequential baseline is
  not proof of an incorrect native author binding.

### Official packaged Facebook feed and passive Windows acceptance (2026-10-02)

- Candidate tuple: Sidecar `51d5378`, Bridge `e8136f7`, Browser `036d839`.
  `AkuBrowser/build/headless-facebook-watch-20261002/AkuBrowser-0.9.0-windows-x64-installed-app`.
  Builder and tuple verifier pass: 412 files / 588,830,979 bytes. Sidecar binary
  SHA-256 `52f1d6fdfe44b87a1e579f5134a584d98b7263abffb874d79551a7ac04527930`.
- Official packaged-worker receipt:
  `build/authenticated-parity-15be6fe4-1430-4b52-8d1d-0b4995773066`.
  X and Facebook feed/follow-up/native-target all pass (6/6): X 5 unique IDs,
  14 blocks, 7 media observations; Facebook 2 unique IDs, 5 blocks, 5 media
  observations. Every capture reports authenticated UI, no login/challenge and
  no within-snapshot duplicate IDs. Facebook watch feed now passes the URL
  contract. Repeated frontier observations are not proof of full feed coverage.
- Worker shutdown/exit, profile release before restore, original runtime health,
  compatible Bridge and one configured capture owner all pass. No observations
  are imported, and original settings/registration remain unchanged.
- Passive native trace spans 05:09:29.129-05:10:43.973 UTC, starts before candidate
  Chrome and ends after worker exit, before restoring the original UI. Nine
  changed-state/event records, complete start/end with available hooks and no
  truncated window inventory. Exact init PID has zero sampled visible windows
  and zero foreground events. This closes bounded standalone headless visibility
  evidence, not a universal zero-blinking guarantee or Quiet/interactive evidence.
- Optional read-only engine check on the private receipt validates all six
  observations / 19 blocks with `validateObservation`. It requires an official
  packaged-worker lifecycle receipt under project build and never ingests or
  prints private source content. Focused Go check passes (0.022s).
- Saved Timeline comparison remains partial: X target has matched native identity,
  author and prose with URL tokens replaced, but only a video poster; Facebook
  target matches native identity/author/text and CDN image path, with changed
  query and explicitly estimated current timestamp. Unobserved older feed targets
  and unverified numeric/pfbid aliases remain distinct from proven source absence.
- Next implementation delta: reuse the existing Bridge self-contained MAIN-world
  structured video resolvers in the headless worker, with exact-ID and trusted
  media URL admission, bounded execution and provenance. Preserve unresolved
  media when evidence is absent or conflicting. The original Bridge collector
  stays unchanged. Then verify the new official package and remaining native
  interactive/Quiet journey gates.

### Quiet authenticated QA preparation (2026-10-02)

- Operator-only `scripts/quiet-authenticated-probe` borrows production
  `quiet.Targets` and `quiet.Worker`, with the candidate's pinned Node/worker.
  It launches a minimized unique loopback host through the Go-owned private CDP
  pipe, without loading or registering a new extension. The existing QA harness
  accepts an explicit `--quiet-probe` binary and preserves stop/test/restore
  guards. Reports and passive visibility summaries distinguish Quiet from
  standalone headless; a minimized visible host is not an exposed source window.
- Cleanup retires Node/hidden targets before closing only the exact unique host.
  No `Browser.close` or root termination is permitted in this adapter. Natural
  root/Job drain must complete before profile reuse. Remaining ordinary windows
  retain the private pipe and block restoration rather than being adopted or
  closed.
- Disposable-profile native fixture passes with configured Google Chrome
  154.0.8037.93 (0.813s): hidden source setup, exact host retirement, an independent
  fixture retaining the root pipe, then exact fixture closure and natural drain.
  Six host-binding cases reject unknown restored blanks, non-page targets,
  malformed and ambiguous identities. Comparator/visibility tests pass 11/11.
- This is QA tooling and fixture evidence. Authenticated Quiet source capture,
  comparison against headless, application Bridge/Settings and real source
  login/reader auto-return still require their own receipts.

### Structured video candidate (2026-10-02)

- The shared headless/Quiet worker now reuses the existing self-contained X and
  Facebook Bridge MAIN-world media resolvers. Original module bytes retain their
  own SHA-256 provenance; a serialized function is a separate execution binding.
  Missing optional resolver code leaves DOM collection intact and unresolved.
- Only exact native post ID/permalink bindings are requested, at most 16 IDs,
  with bounded traversal and CDP time inside the capture deadline. Trusted HTTPS
  poster/MP4 pairs must match the observed DOM poster host/path. Unmatched images,
  mixed posters, unknown aliases and conflicting candidate/playback bindings are
  preserved rather than synthesized. Verified own playback can clear that video's
  unknown flag; overall capture quality remains unverified.
- Worker/media focused checks pass 17/17. Coordinator checks pass 19/19 across
  resolver and receipt comparators, including wrong-source resolver revisions,
  foreign/unsafe media, mixed posters, ambiguity, provenance and playback URL
  comparisons. The Quiet/headless comparator accepts only proven official
  lifecycle receipts and requested native targets; it never claims full parity.
- Read-only Go receipt validation now accepts either official standalone headless
  or production Quiet-driver receipts and verifies the declared capture mode,
  worker exit and profile release. The earlier headless receipt still validates
  six observations / 19 blocks without ingestion (0.023s).
- The new candidate needs an immutable local build and authenticated headless /
  Quiet receipts. Operator helper binary digests are retained in new QA reports.
  This checkpoint does not close live-source or integrated interaction gates.

### Native structured-media / Quiet comparison checkpoint (2026-10-02)

- Local candidate:
  `AkuBrowser/build/headless-structured-media-20261002/AkuBrowser-0.9.0-windows-x64-installed-app`.
  Sidecar `557d721`, Bridge `e8136f7`, Browser `036d839`; verified payload 413
  files / 588,849,490 bytes. UI CfT 152.0.7977.54 and pinned Node 24.16.0.
  Authenticated source QA uses the configured Google Chrome 154.0.8037.93 and
  original profile. No installation, release, registration or account writes.
- Official headless receipt
  `build/authenticated-parity-513c2d75-5572-4c1b-a883-751c25514851/report.json`:
  X/Facebook feed/follow-up/target 6/6; 19 blocks pass the read-only Go engine
  observation validator (0.025s). Runtime/Bridge and one configured profile owner
  restore successfully after explicit worker exit and profile release.
- Production Quiet-driver / packaged-worker receipt
  `build/authenticated-parity-a1112111-92e6-4e18-8d77-d8c3a07f4070/report.json`:
  X/Facebook 6/6; 17 blocks validate in Go without ingestion (0.024s). Exact
  hidden-target/host cleanup, natural profile drain and original restoration pass.
- The saved `quiet-headless-target-comparison.json` proves matching target native
  identities, authors and exact text with identical Chrome product and extraction
  asset hashes. Facebook image host/path matches with CDN query differences.
  X is not media-equivalent: Quiet has no poster while headless has one. Both
  structured resolvers report no matching own playback and retain unknown video.
  Quiet X feed also observes image expectations without media URLs. Diagnose
  renderer hydration and resolver input boundaries before qualifying parity.
- Latest passive visibility receipts are partial because the shared inventory
  cap truncates other Chrome windows. Recorded headless samples have no visible
  root or root foreground event; this does not replace complete coverage. Quiet
  positively records an initial host show/foreground at 06:09:05.166 UTC, then
  minimized state at 06:09:05.291 UTC. Preserve this startup finding separately
  from later hidden source collection; no zero-blinking claim is justified.
- Remaining gates are still open: X media parity, explicit video expectations
  for native Facebook video URLs, qualified visibility, real login/reader return
  and integrated Settings/auto-update/recapture journeys. Native capture success
  and contract admission do not establish complete source quality or release.

### Native media diagnosis and exact-root observer (2026-10-02)

- Native Facebook watch/video/reel permalinks with an exact own ID now retain a
  video expectation even when the DOM exposes only an image. Missing structured
  playback stays unknown; unrelated images and unverified aliases are preserved.
- Bounded count-only structured-media diagnostics distinguish no exact returned
  candidate, no safe own poster/playback pair, and DOM path mismatch. Coverage
  retains at most eight snapshot summaries; unavailable counters remain null.
  Worker focused checks pass 17/17, including the video-expectation delta.
- QA-only Windows observation binds the exact source Chrome PID after worker
  initialization. Its independent aggregate scan cannot be displaced by other
  Chrome windows in the shared sixteen-window inventory. The startup/global
  trace remains separately qualified and retains the previously observed host
  activation. After-init sampling cannot establish absence of startup flashing
  or visibility shorter than the 100ms polling interval.
- Observer summary checks pass 4/4. The disposable Google Chrome 154 fixture
  observes its known minimized root without an exposed window (0.460s); a
  passive exact-PID handshake also reaches a clean start/end receipt. These are
  tool/fixture checks, not authenticated source acceptance for the new delta.
- Next: immutable candidate build and new official authenticated receipts to
  resolve the media diagnosis and qualify collection-phase visibility. Actual
  Settings/Bridge/social reader/login integration gates remain open.

### Transition implementation checkpoint (2026-10-02)

- Production pins the Chrome subprofile selected from Local State before initial
  headed launch and carries it through headless and browser replacement. Missing
  selected profiles and malformed metadata fail explicitly; no cookies are copied.
  Six selection cases pass, including a non-Default authenticated profile.
- Headless's request deadline now includes pipe writes. A blocked write retires
  the owned worker tree before returning. Two pipe tests pass; a real Windows
  owned-Node fixture with unread stdin verifies timeout and Job release (8.10s).
- Official candidate 13a113b headless receipt
  `build/authenticated-parity-7548d56f-e9ff-4c4a-b07a-0f6eb593ea8e/report.json`
  passes six captures and 17-block Go admission without ingestion. Its exact-root
  after-init trace completes over about 62 seconds with no visible/foreground
  root. Quiet receipt `build/authenticated-parity-50495749-1efc-4013-b8ab-3fa87127b185/report.json`
  also passes six captures, but still lacks the X poster and records startup
  foreground activity. Both restore the original healthy runtime and profile.
- Count-only X diagnostic receipt
  `build/authenticated-parity-72e2b2ba-da44-47fb-b134-7bdf366c673c/report.json`
  isolates a depth boundary: default depth 9 visits 266 nodes, depth 12 visits
  408, neither matches; a bounded diagnostic finds own Tweet objects at depth 13.
  This instrumented run is not an official parity receipt and restores cleanly.
- The shared X resolver now accepts an explicit depth up to 16 while retaining
  Bridge's default 9. Headless requests 16 with the same 1500-node and time caps.
  Bridge resolver/runtime checks pass 9/9, including deep own/quoted media and
  depth-cap fixtures; worker checks pass 17/17. New packaged/live proof is pending.

### X playback-format diagnosis (2026-10-02)

- Candidate Sidecar 435d7a1 / Bridge 208b705 passes immutable local packaging.
  Official target receipt `build/authenticated-parity-2daa58ed-93e9-4ea7-b16f-f31f960955be/report.json`
  now finds three matching structured objects / one candidate within 841 nodes,
  but retains unknown video because no safe poster/MP4 pair is returned.
- Count-only diagnostic `build/authenticated-parity-bafdf833-9a32-47c5-9093-fbda38cdef43/report.json`
  confirms a JPG poster paired to HLS plus four unpaired MP4 variants. Both runs
  release the profile and restore the original runtime. This is format evidence,
  not playback or full-parity acceptance.
- Headless now explicitly requests MP4 pairing by matching native video asset
  family/ID, preferring the available larger resolution. Bridge's unspecified
  default keeps existing pairing behavior. Foreign asset variants and HLS-only
  evidence stay unpaired. Ten Bridge resolver/runtime and nine worker checks pass.
  New official package/source validation is recorded in the next checkpoint.

### X MP4 and selected-profile native validation (2026-10-02)

- Immutable candidate `headless-transition-xmp4-20261002` uses Sidecar `107d905`,
  Bridge `8dd4d6d`, Browser `036d839`; 413 files / 588,866,906 bytes verify.
- Official receipt `build/authenticated-parity-366d44de-b797-4201-8c36-d4fbdd82b0b8/report.json`
  passes X feed/follow-up/target and Facebook feed/target: five observations /
  14 blocks pass Go admission without ingestion. Facebook offers no valid
  continuation in this run; its follow-up is untested, not a sixth success.
- X target media is now video with one own playback URL and resolved media
  recovery, without the unknown-video flag. This proves the returned metadata,
  not a decoded playback frame or full legacy parity.
- Exact-root after-init visibility observation completes over about 72 seconds
  with zero visible/exposed/foreground root samples. This excludes startup and
  intervals shorter than sampling. Worker exit, profile release and original
  runtime/Bridge restoration all pass.
- `TestAuthenticatedCaptureReceiptObservationContract` permits bounded official
  partial journeys to validate admission separately. The original parity test
  still requires every X/Facebook feed/follow-up/target label; neither accepts
  diagnostic workers or missing lifecycle proof.
- `TestOwnedChromeSelectedSubprofileSmoke` launches packaged worker and configured
  Google Chrome 154 against a disposable Local State selecting Profile 2. It
  verifies Profile 2 Preferences are created, Default Preferences are absent,
  and owned cleanup completes (3.428s). No authenticated profile is modified.
- Facebook Watch target receipt `build/authenticated-parity-a8e56acc-a107-4516-8ede-3f779236dbfa/report.json`
  reports `empty_unverified`, despite authenticated/ready state. Count-only
  diagnostic `build/authenticated-parity-f31de379-82eb-43c5-b339-a9bd7e97aa56/report.json`
  sees a Watch page with two video elements but no admitted post candidates and
  no structured media candidate within headless limits. Both restore cleanly.
  The target derives from an earlier headless feed observation, not a legacy
  acceptance baseline. Legacy content-script uses the same adapter discovery
  and admission; a live legacy comparison remains required before classifying
  this as a headless regression or a shared surface limitation.

### Broader target and decoder proof (2026-10-02)

- Count-only Facebook receipt `build/authenticated-parity-beb4e025-9fd6-45c2-8fd5-080662c39723/report.json`
  repeats the Watch diagnosis using both the headless limits and the legacy
  resolver defaults. Neither returns a candidate; shared adapter discovery
  reports zero structural/admitted candidates. Raising resolver limits alone
  does not repair this surface. Original runtime and profile restore pass.
- Instrumented X receipt `build/authenticated-parity-73d7e36e-92e4-4b12-8272-5d79ab57c481/report.json`
  captures the native video target and a temporary muted element decodes four
  frames at 1920x1080, readyState 4, without a media error. The probe removes its
  element and shuts down cleanly; profile release and original restoration pass.
  This is decoder proof in source Chrome, not the rendered AkuBrowser player.
  An earlier probe `c4f334bb-5894-4601-a3f4-61007de52591` timed out waiting for a
  presentation callback on an invisible element; keep that diagnostic separate.
- The operator harness now supports `--target-index 0|1`. It verifies the selected
  native ID/permalink before stopping the runtime and records the index. A prior
  headless or unverified baseline is no longer mislabeled as saved legacy Timeline
  evidence. Fourteen comparison/selection checks pass.
- Official second-X-target receipt `build/authenticated-parity-6bca3044-556a-4ba3-84c0-26f373fe9e46/report.json`
  captures one native post with exact baseline text and clean restoration. Strict
  comparison reports `author_binding_mismatch`: the saved author label has a
  trailing relative-time token absent on the native target; the handle and
  remaining label match. Do not turn this into a full-parity success implicitly.
- A fresh read-only Timeline baseline examines 417 items and selects two targets
  per source with verified native ID/permalink bindings:
  `build/authenticated-baseline-3617d6a3-abdd-4110-8dd5-c189f183c5c6/baseline.json`.
  The old second Facebook baseline had an unverified ID/URL binding. The fresh
  second-Facebook-target attempt was rejected at preflight with
  `inbox_active_or_unverifiable`; no stop was issued and no capture occurred.
- After the original runtime naturally became idle, official receipt
  `build/authenticated-parity-ad973da3-7542-4281-a9d5-ef91a22e0c22/report.json`
  captures the fresh second Facebook target. Native identity/author and all
  855 text characters match the saved baseline; the single image's host/path
  also matches. The observation passes Go admission, with quality still
  `unverified`. Worker/profile release and healthy original restoration pass.
  This closes that bounded image-post comparison, not Watch/video coverage or
  the complete integrated Facebook gate.

### Post-push Facebook target diagnosis (2026-10-02)

- Checkpoints Sidecar `cbd6eac`, Bridge `8dd4d6d` and Browser `036d839` were
  pushed to their existing main branches; remote SHAs match local commits.
- Legacy Bridge's `isNativePostUrl` rejects the tested Facebook Watch URL for
  native recapture. Preserve this existing scope limitation separately from
  headless regressions; ordinary Facebook feed-video coverage still needs proof.
- The fresh five-image saved Facebook post returns no observation in official
  receipt `build/authenticated-parity-d79555f0-3e6d-4df4-b513-ad7782631cd6/report.json`.
  The QA harness had used X's 12-second hydration budget for both sources. It
  now matches the source defaults: X 12 seconds, Facebook 25, while retaining
  the 45-second capture / six-minute interruption limits. Fifteen QA tests pass.
- Receipt `build/authenticated-parity-f174b771-a638-4b66-8b2d-ad5c80370dbb/report.json`
  remains empty with 25 seconds. Count-only diagnostic
  `build/authenticated-parity-1cef1c5a-690b-4e6b-8dc1-f8181809f2b2/report.json`
  sees a native post page with an explicit unavailable-content notice and zero
  articles, post bodies, post actions or admitted candidates. Both restore the
  original runtime/profile. This does not establish a five-image extraction loss
  or explain why that native page is unavailable in the current session.
- Headless now recognizes a bounded standalone unavailable notice only for an
  empty, exact requested Facebook native target, after readiness. Feed pages,
  redirects, loading shells and text inside posts remain excluded. The typed
  `target_unavailable` result describes this post/current session and disables
  automatic retry; it neither marks the account unavailable nor deletes data.
- Count-only error diagnostics now distinguish structural/admitted candidate
  counts and preserve unknown values. Twelve worker checks and the Go failure
  mapping check pass. Immutable packaging and native verification of the new
  error classification remain pending at this checkpoint.
- Candidate `headless-facebook-availability-20261002` (Sidecar `d6ec336`) verifies
  413 files / 588,868,578 bytes. Initial native receipt
  `build/authenticated-parity-310ef5bb-1330-4378-868d-8440966ec2cd/report.json`
  still returns `empty_unverified`. Count-only follow-up
  `build/authenticated-parity-38af4d76-afc6-4dd6-921e-1df862f396b7/report.json`
  identifies the exact notice variant ending in "right now" inside the main
  region and heading. Both restore cleanly. The bounded exact-line matcher now
  includes that observed variant; native verification must be repeated.
- Final candidate `headless-facebook-availability-v2-20261002` (Sidecar
  `9a869d7`, Bridge `8dd4d6d`, Browser `036d839`) verifies 413 files /
  588,868,593 bytes. Official receipt
  `build/authenticated-parity-9b3c8cd0-5b69-4739-a5f6-8baecf42edad/report.json`
  now returns the expected `target_unavailable` classification. Explicit worker
  exit, profile release and healthy original runtime restoration are confirmed.
  This passes the negative-case classification gate; it is not a successful
  post capture or a full source-parity result. Focused engine routing/failure
  regression checks also pass (0.162s). No installation or default change.

### Foreground-free Facebook rendering investigation (2026-10-02)

- Checkpoint `e8caa0f` was already pushed. Focus-only A/B/A receipt
  `build/authenticated-parity-acdb5bd6-7d11-400f-bbef-321a1c774b86/report.json`
  changes `document.hasFocus()` as requested but does not recover the unavailable
  five-image target. Its saved permalink is `media_parent_id`, inferred from an
  album parent ID and author path. ID/URL consistency is not proof of a working
  post URL. QA comparison now exposes inferred/observed/unknown link provenance.
- Read-only Timeline inventory examines 418 items, including 46 Facebook items.
  All five saved multi-image cases have inferred media-parent links; none is a
  direct-anchor multi-image control. This is a baseline limitation, not proof
  that these URLs are wrong or that focus never affects Facebook.
- Cold-target / feed / warm-target receipt
  `build/authenticated-parity-d8f4c1fa-af87-4f8e-8f15-f65930fd6ff0/report.json`
  still sees unavailable notices at both target visits. Timers run, but animation
  callbacks are zero in all three one-second samples; the bounded feed capture
  times out at 15 seconds. Do not generalize that diagnostic deadline to product
  capture failure. Original runtime and profile restoration pass.
- Disposable fixture `build/headless-frame-probe-ce274055-5c54-4ca1-9bf2-96ad8598e156/report.json`
  isolates the rendering defect: hidden targets return zero animation callbacks
  with focus emulation off or on; ordinary targets return approximately 60/sec.
  Authenticated ordinary-target diagnostic
  `build/authenticated-parity-78b82e2c-7cc4-4eab-b249-b5431e89330d/report.json`
  restores frames and captures two feed posts. The inferred target remains
  unavailable cold and warm. Restoration passes; this is diagnostic evidence,
  not packaged parity acceptance.
- Two-source fixture `build/headless-two-source-frames-1b03cc2a-1dcc-4f43-8366-cd78f047d59d/report.json`
  shows the second ordinary background tab also needs CDP focus emulation:
  its 1.2-second sample changes from zero frames/hidden visibility to 73 frames/
  visible. No OS activation command is used. All diagnostic exact-root observation
  windows record zero visible/foreground samples; global inventories are partial
  and sampling cannot guarantee absence of brief blinking.
- The owned headless launcher now creates ordinary background targets, enables
  focus emulation per target and removes the obsolete hidden-target bootstrap.
  Borrowed Quiet and legacy Bridge code are unchanged. The two-source cookie/
  navigation/restart smoke initially caught missing second-tab rendering, then
  passes with the combined correction. All 39 worker/QA tests pass. Packaged
  authenticated X/Facebook and window verification remain pending.
- Candidate `headless-rendering-20261002` contains Sidecar `1931a03`, Bridge
  `8dd4d6d` and Browser `036d839`; 413 files / 588,868,558 bytes verify. The native
  two-source rendering/cookie/restart smoke passes against Google Chrome 154
  and bundled Chrome for Testing 152. An initial authenticated preflight saw an
  active Inbox and issued no stop; execution resumed only after it became idle.
- Official receipt `build/authenticated-parity-e5b3756f-2dd1-4262-a359-7f901ecc5c89/report.json`
  passes five captures: X feed/followup/target and Facebook feed/target. All seven
  blocks pass Go observation admission without ingestion (0.024s). Facebook's
  direct-anchor target matches native identity, author, text (853 Unicode code
  points) and the image host/path; signed CDN URLs differ. Quality stays
  `unverified`. The X target retains the previously documented author-label
  mismatch. No Facebook continuation was offered, so this is not a six-capture
  or complete legacy-parity pass. Exact-root visibility observation for roughly
  29 seconds records zero visible/foreground samples; global inventory remains
  partial. Worker exit, profile release and healthy original runtime/Bridge
  restoration all pass. No installation or collection-default change.
- Official target regression
  `build/authenticated-parity-6031293f-ddc0-4163-80e9-56e9394acace/report.json`
  retains the X target's owned inline MP4. The inferred five-image Facebook target
  still returns `target_unavailable` with the corrected renderer, so it must
  remain an open URL/availability case rather than a solved foreground issue.
  Exact-root observation for 33 seconds records zero visible/foreground samples;
  worker exit, profile release and healthy original runtime/Bridge restoration
  pass. Next Facebook evidence should use a live directly observed permalink
  for multi-image/feed-video comparison; never invent a replacement post ID.

### Approved Facebook dialog extraction correction (2026-10-02)

The user approved implementing native-post dialog scoping in the headless
collector after read-only receipt `authenticated-parity-f5242ba5-5b8a-48c3-885b-9e11b33933a3`
reproduced unscoped rejection, scoped success, then unscoped rejection on one
post. Scoped and direct navigation matched identity, author, full text and media.
The original unavailable target was not found and remains unresolved.

Scope: bind a single visible dialog to the native route's exact post identity;
wait for identity hydration, exclude the feed underlay and preserve conflicts
within the dialog. No-dialog pages retain existing behavior; ambiguous dialogs
must not select a first/longest record. Legacy Bridge is unchanged. Validate
text, image/video preservation, ambiguity, readiness and native packaged capture
before accepting the change. No default migration or installation is authorized.

Implementation and validation:
- Worker boundary v4 selects a unique visible native-post dialog and keeps all
  bindings of its exact route identity for the existing author/text conflict
  check. Missing identities wait within the existing hydration deadline. Hover
  evidence is limited to that dialog and includes links whose href appears only
  after hover. No-dialog pages retain their existing extraction behavior.
- Forty-eight worker/QA tests pass, including text, multiple images, video
  evidence preservation, wrong IDs, ambiguous/nested/hidden dialogs, readiness,
  no-dialog conflicts and sanitized dialog diagnostics. These fixtures do not
  establish live Facebook video playback parity.
- Initial package `headless-dialog-20261002` passes X feed/followup/target but
  returns empty Facebook feed/target in receipt
  `authenticated-parity-f6ab5163-8490-4e5a-a473-5bc5cf7fb42b`. Feed diagnostics
  show missing identities; target diagnostics motivate the bounded identity
  investigation below. Do not count this run as a source parity pass.
- Instrumented packaged receipt
  `authenticated-parity-0be519a5-0de5-4f6d-bb7a-7e9ad167123c` confirms the new
  collector itself selects `native_post_dialog` after a feed-anchor click and
  direct navigation: both return the same native identity, author, text and
  five image paths. The additional diagnostic projection is no longer needed
  for the initial collection to succeed. This is a bounded diagnostic, not
  full legacy pipeline parity.
- Final candidate `headless-dialog-v2-20261002` verifies 413 files /
  588,871,321 bytes. It contains the uncommitted source delta on `2d486b9`, not
  an installed release. Official receipt
  `authenticated-parity-dd4b1c8f-7063-4785-a131-9c7648d5fb7c` passes Facebook
  feed, continuation and the existing direct-anchor image target. Three
  observations / four blocks pass Go admission without ingestion (0.022s).
  The target matches identity, author, text and image host/path; quality remains
  unverified and signed CDN URLs differ. Original runtime, Bridge and profile
  ownership restore successfully. Exact-root observation records no visible or
  foreground samples; sampling is bounded and does not guarantee zero blinking.
- Remaining identity case: receipt
  `authenticated-parity-43e97876-ea28-4314-9ceb-2542df7d884a` passes Facebook feed
  and continuation but holds the six-image comparison target at
  `dialog_pending_identity`. Count-only follow-up
  `authenticated-parity-d61a6ae0-ecf0-4e17-bfb3-7ea3ffa6162f` confirms that the
  dialog's own permalink ID differs from the requested native route, although
  author and six image paths match; no canonical metadata resolves the binding.
  Do not infer an alias or rewrite stored identity from that similarity alone.
  This limitation, the original unavailable target, and live video/full legacy
  parity remain open. Browser remains default; no installation performed.

### Facebook network and initial-route investigation (2026-10-02)

- Production dialog correction is committed as `e7bc7a2`. Subsequent probes are
  isolated operator diagnostics under ignored `build/`; no production collector
  changes, private API replay, installation or default migration were performed.
- Passive CDP receipt `authenticated-parity-f751aa65-3d99-4555-b3cc-b960971500c9`
  observes 108 Facebook document/Fetch/XHR requests and fully inspects seven
  selected content responses. A live control's feed click issues
  `CometSinglePostDialogContentQuery`; direct navigation carries its identity in
  the initial document. Both captures match identity, author, full text and four
  image host/path values. The initial probe `57442f4e-fec5-4894-a402-66d54590a87c`
  exhausted its body budget; do not use its skipped later bodies as negative data.
- Structured-route receipts `99a147a6-61a3-4c5b-b3e1-945273434b0b` and
  `e3f856d2-6647-42a6-9b2e-7dace9ce3acf` distinguish a server-delivered unavailable
  view from merely finding an error module name. The original target's
  `initialRouteInfo.route.rootView.props` and `hostableView.props` contain the
  unavailable title and `privacy: true`; `SiteData.ef_page` is null. The same
  result appears before and after control navigation. The flag does not prove
  that the post is private or identify the underlying availability/URL cause.
- A saved directly observed control permalink opens in a fresh Chrome process
  without a preceding feed click: its initial route contains `storyID` and
  `SiteData.ef_page = CometSinglePostDialogRoute`. Persistent profile caches were
  not cleared; this is not a cache-free experiment or a same-post comparison.
- A bounded saved Timeline audit examines 686 items, including 58 Facebook items.
  One record matches the original target, retaining `media_parent_id` provenance;
  no alternative observed permalink is recovered. Its internal-click path and
  matched foreground/headless behavior remain untested at this checkpoint.
- An active Inbox preflight blocked a route probe without stopping the runtime;
  execution resumed after the session finished naturally. All four completed
  diagnostic runs confirm worker exit, profile release and healthy original
  service/Bridge restoration. These are diagnostic receipts, not source-parity
  passes. Next evidence: test the exact URL in foreground with the same profile,
  and recover the original post's observed permalink or authoritative identity.

### Foreground control and saved-URL survey (2026-10-02)

- Foreground receipt `authenticated-parity-c0f2224f-b0cf-4df9-a439-3a570251fb38`
  uses the same registered Chrome 154 and authenticated profile, with headless
  and focus emulation disabled. Computer Use visually confirms the exact old
  URL remains unavailable and the control shows text/image. Native observation
  confirms foreground presence; it does not prove uninterrupted foreground.
  Initial error route properties match headless. Original runtime/Bridge restore.
- Survey snapshot contains 1,000 saved Timeline items, including 86 Facebook
  items: 11 lack a permalink; 75 unique destinations are tested. Among 40 post
  URLs, 31 are observed anchors and nine are inferred media-parent URLs. One
  inferred URL (the original foreground-tested case) explicitly reports
  unavailable: 1/40 post URLs, or 2.5% observed in this saved sample.
- The other post results are six exact-identity captures and 33 pages with post
  structure but unverified target identity. Do not count all 39 as parity passes.
  Among 35 photo URLs, 28 show matching loaded media; seven remain unverified.
  Tracking parameters are not photo identity; 23 initially inconclusive photo
  cases are rechecked using photo ID plus visible media host/path matching.
- The five batch receipts are `587b84e0-592d-45c4-89a7-d1cf7a26ebf4`,
  `76a379c6-b88d-46b7-a2fe-e66fce99d261`,
  `6a9169c9-90d2-46f6-9fff-997b788e4a76`,
  `eaa6f72c-2c3b-4736-a337-38bc4359dd61`, and
  `bd497971-1390-480a-8213-9bc1147b1c30`, each under
  `build/authenticated-parity-<id>/report.json`. All confirm worker exit, profile
  release and healthy service/Bridge restoration. Summary:
  `build/facebook-url-survey-summary-20261002.json` (private local diagnostics).
- This is a bounded availability survey of saved data, not a random Facebook
  prevalence estimate or a replacement-quality proof. Its unresolved identity
  cases motivate the fresh paired comparison above; historical URL archaeology
  is no longer the main implementation trajectory.

Fresh pilot preparation: raw observations from the latest completed Browser
runs are read with SQLite in read-only mode, preserving acquisition provenance
before AI selection. The available reference has six unique X candidates
(video evidence) and one Facebook candidate (image evidence), captured at
14:13:31Z and 14:12:48Z respectively. By pilot preparation completion these are
over the 30-minute target gap, so they are not accepted as a fresh paired proof.
Local `build/fresh-collection-pilot-worker.mjs` is prepared with a stale-baseline
guard; no live paired pilot has run at this checkpoint. The next proof requires
new Browser acquisition and broader content coverage, then prompt headless
comparison on the same profile. Latest is not automatically fresh enough.

### Fresh Browser versus headless pilot (2026-10-02)

After checkpoint `ed2e978`, a new normal Browser update completed. Raw SQLite
observations verify `aku-bridge` provenance: X captured five unique candidates
at 14:59:39Z (image/video), Facebook one at 14:58:55Z (image). Existing source
settings were preserved; only X/Facebook evidence enters this comparison.

The headless feed pilot ran on the same registered Chrome/profile about
1.35 minutes after X and 2.15 minutes after Facebook. It captured three X
candidates and one Facebook candidate, but neither source overlapped the
Browser candidate IDs. Different feed samples do not establish either parity
or lost content. This is a successful acquisition smoke, not a quality pass.

An immediate target pilot used URLs from that fresh Browser baseline:

- X: exact native post identity and all 30 text characters matched. The author
  differed only by the Browser's relative-time suffix. Both had inline video
  playback evidence; headless reported readyState 4, loaded=true and playback
  time about 2.37 seconds. Headless additionally returned a video poster, so
  raw media counts (one versus two) are not a missing-video regression.
  This supports one video target, not full video or image parity.
- Facebook: the Browser block's direct anchor is a `/photo?fbid=...` URL,
  although the block carries a `facebook:post` identity. Direct headless
  capture returned `empty_unverified`, not `target_unavailable`. This is an
  unresolved photo-route/extraction/identity case; neither content absence nor
  a headless-only regression has been established. Do not silently translate
  the photo ID into a post URL or count a loaded unrelated image as parity.

Both bounded stop/test/restore runs confirmed worker exit, profile release,
runtime restoration, healthy service and compatible Bridge. Private receipts:
`build/authenticated-parity-ad72fd2a-8a45-4b4c-b08e-e47123502dfe/report.json`
(feed) and
`build/authenticated-parity-5560d695-109c-41db-8953-cef709f51b5f/report.json`
(targets). The local diagnostic worker intentionally returns a diagnostic
completion code; the outer harness does not claim official parity success.
Detailed observations remain in ignored `build/fresh-collection-pilot-20261002.json`
and `build/fresh-target-pilot-20261002.json`, outside tracked source.

Next: distinguish Facebook photo-viewer evidence from post extraction using
the same fresh target, then extend matched fresh samples and continuation.
Repeat the baseline when the 30-minute pairing window expires. Headless stays
opt-in; no production collector change or default switch follows this pilot.

### Fresh photo-viewer diagnosis (2026-10-02)

After checkpoint `14ea20d`, the exact Facebook photo URL from the fresh Browser
baseline was inspected with packaged headless Chrome and the same registered
profile. Four observations at approximately 4/8/12/16 seconds consistently
showed the same `fbid`, a completed document, no login redirect and no explicit
unavailable notice. A visible, loaded image matched the baseline CDN host/path
and had natural dimensions 2048 x 1465. The normalized baseline text also
occurred in page text. The baseline was about 9.8 minutes old at completion.

The packaged extractor nevertheless returned zero posts: its discovery/scope
contained zero eligible candidates, with no subsequent identity rejection.
Two visible article elements existed, but no visible post-message markers and
no visible dialogs. This locates the observed failure at candidate discovery
on the photo surface, before post admission. The exact selector/admission
reason has not been separately measured. Static inspection confirms discovery
uses the shared Facebook adapter's feed/post selectors and admission rules;
the headless native-post dialog scope does not apply to `/photo` routes.

For this sample, foreground rendering is not needed to obtain the image.
Page-wide text presence plus matching image is photo availability evidence,
not a proven author/text/photo ownership binding or complete post parity.
Do not relax post admission or substitute the photo ID as a parent-post ID.
The next scoped work is a photo-surface evidence path bound to the observed
photo ID and existing baseline media, with ownership kept separate, followed
by fresh matched feed/post comparisons. No production source was changed.

Private evidence: `build/facebook-fresh-photo-probe-result.json` and
`build/authenticated-parity-81f5744e-8d73-486d-9710-b0b1d1494508/report.json`.
The receipt confirms worker exit, profile release, restored runtime, healthy
service and compatible Bridge. This remains a diagnostic result, not an
official parity pass or default-mode gate closure.

### Headless photo evidence implementation (2026-10-02)

Checkpoint `882d310` records the preceding diagnosis. The new headless-only
`facebook-photo-evidence.js` reads bounded JSON script records for the exact
photo-route ID, requires Photo metadata, a consistent owner and image path,
and matches that image to a visible loaded DOM image. It rejects conflicting
IDs/owners/images, hidden/unloaded media, untrusted media hosts and excessive
evidence. Photo identity remains separate from post identity. The module does
not infer a parent post, author or body from page-wide text.

The worker loads and hashes this asset, the Facebook snapshot carries photo
evidence, and empty-capture diagnostics expose only an allowlisted status and
the unresolved post binding. Existing post admission is unchanged: a photo
alone still cannot produce a successful post Observation. This implements the
photo evidence stage, not complete photo-to-post collection.

Live source-module injection into the existing packaged headless Chrome
returned `verified_photo_media` on all four observations of the same target:
exact photo ID, owner present and loaded 2048 x 1465 image. Baseline age at
completion was approximately 19.8 minutes. Receipt:
`build/authenticated-parity-43179115-7c57-4b25-90af-2219d73303ff/report.json`.
Runtime/Bridge restoration passed. This is source-module validation; the new
worker asset has not yet been rebuilt into a release package.

An earlier attempt timed out during diagnostic-worker initialization because
an asynchronous file read followed readline construction. Moving that read
before input construction fixed the local harness; its failed receipt also
confirms runtime restoration (`5b07a9dc-ae4f-40d3-bb83-ea10549f8f44`).

Next: validate the structured photo-to-container-story relationship and owned
text/author before adapting it to post admission. Preserve separate photo and
post IDs and compare against fresh Browser evidence. Full parity, continuation
and package validation remain open; Browser remains the default.

### Parent-story validation after photo-evidence push (2026-10-02)

Commit `3bb3151` (photo evidence implementation) is pushed to `origin/main`;
remote SHA verification matched. All 42 worker tests passed before push.

Read-only metadata inspection of the same photo found matching fragments for
both `container_story` and `creation_story`: one consistent numeric parent
post ID, one consistent native `/posts/pfbid...` URL, actor and story identity.
The photo ID differs from the parent post ID. The opaque URL identity and
numeric parent ID are linked by the structured story record, not inferred
through numeric URL construction. The story's author and 71-character text
match the Browser baseline. The photo's own message/owner match as well.

Following that exact metadata-provided parent URL with the existing packaged
headless post collector succeeded: native URL identity matched, author and
all text matched, and the one image matched the baseline CDN host/path.
Private receipts:
`build/authenticated-parity-75bf17ca-a439-4c49-ae3a-f57e97bdb46a/report.json`
(metadata) and
`build/authenticated-parity-6d6bfb82-460e-4a97-8de3-031ae64ddfbe/report.json`
(parent capture). Both restored the runtime with healthy compatible Bridge.
Detailed parent capture is in `build/facebook-parent-target-result.json`.

The baseline was approximately 46.5 minutes old at metadata completion and
48.4 minutes old at parent capture start. Therefore this validates a route
resolution mechanism and content agreement on one sample, not the <=30-minute
fresh parity gate. No automatic photo-to-parent navigation was introduced in
this validation step. Next implementation can use the explicitly bound native
parent URL with conflict checks, a bounded navigation budget and separate
photo/post identities; then repeat with fresh Browser samples. Complete
replacement/default readiness remains open.

### Integrated photo-parent navigation and fresh pilot (2026-10-02)

Checkpoint `0d56b22` records the preceding parent-route validation. Owned
headless target capture now permits one photo-to-parent navigation within the
original capture deadline. A metadata binding requires consistent story IDs,
numeric parent ID, explicit native URL, actor and body across fragments. The
loaded photo evidence is required first. After navigation, the exact native
parent page must corroborate the author, text and photo image path before its
post is returned. Photo ID and native parent identity remain separate in
coverage provenance. Borrowed Quiet behavior is excluded; the shared Browser
adapter is unchanged. Conflicts and redirects fail closed. All 46 worker tests
pass, including conflicting metadata, mismatching post evidence and Quiet.

A new normal Browser update provided a Facebook photo baseline captured at
15:53:52Z through `aku-bridge`. The source-worker integration pilot started
about 1.69 minutes later and completed capture in 6.2 seconds. It resolved the
photo to its parent and returned one parent post with identical author and all
70 text characters. The baseline image matched the loaded headless image's
CDN host/path (headless dimensions 960 x 503 versus Browser 570 x 299).

Headless also returned a second loaded image (261 x 196). Its relationship to
the post has not been independently checked. Raw media equality therefore
does not pass; do not call this complete media parity or silently discard the
additional image. This proves fresh route resolution and baseline-content
retention for one sample, with additional-media ownership still open.

Receipt: `build/authenticated-parity-767a9e7d-15aa-40e7-94d4-8d5d90f6d3ca/report.json`.
Private comparison: `build/fresh-photo-integration-result.json`. Worker exit,
profile release and restoration with healthy compatible Bridge all passed.
The test uses current source assets with packaged Chrome; rebuilding the
release package and downstream recapture/dedup handling of photo-to-parent
identity remain unverified. Next: inspect the additional image's ownership,
then broaden fresh samples and validate downstream identity handling before
declaring replacement readiness. No default-mode change is authorized here.

### Comment-media correction and downstream identity audit (2026-10-02)

The extra 261 x 196 image was independently traced to an article labeled as a
comment/reply, with no post-action header. The primary baseline image has no
such comment article ancestor. Evidence receipts:
`61775c1d-e335-4181-99bc-df88c949b61f` (DOM ancestry) and
`998a178c-df02-43a2-a21e-a69c6c874ffe` (comment-label confirmation), under
ignored `build/authenticated-parity-*/report.json`.

Headless ownership boundary v5 now treats explicitly labeled comment/reply
articles as separate owners even when they contain images. It retains the
existing behavior for unlabeled media-presentation wrappers. The shared Bridge
adapter is unchanged. English/Indonesian comment/reply labels have regression
coverage; other unobserved locale markup remains outside this proof. All 47
worker tests pass.

The repeated integration pilot using the same fresh Browser reference passed
at a 13.25-minute gap: verified photo-to-parent identity, equal author, all 70
text characters, one image on each side and equal media host/path. Capture
took 4.0 seconds. This closes the additional-comment-image discrepancy for
this sample. Receipt:
`build/authenticated-parity-3da15be4-8f9a-47ba-b862-a2e225cb4fb0/report.json`.
Runtime restoration and healthy compatible Bridge were verified.

Read-only downstream audit found an integration gap: store `recapturedBlock`
matches only the job evidence key or native URL; the parent block has neither
the old photo evidence key nor its URL. `nativeIdentityRelation` classifies
different nonempty platform IDs as conflicts. Consequently the successful
worker capture is not proof that recapture updates an existing photo-backed
item or deduplicates it against its parent. No store matcher or persisted
identity was changed during this audit.

Next: introduce a narrowly validated photo-to-parent relation for headless
recapture and identity reconciliation, with mismatch/forgery/ambiguity tests.
Keep photo and parent IDs distinct and avoid merging by text similarity alone.
Full product journey, broader fresh samples and package validation remain open.

### Internal recapture and persisted parent identity (2026-10-02)

Checkpoint `cae5e19` commits photo-parent navigation and comment-media exclusion.
The internal owned headless completion path now has a separate store entrypoint
for accepting a photo-parent result. Public Bridge completion retains its
existing matcher; caller-supplied recovery relation markers are stripped before
persistence. Headless job routing, exact photo ID, native parent URL/platform ID,
saved author/text and recovered image evidence must corroborate the transition.
An item with missing media can use its saved exact photo URL and nonempty caption;
existing saved images, when present, must all be corroborated.

Successful recapture keeps the timeline item's evidence key and real parent
platform identity separate, updates its evidence override, and creates no second
timeline row. The store issues the persisted relation marker itself. Future
parent observations may reuse this saved key only through that persisted proof,
with matching native parent URL and author. Short captions are supported without
the generic text-fingerprint threshold. Ambiguous saved keys are not selected.
Later direct recapture preserves an already verified relation instead of
accepting a replacement relation supplied by the caller.

Fixture validation covers internal versus Bridge entrypoints, wrong photo IDs,
conflicting query IDs, forged coverage, wrong author/text/media/parent URL,
one-item recapture, subsequent key reuse and retention on direct refresh. These
tests use isolated test stores, not the running user's database. No live data
migration, installation or runtime restart was performed for this backend change.

Scope limit: generic feed observations cannot create a new photo-parent alias
from coverage alone. Reuse currently requires a relation persisted by internal
recapture. First-time feed reconciliation without recapture, full UI-to-store
headless validation and rebuilt package smoke remain open. Browser remains the
default. This step does not claim four-source replacement readiness.

### Pushed backend and rebuilt candidate validation (2026-10-02)

Commit `28e0b37` pushes internal recapture and persisted parent-key reuse to
`origin/main`; remote SHA matched. A new fixture explicitly tests a first
parent-feed encounter with identical long author/text and claimed photo-parent
coverage but no persisted relation. It retains the parent's own evidence key
and reports an identity conflict rather than guessing an alias. Focused photo
recapture/authority/first-encounter store tests pass. This is a fail-closed
boundary proof, not automatic first-feed relationship discovery.

The local installed-app candidate was rebuilt at
`AkuBrowser/build/headless-parent-28e0b37-20261002/AkuBrowser-0.9.0-windows-x64-installed-app`.
Builder result: 414 files, 588900042 bytes; Sidecar SHA-256
`d07ec18175fb651107ec4edde1f3cc76ecd6fbf603879684627608f44eac1ccd`.
The default external c2patool path was absent; the builder accepted the pinned
binary from the prior candidate with its normal provenance checks. No new tool
download or installation was needed. The candidate declares dirty local source
state (including untracked experiments/test work); it is not a clean release.

Packaged Node and Chromium 152.0.7977.54 passed the headless machine smoke on a
new isolated profile: both source targets rendered animation frames and shared
and retained the loopback fixture cookie. Capture, Chrome control, worker and
Facebook extraction/boundary/photo-evidence assets were hash-compared against
current source and were identical. The smoke imports the identical source
Chrome module; it does not claim an authenticated four-source product test.

No installed runtime/profile/configuration was changed. Remaining gates include
authenticated rebuilt-package capture, UI-to-store recapture, broader fresh
source coverage and first-time relationship discovery without saved recapture
proof. The successful package and boundary checks do not close these gates.

### Authenticated rebuilt worker and UI recapture transport (2026-10-02)

Authenticated tests now import capture/source assets from the rebuilt candidate,
not source overrides. The harness uses the registered logged-in Chrome
154.0.8037.93/profile; packaged Chromium 152 was tested separately on fixtures.
The latest Browser update's Facebook run failed `capture_empty` while X, IG and
LinkedIn completed. The most recent completed Facebook reference (16:19:33Z)
remained within the 30-minute window for this diagnostic.

The rebuilt worker returned `empty_unverified` at 16.10- and 18.37-minute gaps.
It reported authenticated UI, completed document, loaded verified photo media,
no login/challenge, but no verified parent binding. Metadata inspection found
two distinct story IDs/post IDs/URLs across `container_story` and
`creation_story`: the container has a 945-character message; creation has no
message and its post ID equals the photo ID. The current consistency rule
correctly declines this case. Do not call this a package parity pass or treat
the two different relation roles as interchangeable identities.

Private receipts: `06e8da41-4f28-419c-bbf2-2fec6d5a8de2` and
`84d99fa3-871f-4fa5-b5a7-d53fcbbf88cd` (packaged capture),
`baebca72-6884-416f-833c-1a543c46874a` (relation diagnosis), under ignored
`build/authenticated-parity-*/report.json`. Runtime restoration passed.

UI inspection exposed a separate integration gap: Recapture still gated on
Bridge and awaited extension messages. It now uses collection readiness and
the job's durable collector stamp. Internal headless/Quiet jobs poll a bounded
read-only `/api/media-recaptures/{id}` projection (ID/status/outcome/error only),
while Bridge jobs retain extension dispatch. Poll requests have individual
timeouts, total waiting is bounded, and foreground offers are suppressed in
headless. No automatic mode switch or foreground action was added.

Four Node tests pass, including execution of the actual UI recapture function
with Bridge unavailable, timeline refresh, unavailable/failure states, mismatch
and timeout handling. Store, engine and HTTP suites pass, including loopback
origin checks for the new endpoint. These are fixture/contract checks, not a
live click-through of the new UI: the UI changes are not in the previously
built candidate or installed runtime yet.

### Distinct photo and containing-post diagnosis (2026-10-02)

The reference item has zero text and reports `already_complete`; it is not
evidence of a truncated caption. The creation story has no verified message
string and its metadata URL returns to `/photo.php`. The container story points
to a native `/posts/` route. Selecting creation as a native post was rejected
before navigation by the diagnostic route guard; these attempts are not
capture failures or parity results.

Read-only headless navigation to the explicit container URL succeeded: exact
native identity, matching author, 942 extracted text characters and four media
items, including the reference image. The reference has one image and no text.
Thus replacing the photo item with the container would change its content scope.
This is a mechanism diagnostic at a 31.41-minute reference gap, outside the
fresh-parity window. It is not a fresh parity pass. Receipt:
`build/authenticated-parity-60ef9c21-5007-4b38-8611-4bfe9afc6bea/report.json`.
Worker exit, profile release, runtime restoration and compatible Bridge health
were verified. No production binding rule was relaxed. A regression fixture
keeps the two identities distinct for both absent and explicitly empty photo
messages, even when their owner matches.

### Photo-only missing-media recovery (2026-10-03 local)

Implemented a recapture-only photo evidence path. For an explicit Facebook photo
URL, round one, owned headless and `recapture_media`/`missing_media`, the worker
can return exactly one verified visible photo without navigating to the parent.
Requested and actual photo IDs, structured metadata ID, owner, trusted image URL
and loaded dimensions must agree. This result does not claim live author/body
evidence or admit a new feed post. The module is included in source provenance.

The internal store completion path corroborates the saved permalink/evidence
key, requested photo ID, returned page/block/proof, headless job ownership and
missing-media reason. It accepts only one image and an originally unavailable
item with no media. It preserves saved caption (including empty), author,
platform ID, permalink, relationships and evidence key. It creates no parent
alias and no new timeline row. Bridge submissions and mixed/mismatching evidence
are rejected. Existing image replacement, playback-error repair and first-feed
photo admission are outside this path.

Authenticated source-worker diagnostic receipt:
`build/authenticated-parity-d51a7d93-2369-4e80-a54c-463b488cdb1a/report.json`.
Result: verified photo proof, one block, one image, matching reference image host
and path, no album caption or parent relation. The reference was 40.83 minutes
old, so this is mechanism evidence, not a fresh parity pass. It used current
source capture/assets with the earlier package's Chrome launcher and registered
authenticated Chrome, not a newly rebuilt package. Runtime stop/restore,
worker exit, profile release and compatible Bridge restoration passed.

Store, engine and HTTP suites pass. Worker/UI Node tests cover actual capture
routing, wrong IDs/redirects/unsafe media, saved-content preservation, single
timeline-item completion, and rejection through the Bridge entrypoint.

### Combined candidate and remaining integration evidence (2026-10-03)

The combined candidate was rebuilt at
`AkuBrowser/build/headless-photo-recapture-20261003/AkuBrowser-0.9.0-windows-x64-installed-app`.
It contains the current worker, store and embedded UI changes (415 files,
588919707 bytes; Sidecar SHA-256
`8c055ae2247ad18b44327b25974bb8fece3f26b11688a92e9778639b51dc7085`).
This is a dirty-source local candidate, not an installed release.

Packaged Node/Chromium passed the isolated machine smoke: rendered frames and
shared/retained loopback cookie. The source Chrome controller used by that smoke
does not establish an authenticated product journey. Authenticated diagnostic
`bd0ddc5a-4f13-4415-9955-a9221cc6f597` imports worker/capture/assets from this new
package and returns one verified photo block without parent content. Its URL
host differs from the reference but its image path matches; reference age was
46.16 minutes. Runtime/profile/Bridge restoration passed. This remains a
mechanism diagnostic, outside fresh parity.

The packaged binary ran on a separate loopback port and fresh fixture database
with no app shell. Its embedded app and recapture transport match source. The
actual UI recapture function polled the real HTTP endpoint, read a persisted
completed job and refreshed timeline once. Foreign origins were rejected and
private payload/result fields excluded. Receipt:
`build/packaged-recapture-ui-smoke-20261003-v3/report.json`. Queue response and
worker completion were fixture inputs: this does not close the full journey.

Current-state correction: re-reading the reference photo block shows three
distinct images with zero text, not a single-image feed baseline. The one-image
photo recovery demonstrates an individual attachment mechanism only. It does
not prove full feed-media parity or complete recovery of a multi-image item.
Historical single-image claims above must not be used to close that gate.

Engine integration fixture now seeds a Facebook photo through normal
claim/observation acceptance, switches ownership to headless, queues a real
recapture and verifies Bridge cannot claim it. Headless claim/acceptance updates
the store, preserves author/caption/platform identity and leaves exactly one
timeline row. Focused test
`TestHeadlessPhotoMediaRecapturePreservesSavedFacebookItem` passed. Its capture
observation and process are synthetic, so it is not live worker/UI proof.
The HTTP regression
`TestMediaRecaptureStatusProjectsDurableStatesWithoutPrivateEvidence` also
passed for all four durable states and an exact four-field response projection.

Fresh baseline attempt `session_554df7a91e6c52d0ba3190309f54b14d` completed
partially: Facebook and X failed `quiet_capture_failed` with Quiet collector
unavailable at dispatch; Instagram/LinkedIn completed. Loopback and compatible
Bridge health remained healthy. No settings/mode change or runtime installation
was made to bypass this baseline failure. This attempt supplies no fresh X/FB
parity pair, and its failure must not be attributed to headless capture.

### Quiet readiness and authenticated recapture chain (2026-10-03)

Inspection identified a false-ready state: coordinator availability checked a
bound backend pointer/generation, while the Quiet worker could already be failed
or retired. `CaptureAvailability` is now an optional nonblocking capability;
Quiet clears its atomic readiness flag before failure/retirement cleanup.
Coordinator status and new-command selection exclude unavailable workers.
The existing Browser selection can then choose its existing Bridge route for
new work; already queued Quiet jobs retain their stamped owner and fail
explicitly. No mode switch, automatic retry or reassignment of queued work was
added. Legacy backends without this optional capability retain their contract.

Collection/Quiet, engine and HTTP suites pass, including the engine regression
`TestUnavailableQuietWorkerDoesNotOwnNewCommandsOrChangePinnedRoute` and photo
recapture integration. A race-detector run was unavailable in the current
CGO/GCC environment; the shared readiness flag is atomic and worker lifecycle
fields remain serialized by its existing operation channel. The rebuilt
candidate above predates this readiness fix; installed runtime is unchanged.

An authenticated integration harness now connects the actual UI recapture
function, real HTTP queue, engine owned-capture loop, packaged headless worker
and database persistence. Receipt:
`build/authenticated-parity-c9f45427-c055-4e39-9215-a7bca5a2cbb3/report.json`;
detail `build/recapture-live-latest.json`. It passed: headless collector stamp,
completed/recovered job, one saved image, preserved evidence key/platform ID/
permalink/author/caption, exactly one timeline row, and one UI timeline refresh.
Worker exit/profile release and healthy compatible Bridge restoration passed.

The harness seeds an unavailable item in an isolated database and uses fixture
permission/initial-owner state. It runs the current compiled source engine/HTTP
with the rebuilt candidate's actual worker and registered authenticated Chrome.
The UI function executes in a VM, so this proves the transport/worker/store chain
but not a rendered button click or full installed-app behavior. The target was
old (802.69 minutes), so this is not fresh parity or multi-image equivalence.
Startup debugging was first isolated on an empty profile; no production trust
or access checks were disabled to make the fixture run.

The readiness fix has now been rebuilt into a separate local candidate at
`AkuBrowser/build/headless-quiet-readiness-20261003/AkuBrowser-0.9.0-windows-x64-installed-app`:
415 files, 588920219 bytes; Sidecar SHA-256
`e982689df15c40b6f4238f19710210c21d3f1153e2f565b1d665f2343db0970c`.
The manifest declares dirty Sidecar inputs. This candidate has not been installed.
Rendered UI validation remains open.

The user authorized one temporary Adaptive Fidelity Update to obtain a fresh
Browser baseline, followed by restoration of Quiet. The scoped helper passed
syntax checking and a read-only dry run against the current Browser/Quiet
settings. It preserves the other settings during restoration and observes the
same Update session without restarting it. Live receipt and source-specific
outcomes must be inspected before this supplies any parity baseline.

Adaptive baseline session `session_b76e8c24557050fb7e47ad25325ca1e2` finished
partial. Quiet was restored and collection mode remained Browser. Instagram,
LinkedIn and X completed; Facebook failed `capture_empty`. Facebook diagnostics
showed two action-anchored candidates rejected for missing required identity;
this is a Browser/Bridge baseline failure, not a headless comparison outcome.
Receipt: `build/adaptive-baseline-5538ba18-1092-4cca-9404-4197ebd78921/report.json`.

The exact-session raw X baseline contains eight blocks from `aku-bridge`,
captured at `2026-10-03T05:55:20.276Z`. Authenticated headless feed diagnostic
`762a8ae8-110b-4083-89f7-a633b02365fa` ran 1.50 minutes later and captured three
native X IDs with no baseline overlap. The diagnostic completed and runtime,
profile release and healthy compatible Bridge restoration passed. Different
feed results provide no matched content/media parity evidence; the next X
check must capture the baseline URLs directly. Detail:
`build/fresh-x-pilot-20261003.json`. Facebook has no fresh usable baseline from
this session.

Same-URL X diagnostic `e392df65-f3b1-4477-96b9-a766f04b096a` captured two
distinct targets from that raw Browser session 3.96 minutes after capture.
Both native IDs were observed once. Media counts matched (one image and zero
media respectively), including the image host/path. Raw author/text equality
was not universal: the image post's text differed only by the observed link's
`twclid` query parameter, and the other Browser author included a relative-time
suffix absent from headless. Preserve those raw mismatches; this bounded check
does not close feed, video playback, pagination, or full-platform parity.
Runtime/profile/healthy compatible Bridge restoration passed. Detail:
`build/fresh-x-exact-20261003.json`.

Field-difference diagnostic `build/fresh-x-differences-20261003.json` confirms
equal prose with URL tokens separated, matching link origin/path with only
`twclid` present in the Browser query, and matching authors after separating the
observed relative-time label. The raw strings remain preserved. These two cases
support bounded equivalence under the approved harmless-formatting rule; they
do not prove URL navigation behavior or close broader X source acceptance.

Current authenticated Facebook feed diagnostics were also run against the
readiness candidate's actual worker. First receipt
`2a843c03-f8ab-42e7-b3be-34d203dea5d0` returned `empty_unverified`. The helper
was corrected to retain error diagnostics, then receipt
`112b7ba5-79bd-49b5-9730-09f5758e0796` captured one native item containing five
images. No production extractor change occurred between these runs; the new
success cannot be attributed to a collector fix. Quality remains `unverified`
and text expansion was skipped under `detect_only`. Both runs restored the
runtime/profile and healthy compatible Bridge. This demonstrates a current
multi-image acquisition, but with no usable paired Browser item it does not
close Facebook completeness, stability or parity. Detail:
`build/facebook-current-feed-20261003.json`.

Rendered Recapture harness diagnosis remains scoped to disposable UI/capture
profiles. Its sandboxed run failed Windows profile-owner inspection before
capture Chrome launch; running outside the sandbox preserved the ownership
check and initialized successfully. A separate cascading missing startup
metadata error is now rejected explicitly by the harness. No production trust
or ownership guard was relaxed.

The escalated isolated run rendered a visible enabled Recapture button on a
separate packaged UI Chrome profile. The subsequent diagnostic hit-tested that
button but observed no document click event and no recapture HTTP request; the
application handler was not entered. This currently points to headless UI
input/focus dispatch, not a queue/backend rejection. The local harness requires
a focused verification after its input correction. These receipts do not yet
close the rendered product interaction gate.

The focused UI-headless input correction (page focus and explicit mouse button
state) still produced no DOM click or HTTP request. This result leaves the
rendered interaction unverified; it is not a failed backend capture. The next
bounded check uses the actual served UI in Codex's interactive in-app browser
while collection remains headless. Auto-review rejected opening that visible
fixture tab because the existing foreground authorization covered only one
Adaptive Update. Explicit permission for the visible fixture/Recapture action
has been requested. No alternate UI action may bypass that rejection.

The user then explicitly authorized the visible in-app fixture and Recapture
click. The first fixture expired while approval was pending and restored the
runtime without a recapture job. The following run queued and recovered the
photo, but the helper closed immediately after durable completion and raced
the UI's final status read. This was corrected in the local helper by retaining
the fixture briefly for operator UI evidence; no production code changed.

Authenticated receipt `83ca4fe1-fe46-4f57-a635-ccff96daac21` and fixture directory
`build/recapture-iab-a8a12251-ea8d-4c3d-8739-a545f5b7a042` now prove the rendered
single-photo journey: the observed Recapture button was clicked through Codex's
in-app browser, the UI showed its in-progress state, an actual headless job
completed/recovered, and the UI refreshed to display the recovery notice and
loaded image. `ui-evidence.json` records one Timeline card and no remaining
Recapture button; `ui-recovered.jpg` captures the completed UI. Backend evidence
preserves the evidence key, platform ID, permalink, author and caption, with one
image and exactly one Timeline row. UI evidence is a separate operator artifact
in that same fixture directory; do not require it to be embedded in the worker's
already-written report.

The worker exited, the authenticated profile was released, and runtime/healthy
compatible Bridge restoration passed. This uses a seeded unavailable item and
fixture permission/initial-owner state, current compiled engine/HTTP UI plus
the candidate's actual worker and registered authenticated Chrome. Its source
reference was 853.27 minutes old. It closes the served rendered Recapture
transport/worker/persistence gap for one photo, not fresh parity, full album
recovery, installed-app handoff, or four-source/default acceptance.

Next: acquire a second fresh X/Facebook window and a working Facebook Browser
baseline for media parity,
including multi-image items. The installed runtime has not received these
changes. Full parity remains open.

### Second fresh acquisition window and X avatar regression (2026-10-03)

The user authorized exactly one additional Adaptive Fidelity Update and Quiet
restoration. Session `session_b3dc395ed94c44ba41ef8bd4e1d83f8f` completed all
active sources. The exact-session Browser/Bridge export contains eight X blocks
and one Facebook block; it does not reuse failed or older source observations.
The helper verified restoration to Browser/Quiet.

Authenticated diagnostic receipt `1adf4aef-5ebe-4e23-9ad3-4f7d52e097d7` compares
the actual new baseline URLs using the packaged worker and registered Chrome
154/profile. Detailed results are private under
`build/fresh-window2-exact-20261003.json`. Its outer harness uses an older
preflight fixture and intentionally reports `fresh_window2_complete`; those
outer fixture IDs/counts are not the comparison targets or failed captures.

- Facebook: one exact native ID, author, text and image host/path match within
  4.67 minutes. This is usable fresh single-image evidence, not full Facebook
  acceptance; only one of the two Browser windows produced a usable FB baseline.
- X: two exact native IDs match within 4.01 minutes. Text is equal and author
  differences are relative-time labels. One native video has the same poster and
  MP4 host/path as Browser, but headless additionally emits the author's 48x48
  `pbs.twimg.com/profile_images/` avatar as `video_poster`. Record that extra
  media attribution as a headless regression, not harmless count variance.

The X-only headless extractor now excludes that CDN profile-image namespace
before classifying attachments. It retains author/avatar metadata, native
video posters and real images, with no Bridge production collector change.
The new rendered-extractor VM regression test passes; all 52 worker tests pass.
This correction is newer than the packaged readiness candidate and does not
update the installed runtime. Live source verification and package refresh
remain separate evidence requirements.

The first source retry exited before init because the temporary helper resolved
its source root against the candidate working directory. Receipt
`62ebdc20-3dfa-4299-860b-ac0eb561afb0` verifies healthy runtime/profile/Bridge
restoration. The helper was corrected to an explicit source root; this is an
environment harness failure and supplies no source-quality result.

After that path correction, receipt `1b9668fe-e17b-45f6-be4b-2e86352478b7`
verifies both same X URLs with the current source worker and packaged Bridge
assets/registered authenticated Chrome. The actual gap is 7.53 minutes; both
native IDs and texts match, relative-author labels are the only author variance,
and media counts are now 1/1 and 0/0 with matching host/paths. The unwanted
avatar is absent. The video retains the same poster and MP4 as Browser. This
is live source correction evidence, not a rebuilt-package or player proof.
Detailed before/after results remain separately preserved in ignored build
artifacts. Worker shutdown, profile release and healthy compatible Bridge
restoration passed; final settings independently read Browser/Quiet.

### Rebuilt X filter candidate checkpoint (2026-10-03)

Canonical `scripts/build-windows-installed-app.ps1 -AllowDirty` built
`AkuBrowser/build/headless-x-avatar-fix-20261003/AkuBrowser-0.9.0-windows-x64-installed-app`.
The default c2patool workspace location was absent, so the builder reused the
previous local candidate's binary through its explicit `-C2paToolPath` option.
The official release-pin SHA-256 and version checks remained enabled and passed;
no tool was downloaded or installed. Build manifest, staged config/schema probe,
Chrome pin and payload checks passed: 415 files, 588920533 bytes, Chrome for
Testing 152.0.7977.54. Sidecar remains
`e982689df15c40b6f4238f19710210c21d3f1153e2f565b1d665f2343db0970c`.

The packaged and source `vendor/x-extract.js` SHA-256 both equal
`4412d41c1110cf4a3a1e3bd7dd9a712ef4bed8a81d6e7f342b16e7e43cf0f354`.
This packages the live-verified source correction, but is not new packaged
authenticated capture or player evidence. The manifest records Sidecar as dirty
at HEAD `28e0b37`; this is a local candidate, not a release. Existing runtime,
configuration and default mode were not changed. No commit/push/install occurred.

The user requested a cumulative 2-million-token ceiling. The original native
segment reached `budgetLimited` at 1,000,427 tokens; no tool could modify that
active cap. After the user continued, native readback returned no goal. A new
segment was therefore configured for the remaining 999,573 tokens, retaining
the same full objective and the prior checkpoint as a cumulative baseline.
New-segment counts exclude earlier work; aggregate worker coverage remains
partial. No counter reset, old-goal completion or cap modification was claimed.

Authenticated receipt `bad58f9e-0390-4fae-a87c-76d5e847cfe1` then ran the rebuilt
candidate's actual worker on the same second-window URLs. The private detailed
report `build/fresh-window2-packaged-20261003.json` proves the Facebook native
ID/author/text/single image within 15.34 minutes and two X native IDs/text/media
within 14.68 minutes. The corrected X video produces exactly one media item
with matching poster/MP4; the unrelated avatar is absent. Relative-time author
labels remain harmless recorded variance. Profile release and healthy runtime/
compatible Bridge restoration passed, with independent Browser/Quiet readback.
This closes the updated packaged extraction check for these three examples;
it does not prove player, multi-image, installed handoff or full source parity.

### Additional Facebook windows: photo media is separate from post parity

The user authorized at most two more Adaptive Updates, restoring Quiet after
each. Both completed and restoration passed:
`session_093bdd2988c8f1ed52ae707f2a44afa2` and
`session_ea0dc377f15444addcfb8090a2e67a2e`. Exact exports preserve raw Bridge
observations separately. Each has one Facebook feed item with the same identity,
one image, empty caption and a photo permalink; no multi-image or video case was
observed. Observation page routes are the feed, so this is not evidence that
the Browser acquisition ran on the photo detail page. These windows are not
additional independent content-type coverage.

Receipt `7a51fd88-008d-48f6-8f2a-7fa2bf1a16b0` attempts the first window's exact
photo URL within 2.06 minutes using ordinary post capture. It reports
`empty_unverified`: authenticated UI is present, no login/challenge is detected,
and photo media is verified, but post binding is unverified. Do not admit that
photo as a parent post or invent author/caption to make the comparison pass.
The Browser feed block and a photo-detail extraction have different evidence
scopes; this result alone cannot establish a feed acquisition regression.

Receipt `68cb014a-21f2-407a-8c55-aafdd6397b95` separates those scopes against the
latest baseline within 3.59 minutes. Its headless feed captures two native IDs
and one image, with no overlap with the single Browser baseline item. Feed
personalization remains an unverified comparison, not a matching-post failure.
The explicit exact-photo missing-media capture returns one image with the same
host/path as the Browser reference, with no invented author or caption. This
proves fresh photo media availability for the bounded recovery path, not general
post admission, album completeness, or Timeline persistence in this diagnostic.
Worker exit, profile release and healthy compatible Bridge restoration pass.

The two-Update foreground allowance is now exhausted. A targeted read-only
foreground sample-selection request (at most ten Facebook posts, then Browser/
headless comparison and Quiet restoration) was approved by the user's
"ya silahkan lanjutkan". The bounded discovery found the public Physics Girl
video described below. This does not extend the exhausted two-Update allowance.
Do not keep repeating unrelated feed Updates or claim missing content types
as passed.

A read-only Luna scout also reconciled the integrated handoff evidence:
`TestCollectionSettingsRenderedFixture` proves Settings/UI/API persistence with
fake capture processes; `TestBridgeHeadlessHandoffWindowsSmoke` proves real
Chrome/Bridge HWND lifetime and post-close auto-return, but uses a synthetic
reader page, direct coordinator mode request and fixture permissions. Neither
proves the combined actual source-authenticated Settings/reader/login journey.
The next integrated proof must use the normal Settings and reader action paths,
retain the same profile authentication, and verify a subsequent headless source
check. The canonical Windows smoke can be extended, but its isolated foreground
runtime swap is separate authorization from the completed Adaptive Updates.

### Settings boundary prepared for the Windows handoff smoke

`TestBridgeHeadlessHandoffWindowsSmoke` now requests Headless through the real
`PUT /api/settings` endpoint instead of calling the coordinator's request method
directly. It preserves the existing visibility, selects the two supported
sources, and requires the HTTP response to expose persisted Headless plus
effective Browser/pending before the explicit initial replacement. Additional
assertions require the persisted/requested selection to remain Headless while
the actual native-window guard holds Browser, and require settings to stay
unchanged after auto-return. Existing retirement ACK/ownership assertions remain.

The opt-in test compiles with the live environment variables absent. This
invocation supplies no live Chrome proof: the test is gated, so do not report
the new Settings integration as passed Windows acceptance yet. The reader
page, permission admission override and initial replacement remain fixture
boundaries; the real source-authenticated rendered Settings/reader journey is
still required. No installed executable or runtime changed for this test-only
preparation. Run the extended live smoke only with appropriate foreground and
runtime-swap authorization after the active source-validation work is idle.

### Authenticated Watch video renders, but post extraction remains unverified

The approved foreground discovery inspected fewer than ten feed posts and
selected the visible Physics Girl video labelled "2 days ago". Clicking that
post's timestamp exposed the native URL
`https://www.facebook.com/watch/?v=1639349817600268`. The primary Chrome tab is
URL-discovery evidence only, not the managed Browser/Bridge baseline. Its
visible playback, author and caption are recorded in ignored
`build/fb-video-discovery-20261003/discovery.json` and `foreground.jpg`.

The current packaged worker was then run against that exact URL with the
registered authenticated collection profile. Receipt
`authenticated-parity-15bb7e3c-00b0-4ba0-bcd4-6f06fa39879f` reports
`empty_unverified`, zero structural/eligible candidates, authenticated UI and
no login requirement or challenge. A second bounded diagnostic added the
missing DOM evidence; receipt
`authenticated-parity-a76e3a69-4b5f-4b78-8142-31bec7504d10` confirms the same
target rendered its Physics Girl caption and a playing 720x720 video:
`readyState=4`, `currentTime=24.263753`, duration `232.633333` seconds.
The video element has no DOM poster URL. Both receipts confirm explicit worker
shutdown, profile release and restoration of the healthy compatible Bridge.
Browser/Quiet selection was preserved.

This target therefore does not demonstrate a foreground-only rendering
restriction. The measured gap is Watch-page post discovery/admission: the
shared adapter discovers feed post containers, whereas this Watch page has
no eligible feed post container. Its comment articles and recommended videos
must not be promoted to the requested post. The DOM diagnostic is private
test evidence and does not admit an item or prove a usable media URL.

Before expanding headless behavior, verify whether legacy Bridge can collect
the same Watch target and keep Watch detail support distinct from feed parity.
Any headless-specific fallback must require exact target identity, corroborated
owner and isolated caption/video evidence; it must fail closed on comments,
recommendations, conflicting identity and unresolved playback URLs. This
sample does not close Facebook video parity, multi-image completeness or the
installed Settings/reader/auto-return gate. No shared Bridge collector was
changed by this diagnostic.

### Headless collection pauses playback while retaining media evidence

The user clarified that collection needs media URLs, not sustained playback.
After approval to continue, the owned headless Chrome path now installs an
early document/frame guard for native `play` and `playing` events. The guard
immediately pauses HTML media elements, including repeated site playback
attempts. It does not replace `play()`, strip media sources, block metadata,
change persistent browser settings, or affect borrowed Quiet/interactive
contexts. Ordinary Chrome autoplay flags alone do not cover muted autoplay.

`playback-policy.test.mjs` verifies repeated attempts, retained source and
metadata, and unchanged native playback methods. Its opt-in real Chrome test
uses generated local media and an isolated profile; muted video autoplay and
script retries remain paused with loaded metadata through two navigations.
Both tests pass with packaged Chrome 152. The complete worker suite passes
53 tests and skips only this opt-in real Chrome case, which passed separately.

Candidate `AkuBrowser/build/headless-paused-media-20261003/` was rebuilt with
the current worker; packaging checks pass (415 payload files). Its authenticated
same-target Facebook diagnostic is receipt
`authenticated-parity-98d2498b-d30b-4dbb-87e6-9b181979afca`, using the registered
Chrome/profile rather than downgrading the live profile to bundled Chrome.
`build/fb-video-discovery-20261003/headless-paused.json` records the Physics Girl
video at `currentTime=0`, `paused=true`, `readyState=4`, 720x720 and duration
232.633333 seconds after the full hydration wait. Caption and author still
render. The recommended video is also paused. Worker exit, profile release and
healthy compatible Bridge restoration pass; Browser/Quiet is retained.

Watch post discovery remains `empty_unverified` with zero candidates. This
change closes sustained incidental playback in the measured target, not Watch
post admission, extraction of a playable media URL, or video parity. No package
was installed and no shared Bridge collector was changed. The next media
validation must keep exact video/post ownership and resolve an admissible URL
without depending on playback; retain the same-target legacy baseline gate.

### Progress checkpoint for the approved commit/push (2026-10-03)

The user authorized committing and pushing this validated checkpoint to
`abangkis/AkuSidecar`, branch `main`. Scope includes exact photo-only missing
media recovery with retained saved identity/content, durable Recapture UI
transport and bounded status endpoint, Quiet backend availability/routing,
X avatar exclusion, headless playback pause policy, the prepared Settings API
handoff assertions, and this evidence ledger. Untracked `experiments/` and
ignored build/private authenticated evidence are excluded.

Pre-commit Go tests pass for `internal/store`, `internal/engine`,
`internal/httpapi`, `internal/collection` and `internal/collection/quiet`.
The four Recapture transport/UI tests pass. Current worker evidence remains
53 passed plus one gated Chrome test, separately passed in actual packaged
Chrome; the rebuilt candidate and authenticated paused Facebook diagnostic
are recorded above. The opt-in Windows handoff remains gated, not a newly
passed live acceptance test. `git diff --check` passes.

Acceptance status and execution order:

1. Photo-only Recapture's actual UI-to-headless-to-isolated-store path has
   passed; retain single-image/exact-photo scope and saved item identity.
2. X has bounded fresh same-URL text/image/video evidence, including the
   packaged avatar fix. Broader collection stability, continuation and mixed
   media coverage remain open, including live checks after playback policy.
3. Facebook has bounded fresh native-post single-image evidence and verified
   photo media recovery. Watch renders while paused, but Watch discovery and
   a usable exact-owned video URL are not proved. Obtain a same-profile legacy
   Browser/Bridge observation of the exact sampled target before deciding
   whether Watch support is a parity fix or additional surface support.
4. Validate Facebook video URL acquisition without sustained playback and
   fresh multi-image completeness, then repeat aligned X/Facebook collection
   windows. Separate shared adapter gaps from headless regressions; do not
   modify the shared production collector just to make a PoC pass.
5. Close the integrated rendered Settings, authenticated reader/login,
   interactive-window close, auto-return and subsequent headless collection
   journey. Current fixture/smoke proofs cover separate boundaries.
6. Begin IG/LinkedIn only after X/Facebook qualify. Browser remains default
   until all four sources pass. Commit/push does not install this candidate
   or change the default/runtime on the user's machine.

The cumulative task ceiling is 2,000,000 tokens. Last native readback remains
195,849 for the continuation segment plus the prior 1,000,427 checkpoint
(1,196,276 cumulative, partial coverage). Its status is still `blocked` after
the user resumed; the available tool cannot reactivate/reset that counter, so
this is a stale measurement, not complete accounting of subsequent work.

### Legacy Watch target contract checked before a live baseline attempt

The same-profile Browser baseline preflight passed after checkpoint `b06a512`:
healthy runtime/compatible Bridge, one registered Chrome profile owner,
Browser/Quiet and no active capture. Further inspection found that the unchanged
production Bridge's Facebook `nativePostPath` in `source-catalog.js` excludes
`/watch/`. Executing its exported `isNativePostUrl` on the exact observed URL
returns false. `service-worker.js` uses this check in `assertRecaptureTarget`,
including targeted `collect_visible` commands. The private proof is
`build/fb-video-discovery-20261003/bridge-target-contract.json` and records the
source-catalog SHA256. This is native-target contract evidence, not a live
Browser observation or full parity verdict.

The proposed foreground fixture was therefore stopped before launch; no
permissions, production DB or shared Bridge code changed. The unused new
wrapper was removed. Do not force readiness, silently enable Watch URLs in
Bridge, or substitute a guessed native URL merely to produce a baseline.
This target is not eligible for comparison through the current native-target
route. The video-URL acquisition investigation can continue read-only using
exact target metadata with playback paused; a supported permalink must be
observed/corroborated before it becomes a legacy comparison target. Feed-video
capture parity and Watch-detail support remain separate outstanding evidence.

### Exact-target delivery URLs discovered with playback paused

Two bounded metadata diagnostics used the current packaged playback guard and
the registered authenticated profile. Receipts
`authenticated-parity-add4a610-60cf-48c5-8fbe-6f882cee0682` and
`authenticated-parity-931956c6-1237-4225-b8e4-fd22faf84b3d` confirm profile
release and healthy compatible Bridge restoration. The target video remained
paused at zero with `readyState=4` and the same 720x720 dimensions/duration.

The read-only JSON walk was bounded to 8 MiB, 80,000 nodes and depth 32. Exact
ID `1639349817600268` records include typed `Video` fragments, a consistent
Physics Girl owner ID, and modern `videoDeliveryResponseResult` /
`progressive_urls` delivery branches. These branches expose two distinct
trusted HTTPS `fbcdn.net` progressive MP4 URL candidates. Signed URLs remain
only in ignored private evidence; no playback or media download was used to
validate them, and no production item was admitted.

The same exact-ID typed metadata exposes the native URL/permalink
`https://www.facebook.com/reel/1639349817600268/`. This is observed evidence,
not an invented Watch alias. The unchanged Bridge's exported `isNativePostUrl`
accepts this Reel form. Private evidence and scope are recorded in
`build/fb-video-discovery-20261003/target-delivery-metadata.json` and
`target-delivery-summary.json`. The next same-video comparison should use this
observed supported URL on both sides. Its rendering, Bridge admission,
headless admission and reusable URL quality are still unverified; the old
Watch failure is not a parity verdict for the Reel route.

### Observed Reel permalink renders but item discovery remains unverified

Receipt `authenticated-parity-94cf88bb-0921-4641-97d7-3ef6c202b3b2`
tested the observed Reel permalink using the same registered authenticated
profile and packaged playback guard. The page retained the exact video ID,
Physics Girl author and matching caption. The target video was visible,
720x720, metadata-ready, paused at zero. A second suggested video was also
present, so any future media admission must bind the exact target rather than
selecting the first available media URL.

Normal capture returned `empty_unverified`: zero structural and eligible
candidates, with no login requirement or challenge. This identifies a Reel
item-discovery boundary; it does not establish a content-rendering restriction
or Browser/Bridge parity failure. Accepting the URL in the legacy target
contract is not proof that its collector admits the item. Private diagnostic:
`build/fb-video-discovery-20261003/reel-target-delivery-metadata.json`.

The worker shut down explicitly, released the profile, and the original
runtime restored healthy with one profile owner and compatible healthy Bridge.
Next: obtain a normal legacy observation on this supported permalink, then
decide whether a bounded headless discovery adapter is needed for parity or
additional detail-surface support. Preserve exact video/owner/poster binding,
including conflicting suggested-video evidence, before promoting delivery
URLs. Fresh feed-video and multi-image parity remain open.

Budget readback for this checkpoint: active native segment 355,287/803,724
tokens, plus 1,196,276 measured before this segment, for 1,551,563 cumulative
measured tokens against the approved 2,000,000 ceiling. Coverage remains
partial; this does not erase unmeasured activity or change the saved default.

### Resolver-only limit comparison on the same paused Reel

Receipts `authenticated-parity-166470d5-14e4-45e4-9f93-d0e0a21df6fa`
and `authenticated-parity-98566158-40be-4243-81b5-1000e34a2462`
tested the unchanged packaged Facebook resolver on the exact target ID after
ordinary item discovery returned zero. This explicit diagnostic request is
not an admitted post or a full live Browser/Bridge baseline.

Both headless limits (12 scripts, 131072 per script) and the resolver's Bridge
default limits (32 scripts, 256000 per script) inspected zero matching scripts
and returned zero candidates. The exact-ID script at index 11 was 257635
characters, exceeding both per-script caps; further exact-ID scripts appeared
after the first 32. Script lengths are JavaScript string lengths, not measured
UTF-8 byte counts. Thus raising only headless limits to current Bridge defaults
would not solve this observed sample. This is evidence of a bounded structured
data selection gap in addition to the separate item-discovery gap.

The first limits diagnostic failed in its own script-envelope selector, was
corrected, and rerun once. All three receipts verify healthy restoration and
compatible Bridge. Existing Bridge Facebook adapter/resolver tests pass 15/15.
Private sanitized evidence: `build/fb-video-discovery-20261003/reel-resolver-limits-summary.json`.
No production limits, source permissions or collector admission changed.
Next investigation should reuse these measured envelopes, preserving exact
ID/owner/poster and suggested-video isolation, rather than broadly increasing
limits or mistaking this diagnostic for feed parity.

### Updated Settings API and Windows handoff smoke passed

The staged paused-media candidate passed the actual opt-in
`TestBridgeHeadlessHandoffWindowsSmoke` in 18.45 seconds through the canonical
stop/test/restore wrapper. Receipt:
`build/bridge-handoff-09a1b592-e4b2-4c0e-bb83-6c8dd53cffcc/receipt.json`.
The wrapper verifies the original runtime restored and the test passed.

The test now exercised the real Settings PUT boundary: headless persisted,
visibility preserved, requested/effective pending state exposed. Actual Bridge
bootstrap/close ACK and natural process drain passed. An open disposable
interactive HWND retained Browser generation 3, then closing that window
allowed headless generation 4 without changing the saved selection. No extra
blank fixture tabs were observed.

This uses a disposable profile and a static local reader with fixture-only
source permission setup. It is not authenticated Facebook/X reader/login
acceptance, rendered Settings UI proof, or subsequent social collection proof.
Those integrated user-journey gates remain open; do not broaden this result to
claim them complete. No install, production settings or default changed.

### Packaged X target regression after playback guard passed

Receipt `authenticated-parity-535123c3-6d7d-45d6-b3bf-adb70e239b38`
used the packaged worker, registered authenticated profile and the previously
recorded target `x:status:2105265191986598158`. Capture succeeded, matched one
copy of the requested ID and returned its own video with a playback URL. A
separate reply was captured with zero media, keeping those IDs distinct.
The observation retains `headless_dom_observation` / `no_production_admission`
limitations. This is a current same-target regression result, not a fresh
aligned feed window or full parity claim based on the old saved baseline.
The original runtime restored healthy with one profile owner and compatible
Bridge. X video URL extraction still works with the packaged pause policy;
broader fresh collection and production journey gates remain open.

### Native target baseline fixture stopped at the production dispatch boundary

A bounded read-only fixture investigation made no helper or test changes and
launched nothing. The normal `/api/updates` request accepts an intent and builds
a feed catch-up command; it does not expose an arbitrary target URL. The target
route is Timeline media Recapture, where the store derives the permalink from
real saved evidence and enforces the media-recovery reason. Its Bridge dispatch
comes from the product UI. A source-catalog accepted URL alone cannot substitute
for that evidence, actual source permissions or registered readiness.

Do not seed synthetic Timeline evidence or inject extension/UI messages to
manufacture this parity baseline. Use real Browser observations and supported
product actions. The user approved one additional Adaptive Fidelity Update
after the previous bounded Update permissions were exhausted; the existing
helper passed its read-only preflight before this approval. This single Update
uses current active sources and must restore Quiet. Qualification analysis
remains limited to X/Facebook; no new IG/LinkedIn qualification is implied.

### Additional fresh acquisition window and bounded headless comparisons

The one approved Update completed as
`session_629befadde319e395243b5213881389c`, restored Quiet, and retained Browser.
Its exact raw observations were exported without fallback: X 9 unique blocks
(including one video), Facebook 1 photo block with 4000 characters of caption
and one image. Both source runs completed through `aku-bridge`.

Receipt `authenticated-parity-c5ccd614-4d54-41c2-a929-96d34ac807ff`
then captured fresh selected URLs through the packaged headless worker.
The X video `2105897298610037233` matched ID, normalized text (145 characters)
and media host/path sets. Author headers differ only by the separately measured
feed timestamp suffix; exact author strings are not equal. Facebook photo
`1101023269520351` returned verified photo-media evidence but unverified parent
post binding, so ordinary item capture remained `empty_unverified`. This does
not establish full item parity or a content-unavailable error.

Receipt `authenticated-parity-41561fc2-e3e6-49f8-9e60-b8dae3f3f362`
captured Home Feed with one bounded scroll: one distinct post, three distinct
images repeated in two snapshots. Its post differed from the Browser baseline,
so album completeness remains unpaired. Detect-only policy skipped caption
expansion. Receipt `authenticated-parity-4c13ec1b-5cfa-4458-959d-ae4b5b6d994d`
used normal content-expansion policy on a newly loaded feed and returned zero
blocks after candidate rejection for missing identity. This changed feed cannot
prove expansion caused the failure.

A subsequent instrumented normal-policy feed capture,
`authenticated-parity-e1ad0c5d-2486-4799-a861-1479bd400c05`, admitted video
`1868485030846148`, expanded its caption to 748 characters, and observed its
loaded poster. Stream URL resolution remained unresolved: zero traversed nodes
and zero resolver candidates. It is genuine headless feed-video discovery, not
usable video URL proof or legacy parity. All completed receipts verify healthy
runtime/Bridge restoration. One earlier feed attempt was refused by inbox
preflight before interruption; it was retried only after active-session state
was verified clear. No additional foreground Update was started.

Private evidence lives under `build/baseline-session_629befadde319e395243b5213881389c/`.
The outer stop/test/restore wrapper still carries its old preflight fixture;
the diagnostic reports preserve the actual new session, target IDs and times.
Never relabel the wrapper's old target summary as this fresh comparison.

The operator fixture investigation corrected its initial dispatch conclusion:
a test run can use real Store.StartRun and normal Bridge background polling.
The product UI ping/heartbeat/configure path provides real source readiness and
permissions; no arbitrary-target public API or synthetic Timeline row is
required for an isolated operator test. Prepare that bounded fixture without
injected UI messages or fabricated permissions, then validate it before launch.

### New accounting segment explicitly authorized

After the old native budget ended, the user explicitly requested accounting
from zero with a new 1,000,000-token cap. The host then reported no existing
goal; creation succeeded with active status, tokenBudget 1000000 and tokensUsed
0 at creation. This is a new accounting segment, not a reset of implementation
or evidence. Prior measured usage (1,196,276 plus 809,438 = 2,005,714, partial)
remains historical and is not deducted from the new segment. Saved budget
defaults were not changed. Delegate coverage remains unverified.

The first resumed resolver diagnostic was refused by preflight because actual
session `session_7b4fb1c4c6940b2fde24ed794d5196d9` was running. It launched no
worker and did not stop the runtime. Do not cancel or restart that session to
make room for QA; revalidate its terminal state before profile handoff.

### Shared headless/hidden-Quiet worker script selection correction

The resumed exact-ID video diagnostic found a small matching script at index
35. Current headless selection inspects only the first 12 scripts. A diagnostic
48-script envelope returned the exact video ID and a playback URL, while its
poster did not match visible DOM, so no item admission is justified by that
result. Correct only the headless request's script-count cap to 48, retaining
131072 per-script, 524288 aggregate, 6000-node and depth-24 bounds. Preserve
exact candidate ID and DOM poster matching; no shared Bridge collector change
or poster fallback is included. This module is also used by the borrowed
hidden-Quiet backend; the change is not exclusive to owned headless Chrome.
The legacy AkuBridge collector remains unchanged. Validate delayed valid evidence, foreign IDs,
and evidence beyond the count cap before accepting this change.

Validation: structured-media tests passed 10/10; the worker suite passed 54
tests with one opt-in real-Chrome playback test skipped (55 total, zero failures).
No package rebuild or authenticated 48-script-only admission proof is claimed.

The diagnostic receipt `authenticated-parity-d72bfd26-f439-4def-97a5-3108805fc106`
used the actual discovered feed video `1868485030846148` on its Watch route.
The original 12-script envelope traversed zero nodes. The broader diagnostic
envelope returned one exact-ID playback candidate, but its poster did not match
the visible DOM poster. It also raised byte/node/depth bounds, so this is not
proof that the production count-only correction resolves this target. Playback
remained paused at time zero; runtime and real Bridge readiness were restored.
Keep the mismatching candidate unadmitted until ownership evidence is adequate.

Session `session_7b4fb1c4c6940b2fde24ed794d5196d9` subsequently ended partial,
with both X and Facebook failing `quiet_capture_failed`; it is not a usable
Browser baseline. No Update was initiated to replace it.

Review of the new native Reel fixture found that Quiet plus
`foregroundAuthorized=false` cannot establish a foreground baseline. Correct
the fixture to an explicitly authorized Adaptive capture, retain private raw
observations for paired comparison, and keep production DB/settings untouched.
Compile and filesystem dry-run evidence do not authorize its live launch.

Readonly failure inspection identified the dev-runtime prerequisite gap:
`runtime/dev/headless-worker/node.pin.json` is absent. The subsequent generic
Quiet-unavailable errors come from a retired worker and do not establish a
social-content failure. The dev builder currently stages the reader broker but
omits the adjacent worker required by the executable. Add the existing official
pin-checked AkuBrowser worker staging helper to the dev build. Validate staging
in an isolated build directory first; do not replace the live runtime or restart
it as part of this build-path correction.

The isolated staging run passed at
`AkuBrowser/build/dev-worker-prerequisite-20261003/headless-worker` with 16
source files and official pinned Node 24.16.0; the helper verified distribution,
binary and license hashes. PowerShell parsing of the modified dev builder and
`git diff --check` passed. The live `runtime/dev` directory was not staged or
rebuilt, and no registration, settings or runtime process was changed.

Candidate dev builds stage `headless-worker.next`, preserving the active
worker directory. The restart helper checks the candidate prerequisite before
interruption, promotes worker assets after stop, restores the previous directory
if that move fails, and retains the old directory for diagnosis/rollback.
Its PowerShell syntax passed; live restart/promotion is still unverified.
`scripts/test-dev-worker-promotion.ps1` also exercised the actual production
promotion block in isolated directories: successful promotion retained old
assets, and an intentionally missing candidate restored the old directory.
No Supervisor, browser, binary or profile was involved in this check.

The corrected native-target fixture now uses the unchanged Bridge policy's
foreground path: `recapture_media`, `adaptive_fidelity`, and explicit foreground
authorization. It retains raw observations privately and a sanitized summary,
waits up to 90 seconds for genuine source readiness, and requires both runtime
stop and foreground opt-ins. Compile, syntax and filesystem dry-run passed;
root reviewed the revised policy/receipt path. One live Recapture approval was
requested separately; no run is authorized until that answer arrives.

Built candidate `AkuBrowser/build/headless-script-envelope-20261003/` from
Sidecar 9aafed4 with the current dirty source, Browser 036d839, Bridge 8dd4d6d.
Build passed (415 files, 588921372 bytes), retaining Sidecar executable hash
e982689df15c40b6f4238f19710210c21d3f1153e2f565b1d665f2343db0970c while staging
the revised external worker sources. This is an uninstalled candidate; bundled
Chrome 152 must never open the registered authenticated Chrome 154 profile.
The installed-app builder verifier passed for the same candidate tuple and
confirmed the 415-file payload, production Bridge identity and Chrome version.
The packaged structured-media source was inspected and contains the intended
48/131072/524288/6000/depth-24 envelope.

Prepared `build/facebook-feed-video-production-envelope-worker.mjs` to derive
the request directly from that packaged module, reject unexpected bounds, and
omit the broad metadata traversal and extended-limit probe. Its syntax passed.
The authorized headless stop/test/restore probe is now running against this
package; report its receipt and restoration outcome before making any result
claim. Its target-only diagnostic scope is not fresh feed parity.

That run completed as `authenticated-parity-ae38b6ac-5bc5-42f4-baa9-90321c5ebbd3`:
the exact production envelope inspected one 38552-character script, traversed
142 nodes and returned one exact-ID video with playback URL. Thus the count-only
correction reaches this evidence without larger byte/node/depth limits. The
poster still differs from both visible video posters; candidate admission stays
blocked. Both loaded videos remained paused at time zero. Normal Watch-target
capture failed discovery, so this does not establish a captured/admitted post.
The wrapper completed and recorded restored=true, healthy=true, compatible
healthy Bridge with registered Chrome/profile ownership verified.

Preparation for the paired Reel baseline found a comparison-only route gap:
the shared headless URL canonicalizer supports `/reel/<id>/`, but the parity
helper's native identity parser omits it. Extend that parser and its tests to
the same exact native ID contract. Retain explicit media-Recapture baseline
scope and fullParityVerified=false; do not label this as normal feed parity.
The comparison tests passed 14/14. Added a native-Bridge baseline projection
that requires actual Bridge transport, matching observed page/row identity and
capture time; it never fills missing row fields from the target URL. Empty or
neighboring evidence yields zero eligible targets, not an invented baseline.
The foreground wrapper now saves this private projection after the raw result.
Combined comparison/projection tests passed 17/17; wrapper syntax passed.

The user approved one foreground native-target Recapture, and that run was
consumed as `facebook-reel-bridge-baseline/run-032a99d6-59e2-4c96-99a6-2ed362e14203`.
Chrome 154.0.8037.93 and genuine Facebook Bridge readiness passed. The queued
command failed before observation with `visible_recovery_required`, so this
receipt contains no usable media baseline. Fixture cleanup also reported
`CloseForRetry` unsupported scoped host retirement. The wrapper subsequently
verified the original service healthy, one exact registered profile owner and
compatible ready Facebook Bridge (`restored=true`). That restoration does not
erase the fixture's scoped-cleanup failure or prove capture succeeded.

Investigate the genuine foreground/lease authorization path and supported
fixture-only cleanup wiring. Do not manufacture lease ACKs/readiness, change
shared production Bridge behavior, or run another foreground attempt under
the consumed one-run approval. Fix and validate the fixture before proposing
a further live test.

Accounting limitation after the user's resume: native `get_goal` still reports
blocked and 326381/1000000, unchanged during the approved live test. Available
goal tools expose no resume transition and cannot replace an unfinished goal.
Treat that count as the last measured cutoff with partial coverage; work after
resume is currently unmeasured by the native counter. Preserve the requested
one-million cap and historical usage rather than claiming zero/reset or raising
the cap. No completed-goal claim is justified.

Source review confirms the independent cleanup cause: minimized launch marks
the Window as a capture host, but the fixture never binds `SetCaptureHandoff`;
`CloseForRetry` therefore correctly refuses unsafe retirement. For the capture
failure, only the wrapped code survived: cause/details were not exported before
the isolated DB was cleaned up. Preserve genuine failed-run error metadata in a
private receipt before cleanup, and wire the real authenticated close-host
transport. Do not attribute `visible_recovery_required` to authorization or
Facebook surface behavior without its underlying error evidence.

Also preserve the production profile-slot contract: main resolves
`appshell.ResolveProfileDirectory` and passes `--profile-directory` explicitly.
The fixture currently supplies only UserDataDir; add the canonical resolved
slot to the launch and private metadata. Same user-data path alone is weaker
than verified same profile-slot selection. This gap is not yet a proven cause
of the wrapped capture failure.

Fixture-only cleanup correction selected after source review: this test opens
the ordinary product-root UI, not a static split capture host, and the wrapper
requires the registered profile to be fully drained before test launch. Use
the ordinary owned foreground UI lifecycle (`StartMinimized=false`) so its
supported `CloseForRetry` waits for owned-process cleanup. Do not tag that UI as
a hidden capture host, fabricate a close-host ACK, or change the production
retirement guard. Any further live approval must explicitly include the owned
visible test UI plus its one managed Recapture target and runtime restoration.

Root completed this bounded fixture correction after the investigation worker
was interrupted: explicit canonical profile-slot launch, ordinary owned UI
lifecycle, and private failed-run metadata export before DB cleanup. Gofmt,
wrapper syntax, filesystem-only dry-run and HTTP package compilation passed;
the compile command ran zero live tests. Normal owned-process drain remains a
live verification requirement, not a claim from dry-run. No second foreground
run has been issued and the previous one-run approval is consumed.

The explicitly approved retry was consumed as
`facebook-reel-bridge-baseline/run-a1140cdf-4cae-4482-b794-bd3f9bcf7687`.
It failed before Chrome launch (0.03 seconds in test), and the wrapper verified
runtime restoration. Root's previous fixture correction missed a Launch
contract: PrivateCDP requires StartMinimized=true. Correct the ordinary owned
UI fixture to use no private CDP; use canonical executable discovery/version
inspection instead, since its only CDP call was Browser.getVersion. Keep the
production private-CDP/minimized-window restriction intact. Preserve launch
failure metadata privately so early precondition errors are not discarded.

That correction is now applied: private CDP removed from ordinary UI launch,
version 154.x checked through appshell.Discover's Windows executable-resource
probe, early launch error saved privately, and production Launch restrictions
unchanged. Gofmt, HTTP-package compile (zero live tests), filesystem dry-run and
diff check passed. Another live capture has not been issued.

The newly approved no-CDP live run completed as
`facebook-reel-bridge-baseline/run-9ca5d122-7767-4726-a009-0e9a9fa85a3c`.
Registered executable version 154.0.8037.93 and real Facebook Bridge readiness
passed; ordinary owned browser cleanup no longer reported an error. The
wrapper verified restored=true, with healthy service/profile owner/Bridge.
The exact target command still failed before observation. Private error export
now proves causeCode=source_readiness_failed, readiness.state=page_shell, zero
selector/structural/semantic/action candidates, no feed root, complete document,
visual=true and loading=false. The service-worker path shows the authorized
foreground call occurs before target readiness preparation. Its generic error
text still says Quiet, although actual payload is authorized Adaptive Recapture.

This is native Bridge same-target readiness failure, not usable post/media
baseline evidence. Alongside headless discovery failure on the same target, it
supports a shared Reel discovery coverage gap; it does not prove media absent,
login failure, all-Facebook failure, or headless-only regression. Record this
target's unsupported comparison scope and return qualification work to recent
capturable Feed posts. Avoid another unchanged-target foreground retry or
relaxing admission/readiness solely to manufacture a baseline.

The user approved one further Adaptive Update. Session
`session_4b8992906336b466f0f712b68a44e369` completed, and the helper verified
Quiet restored with collectionMode=browser. Exact raw acquisitions exported:
X six blocks, one image, observed 14:15:32Z; Facebook one block, one image,
observed 14:14:51Z, both drivers aku-bridge. The Facebook direct anchor is a
photo route, not verified parent-post permalink; preserve that distinction.

Prepared a new private diagnostic from this session, selecting the X image and
one text target plus the directly observed Facebook photo URL. The 30-minute
freshness gate is enforced per capture. This is same-target media/body testing,
not simultaneous feed coverage. The outer stop/test/restore wrapper retains
its old preflight fixture; use the private session-specific report for actual
comparison IDs and times, never the outer fixture's case labels.

Headless receipt `authenticated-parity-c1f8e30d-7fa5-4d8c-ab7d-4434fc092ce7`
captured one X image target and the Facebook photo target within seven minutes
of Browser acquisition; both succeeded. The second selected X text row was
not requested by the outer wrapper, so mark it untested. X text matched exactly;
author differed only by feed `· 5h`, and the same PNG CDN asset appeared as
`.png` versus `?format=png`. Preserve raw differences while validating the
narrow author/asset representations in the comparison helper.

Facebook returned the native pfbid parent with identical author, 105-character
caption and image host/path. Crucially, coverage.photoParentResolution is
verified for exact photo ID 10164630943077347 and the returned native parent,
with provenance structured_photo_parent_and_matching_native_post. Source
review confirms this marker is emitted after structured binding plus matching
native-post DOM checks; this is stronger than content similarity. Extend the
comparison helper to report this explicit relationship without merging photo
and parent identities or inferring it for unproven cases. Keep full parity
unproven and capture-quality limitations visible.

Fresh-target comparison validation completed: 18/18 focused Node tests passed,
including rejected author handles/display names, conflicting image formats,
spoofed CDN hosts, absent photo-parent proof, wrong native bindings and multiple
conflicting parents. The helper preserves raw author and URL differences;
only the narrowly verified X display-time/PNG-format representations are
normalized. Other image URLs retain exact equality in the additional asset
comparison; host/path equality remains a separate diagnostic.

The combined private report confirms the first X image target has exact
normalized text (37 characters), URL-bound author identity and matching PNG
asset/format, with different raw URLs. Facebook has exact normalized text
(102 characters), exact author and matching image host/path, with different
signed URLs. Earlier 38/105 figures counted raw whitespace; these normalized
counts do not imply a text regression. Photo and native parent IDs remain
separate. Neither signed-URL equality nor overall production quality is proven.

A second headless-only stop/test/restore receipt,
`authenticated-parity-28a8ee9b-f4ec-4aad-b82e-6aa82431d3f5`, captured the
remaining X text target at 14:38:55Z, within 30 minutes of acquisition.
Its exact native ID and normalized 164-character text matched, URL-bound
author identity matched, and both sides observed zero media. The diagnostic
also returned surrounding rows; only the selected native target qualifies
for this comparison. The outer preflight fixture labels are not target evidence.
Both headless receipts verified restoration, healthy runtime/compatible Bridge
and one exact profile owner; the second also verified the registered Chrome
executable. The combined report remains bounded sequential target evidence,
with fullParityVerified=false and production admission unverified.

Remaining qualification gates: fresh Facebook multi-image/video comparison,
actual production admission/Recapture for supported recent targets, authenticated
Settings-reader-login-auto-return journey, and live dev-worker prerequisite
promotion. Instagram/LinkedIn and default migration remain subsequent gates.
The approved single foreground Update is consumed; no additional foreground
collection was performed for the second X headless test.

The next approved single Adaptive Update completed as
`session_b907b90c39264916712362639d810c6a` at 14:43:01Z with Quiet restored and
collectionMode=browser. Raw aku-bridge acquisition yielded seven X blocks
(three images) and one Facebook photo block (one image); no Facebook video or
multi-image baseline was obtained. Do not count that missing content-type
sample as failure or acceptance, and do not repeat foreground Updates without
new approval. Browser Facebook coverage was bounded: two viewport snapshots,
one scroll performed of two requested, stop=no_movement, one unique block.
This limited yield does not describe the user's whole feed.

Receipt `authenticated-parity-bcf20dd4-9f43-4726-9881-eb4e0f4e0afe` compared
fresh targets within three minutes. X quote post 2106324463054626846 matched
native identity, URL-bound author, normalized 340-character text and both image
assets/formats. Raw media URLs still differ. The second selected X text target
was not requested and is untested in this window. Facebook photo
10164631460962347 failed with photo_parent_unverified; the first photo's success
does not generalize to every fresh photo. Runtime and compatible Bridge were
restored healthy, with one registered executable/profile owner.

Added privacy-safe photo-parent corroboration error diagnostics in capture.mjs:
route equality plus bounded candidate/identity/author/text/image match counts,
without content, IDs or URLs. No admission check or timeout changed. Focused
navigation tests passed 3/3; full worker suite passed 54 with one opt-in real
Chrome playback test skipped. Candidate package still has the earlier capture
module; the subsequent diagnostic imports the local source module explicitly,
with packaged launch/assets. It is not verification of a rebuilt package.

The first source-diagnostic helper attempt exited before capture because its
relative import resolved under the package working directory; receipt
`authenticated-parity-93e71f2e-9c56-4e69-9fb8-a0b314e40066` verifies restoration.
After the causal absolute-import correction, receipt
`authenticated-parity-d249d318-7068-44e7-80ff-fc887a36e231` reproduced the photo
failure at 14:47:49Z. Diagnostics prove routeMatches=true and zero post/native
identity candidates after the bounded parent hydration wait. This is parent
post discovery failure, not mismatching caption/author/image, and does not by
itself prove Facebook returned a native content-unavailable notice.

Receipt `authenticated-parity-39b89f22-0791-4799-a663-3920c2083c7e` then tested
the existing media-only missing_media Recapture path for the same photo at
14:49:04Z. It succeeded with exact photo metadata and visible-image ownership,
facebook:photo:10164631460962347, one image and the same image host/path as
Browser. It did not navigate to or admit the unavailable-to-extractor parent.
This establishes recoverable media, not full post/text parity or a fresh Store
merge. Existing media-only Store rules retain saved body and identity; do not
promote photo identity into a post or enable a blind full-collection fallback.
Both completed diagnostic receipts verify healthy runtime, compatible Bridge,
one profile owner and registered executable after restoration.

Current classification: X two-image target is equivalent within this bounded
window; the new Facebook parent-target capture has a reproducible discovery
gap, with successful media-only recovery. Facebook feed replacement and
video/multi-image parity remain unverified. Next useful evidence is acquisition
of the same recent Facebook item on the headless feed plus actual media-only
Store admission, preserving body/identity and diagnosing discovery separately.
Avoid interpreting repeated generic Updates as guaranteed video sampling.

Receipt `authenticated-parity-477df82c-2213-4ffe-8df0-cb0330b544e7` searched
the authenticated headless Facebook feed with two bounded scrolls at 14:51:45Z.
It returned two observations of one different native pfbid post and one image
per observation. ID, author, text and image paths did not match the Browser
photo target. Feed order/yield differences remain unverified parity, not a
proven source regression. The final frontier had no anchors, so continuation
was not exercised. Healthy runtime/compatible Bridge and selected-profile
ownership were restored; no foreground collection was performed.

Added opt-in `TestPhotoMediaLiveEvidencePreservesSavedBlock` to replay the real
Browser photo baseline and successful headless media-only observation into an
isolated Store. The fixture deliberately removes the saved image to simulate
missing-media recovery; it does not edit production data. The actual owned
headless job claim/completion path recovered the captured image and preserved
every non-media field via deep comparison, with exactly one Timeline item.
The test passed using session_b907b90c39264916712362639d810c6a's evidence.
Default tests skip without explicit evidence-file environment variables. No
network or browser operation occurs in this replay, and this is not a real
installed-app UI click or proof the production item was missing its image.

Next foreground acquisition should be targeted toward a known Facebook video
or multi-image surface rather than another generic Update with the same short
feed. Prepare a concrete read-only fixture before requesting that scoped
approval. Installed-app authenticated Settings/reader/auto-return remains open;
no candidate installation, default change, commit or push occurred in this step.

### 2026-10-13: generic reader-priority exclusive fallback, local only

Approved scope: automatic batch pause, preserve user reader windows and resume
after the last confirmed user close; no real authentication or production
integration. Implemented a generic injected-adapter execution controller separate
from auth strategies. Missing cookie/startup/ownership qualification selects
sticky exclusive execution. Reader requests fence old leases synchronously;
drain/stop precedes reader opening. Interrupted and unstarted jobs remain in the
in-memory fixture queue. Fresh session/account verification gates resume.

Validation at 15:03 WIB: 19 unit tests and 30 checks in Chrome 154.0.8037.98 passed.
Downgrade preserved the same two reader windows/process, paused only the owned
collector, and resumed retained work after the final user-close simulation.
No duplicate publication; account change and logout denied restart. Partial and
timed-out collector starts have tracked cleanup and explicit pending status.
The first browser trial exposed fixture close acknowledgment preceding target
disappearance; bounded readback fixed the harness before the final passing run.

All fixture processes and profiles were removed, independently verified. No
acceptance archive, real-profile operation or production restart was performed.
Capability flags remain synthetic inputs. The retained bootstrap auth window is
excluded from reader inventory, so production profile-lock handoff is not proven.
Production control adapters, reader-close event wiring and durable queued work
remain future integration tasks requiring a separately scoped implementation.

### 2026-10-13: limited Sidecar synthetic integration, default disabled

Approved scope: Sidecar integration with local fixture/synthetic login, no real
authentication or default enablement. The Go Coordinator now has optional fixture
hooks, bound only by an `auth_session_fixture` build. Engine admission closes for
reader requests, the actual collector/reasoning drains, and a SQLite pause marker
preserves unstarted commands/source runs before the session lease is released.
Claims honor that flag transactionally. Existing Manager replacement preserves
reader ownership until explicit user-close/natural exit and rejects failed
cleanup. Fresh synthetic expected-account checks gate resume; never-claimed
queued headless commands are rebound to the new Engine epoch/generation.

Validation: 19 fixture leaf cases passed (8 Engine, 8 Store, 3 HTTP), covering
actual collector drain/next-source resume, persistent SQLite restart, stale and
duplicate results, cancellation, unknown inventory, failed owner cleanup,
synthetic cookie login/logout and account mismatch. Existing default capture and
reader selections passed across five packages. An ordinary Sidecar binary built
successfully; file selection excludes fixture binders. No production startup,
installation, profile/auth change or acceptance archive was performed.

Current limits: Go browser/process adapters are fake; physical Chrome profile
lock handoff and full OS reader-broker opening are not established. The existing
HTTP close endpoint and actual Engine reader borrow are exercised. In-flight
commands drain, rather than being cancelled and replayed; only unstarted
headless commands are resumable. Media recapture and non-headless pending routes
are rejected. The next bounded validation can replace these process adapters
with owned fresh Chrome fixture processes, before requesting any real auth test.
Reproduction uses `scripts/test-auth-session-sidecar.ps1`; `-VerifyDefault` adds
default regressions and a disposable compile check, without running Sidecar.

### 2026-10-13: owned Chrome Sidecar fixture adapter, locally validated

Approved scope: replace the synthetic process/capture boundary in an opt-in
Sidecar fixture with owned Chrome processes, a freshly created project-local
profile and loopback invented-account authentication. Do not connect to existing
browsers, profiles or debugging endpoints. Keep the ordinary build and production
startup disabled for this path. No real authentication, installation, user runtime
operation, commit or push is authorized by this implementation request.

Acceptance must exercise the real Go Coordinator/Manager/Engine/SQLite path and
prove collector drain before reader handoff, release of the owned process tree
before profile reuse, a single synthetic login across sequential owners, all
remaining reader windows (including bootstrap) retaining ownership, final user
close/natural exit, durable Engine/SQLite restart, cleanup failure and session
change/logout blocking resume. Unknown inventory or release evidence must fail
closed. Do not claim Windows foreground activation, full OS broker opening,
concurrent session reuse, media recapture or real-site authentication from these
fixture results.

Implemented a fixture-tagged Windows process adapter and narrow Node/private
CDP-pipe bridge. The bridge joins a Job Object before Chrome launch. Launched
Chrome PIDs must be job members, and profile reuse requires complete membership
to return to bridge-only. Bootstrap is the original Chrome-created target,
navigated to the loopback fixture and counted with all remaining windows.
Final-window close waits boundedly for root exit without treating pipe loss as
release. Before-launch synthetic authority and after-launch actual browser
proof must match account/revision before queued claims are reopened.

Validation: `scripts/test-auth-session-sidecar.ps1 -VerifyChrome -VerifyDefault`
exited 0 on Chrome 154.0.8037.98, Node 24.16.0 and Go 1.25.13 windows/amd64.
Seven Chrome leaf cases passed: smoke, active capture/handoff/multiple windows
and durable Engine/SQLite replacement, injected cleanup rejection, unknown
inventory, logout, account change, and browser-cookie loss. Resumed capture
executes Chrome HTTP against the invented source and stale/duplicate evidence
is rejected. The 19 synthetic leaf cases, default selections in five packages
and ordinary binary build passed. The unchanged standalone fallback scenarios
passed 30 Chrome checks after the shared launcher update.

All registered fixture jobs were verified empty before disposable output
removal; independent process inspection found zero matching Chrome/Node
processes and the project QA output parent is empty. No acceptance archive,
commit, push, installation or user runtime operation was performed. Engine/Store
replacement preserves the existing Manager/bridge/reader; a full production
binary restart, Windows foreground, OS broker, production DOM extraction and
real-site authentication remain unproven. Cleanup fault injection is a local
test of conservative ownership retention, not an observed real-site failure.

### 2026-10-13: synthetic Chrome OS reader-broker/foreground fixture (validated with fresh physical intent)

Approved next step: exercise the native reader request/broker/Windows activation
path with an owned fresh Chrome profile and invented loopback login. Fixture
windows may intentionally become foreground during the explicit test. Do not
register native messaging hosts, install/reload extensions in existing profiles,
use production pipe/port ownership, or change authentication/runtime users.
Ordinary production URL, helper-parent/image/job, ticket, HWND/PID/property and
foreground authorization must not be relaxed. Any isolated fixture entry points
must be absent from ordinary builds and preserve default broker behavior.

Acceptance: an actual explicit fixture UI intent launches the actual helper as
its direct child; the Windows broker authenticates the connection, prepares the
actual Engine-owned Chrome reader and binds the exact window, exchanges a fresh
one-use ticket, activates it and checks actual OS foreground/visibility state.
Browser-session proof must still match the synthetic account with no automatic
second login. All reader/bootstrap windows retain ownership and batch pause,
and final close resumes only after verified owned-tree release. Negative cases
must reject wrong/expired/replayed binding and changed foreground; existing
Chrome session-change regressions retain their separate scope.
Use disposable project-local outputs, fresh pipe names and bounded cleanup;
never stop user processes to make a fixture bind or test pass.
No real-site authentication, installation, production enablement, commit/push
or full production binary restart is part of this next implementation scope.

Validation: `scripts/test-auth-session-sidecar.ps1 -VerifyBroker -BrokerTestRegex
'^TestBrokerFixtureOSReaderHandoff$' -VerifyDefault` exited 0. Cold activation was
honestly denied for `ui_foreground_changed` (Applied/Readback false). After
retained-reader/paused-queue proof, a physical native Retry explicit reader button
launched a fresh helper/request/ticket. The accepted path was
`warm_retained_owner_fresh_physical_intent`, with actual Applied/Readback true and
independent exact HWND/PID, visible/not-minimized checks. One login remained;
reader/bootstrap windows held pause until final close, then natural root and
whole-Job release preceded resumed capture (three launches/release proofs).

Actual helper/pipe negatives passed for indirect parent, wrong image, changed
foreground before a new request, wrong HWND/PID/property/value and expiry.
Native binding replay was rejected; consumed ticket replay on a fresh exchange
passed a separate protocol regression. Tagged broker contracts, ordinary broker/
appshell regressions, 19 synthetic cases, default five-package selection and
ordinary build passed. No automatic intent replay, input injection, foreground
grant or deadline extension was added. Cold first-request activation, installed
extension/host integration and changes after ticket claim remain unproven.
The existing seven real-Chrome leaf cases also passed after the cleanup-marker
change. Independent process inspection found zero remaining fixture processes.

### 2026-10-13: cold first-request fixture activation (validated locally)

The owner authorized commit/push of the validated OS fixture delta, then the
proposed next step: resolve cold first-request activation within the isolated
Chrome fixture. Commit `f141dc6` is verified on origin/main. The previous warm
physical retry result remains valid and distinct from cold acceptance.

Acceptance requires the first fresh explicit fixture intent and helper to reach
actual exact-reader Windows foreground/readback while collector drain and reader
ownership keep batch admission paused. Preserve one synthetic login, bootstrap
inventory, final-window/whole-Job release and verified queue resume. Diagnose
Chrome preparation and foreground transitions before choosing the smallest
fixture change; do not weaken actual broker identity, ticket, binding, focus or
expiry checks. No input injection, foreground grants, extended deadlines or
automatic native-intent replay may make the cold test pass. A warm retry cannot
satisfy the new cold acceptance gate.

The proposed isolated cold preset matches production native-reader preparation:
a normal initial window reused for the first reader, instead of the old fixture's
second minimized window. A real Open explicit reader button starts the first
helper before preparation. An independent ownership window may be added after
the first acknowledgment to preserve multi-window coverage without changing the
cold focus transition. The existing broker's exact-window-already-foreground
success remains valid; distinguish Readback success from an Applied focus write.
This is a causal hypothesis to validate, not a production activation claim.

The first coordinated cold attempt reached no reader request: the owner reported
the fixture window/button was not visible, and the physical-click gate timed out.
That result does not evaluate native-reader startup. Correct only the owned cold
UI presentation: one no-activation topmost placement on the current monitor work
area, with native window/button visibility and bounds readback before waiting.
Remove that owned topmost state on the physical click before launching the helper.
No other window is modified and foreground is not repeatedly restored. Warm
presentation remains unchanged. Coordinate one new live attempt after these
visibility checks pass.

The owner subsequently confirmed that the corrected window was visible but they
waited for the chat instruction to click; that announcement arrived too late.
Use the owned UI itself as the start signal: keep the button disabled during
preparation, then show a cold-only instruction to click once when Open explicit
reader becomes enabled, without waiting for chat. This changes coordination
only; the native request begins on the physical click and retains its original
preparation/activation lifetimes. No new foreground or desktop operation is
needed for this observed timing gap.

Validation: the exact `-VerifyBroker -BrokerTestRegex
'^TestBrokerFixtureOSColdFirstRequest$' -VerifyDefault` helper exited 0. The first
physical Open request accepted `cold_actual_success` with Applied false and
Readback true, exact HWND/PID visible and not minimized; no retry was permitted.
The normal initial reader was already foreground and the broker verified it.
Cold UI startup was unfocused without an explicit startup foreground call; its
temporary topmost presentation was removed before helper launch.

One invented login persisted. Closing the original reader/bootstrap retained the
independent window, owner and paused queue. Final close/natural root exit and
whole-Job release preceded resumed capture (three launches/release proofs).
Five wrong/expired binding cases, changed foreground before a new request and
native binding replay rejection passed. Parent/image negatives remain covered
by the preceding warm OS case. Tagged contracts, 19 synthetic cases, ordinary
broker/appshell regressions, default five-package selection and ordinary build
passed. Seven existing Chrome leaf cases and 30 standalone fallback checks
passed on the current launcher; aggregate owned-job cleanup removed test output.

The cold fixture gate is complete; installed extension/host integration, full
production restart, changes after ticket claim and real-source authentication
remain outside this result. No broker guard/lifetime, authentication, user runtime
or production setting changed. This validation checkpoint preceded commit/push;
the owner subsequently authorized commit/push of the nine-file cold delta on
2026-10-13. The preceding approved fixture commit `f141dc6` was already pushed.

Use only new project-local profiles, invented loopback sessions and privately
owned processes/pipes. No real-source authentication, installation, registration
or runtime operation is authorized in this phase. Commit/push was separately
authorized after validation, as recorded above.
Coordinate any required physical fixture click with the owner before the live
test. Record exact accepted path, negative checks and cleanup evidence afterward.

### 2026-10-13: full fixture process restart review and tests (validated locally; reader closure confirmed)

After cold fixture commit `cf8ea50`, the owner authorized review and testing of
full Sidecar fixture process shutdown/restart. This phase uses only a fresh
project-local Chrome profile, invented loopback login, disposable fixture
database and explicitly owned child processes. No existing authentication,
runtime, registration, installation, production setting or commit/push is in
scope. The previous Engine/SQLite replacement result remains distinct: it reused
the same Manager, bridge and live browser owner.

Review actual process/Job lifetime before choosing the smallest test harness.
Require distinct OS process identities and newly constructed Engine/Manager/
bridge state across restart; record graceful-exit and abrupt-termination reader
window fate honestly. Do not retain the old Chrome Job handle in a controller to
manufacture reader survival. A separate controller containment job may bound
cleanup and prove the old tree empty before a successor uses the owned profile.
An existing profile may be reopened only as the same freshly owned fixture
profile after release/identity checks, never via a generic existing-profile flag.

Verify persisted queue/run identities, pause/claim safety, synthetic account and
browser proof without a second automatic login, fresh epoch/generation and
rejection of stale/duplicate results. Unknown ownership/release/session evidence
must keep recovery closed. State clearly whether the executable is production
`cmd/akusidecar` or a tagged fixture worker; a test worker is not production
startup proof. If preservation across process death needs a new owner/keeper
architecture, report the gap and proposed contract before expanding implementation.
No foreground activation or physical click is required for this lifecycle phase.

Reviewed test contract: use a clearly named, fixture-tagged worker executable
that composes real Engine/Store/Manager/Coordinator and Chrome bridge from scratch
for each OS PID. The controller keeps only synthetic external authority and a
separate containment job. Observe graceful shutdown and abrupt termination of
the verified owned worker. The current inner kill-on-close Job is expected to
close reader windows; this is a preservation gap to measure, not a keeper change
to make the test appear successful. After old-tree/window release, issue a
private one-use reopen grant bound to this controller's exact freshly created
run/profile and process identity. Recovered commands must pass the real fixture
authority/browser gates before stamp rebinding and pause release. Isolate epoch
rejection by changing only the epoch of an otherwise valid pending payload;
check duplicate completion separately. Manager generations are local and may
restart at one; the new Engine epoch distinguishes process instances.

Final validation: `scripts/test-auth-session-sidecar.ps1 -VerifyProcessRestart
-VerifyDefault` exited 0, lifecycle 5.03 seconds. The dedicated command is
`cmd/auth-session-process-fixture`, not production `cmd/akusidecar`. Graceful
workers changed PID 36420 to 31056; abrupt workers 37408 to 22236. Both observed
old root exit, complete old containment-tree release and destroyed native
reader/bootstrap windows before successor launch. `readerPreserved=false` and
`innerJobDuplicated=false`: full-process window preservation was not established.
The subsequent lifetime decision below accepts closure instead of introducing
a keeper to preserve those windows.

New components reopened the same owned profile/SQLite with unchanged run IDs,
account/revision, one login and two collections. An old-epoch-only mutation of
an otherwise valid payload and duplicate current-command completion were each
denied. Local generation restarted at one. Seven bad grant fields and persistent
one-use replay were rejected. Missing external authority retained SQLite pause
and collection count one even while the browser stayed authenticated; restored
invented authority and explicit recheck used real binder/browser hooks to verify,
rebind never-claimed commands and release pause.

Nineteen synthetic cases, tagged contracts, default five-package regressions and
ordinary build passed. Current seven Chrome cases and 30 standalone fallback
checks passed. Aggregate cleanup removed output; independent inspection found
zero fixture processes and both QA parents have zero run directories. No real
runtime, authentication, installation, registration, commit or push occurred.
Production startup/extension/native-host flow and post-claim races remain outside
this result. The subsequent owner-lifetime review and decision are recorded below.

### 2026-10-13: owner remains a child of Sidecar (approved scope)

After reviewing an independent reader-owner/reconnect proposal, the owner required
that child processes must not outlive their parent and selected ownership beneath
Sidecar, rather than beneath AkuBrowser or an independent fixture controller.
Normal handoff retains reader windows while Sidecar lives. Full Sidecar exit or
crash closes owned reader/bootstrap windows and the complete browser tree;
restart restores durable queued work, not the old windows. No standalone keeper,
detach-to-survive path, automatic reader intent replay or foreground restoration
is part of this design.

The authorized continuation updates the design and fixture documentation, reviews
actual hierarchy/normal/crash cleanup, and compares existing restart evidence
with this contract. Only a concrete verification gap justifies added fixture
testing. Baseline `f17ca37` already demonstrates full worker replacement with old
trees/windows released and no duplicated inner Job handle. The outer controller
Job may clean up a failed test, but must not mask a failed parent-death assertion
or preserve browser lifetime on the worker's behalf.

Recover only after full old-tree release and scoped one-use authorization for the
same profile created fresh in that test. The replacement must pass synthetic
authority plus actual browser account/revision checks before existing hooks can
rebind never-claimed queued work and clear pause. Fresh Engine epochs reject old
results; local Manager generation may restart at one. Claimed, completed or
cancelled work is not converted into new pending work. Unknown cleanup/session
evidence keeps admission closed, without an automatic login.

This continuation uses only synthetic fixture state and project-owned processes.
No real authentication, user runtime, installation, registration, commit or push
is authorized. Production startup and installed host lifecycle remain unproven.

Source review confirms the full-worker tests check release before any fallback
controller force-cleanup. The added Node-crash case kept the Go parent alive and
revealed Manager Ready/Done remaining unsettled after actual Chrome/window exit.
A first correction exposed a second release-order issue: empty Job accounting
preceded the Chrome root handle's signal. The tagged bridge now waits for Node
exit, exact owned Job cleanup and pinned Chrome root signals before failed-owner
notification. Late registration after EOF is rejected; pinned handles must belong
to the exact Job. The test requires root/tree/recorded-window release before Done
failure and denial of new Manager leases, without login, capture or relaunch.

Graceful and abrupt process restart now each pin the old Chrome root before stop
and wait for its signal before issuing the scoped reopen grant. Final canonical
`-VerifyChrome -VerifyProcessRestart` exited 0: eight Chrome cases in 17.027 seconds,
process restart in 4.99 seconds. Graceful worker PID 37208 to 38780 (old Chrome
32300); abrupt worker 26776 to 36584 (old Chrome 52780). Both retain same owned
profile/SQLite/account/revision/IDs, one login, two collections, fresh epoch/local
generation one, stale/duplicate rejection, unavailable-authority pause and grant
negative/replay checks. Nineteen synthetic cases and tagged broker contracts also
passed. Ordinary/default and standalone-30 evidence is reused on unchanged inputs.
Independent read-only inspection found zero matching fixture peers and zero run
directories. Validation of three tagged Go files and three documents preceded the
owner's subsequent commit/push authorization on 2026-10-13.

At this checkpoint, startup death before Node Job assignment was not verified.
Chrome launch is gated until assignment/private RPC, but the initialized-owner
test did not establish Node lifetime during abrupt Go startup death. The next
authorized gate below addresses that fixture boundary. Production startup,
authentication and runtime activation remain outside this phase.

### 2026-10-13: startup parent death before Node Job assignment (authorized fixture gate)

The six-file child-Sidecar delta was committed/pushed as `168cc5d` after explicit
owner authorization. The owner then approved actual fixture worker death during
startup before Node joins the inner Chrome Job. Pause deterministically after
Node ready and before assignment, retaining the existing private startup/identity
guards. Prove the observed Node is unassigned to that inner Job, then terminate
only the verified Go root. Require pinned Go/Node handle exit and empty outer
containment before deferred fallback cleanup. A live-parent pipe-close test or
random timing is not full OS-parent-death evidence.

No Chrome/window/login/capture may occur before assignment. Unknown release must
block profile reuse; no independent keeper or parent-survival path is permitted.
Use only a fresh project QA run, synthetic authority and owned processes. A narrow
fixture correction is allowed only for a demonstrated failure. The initial
implementation scope did not authorize commit/push; the owner separately approved
publishing the validated seven-file delta afterward. Real authentication, user runtime,
installation, registration and production startup remain outside scope.

First measured narrow startup run passed (0.12 seconds): actual Go PID 34884,
Node PID 37312, canonical Node image/creation/direct-parent proof, false inner Job
membership/zero members and exact outer Go+Node peers. Only the Go root was
terminated; both pinned root handles signalled and outer containment emptied
before fallback while its controller Job stayed retained. No Chrome/windows,
profile/SQLite, login/capture or reopen grant occurred. Node exited naturally in
this pre-Chrome fixture state, so no lifetime correction was needed. The bounded
result does not cover production startup or arbitrary instruction-level deaths;
the final regression and cleanup readback follows below.

Final validation: `scripts/test-auth-session-sidecar.ps1 -VerifyChrome
-VerifyProcessRestart -VerifyDefault` exited 0. Startup passed in 0.12 seconds
(Go 40320, Node 19572), Chrome eight cases in 17.164 seconds, full OS restart in
5.10 seconds (graceful 47876 to 52424; abrupt 3252 to 17200). Startup again proved
unassigned Node/exact outer peers, both pinned roots signalled and outer empty
before fallback, with no Chrome/windows/profile/SQLite/login/capture/reopen grant.
Nineteen synthetic cases, tagged broker contracts, five-package default regressions
and ordinary build passed. Existing browser/session, epoch, duplicate, malformed
grant and replay checks passed; standalone JavaScript evidence remains unchanged.
Independent audits found zero fixture peers and zero run directories. Validation
of four fixture/helper files and three documents preceded the owner's subsequent
commit/push authorization on 2026-10-13.

The previous ready-before-assignment fixture uncertainty is now measured. Earlier
pre-ready intervals, production startup, real-source authentication and installed
host activation remain outside this result. No lifetime mechanism was changed.

### 2026-10-13: before-ready parent death and stalled handshake (authorized fixture gate)

Checkpoint `112f2df` was committed/pushed with explicit owner authorization. The
owner approved the next bounded tests: kill the actual Sidecar fixture worker
before Node sends ready, and leave Go alive with a stalled Node handshake until
the existing eight-second timeout fails. Use a deterministic private fixture
barrier in the actual Node bootstrap, available only to authenticated fresh
fixture startup. No ordinary endpoint or production configuration is introduced.

Verify actual process identity/direct parent, pinned handles and known missing
inner Job membership. The pre-death outer tree must be exactly Go+Node. Only Go
may be terminated in the death case; Node and containment must release before
fallback. The timeout case must identify an actual timeout at the original
deadline and verify child/tree cleanup before acceptance. No Chrome/windows,
profile/SQLite, login/capture or reopen grant may appear in either case.

Add a fixture correction only if the new test demonstrates failure. Reuse prior
evidence while its inputs stay unchanged; rerun the relevant startup/Chrome/
default checks for changed boundaries. No real authentication, user runtime,
foreground activation, installation or registration is authorized. Commit/push
was outside implementation scope and separately approved after validation below.

First narrow evidence: pre-ready parent death passed in 0.12 seconds; handshake
timeout returned at 8021 ms with NodeWaitAtReturn=WAIT_TIMEOUT while Go remained
alive. The test rejected later parent teardown as a substitute for cleanup at
error return. The tagged startup cleanup had waited on stdout/closed before the
sole `cmd.Wait()` completed. A separate completion channel now records that real
wait and startup cleanup waits for it; unknown wait is failure. The original
eight-second deadline is unchanged.

Corrected narrow tests passed: pre-ready death 0.16 seconds (Go 3252, Node 26004),
timeout 8.07 seconds (Go 1440, Node 6508). Timeout elapsed 8042 ms, ready false,
pinned Node already signalled while Go stayed alive and outer containment was
exactly Go-only. No Chrome/windows/profile/SQLite/login/capture/reopen grant was
created. Final regression and cleanup results follow below.

Final canonical `-VerifyChrome -VerifyProcessRestart -VerifyDefault` exited 0:
Chrome eight cases 17.522 seconds, process suite 13.477 seconds (full restart
5.16; Node-ready startup 0.11; pre-ready death 0.12; timeout 8.06). Final pre-ready
Go 51904 / Node 8172 released both root handles and outer containment before
fallback. Final timeout Go 12908 / Node 24600 reported 8026 ms, ready false,
pinned Node signalled at return with Go still alive and outer-only-Go, without
browser/window/profile/SQLite/login/capture or reopen work.

Nineteen synthetic cases, tagged broker contracts, five-package defaults and
ordinary build passed. Existing browser/session/epoch/duplicate/grant negatives
passed. Shared launcher/standalone inputs are unchanged; reuse their prior
30-check evidence. Independent audits found zero fixture peers and zero run
directories. Validation of three tagged Go files, one fixture driver and three
documents preceded the owner's subsequent commit/push authorization on 2026-10-13.
Authentication, runtime, production startup/host activation
and foreground operations were untouched. Earlier instruction-level startup
intervals before the barrier marker remain outside this measurement.

### 2026-10-13: main dev pilot milestone and ordinary launcher gate (authorized)

The owner approved updating the plan toward a main-dev pilot after `dca33be`.
Planning estimate: one to three focused working days, conditional rather than a
promised release date. Acceptance is divided into bounded gates:

- **DEV-1:** verify and close ordinary launcher parent-first lifetime using actual
  `appshell.Launch`, a fresh QA run/profile and no-UI synthetic root/child processes.
- **DEV-2:** explicit development-only integration of reader priority, safe drain,
  durable pause/never-claimed resume and verified source account/browser session.
  Production defaults stay disabled; fixture binding is not silently enabled.
- **DEV-3:** integrated synthetic pilot covering active batch/reader, bootstrap and
  multiple windows/final close, restart, cleanup failure, session change, stale/
  duplicate results and cancellation. Unsupported media/non-headless work must
  remain blocked or receive separate coverage before broader enablement.

Implement DEV-1 first. Source-only review identified an ungated headed Chrome
Start-before-Job-assignment interval; private-CDP attach failure explicitly
quarantines pipes because descendants are unverified. That is a source-visible
gap, not evidence of a measured production leak. A tagged/private fixture barrier
must expose the real launcher interval. Verify actual parent/root/child identities,
pinned handles and Job memberships, kill only Go, and assess root/child release
before outer fallback. No UI, Chrome or authentication is needed for this first
test. A failed assertion may justify a bounded ordinary-launcher lifetime fix.

Preserve private CDP handle inheritance, arguments, real waits and fail-closed
cleanup; a merely suspended but unassigned process is not a sufficient fix.
Rerun relevant ordinary regressions, Chrome/process fixtures and build for any
shared source change. Keep owner beneath Sidecar and remove no existing work.

First measured DEV-1 baseline failed: only Go 7352 exited; synthetic root 27548
and child 31276 returned `WAIT_TIMEOUT` (258), and both remained in the outer
controller Job before fallback. The private per-window Job was empty, with
verified actual lineage/image/creation identities and pinned handles. No UI,
login or capture occurred. The bounded correction must cover both parent death
before assignment and per-tree cleanup while the parent remains alive.

These gates prepare source for a pilot; they do not authorize main-dev runtime
activation, actual authentication tests, installation, registration, commit or
push. Record each gate's evidence and remaining work instead of treating all
fixtures as proof that the feature is active in a user's instance.

### 2026-10-14: DEV-1 ordinary launcher lifetime completed in source/fixture

Shared Windows `Launch` and `StartOwnedCommand` establish a noninherited
process-lifetime Job before spawn and use suspended creation, verified per-tree
assignment and pinned startup-thread resume. This covers an unassigned root on
Go death and prevents descendants from being created before inner ownership.
Per-tree close never closes the Go lifetime handle. Existing `exec.Cmd`, caller
attributes, private CDP pipes and actual terminal waits are retained; startup
failure cleanup has a bounded wait and conservative unverified reporting.

Final canonical `-VerifyDefault -VerifyChrome -VerifyProcessRestart` exited zero:
Chrome 16.354 seconds (7 top-level / 8 leaf cases); process 21.265 seconds
(7 top-level / 9 leaf cases). Four new leaf cases prove pre-assignment only-Go
death, rejected startup terminal release while Go lives, resumed actual launcher/
owned-worker descendant membership, and isolated tree closure followed by Go
death. Every parent-death acceptance precedes outer fallback cleanup. Nineteen
synthetic cases, broker contracts, default regressions and ordinary build passed.

Appshell/headless/capture checks, Linux appshell compilation and ordinary real
private-CDP smoke also passed. The latter used checksum-pinned existing CfT
152.0.7977.54, a fresh profile and minimized loopback page (0.47 seconds), proving
roundtrip/exact target closure/root exit/Job drain/pipe-release order. The earlier
Node-only Chrome smoke failed once at initial launch with `fixture_chrome_closed`;
its cause is unidentified, and the final suite passed. No flake repair is claimed.

Independent inspection found zero scoped fixture peers and zero QA run/CDP
profile directories. Ignored QA transcripts retain the baseline and final proof;
15 source/test/document files are uncommitted. No real authentication, user
runtime, foreground operation, installation, registration, commit or push occurred.
Clean-machine/installed-main parity is unmeasured. Proceed next to DEV-2 explicit
development priority/pause/verified-resume binding, then DEV-3 integrated synthetic
pilot acceptance; no reader feature has been activated by DEV-1.

### 2026-10-14: DEV-1 committed/pushed, DEV-2 source integration authorized

The owner authorized commit/push and continuation after the DEV-1 reviewable
result. Commit `7740deb` contains all 15 validated files; local HEAD and remote
`origin/main` both read back `7740deb565c1ffd1099d40db4005339215bbec5b`.
No payload code changed during commit/push, so the existing acceptance evidence
remains applicable. DEV-2 now proceeds at source/synthetic scope with explicit
development opt-in and a defined session verifier; Bridge readiness alone is
insufficient. Real authentication and user runtime remain excluded. DEV-2 will
be left reviewable, without a new commit/push until separately authorized.

DEV-2 implementation contract: `auth_session_dev` plus explicit dev opt-in;
the working synthetic main-entry runner additionally requires fixture adapters
and a private verified fresh QA grant. Ordinary builds/non-dev/missing providers
reject before state/runtime side effects. The runner must invoke the new strict
development binding, share actual Engine/SQLite/Coordinator/Chrome orchestration,
and distinguish synthetic source/profile/account/revision/current-owner evidence
from real authentication. Unsupported media/non-headless admission remains closed.
Ordinary UI/native-broker acceptance remains DEV-3.

### 2026-10-14: DEV-2 completed at source/synthetic scope; DEV-3 remains

Actual `cmd/akusidecar` now dispatches explicit dev synthetic integration before
ordinary startup. Windows dual tags `auth_session_dev auth_session_fixture`,
`--dev --dev-session-reuse=synthetic-fixture` and a private fresh-QA grant from
the verified actual test-controller image/creation identity are required. Three
build variants and five early CLI rejections proved defaults, non-dev, missing/
unsupported providers and missing grants cannot mutate ordinary state.

New development capability checks source/profile/account/revision, physical
profile identity, current owner generation/PID/driver and Engine epoch; browser
proof is tied to the actual queried process. Fixture wrappers remain distinct.
Reader requests drain capture/related reasoning, transactional pause fences
claims, restart restamps never-claimed work, and paused cancel does not revive
it. Unsupported media/passive-media/Browser admission and frozen Browser/
Facebook source plans are rejected before resume. No real-source verifier exists.

`scripts/test-auth-session-sidecar.ps1 -VerifyDevelopment -VerifyDefault
-VerifyChrome -VerifyProcessRestart` exited zero: dev 13.220 seconds, Chrome
16.632 seconds (8 leaf cases), process 21.439 seconds (9 leaf cases), synthetic,
config/main and default five-package regressions/build. Final development-only
frozen-plan changes passed `-VerifyDevelopment` again, exit zero, 12.293 seconds,
including actual-main graceful/abrupt restart 4.67 seconds. Shared/default inputs
were unchanged after the full gate.

Physical main restarts proved old windows/Chrome roots/trees released before
fallback, durable SQLite/profile reuse, fresh epoch, one synthetic login,
stale/duplicate denial and fresh-authority admission. Invalid evidence/startup,
drain, mismatch latch, restart, paused cancellation and frozen-plan tests passed.
Initial faulty test predicates were corrected without weakening the invariants;
exact commands/failed and final runs are indexed in ignored project QA evidence.
Independent inspection found zero scoped peers and zero disposable run dirs;
diff check passed. All 27 DEV-2 files remain uncommitted after pushed `7740deb`.

DEV-3 must prove actual ordinary UI/native-broker entry and acceptance with
synthetic authority. Current dispatch bypasses ordinary main startup and covers
only accepted-capture reasoning recovery, not every reasoning lane or real-source
authentication. No user runtime, real login, install/register, foreground operation
or new commit/push occurred. Actual-account testing and user runtime activation
remain separately authorized gates.

### 2026-10-14: DEV-2 committed/pushed; DEV-3 UI/native-broker scope authorized

The owner approved all 27 DEV-2 files and continuation with new profiles/login
synthetically. Commit `0498548` was pushed and read back at `origin/main` as
`04985483bd2b4c961e7b034826f6e8760dd48b34`; successful payload validation is reused.
DEV-3 now requires UI intent → native helper → authorized broker → verified
reader foreground/lifetime → paused queue/verified resume on the development
binding. Engine-only opening and the earlier legacy fixture binder do not prove
this path. Any physical click must receive a concrete ready cue, without an
early-click penalty or acceptance manufactured by fallback. Original auth/user
runtime/install/registration remain excluded. Record actual paths and untested
ordinary web UI/installed-host parity explicitly; no new commit/push is implied.

DEV-3 cold physical opening now has partial measured proof: actual dual-tag main,
owned Win32 UI, unchanged native helper and actual HTTP server produced exact
reader foreground/readback and durable action audit after capture/reasoning drain,
with one synthetic login. Initial filename rejection was corrected by staging
`akusidecar.exe`; no production native-client allowlist change was made. The next
assertion failed because fixture runtime readback requested `/api/health` instead
of `/api/collection/runtime`. Full multiwindow/resume/lifetime acceptance remains
pending. Original and corrected physical transcripts are kept independently.
The corrected endpoint passed strict actual-server contract tests. A subsequent
fresh trial received its operator cue but no Open click receipt within 120
seconds; user observation is pending before another physical attempt. Scoped QA
process census and disposable run-directory inventory are empty. DEV-3 source
changes remain uncommitted and do not activate ordinary user runtime.

### 2026-10-14: DEV-3 selected synthetic native composition accepted

The operator confirmed the timeout trial's window was visible but not clicked,
then provided readiness for another fresh-profile trial. The complete selected
Win32 development UI/actual main/API/unchanged native-helper path passed in
6.01 seconds, exit 0. It measured exact first physical reader foreground/audit,
capture/reasoning drain, bootstrap/multiple-window ownership, final-close verified
headless readback, same-account/profile continuation with one login/two captures,
and foreground/duplicate/stale-epoch/cancelled denial. Only actual main was then
terminated: pinned UI/helper/Chrome roots, UI HWND and outer Job tree ended before
fallback; reopened SQLite retained durable pause and never-claimed claim fence.
The staged helper was a direct UI child with stdin blocked and no native intent.

Evidence: `runtime/qa/auth-session-sidecar/dev3-physical-operator-retry-validation.txt`.
Independent QA census and disposable run-directory inventory were both zero.
At that acceptance checkpoint, the 23 DEV-3 files were uncommitted. This measured gate does not establish
ordinary web frontend/installed-host parity, real-source authentication, media
recapture or production readiness. Original auth/user runtime/install/registration
remain untouched. Next checkpoint is review/authorized commit of this delta, then
design the ordinary UI synthetic acceptance path before any runtime activation.

### 2026-10-14: DEV-3 review and publication checkpoint

The owner authorized review and commit/push of the 23-file delta. Scoped review
found no concrete blocker. Existing physical/native and preparation validation
is reused with unchanged implementation inputs; patch whitespace and JavaScript
syntax checks passed. The next proposal is ordinary web UI/bridge acceptance
under a separate QA composition, fresh profiles and synthetic login, preserving
private transport and recording installed-host parity separately. No runtime
activation, original authentication, installation or registration is authorized
by this publication checkpoint.

### 2026-10-14: ordinary web frontend/bridge synthetic QA authorized

Following DEV-3 commit `1812d98`, the owner authorized design and testing of the
ordinary web frontend and bridge in a separate QA instance, with new profiles
and synthetic login. Use real production web assets, request/result correlation,
an isolated server/database, private transport and Sidecar-owned process lifetime.
No original authentication, user runtime, installation or global registration is
authorized. Verify private native-host scoping before loading its UI extension;
an existing registered host must never be invoked accidentally. Any substituted
transport remains an explicit evidence boundary rather than a parity claim.
This continuation does not authorize another commit/push.

Selected step-1 design: actual frontend assets/injected relay/server/Store and
synthetic development authority, project-pinned CfT under owned Session/Job, new
UI profile and ephemeral loopback origin. The staged extension preserves the
trusted-click content script but omits `nativeMessaging` and substitutes an
explicit native-call denial, verified before launch. This prevents use of any
existing Windows-registered host. The narrow frontend guard requires ready
verified development headless status and a supported source; the exception stays
closed for normal/unknown/pending/browser/unsupported cases while preserving the
existing ordinary Browser path. Test actual render, relay ping/
probe, physical click correlation/action/cancel/audit and terminal unsupported
result plus owned cleanup. Native helper/foreground/handoff/app-mode/installed-
host parity is outside this phase and must not be inferred from the separate
DEV-3 native evidence. No physical UI run precedes preparation/root review.

Closed native admission may use a minimal dual-tag-only server registration
after real bridge/source/URL/epoch checks and before reader borrow, nil for
ordinary builds with no new endpoint/positive capability. Assert typed rejection,
audit and zero helper/reader transition. A bounded 1.5-second staged worker denial
is only orchestration to observe the real concurrent relay POST; it does not prove
native transport, ticket timing or handoff.

Owned headless preflight reached actual app/Timeline/relay/content readiness and
an enabled link, but the link was below the viewport. Separate rendered/enabled
from in-viewport facts; physical readiness records the offscreen rectangle and
the human scrolls the real page before clicking. No CDP scroll/click or DOM
rearrangement substitutes for that journey. Preserve the diagnostic failure.

Frontend preparation passed at `frontend-preparation-final.txt`: 29 Node checks,
three main variants/four CLI early failures, staging/closed-before-borrow/actual
server-relay/cancel/Store-seed contracts and ordinary reader/broker regressions.
Typed passive headless skips are not collector/source-auth parity. Actual owned
headless UI passed in 10.23s with real assets/Timeline/content, fresh UI profile,
one synthetic login, no native helper/broker/action, and graceful exit leaving
the owned tree empty before fallback. App-only screenshot was reviewed. Physical
UI click/readback remains pending operator readiness; no visible UI has launched.
The target is Open source evidence in the QA frontend: native activation is
disabled card; the human must scroll the real page. Source/doc changes remain
uncommitted. Abrupt parent death/native foreground/full-host parity are separate.

### 2026-10-14: one temporary QA native host approved for full acceptance

The owner approved a single uniquely named HKCU Google Chrome NativeMessagingHosts
QA leaf (`com.akubrowser.qa_reader_<32hex>`) after the pinned-source discovery gate.
Existing parent namespaces were checked read-only in both registry views. This
is a bounded exception to earlier no-registration scope; other keys/ancestors,
production hosts, install/policy/original-auth/user-runtime changes remain excluded.
Prepare/review exact manifest/helper/main hashes, fresh root and private pipe
before Coordinator applies the new leaf. Cleanup requires owned trees empty and
the key contents/value still matching the ownership receipt. Full native mode
must prove actual frontend/Chrome/helper/broker/reader, drain/pause/final-close
verified resume and relevant failures with unchanged identity/foreground checks.
Closed-native phase 1 is partial evidence, not completion. Detailed audit/plan:
`auth-session-frontend-qa-acceptance.md`, `auth-session-frontend-native-qa-plan.md`.

Update this ledger with exact validation and unresolved gaps after each phase.

Full frontend/native QA checkpoint (2026-10-14): the configured-original-worker
and scoped native-host preparation passed; three main variants/helper/controller
built, missing/foreign/unregistered startup was rejected before SQLite/Node/Chrome,
and Root preview confirmed four-view exact-name collision absence plus zero scoped
QA peers. The single host is authorized but has not been applied. Physical
frontend/native handoff, pause/drain/resume, multiwindow and parent-death gates
remain open pending operator readiness. Canonical command:
`scripts/test-auth-session-sidecar.ps1 -VerifyDevelopmentFrontendNative -DevelopmentFrontendNativeTaskRoot <reviewed retained root>`.
See `auth-session-frontend-qa-acceptance.md` and `auth-session-frontend-native-qa-plan.md`
for the exact prepared receipt, evidence, apply/readback and cleanup order.

A phase is complete only when its acceptance gate passes. Changes to scope or
invariants must be recorded here before implementation. This roadmap does not
authorize commit, push, installation, runtime restart or release publication.

Latest limited physical trial (2026-10-14):
`frontend-native-monitor-preparation.txt` passed; real frontend click and
Chrome-launched helper identity/parent/Job/age/handle/topmost-release checks passed.
`frontend-native-physical-monitor-trial.txt` then failed the combined pause/owner
predicate before capture drain. Remaining composed acceptance gates are open.
Next review targets a harness-ordering mismatch: SQLite persistence is expected
before capture release although the binding persists after active work drains.
No additional physical retry occurred. Registry cleanup, four-view absence and
zero scoped peers were verified, then all three attempted disposable roots were
removed. Preserve stable logs/synthetic SQLite and current uncommitted changes.
The user disabled this task's budget; saved default stays 1,000,000. Historical
921,237-token measurement is partial and excludes resumed work; latest native
goal read is null and no reset/replacement counter was created.

2026-10-14 pause-order correction: authorized and implemented separate admission,
reasoning-blocked and post-drain SQLite/pre-lease-release evidence. Focused
regression and preparation passed. The physical frontend trial now proves real
Chrome helper → exact reader foreground → app/relay/API terminal completion with
one synthetic login, and correct pause/PID/driver/lease ordering. It then fails
the remaining-window combined predicate after bootstrap close. Isolate inventory
error/count/bootstrap and Coordinator pause before changing ownership behavior;
multiwindow/final-close resume/parent lifetime acceptance remains open. The exact
temporary host and disposable root were cleaned with four-view absence and zero
scoped peers. Logs/minimal synthetic evidence retained, delta uncommitted, no
original authentication or user runtime touched. Full details: acceptance audit.

2026-10-14 multiwindow step 1 authorized and completed: before/after-bootstrap
diagnostic receipts now separate known/error/count/bootstrap inventory from
Coordinator and SQLite pause, with process/Manager PID, driver/generation/leases/
work, expected reader PID and close error. Controller logging precedes assertions;
existing lifecycle predicates are preserved. Focused tests and ordinary/dual-tag
builds pass. No physical UI, login or registry action ran at this step, and the
live multiwindow cause remains open pending a new synthetic physical trial.
Delta remains uncommitted; original authentication/user runtime remain untouched.

2026-10-14 multiwindow diagnostic/correction: actual snapshots proved two windows
and bootstrap still present after one-tab close; pause and reader PID/driver were
unchanged. Fixture window inventory now retains all target IDs and close verifies
the whole selected window disappears, refusing moved/replacement targets and
requiring root exit for final close. Six Node tests and actual Chrome restart/
multiwindow regression passed. The corrected one-click frontend/native physical
journey passed (`frontend-native-window-close-physical-trial.txt`): exact foreground,
bootstrap 2→1, remaining-window pause, one-login final-close verified resume,
denials, post-resume UI/headless parent death and persisted claim fence. Both
temporary host/root cleanups were verified. No original auth/user-runtime action
or publication occurred; 1-million native budget uses the newly configured scope.
Separate next lifetime gate: Sidecar death while reader is still open. The current
parent-death stage is after headless resume and must not substitute for it.

## Synthetic live-reader parent-death acceptance status — 2026-10-14

Implemented an isolated prepared scenario for actual-main death while reader is
still open. Direct original-command snapshots now prove prepared/unclaimed queue
state without exposing payload bytes; zero completed-request leases are accepted
only with live-window/PID/driver/generation/pause/drained-work evidence. Targeted
contracts passed. The three physical attempts exposed fixture assumptions and
failed before parent-death-ready; abrupt UI/reader death and original SQLite row
retention after only-main kill are still unproven. All trial/build roots and the
single QA host were cleaned. Next gate needs a fresh prepared physical test with
operator readiness. No production authentication, runtime, installation or new
commit/push is covered. Detailed evidence: `auth-session-frontend-qa-acceptance.md`.

## Separate synthetic lifetime and foreground gates passed — 2026-10-14

The automatic actual-main lifetime test now passes without manual input or native
registration: live reader/owned UI die after only-main termination, whole Job
empties before fallback, and original queued command/payload/claim metadata and
pause survive SQLite reopen. `foreground_only` separately passes the actual
frontend/native foreground/API/UI journey with one physical click. Durations are
3.29s and 32.42s. Prior normal bootstrap/final-close resume proof remains distinct.
All split-test roots and the approved temporary QA host are cleaned. Next readiness
discussion may use these fixture gates; production auth, runtime/installation,
media recapture and non-headless collection remain outside acceptance. No new
commit/push was performed and Git metadata is unavailable. See the acceptance doc.

### 2026-10-14: persistent capture pause across build configurations

The authorized rollback correction moves the SQLite transactional claim guard
into every build while retaining tag-only pause/resume APIs and default-off
development activation. The existing marker key/schema remain compatible. Any
marker value blocks the paused session's runs before claim mutation, and query
errors fail closed. Tagged APIs reject unknown values without clearing the fence.

The dedicated `scripts/test-capture-pause-compatibility.ps1` harness builds ordinary,
fixture, and development Store test binaries and exchanges one synthetic SQLite
database across five separate processes, including downgrade-blocked claim and
upgrade resume. No original authentication, browser, registration, or user runtime
is accessed. A rollback binary must itself contain the common guard; historical
unguarded binaries remain unsuitable. Real-source verification and full ordinary
main startup/ownership acceptance are subsequent gates, not covered by Store tests.

Validation passed: two guard cases across three builds plus five cross-build
stages; the canonical `-VerifyDefault` helper passed synthetic integration/broker
contracts, ordinary config/main/capture-reader regressions and the default build.
All temporary synthetic databases/binaries were cleaned; the two result logs are
retained in `runtime/qa/auth-session-sidecar/capture-pause-*.txt`. Original auth and
user runtime remain untouched. This implementation is not yet committed/pushed.

### 2026-10-14: source-scoped verifier contract, synthetic provider only

Pause guard commit `d6d185e` is pushed and remote-main identity verified. The next
authorized delta replaces a shared account identifier with copied expected
identities per source and introduces version-1 authority/browser probe requests,
fresh request correlation, explicit auth states and bounded observation age.
Browser ownership still requires matching stable epoch/generation/PID/driver;
revision disagreement and rejected proofs keep the queue/failure latch closed.
The canonical development helper includes reader/pause and actual runtime-status
contracts as well as automatic synthetic process restart. No physical frontend
test or native registration is part of this continuation.

The provider/domain remain synthetic-only and default-off. This does not resolve
real-source identity extraction or prelaunch verification without a browser:
those still need an expected-checkpoint/quarantined-startup design. Original auth,
runtime, installation and credential/session export remain outside scope.

The combined `-VerifyDevelopment -VerifyDefault` helper passed all selected
contracts and the ordinary build. Verification includes whole-vector owner
pinning, canceled-probe rejection, immutable expected identities, redacted errors
and unchanged SQLite command/pause across failed resume and Retry. Actual tagged
main's graceful/abrupt restart passed with one synthetic login and two captures
each, complete old-tree/window release, original SQLite/profile identity and fresh
epoch before verified resume. Drain-test teardown waits for reasoning idle.
All new test roots were cleaned; no physical click, registration or original auth/
runtime was used. Log: `runtime/qa/auth-session-sidecar/session-verifier-contract-validation.txt`.
The nine verifier files remain uncommitted; guard commit `d6d185e` is published.

### 2026-10-14: expected-account checkpoint and Store-only admission fence

Verifier `060d431` is pushed. The next authorized Store delta adds a private
versioned synthetic expected-account checkpoint, durable required/fence markers
and a volatile authorization permit. All-build command/media claim guards keep
protected databases closed without a matching current handle permit, including
cold-open and downgrade. Ordinary builds have no activation API; unprotected
databases preserve their existing path. A fresh fence and monotonically advanced
checkpoint generation invalidate old handles. Pause remains authoritative, and
unsupported media/non-headless work is not enabled by a receipt.

`test-account-checkpoint-compatibility.ps1` uses three test binaries and seven
separate processes on one synthetic database. Receipt/owner values are simulated;
the step does not launch Chrome or alter Engine startup order, touch original
authentication/user runtime, install/register anything, or publish changes.
The subsequent integration must persist closed admission before owner launch and
bind actual v1 verifier evidence before any recovery/capture permission.

Store checkpoint validation is complete: ordinary/fixture/dev unit contracts and
seven separate-process database stages passed, together with prior pause
compatibility, selected default regressions and the ordinary build. Reauthorization
uses a simulated terminal drain; owner/session receipts are not live browser
evidence. A valid new owner can authorize without mutating old-stamped queued work,
which stays unclaimable. The logs are the three `account-checkpoint-*.txt` files
under `runtime/qa/auth-session-sidecar`; owned temporary roots were cleaned.
The delta remains uncommitted. Owner startup ordering and verifier-to-Store proof
binding remain the next integration gate, within a separately authorized
synthetic fixture step.
The complete Store suite additionally passed in all three build variants.

### 2026-10-14: pre-owner fence and verifier-to-Store integration authorized

The 13-file Store checkpoint is published as `8abe4e0` with exact remote SHA
verification. The next scoped implementation prepares durable closed admission
before synthetic development owner startup, validates persisted expectations on
reopen, and binds fresh version 1 verifier vectors to Store authorization before
verified recovery/resume. Reader handoff must revoke the permit after draining;
headless return must use a fresh fence and proof. Fresh enrollment is explicit;
reopen cannot learn accounts or log in again. Real authentication/user runtime,
installation and registry operations remain excluded. Automatic process/session
evidence does not replace physical foreground/native acceptance.

The synthetic integration is implemented and validated: Store compatibility
passed in three builds/seven processes; five prepared-profile guard cases passed;
verifier/checkpoint/HTTP/default-off contracts and ordinary regressions/build
passed. Tagged main's graceful/abrupt restart each proved fence-before-owner,
proof-before-authorization, one synthetic login/two captures, original fixture
SQLite/profile identity, fresh epoch, lost-authority closure and complete old-tree
release. Pause/fence changes during proof reject resume without changing queued
payloads. Shutdown joins coordinator polling before Store close; its intermittent
cleanup regression passed three repetitions. Prepared Node profile scope remains
private, requires an empty owned directory and pins its identity before Chrome.
All owned disposable roots were cleaned; no original auth/runtime, registry,
installation or physical-click acceptance was used. Logs are the
`startup-checkpoint-*.txt` files under `runtime/qa/auth-session-sidecar`.
Publication of this integration delta is authorized after scoped review; real-source verifier readiness and
its separately authorized acceptance remain open.

### Synthetic startup failure matrix — 2026-10-15

Added automatic actual-main coverage for Sidecar death during pending account
verification, stalled authority cancellation at the two-second binding deadline,
and changed-account rejection. All three passed with new profiles and one
synthetic login each: zero captures, all 12 owned processes signalled, Job empty,
expected account checkpoint unchanged, and queued command payload/claim fields
unchanged after two Store cold-opens of the same SQLite database. No fault switch
was added to runtime; the test controls only its loopback authority.

`test-auth-session-sidecar.ps1 -VerifyDevelopment -VerifyDefault` passed, including
the existing restart and default regression checks. Evidence is
`runtime/qa/auth-session-sidecar/startup-failure-validation.txt`; disposable roots
were cleaned. This step does not establish successful Sidecar recovery after
pre-authorization failure or new cross-build downgrade acceptance. Source-specific
verifier/enrollment, default-off activation and rollback design remains next;
original authentication and user runtime remain outside this acceptance.

### Production policy contract with synthetic acceptance — 2026-10-15

The session design now fixes expected identity versus fresh browser proof,
confirmed enrollment, conservative session revision continuity, explicit opt-in
and opt-out, and the supported rollback boundary. Store already rejected changed
accepted revisions; this step preserves that rule rather than adding automatic
session adoption. Actual source observation, confirmation UI, recovery from a
new session and runtime opt-out/drain wiring remain separate work.

The tagged synthetic adapter adds an explicit policy migration under the existing
guard prefix. Migration starts disabled; enable never grants a permit without
fresh verification; disable preserves queued/claimed work and rotates the fence.
The current ordinary guard understands the policy but cannot mutate it. Older
guard-aware builds reject the extra record. No marker is removed on opt-out.

`scripts/test-account-session-policy.ps1` passed five builds and 26 separate stage
processes against the same synthetic SQLite database, including historical
default/fixture guard code from `9fc79f3`. Existing checkpoint compatibility also
passed three builds/seven processes. This evidence is Store-level only: no real
authentication, browser, registry, installed runtime or actual user opt-in was used.
The next step is controller integration of the policy/enrollment contract with
synthetic observations and confirmation actions, before any real provider adapter.

### Direct synthetic policy controller — 2026-10-15

The dual-tag fixture controller now joins provisional enrollment fencing,
request-bound account observation, one-use confirmation, disabled enrollment,
confirmed opt-in and the existing Engine startup verifier. Legacy migration is
explicit. Cold resume uses persisted opt-in with fresh owner/session proof; it
does not perform enrollment or login again. Opt-out disables claims durably before
draining active work and stopping the owner; canceled drain remains closed and
does not kill active capture. Outstanding reader leases are not forcibly closed.

Acceptance uses simulated ownership and synthetic observations, with direct
controller calls and SQLite. It covers stale/canceled/replayed decisions, identity
and owner changes, failed post-confirm proof, active drain, cold resume, disabled
successor, immutable enrollment and atomic rollback. Canonical narrow command:
`scripts/test-development-policy-controller.ps1`. No browser, physical click,
registry, real account or user runtime is used. Normal main remains unchanged.

Next: add a separate synthetic main composition using this controller and test
real fixture-owned Chrome startup, confirmation, opt-out and restart. Actual
confirmation UI and real-provider verifier remain later gates.

### Actual main policy + Chrome fixture — 2026-10-15

The controller delta was reviewed and published as `82e40c7`. A separate explicit
dual-tag main provider now runs the policy controller with a fresh fixture Chrome
profile and synthetic loopback login. Private hooks establish the enrollment
hold before Node/Chrome; scoped decision frames exercise cancel, confirm,
changed-authority rejection, opt-in and opt-out. These frames simulate decisions
and do not establish human consent or a production confirmation UI.

Acceptance pins actual Chrome/Node identity and handles, checks the pre-owner
Go-only Job, durable policy disable while capture ingestion is held, completion
after drain, retained unstarted source work, root process signals and whole-Job
cleanup. CLI default-off/missing-grant rejection and legacy fixture regressions
remain part of the canonical development helper. Normal user startup, original
authentication, registry and foreground remain outside this composition.

The new provider is fresh-only. The next step is a scoped headless recovery-grant
design and actual controller cold-restart acceptance, preserving existing
reader/window release grants. Real-provider verification and confirmation UI
remain later gates.

### 2026-10-18: controller cold restart authorized, synthetic only

Extend the actual-main policy fixture with a separate headless recovery grant,
retaining the same physical SQLite database and Chrome profile. The successor
must fence before owner startup, obtain fresh authority/browser proof and resume
persisted opt-in without enrollment, confirmation or login again. The older
native-window reopen grant remains unchanged. Validate old-process cleanup,
one-use recovery, unchanged enrollment and queued work, and explicit denial when
the account/session proof changes. This authorization excludes real accounts,
user runtime, registration, installation and activation in ordinary main dev.

Actual-main cold-restart acceptance now passes: graceful enabled-idle shutdown,
unavailable-authority denial with full queued payload preserved, abrupt failed
recovery-owner cleanup, then fresh verified resume of the same queued command on
the same physical SQLite/profile. One synthetic login and one capture; expected
accounts/revisions and policy remain unchanged. Only an unclaimed command's
runtime epoch/generation is rebound after successful proof. Old process roots
signal, all owned Jobs empty, and grant replay is denied. No cookie export,
injection, second login or browser-cookie schema dependency is used.

The canonical development/default helper passed, including legacy native restart
and ordinary regression/build checks. Evidence:
`runtime/qa/auth-session-sidecar/policy-controller-restart-final-01955b2e025247f2a1f3f2bd635c84e5.txt`.
Publication of the combined 11-file integration is authorized after review.
Real-provider verifier/enrollment UI and opt-in
activation remain later gates; abrupt controller death during authorized active
capture is not established by this new cold-restart case. User runtime and
authentication remain unchanged.

Proposed next step: one-source production verifier and metadata/migration contract,
developed against offline synthetic/sanitized evidence first. Follow with confirmed
enrollment, default-off activation, rollback and active-capture crash acceptance.
Real-account observation and a main-dev pilot remain separately authorized gates.

### 2026-10-18: one-source offline verifier prototype

Added an isolated X verifier under both `auth_session_dev` and
`auth_session_fixture`, without changing controller, Store, ordinary main or saved
settings. It separates stable account identity, login state and continuity, with
one-use request bindings and freshness checks. All results remain non-authorizing.

The repository has no qualified native X current-account/session corpus. The
route, schema and lineage counters are explicitly invented fixture contracts.
Matching identity alone leaves continuity unsupported; complete synthetic lineage
is compared with the accepted fixture generation. This does not qualify live X
authentication, cookie rotation or session continuity.

`scripts/test-x-session-verifier.ps1` passed 15 top-level tests and 41 subtests,
including completion-time expiry, relogin, replay and malformed evidence. Both-tag
exclusion and ordinary-main dependency isolation passed. Six protected hashes were
unchanged; no browser, authentication or user-runtime operation was performed.
Evidence: `runtime/qa/auth-session-sidecar/x-offline-verifier-validation.txt`.

Next: qualify native source evidence and its continuity contract before adapting
this prototype to the controller. Real-account observation and activation still
require separate authorization. Do not treat the offline result as main-dev readiness.

### 2026-10-18: three-proof offline contract

Separate current-self identity, authentication and baseline-to-recheck continuity
as distinct claims with explicit evidence provenance. A self-response may support
the first two claims without becoming two independent authorities. Enrollment
and the controller's synthetic `Authority` remain policy inputs, not proof of a
currently authenticated browser.

Continuity requires a separately qualified synthetic lifecycle witness spanning
the accepted baseline and verification. Equal snapshots cannot hide startup,
restart, detach, overflow or worker-coverage gaps. Same-account relogin changes
the modeled lifecycle; cookie presence/equality and owner/request IDs are not
session proof. Cache, stale, replayed, mismatched or ambiguous evidence fails
closed without erasing independently valid authentication observations.

This delta stays inside the dual-tag offline X package with no controller,
Store, ordinary-main or runtime activation. All results are non-authorizing.
Next gate remains native-source schema and lifecycle qualification under
separate authorization, followed by a reviewed adapter and synthetic controller
acceptance. No real authentication or user-runtime operation is included here.

`Verifier.VerifyThreeProof` now implements this isolated contract. The canonical
offline helper passed 37 top-level tests and 65 subtests (22 top-level tests and
24 subtests added), both-tag exclusion and ordinary-main dependency isolation.
Four protected runtime/configuration hashes remained unchanged. Evidence:
`runtime/qa/auth-session-sidecar/x-three-proof-validation.txt`.

### 2026-10-18: bounded offline ingress and projection

Add an isolated synthetic CDP byte-stream boundary with bounded framing/parsing,
allowlist projection before application queues, and bounded correlation. Test
secret exclusion, fragmentation, malformed input, stale/pre-window requests,
cache/extra-info ordering, scope changes and exhaustion. All outputs remain
non-authorizing transport metadata; no native X body reader or browser/runtime
integration is introduced. Existing Store, verifier and controller policy stay
unchanged. The original strict lineage requirement for automatic resume remains;
confirmed recovery into a new baseline is an unapproved policy proposal.

Native current-self/authentication semantics and timing qualification still
require separately authorized evidence collection after the ingress boundary is
validated. Fixture aliases and sanitization do not establish native authenticity.

The isolated module and `scripts/test-x-evidence-ingress.ps1` are implemented.
Final acceptance passed 16 tests, including secret exclusion, late ExtraInfo,
cache conflicts, malformed UTF-8/JSON, bounded work/queues, configuration limits,
expiry and clock rollback. Nine protected runtime/configuration and
Store/controller/verifier hashes matched; no existing runtime import was added.
Log: `runtime/qa/auth-session-sidecar/x-ingress-validation.txt`.

### 2026-10-18: bounded body path through actual fixture Chrome

Connect the isolated ingress to a dedicated headless Chrome driver, a bounded
private body reader and the existing dual-tag synthetic verifier. The canonical
helper is `scripts/test-x-evidence-chrome.ps1`. New profiles, one synthetic
loopback login per case, private CDP pipes and the existing inherited Windows Job
keep this separate from user runtime. Process identity and empty-Job cleanup are
part of acceptance.

Only qualified completed requests can redeem a one-use body ticket. Bound frames
before parsing, reject loss/expiry/replay/cache ambiguity, limit decoded bodies
to 4,096 bytes and strip optional names/handles before IPC. Preserve the actual
loopback origin instead of relabeling fixture evidence as native X. A separate
controlled server generation supplies fixture continuity; body data does not.

All results remain non-authorizing. This step changes neither Store policy nor
controller/main runtime wiring. Native X current-self/authentication semantics
and continuity coverage still require separately authorized qualification before
an account adapter or main-dev pilot can be approved.

Final canonical acceptance passed 30 Node ingress/body/clock tests, 40 Go
verifier top-level tests and 65 subtests, both-tag/default-main isolation, one
capped-JSON wire-contract test, and six actual Chrome cases. Three additional
fresh-profile oversized samples required the exact body-size rejection. The
page trigger uses a controlled server cap and high-level body consumption;
verification retains CDP completion and the independent 4 KiB reader limit.
All owned Jobs/profile roots were cleaned and eleven protected hashes matched.
Evidence: `runtime/qa/auth-session-sidecar/x-chrome-verifier-validation.txt` and
`runtime/qa/auth-session-sidecar/x-chrome-verifier-oversize-stability.txt`.

## Session-reuse MVP: concurrency-first critical path (2026-10-19)

### Current limited-pilot decision (2026-10-21)

The earlier decision selected the separate
[bounded dev snapshot pilot contract](x-concurrency-dev-pilot-contract.md),
`aku.x.dev-pilot.snapshot.v1`. The immediate MVP path defers complete native
refresh/rotation, fanout and global startup/worker/writer coverage qualification.
It requires fresh per-role account/login proof, minimum renewal without reload,
known-channel failure closure, fixed owner pairs and a 60-second absolute attempt
limit. Partial global coverage remains explicit; it is not promoted to native
lineage. The strict production contract still requires complete qualified
continuity and is not weakened or automatically selected by the pilot.

The later explicit manual V2 choice above supersedes snapshot V1 renewal as the
MVP gate. V1 evidence and implementation below remain historical reference.

The policy decision is documentation-only. No implementation, native QA/transfer,
login/main-profile access, Store change, runtime activation or rollback occurs.
Store's accepted-revision and durable result gates remain unchanged; native
persistent ingestion requires its own separately authorized compatibility work.
Until then the pilot is fixture/QA with in-memory results. The following macro
stages retain all accepted evidence; they are not restarted by this decision.

Target: an explicitly enabled X-only pilot for one enrolled account, with a
visible native reader and true-headless collector running concurrently in
separate owned profiles. Preserve user windows, durable pending work and the
Sidecar-bounded lifetime of both browser trees. One login must serve both roles.
Exclusive reader-priority handoff is fallback, not the primary deliverable.
Successful exclusive close-and-resume is not a prerequisite for the first
concurrency experiment. Store's accepted-revision rule stays unchanged.

This replaces the exclusive-MVP planning scope from 2026-10-18, not its measured
evidence. No progress is reset: synthetic broker/central overlap, process cleanup,
queue/fence tests and early native self discovery remain reusable within their
verified scope. The [minimal experiment and transfer boundary](x-concurrency-mvp-experiment.md)
are the canonical next-step plan; this update runs nothing and authorizes no
native credential transfer, implementation or runtime activation.

Subsequent explicit authorization implemented the offline harness and a
fresh-profile synthetic Chrome adapter. The [Chrome checkpoint](x-concurrency-mvp-experiment.md#synthetic-chrome-adapter-checkpoint-2026-10-19)
records 27 passing Node cases, one Go report case and three actual-browser cases:
overlap, cookie mutation and collector target loss. Each used one invented login
and independent server-observed overlap; reader windows and owned-Job cleanup
were verified. This is completed synthetic concurrency evidence, not native X
qualification, a real provider, Store admission or main-dev activation.

| Step | Concrete deliverable | Exit gate | Status |
| --- | --- | --- | --- |
| MVP-1: qualify short native X concurrency | Qualified sampled account/login evidence, one approved seed and actual overlapping authenticated reads | No second login, same private account comparison, preserved reader and verified owned cleanup; no durability/rotation claim | Short feasibility accepted on 2026-10-20: four matched checkpoints, two-cookie seed and 447.68 ms overlap. Reuse it; complete refresh/coverage qualification is deferred for the separate bounded pilot |
| MVP-2: wire concurrent owners and pilot proof | Separate reader/collector lifecycle/routing and manual V2 initial-evidence chain, default-off; V1 renewal remains a reference fixture | Reader open preserves active collection; initial sub-six-second freshness at publication and joint 18-second startup (threefold timing amendment 2026-10-25; single policy asset, offline validation only), absolute 60-second attempt expiry and known-invalidation/result fencing pass. Strict/native revision and durable Store gates remain separate | Startup/controller `ebc061e` published. Owner/broker two-phase startup binding connected offline: 44 Node tests, 7 Go tests/20 subcases, four tag gates and two Engine builds. Same prepared document/handle used for acquisition; changed documents and uncertain cleanup rejected. OS ownership remains invented in this test; native owner/transport instantiation and bounded QA acceptance remain. No new parser/renewal investigation, main activation or Store changes |
| MVP-3: narrow dev acceptance and activation | Bounded integrated pilot/failure evidence, explicit limitation acknowledgement, persistent-ingestion compatibility, opt-out and rollback | Pilot behavior and separately approved durable compatibility pass; main-dev activation gets separate explicit authorization | Pending pilot adapter/native timing and durable compatibility. No runtime activation authorized |

### Execution rules for speed

- Current priority: complete pilot integration using synthetic evidence, then
  narrow acceptance. Home-parser diagnostics are deferred; do not create another
  investigation/probe branch merely to improve its error category. Native dev
  admission still needs minimum account/login evidence from an approved adapter,
  but this particular parser is not the prescribed source. Do not misreport
  unknown identity as a passing check or weaken existing policy implicitly.

- Reuse original broker/central concurrency evidence and the later ingress,
  synthetic verifier, ownership/Job cleanup, queue and checkpoint guards. The
  latest published pair-authorized synthetic integration is `bc64be7`; publishing
  it did not enable native concurrency. Re-run only checks affected by future
  wiring; do not repeat successful source A/B/A controls or native overlap.
- Keep one reader role and one collector role. Defer additional platforms,
  multiple collectors, seamless restart, broad media and extra exclusive
  close/reopen permutations. Do not defer reader-plus-collector concurrency.
- Qualify one-way reader-to-headless transfer first. This does not select the
  permanent auth authority or discard the central-vault alternative.
- Stop additional bootstrap timing probes unless a specific concurrency proof
  requires them. Synthetic evidence must not substitute for native compatibility.
- End each bounded experiment with its qualified claims or a named native
  blocker. A short overlap without observed rotation is partial, not permission
  to activate a durable pilot; do not extend samples indefinitely to await refresh.
  Complete rotation/global coverage is deferred for `aku.x.dev-pilot.snapshot.v1`.
  Known evidence-channel failures still revoke; its weaker sampled policy cannot
  satisfy the strict production contract or bypass Store admission.
- Technical support for a real provider needs versioned metadata work; this
  does not authorize relaxing `AcceptedRevisions`, re-enrolling silently or
  converting user confirmation into missing authentication/session proof.

### MVP-1: minimum concurrency work and authorization boundary

The following is the original 2026-10-19 procedure, retained for provenance.
Source controls, the exact transfer and short overlap were subsequently accepted
as summarized above; do not restart them. Its full refresh/coverage assessment
is deferred from the newly selected bounded snapshot pilot. The current next
delta is the [offline pilot acceptance model](x-concurrency-dev-pilot-contract.md#next-offline-acceptance-delta),
not another native login/bootstrap or refresh campaign.

1. Freeze the existing evidence and define one bounded concurrent experiment;
   use the retained QA owner and a fresh derived headless profile, never main login.
2. Qualify current-self/authenticated semantics in both roles and enumerate the
   exact transferable cookie tuples. Do not infer account identity from a handle,
   content author, UI label or cookie fingerprint. The selected contract is the
   guarded current-session bootstrap plus one pinned account-settings source;
   protected-login semantics remain unqualified. The candidate transfer ceiling
   is two exact cookies (`auth_token`, `ct0`, `.x.com`, `/`, unpartitioned), not
   a claim of native presence or sufficiency. Freeze observed attributes before
   export authorization; absent evidence remains unknown rather than logged out.
3. After separate implementation and native-transfer authorization, seed once
   and prove overlapping authenticated reads, preserved reader windows, and
   mutation/coverage-loss behavior. Never copy derived changes back to the reader.
4. Assess native refresh and startup/target coverage against the accepted policy,
   then select reader-owned versus central refresh authority. Keep the Store's
   native evidence/revision gate; do not mint a substitute local lineage.
5. Report overlap, login, refresh, continuity and coverage separately. The
   exclusive close/reopen gap belongs to fallback qualification, not this test.

The plan is specified in [Minimal X concurrency experiment](x-concurrency-mvp-experiment.md).
MVP-2 must explicitly map the enrolled authority profile to its distinct derived
profile/context; existing single-profile checkpoints do not authorize treating
both as the same profile. Any needed compatibility/version change must be
proposed separately without silently changing Store policy.
No test command is newly approved by this documentation change. The prior QA
read-only observation permission did not authorize exporting or planting native
login state; any transfer run needs an exact reviewed manifest and separate
authorization. No main login, Store or user-runtime operation is in scope.

The [selected native contract](x-concurrency-mvp-experiment.md#selected-native-evidence-contract-2026-10-19)
and exact candidate tuple ceiling are now documented against synthetic commit
`86b4113`. The offline-only plan validator/evidence combiner is now implemented
with synthetic-only inputs and non-authorizing results. Next is separately
authorized retained-QA source/attribute qualification, then the already planned
one-way overlap experiment after explicit value-transfer approval. These are
bounded work items inside MVP-1, not new macro stages or a restart of the plan.
If the selected protected source or two-cookie plan fails qualification, name the
failure and review a specific alternative; do not silently broaden access or
repeat fallback/bootstrapping campaigns. The earlier documentation checkpoint
ran no tests; its later offline implementation runs only synthetic regression
checks. Native transfer and main-dev activation remain unqualified.

The retained-QA source/attribute adapter is prepared next, with a canonical
offline-only default (`scripts/test-x-qa-source.ps1`); 37 Node and seven Go
top-level cases passed without opening the retained profile. Native execution
has not run. Its output pins exact route categories and two-cookie attributes,
while authentication remains unknown and the guest control remains not run.
This advances preparation within MVP-1; source semantics, native portability,
coverage and explicit transfer authorization are still required before MVP-2.

Subsequent native metadata execution was explicitly authorized after preparation
commit `a85cb7f` was pushed. Following local Home/cleanup-order fixes, QA run
`e44f91354b004039bf2a48ba9c7d69d2` passed using the same retained login, one exact
settings GET and the two scoped cookie-attribute projections, without transfer.
Offline coverage was 38 Node/seven Go cases. The settings type contract did not
match; authentication remains unknown and the guest control is not run. Next
localize that mismatch with fixed field kinds, then qualify protected semantics;
do not infer login or expand transfer from cookie presence. Job cleanup, clean
retained lease and disposable-root deletion were verified. These are partial
native findings inside MVP-1, not main-dev activation or Store authorization.

After that eight-file delta was published as `9ad4ab9`, the authorized fixed
type probe localized the mismatch: `time_zone` is an object; the existing
predicate accepts only string/null. All other five settings types matched.
Run `2fc104cde2444bc891a2f105b3da08a4` passed forty Node/seven Go offline cases
and native QA without cookie reads, nested-value projection or login attempts.
Cleanup and clean retained ownership were verified. The predicate is deliberately
unchanged. Next review this observed metadata type, then qualify protected-source
semantics; this is remaining work within MVP-1, not a new roadmap or activation.

The fixed-type nine-file delta was subsequently published as `ae17d91`. The
2026-10-20 authorized V3 predicate accepts object/string/null timezone metadata
and rejects other kinds without exporting nested data. Offline preflight passed
67 Node/seven Go cases; retained-QA control run
`51e6e4560844477bb16fd819347600b1` passed with all six signed-in types matching.
The separate empty BrowserContext observed no settings request on natural Home:
this is inconclusive, not a successful negative authentication response. Home
before/after, context disposal, complete Job cleanup, clean retained lease and
disposable-root removal were verified. Normal-close acknowledgment was false;
cleanup depended on the owned Job. No cookie reads/transfer or Store/main-runtime
change occurred. MVP-1 still needs meaningful protected-source qualification and
native continuity; choose a bounded guest-response mechanism or replacement
source rather than rerunning the same empty Home control. See the
[checkpoint](../scripts/auth-session-fixture/README.md#timezone-contract-and-empty-context-control-2026-10-20).

After `5e2eaa9` published the 13-file delta, the authorized direct-navigation
A/B harness was implemented and tested. Offline checks passed 75 Node/eight Go
cases; native run `ad7d6db6db2b4386bafb8bb78d5ebc34` completed in 5.06 seconds.
A (retained QA) returned HTTP 403/aborted, B (empty context) HTTP 400/completed,
with zero body reads and outcome positive_control_failed. Home survived and all
owned tabs/context/Job plus clean lease/disposable-root cleanup were verified.
This closes direct navigation as an unsuccessful comparison mechanism, not
MVP-1 authentication qualification. Do not repeat login, infer an error cause
or reconstruct headers. The remaining decision is a scoped control on the
working natural web-client request path or a replacement source. No session
transfer or main login/Store/runtime access occurred. See the
[checkpoint](../scripts/auth-session-fixture/README.md#direct-navigation-ab-checkpoint-2026-10-20).

After `fc6bf3e` published the 11-file direct-navigation delta, the authorized
natural-web A/B/A control produced native 200/401/200 in run
`c08b440dc64c4097a023569b83640829` (32.81 seconds). The original XHR and final
normal request matched settings; one browser-local Fetch copy with credentials:
omit produced an error envelope without delivering it to app callbacks. Header
values stayed in Chrome. Hook removal, surviving Home, graceful root close,
owned-Job cleanup, clean lease and disposable-root removal were verified. Final
offline preflight passed 83 Node/nine Go cases. This advances the working web
path inside MVP-1, but remains cookie_dependency_candidate: qualify the 401
category before claiming authenticated semantics, account binding or continuity.
No login repetition, session transfer, main login/Store/runtime operation occurred.
See the [checkpoint](../scripts/auth-session-fixture/README.md#natural-web-aba-checkpoint-2026-10-20).

After `2696b5a` published the 11-file web-control delta, the authorized bounded
401 projection produced native 200/401/200 in run
`cd2ea57f2b384e2f93e4f1659d6b5d76` (32.82 seconds). B had a single code-32
envelope with a privately matching canonical message, yielding
provider_authentication_error and cookie_auth_rejection_observed. The provider-
reported rejection meaning is now established for this control; do not repeat
generic error-envelope discovery. Final offline checks passed 90 Node/ten Go
cases. Hook removal, surviving Home, graceful root close, owned-Job cleanup,
clean lease and disposable-root removal were verified. No native message/body,
arbitrary code, credential/header export, transfer or main login/Store/runtime
operation occurred. Account binding, native continuity and sufficiency of the
two allowed cookies remain within MVP-1 and are not implied by this checkpoint.
See the [bounded projection](../scripts/auth-session-fixture/README.md#bounded-401-rejection-checkpoint-2026-10-20).

The subsequent [same-document binding checkpoint](../scripts/auth-session-fixture/README.md#same-document-identitylogin-binding-checkpoint-2026-10-20)
implements a one-reload retained-QA composite observation and private account
comparison, with strict document/context, request ordering, freshness, ExtraInfo
and cleanup guards. Offline checks passed 154 Node/eleven Go cases. Native runs
reused the retained login with no input; both released clean leases and empty
owned Jobs. The corrected run `0184891780c8447e994d6ea7ad172117` observed the
self-ID/entity match and fresh completed settings HTTP 200, but a post-identity
Set-Cookie observation fenced the body read. Binding/login remain unknown;
this checkpoint has NOT passed the native exit gate. The write's cookie identity
and session relevance are unknown, not proven account/session mutation. Next
qualify that write with a bounded value-free name/scope projection; do not retry
the unchanged sample or restart source discovery. No transfer, Store, main-login
or runtime operation occurred. This remains work within MVP-1, not a new macro
roadmap or a reason to substitute exclusive fallback for concurrency.

The [cookie-write qualification follow-up](../scripts/auth-session-fixture/README.md#cookie-write-namescope-qualification-checkpoint-2026-10-20)
published the 15-file binding delta as `b906bd1`, then collected value-free name
and declared-scope metadata in the retained QA profile. Five projected entries
were __cf_bm, domain x.com/path /, Secure/HttpOnly, SameSite none, unpartitioned.
The second run correlated all five setters, including the pinned settings
response, but still reported partial/unresolved 2. The request-only counter was
corrected and validated offline (165 Node/twelve Go tests); no third native run
was made and historical partial reports are not upgraded. The cookie's documented
bot-management role is distinct from account identity but can affect access.
Do not add it to the transfer ceiling or silently ignore it. Next finish bounded
write classification, then review a fixture-only distinction while preserving
unknown/account-write fences. Same-document binding/login and overall MVP-1
remain unqualified; no Store, main login/runtime or transfer operation occurred.

### Historical exclusive-MVP qualification record (superseded planning scope)

The following checkpoints preserve the permissions and evidence of their dated
runs. References to the old MVP-1 or exclusive resume do not replace the current
concurrency-first gates above or expand their historical authorization.

The user subsequently authorized one separate QA Chrome probe with a new
profile and manual X login. The probe must not attach to the existing browser,
copy its profile or inspect its credentials. Network observation stays disabled
while the user signs in; the first observation records only bounded, sanitized
metadata from natural browser traffic after the authenticated UI is detected.
It neither reads response bodies nor sends invented API requests. This approval
creates a real X session only in the QA profile. Original authentication,
source-policy changes, native-provider activation and user-runtime
start/stop/restart remain outside this step. Local profile cleanup is not proof
that X revoked the server-side session.

No native account IDs, handles, credentials, request/response bodies or account
screenshots belong in committed evidence. Record only sanitized claims and
fixed diagnostics. Real profile/database activation remains a separate action
after MVP-3 preparation, not a consequence of publishing source code.

MVP-1 checkpoint: the isolated metadata probe and offline checks are ready
(seven Node tests and Go report-boundary preflight passed). One approved fresh
QA run reached the visible manual-login window but did not detect signed-in
Home within five minutes. It stopped before Network observation, proved the
owned Job empty and removed its profile. Eleven protected hashes matched.
The user clarified that the login screen was visible but no login was performed;
this attempt did not test signed-in Home detection. No native identity,
authentication or continuity proof has been collected. Confirm readiness for
manual login before another QA run.

Second QA checkpoint: after confirming readiness, the user attempted Google
sign-in and then X's phone route in a new profile. Both were rejected by the
respective sign-in UI. The probe never reached signed-in Home or enabled
Network observation; the owned Job/profile cleanup passed. Native sign-in in
the software-controlled QA browser is now a named blocker for MVP-1.
Browser trust/debugging is a hypothesis, not a proven cause. The proposed next
diagnostic is one fresh-profile standard-Chrome control without CDP; no new
login run, security workaround or production-profile reuse is implied.

Standard-Chrome control checkpoint: the separately authorized no-CDP control
completed with a new profile. The user reported successful login and visible X
Home. Two Node checks, the Go outcome-boundary preflight and live owned-process
lifecycle passed; Job/root exit and profile cleanup were verified, and all
eleven protected hashes matched. The saved result is a non-authorizing manual
observation, not verifier evidence. Fresh-profile login is feasible; MVP-1 now
needs a compatible observation path and qualification of the three native
claims. This result implicates the earlier probe configuration as a candidate
but does not isolate CDP from its other launch switches. MVP-2 remains gated.

Two-phase QA checkpoint: the authorized helper now supports normal manual
login followed by a verified old-Chrome release and reopening the same new QA
profile with only a private CDP-pipe argument added. Fourteen Node checks and
three Go preflight tests passed. The live attempt stopped at phase one: the
user reported an unresponsive Google sign-in button, could not complete login,
and requested cleanup. The fixed `other_error` outcome failed the prerequisite;
phase two, Home detection after reopen and Network observation were not run.
The owned Job/root cleanup passed, the profile was removed and eleven protected
hashes matched. The sanitized report is
`runtime/qa/auth-session-sidecar/x-two-phase-e6f9f7dc148a45288d9c49e3d4bead97.report.json`.
This attempt had no CDP during login and does not establish a browser-trust or
server-rejection cause. MVP-1 still needs one successful, compatible same-profile
observation and qualification of identity/authentication/lineage. MVP-2 and
main-dev activation remain gated; no repeated login campaign is authorized.

Accountless popup checkpoint: a loopback-only popup fixture and bounded
phase-one window diagnostics are implemented. Local preflight passed four Node
checks and three Go tests (plus four window-state subtests). The two-phase
preflight passed fourteen Node checks and four Go tests. The diagnostics reject
duplicate/private manual fields, preserve missing evidence as unknown, cap
window accumulation, and distinguish foreground/background/minimized/hidden
observations without inspecting titles, URLs or page contents. No new window
does not imply popup blocking; a blocked-icon observation is separate manual
evidence. The new two-phase report revision is diagnostic-only and leaves Store
policy unchanged.

Automatic local input attempts did not qualify popup behavior: the initial
attempt stopped at input-target handling, and one corrected attempt queued
input but the page observed no click. Profile create/rename/delete operations
passed while directory pins were held. Both Jobs/profiles were cleaned up;
eleven protected hashes matched. The separate `-LocalPopup -PhysicalPopup` mode
subsequently passed after one physical click following the ready instruction:
trusted input and active user activation, a returned handle, loaded local child,
and one additional foreground QA window were observed. The owned Job/profile
cleanup passed and all eleven protected hashes remained unchanged. Evidence:
`runtime/qa/auth-session-sidecar/x-local-popup-ecd97f933d9d49a089e70a753c41d3d2.report.json`.
The fixture guards permit this controlled local popup; Google-specific readiness,
popup/FedCM behavior and same-profile observation remain unqualified. No X login
was retried. The next authorized QA can use the bounded window diagnostics and
explicit manual popup outcomes without changing browser protection settings.

Two-phase repeat with diagnostics passed on 2026-10-18. The user reported that
the Google button still produced no visible change, but phone login succeeded.
The observer saw no additional owned top-level Chrome window; blocked-popup
evidence remains unknown. The old Chrome root exited after one window close;
four verified Job-owned residual processes were terminated before the Job-only-
Node release proof. The same profile reopened with the private CDP pipe, Home
was observed without another login, and the twenty-second sample yielded thirty
status-200 candidates with zero dropped: one HomeTimeline, one account-settings,
and twenty-eight fixed `other` projections. ExtraInfo remains unobserved and no
response bodies were requested. Final Job/root/profile cleanup passed and
eleven protected hashes matched. Evidence:
`runtime/qa/auth-session-sidecar/x-two-phase-9d71e1cafc534f36bc25201466ba8445.report.json`.

MVP-1 now has one compatible login/reopen/observation path; the next delta is
native evidence-source qualification. The observed account-settings operation
is only a candidate. Current-self identity, explicit authentication and lineage
remain unqualified, and `canAuthorize`/permit inheritance remain false. Do not
expand this result into production activation or native body-reading approval.
MVP-2 and main-dev activation remain gated on those evidence contracts.

Account-settings projection implementation: the explicitly authorized
`-TwoPhase -AccountSettings` mode adds one-use body selection for one naturally
observed, completed settings GET, bound to the owned page session. Cache,
redirect, ambiguity, overflow, malformed input and expired tickets reject the
capture. The QA page's cache is disabled for the new mode only. Body parsing is
bounded to 16 KiB/depth eight/1,024 tokens and returns only approved field type
labels/counts; source IDs, handles, settings values, error text and unknown keys
are not exported. Projection occurs before CDP promise resolution, and a second
Go validator checks the value-free report. Normal metadata modes cannot read
bodies. Twenty-six Node tests and five Go preflight tests passed, plus four
window-state subtests. No Store or native-provider authority is introduced;
even an observed body boolean is not automatically qualified authentication.

QA login-effort correction: the first body-mode sample stopped before reading
any body because a separate OPTIONS preflight was counted as a second GET
candidate. The GET-only correction and both preflight-order regressions passed.
The user then authorized one retained dedicated QA profile with an ownership
guard. `-TwoPhase -AccountSettings -RetainQA` uses a fixed manifest, exclusive
Windows lock, pinned directory identities and verified prior Job cleanup; a
dirty or replaced profile is rejected rather than silently adopted. The first
run uses normal manual login and the verified two-phase handoff. Later runs
check Home automatically on the same QA profile, stopping for explicit
reauthentication only if required. Processes still close each run; only the QA
directory persists until user-requested deletion. No main login/runtime or
Store policy change is included. Native body/reuse validation is recorded below.
Retained-mode preflight passed thirty Node tests and six Go top-level tests,
with eleven nested lease/window-state checks. Its temporary synthetic directories
were removed; no Chrome/network/login was started. Ten protected hashes matched;
the fixture bridge changed only for the private retained-profile guard. Native
validation subsequently passed after one initial manual login into this profile.

Retained-profile native checkpoint (2026-10-18): initial run
`58567ad44c7f4fa2ba16383c0231b13b` passed after user-reported Google login, verified
old Chrome exit and same-profile Home reopen. Automatic repeat
`bb14739411bf43e7b2b6bd1008596ced` also passed, reusing the same directory identities
with `manualPhaseOneOutcome:not_required` and no further login/input. Each run
read one completed settings GET and projected a 1,977-byte body without exporting
raw values. Metadata had twenty-one/thirty-five candidates and zero dropped.
Both Jobs/root processes stopped, ephemeral roots were removed, and the single
retained-profile manifest is clean.

The projection contains a `screen_name` string and six settings fields, but the
four inspected ID fields and `authenticated` are absent. This candidate therefore
does not qualify stable current-self identity, explicit native login semantics
or session continuity. It must not authorize Store or be supplemented by guessing
an ID from a handle. MVP-1's remaining delta is a direct current-self source with
the required semantics, assessed using the retained QA session. Main-dev and
MVP-2 activation remain gated; original login/runtime and Store policy are unchanged.

Current-self bootstrap checkpoint (2026-10-18): an explicit
`-TwoPhase -RetainQA -BootstrapSelf` mode now requires the existing retained QA
lease. It permits one fixed post-Home page evaluation with side-effect rejection,
returns only fixed shape/consistency diagnostics, and independently validates the
DTO in Node and Go. Network observation, body retrieval, caller-supplied expressions,
new-profile login and repeated probes are rejected. A direct session-ID lookup
checks only two fixed user-map paths; there is no author/handle lookup. Field
booleans remain unqualified observations and no Store policy changed.

Thirty-five Node tests and six Go top-level tests passed, including eleven nested
lease/window-state checks. Native run `a8558eb505d44f32a4e0bf5055c6de45` reused the
same QA directory identities without login, detected Home, verified pre-Home and
replay rejection plus Network denial, and completed cleanup. Its source diagnostic
is `bootstrap_missing` after Home, with no ID candidate or authentication field
observed. This is not a logged-out result and does not distinguish format from
earlier-page timing. The retained profile is clean; native identity/login/lineage
remain unqualified. Next source assessment should resolve that timing/format
uncertainty with a bounded probe, without widening source reads implicitly.

Earlier bootstrap implementation: the authorized `-BootstrapEarly` addition
uses the same retained-profile bootstrap mode after an initial Home check. One
controlled reload is sampled at fixed before-script breakpoints, limited to
sixty-four pauses/five seconds and the new top-level default execution context.
Only the existing sanitized bootstrap DTO may be returned. Source/Network/body
retrieval and page-state mutation are excluded. Instrumentation must be removed
before a fresh Home check and late snapshot; replay and cleanup failures reject
success. This work remains diagnostic and introduces no Store/session permit.

Early-mode acceptance (2026-10-18): 68 Node and seven Go top-level offline tests
passed; retained account-settings compatibility passed 35 Node and six Go tests.
The latest native attempt reused the existing QA profile and reached Home without
login, but the paused-read stage still encountered a command timeout after
switching to a bound Debugger callframe. The first timed-out command is not yet
identified. No snapshot or late comparison was obtained. Instrumentation
cleanup was unverified; outer Job/root cleanup succeeded and the retained lease
is clean. Resolve the paused-read mechanism before further source qualification;
main-dev activation remains gated and Store policy is unchanged. The next
diagnostic should reproduce this mechanism with accountless local HTML and
synthetic bootstrap state before another retained-session attempt.

Accountless reproduction checkpoint (2026-10-19): the separate
`scripts/test-x-local-bootstrap-repro.ps1` helper now runs a tiny `true` control
and the full projector in two fresh profile/Job cases against loopback HTML.
Eight Node tests and one Go offline test passed. After correcting an observed
initial-frame readiness race, native run `29b9993d7701489d8faf9feb0ca4315c`
reproduced the first `pausedRead` command timeout in both cases (one pause/read
each). Resume had not caused the initial failure. No snapshot or late comparison
was obtained; passing native subtests mean diagnostic execution/cleanup passed,
not that capture qualified. Outer Job cleanup and fresh-profile removal passed;
the retained QA manifest and eleven protected files were unchanged. Next isolate
the paused-evaluation mechanism using local synthetic data. Do not repeat login
or infer account/session failure from this result; main-dev activation stays gated.

Local mechanism isolation (2026-10-19): explicit `-Variants` mode passed 13 Node
and one Go offline tests, then ran four fresh profile/Job cases in native run
`1ce7ee84f5174b50aa6d113ad9619f96`. Instrumentation resume-only passed, and a
fixed ordinary `debugger;` pause allowed `true` evaluation with the original full
callframe parameters, cleanup and late `true`. Instrumentation evaluation still
timed out with minimal callframe parameters and with matched-context Runtime
evaluation. This narrows the observed problem to evaluation at instrumentation
pause in the tested Chrome/harness; it does not identify an internal Chrome cause
or qualify account evidence. All four outer Jobs stopped, disposable profiles were
removed, and retained/protected hashes were unchanged. A possible next local test
is instrumentation-to-normal-breakpoint handoff, followed by transient bootstrap
capture with full projection guards. The handoff is not yet implemented; retain
the main-dev activation gate and do not request another login for this diagnosis.

Local handoff checkpoint (2026-10-19): `-Handoff` now tests exact normal breakpoint
hit/location/context binding after instrumentation discovery, with full original
projection guards. Twenty Node and one Go offline tests passed. Native run
`5fc9b5e5661640daaa84fa0602767974` passed the four-script constant control and
all cleanup checks. Populated synthetic projection reached a verified normal
pause but returned an evaluation/projection error after an earlier empty-state
read succeeded; the old timeout did not recur. Its concrete DTO acceptance is
still pending. Classify and resolve that populated-path failure locally before
considering any retained QA source assessment; no Store/runtime activation occurs.

Local handoff acceptance completed: real Node/V8 inspection isolated the
populated-path failure to copying the bootstrap descriptor with
Object.defineProperty during guarded evaluation. Direct descriptor consumption
removed that operation while preserving side-effect rejection, public DTO and
accessor denial. The corrected preflight passed 37 Node and one Go tests. Native
projection-only retry `a0eaf3c7a5504c12bd2007d19ab027ec` captured two agreeing
synthetic string IDs and both matching entities at verified ordinary breakpoints,
then observed late bootstrap_missing after complete instrumentation/normal
cleanup and a fresh local frame check. Both normal breakpoints matched and were
removed; all rejection counters were zero. Outer Job/root/profile cleanup passed,
and retained/protected hashes were unchanged. The prior four-script constant
control remains accepted. This completes accountless local mechanism acceptance;
X QA driver integration and native account-source qualification remain separate
unfinished steps, with Store/runtime activation still gated.

Retained X QA integration checkpoint (2026-10-19): the preceding 16-file delta
was reviewed and pushed as `b495c9a` with remote SHA verification. A subsequent
working-tree delta extracts the verified correlator into a neutral module and
connects the retained early RPC to the same handoff. Offline checks passed
76 Node/seven Go tests; local extraction checks passed 37 Node/one Go tests.
Native run `35bcb23af6164b14981bb585077f8045` reused the same QA profile without
login, captured a valid string session.user_id candidate matching its normalized
user entity, completed both breakpoint cleanups and fresh Home verification,
then observed bootstrap_missing in the late probe. Two normal breakpoints were
installed/matched/removed, with no rejected hits; replay/Network guards passed.
All auth fields were absent and continuity remains unproven. This completes
retained-QA handoff/source-availability acceptance for the sampled reload, not
explicit login/lineage qualification or Store authorization. Owned processes and
ephemeral root were cleaned, retained identities/manifest stayed clean and all
protected hashes were unchanged. No main login or user-runtime operation occurred;
main-dev activation remains gated on the remaining verifier evidence/contract.
