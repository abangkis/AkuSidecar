# Capture and scheduling

[AkuSidecar](../README.md) / Collection · [Recommendation](RECOMMENDATION.md) · [Timeline](TIMELINE.md)

A scheduled check can stop before it owns a browser, after one useful
observation or during reasoning. Find the session, run and command first.
A queued command has no browser lease. A successful claim does not imply
usable evidence. A recorded observation may survive a later failure.

## Should there be a batch?

The [status view](../internal/engine/auto_update.go) explains a decision.
[Admission](../internal/engine/auto_update_admission.go) repeats the checks
before starting. Require the appropriate source access, onboarding,
calibration, service and Bridge readiness, database health, capacity and
budget. Never overlap update sessions. Distinguish trigger, delivery and
budget authority. Onboarding and ordinary user checks can publish directly.
The scheduler prepares hidden batches. **Prepare batch now** skips cadence
only. It still uses the prepared path and its limits.

| Condition | What to check |
| --- | --- |
| Adaptive demand | [Planner](../internal/adaptiveupdate/plan.go) uses 30 minutes of recent activity, actual reveal pace and preparation lead. Idle standby targets one batch with a 15-minute cadence. Ordinary active refill uses five minutes. |
| Just revealed a batch | One priority refill can bypass normal spacing after the buffer, supply, technical, generation and grace checks. Current reading grace is zero. Pressure can reduce the ordinary target and add 5, 10 or 15 minutes. It decays over a 30-minute half-life. |
| Too little content | [Readiness](../internal/adaptiveupdate/readiness.go) normally targets three items per desired batch, capped by configured item capacity. A thin batch may leave room for another attempt. A full queue always stops. Generation uses a rolling 30-minute window. An empty supply and a technical failure have distinct cooldowns. |
| Continuous background | Fixed 5, 10, 15, 30 or 60 minutes, default 15. A skipped tick waits for the next interval. |
| No model headroom | Compare [quota](../internal/engine/auto_update_quota.go) with [recorded usage](../internal/store/auto_update_usage.go). Default 2M daily, 25% protected from automatic work. Resetting the allowance preserves invocation history. |
| `usage_limit_paused` | An account-level Codex limit stops automatic attempts before another tick. Time alone cannot clear it. Confirm restoration explicitly or complete a visible user-budget check with a real named model invocation and no failed calls. A partial check or reveal is insufficient. |

A scheduler receipt records checking, started with session ID, or skipped
with a reason. A crash can leave checking unresolved. Manual preparation
is separate. [Prepared batches](../internal/store/prepared_batches.go) default
to two, configurable from one to three. Urgency can shorten the normal
24-hour lifetime. Expiry frees capacity without registering reader activity.

## Who owns the operation?

| `captureCollector` | Authority |
| --- | --- |
| `bridge` | AkuBridge in the permitted profile. Quiet normally shares one background window. Adaptive fidelity can use an eligible source tab. The Bridge browser lane is serial even when reasoning overlaps. |
| `browser_quiet_hidden` | Sidecar's hidden worker, currently X and Facebook. Facebook can supply hover evidence. No freshness mutation. |
| `native_pilot` | Separate, explicitly admitted native collector for X or experimental Instagram. Check the source, policy and grant. |
| `headless` | Historical projection. The legacy collector has been retired. Keep old evidence readable. |

Read the [worker capabilities](../internal/collection/workerassets/shared/capture-capabilities.mjs)
and [session projection](../internal/store/session_read_model.go). Only
the transport owner supplies capabilities. A serialized payload cannot
enable them. A session can mix owners. Progressive wait overlaps reasoning
with the next capture. Full wait keeps the stages serial.

### Challenges and pacing

An explicit `challenge_required` is a stop. Preserve only the approved
`cloudflare` or `x_human_verification` category and fixed message. A valid
failure on a claimed X command or recapture persists the [X pause](../internal/store/source_capture_pause.go)
across this database. Stop outstanding X work and reject late callbacks.
Keep prior evidence, ongoing reasoning, other sources and user windows.
Restart, timers and disabling pacing cannot clear it. Confirmation needs
the current pause ID and permits only a new attempt.

The [claim transaction](../internal/store/capture_behavior.go) reserves
one active slot per source including recapture when pacing is enabled.
Reasoning releases that slot. Compute the next eligible time from terminal
history plus the larger of minimum spacing and temporary backoff, then add
the same per-operation jitter across polls and restarts. Only typed temporary
failures get exponential backoff. Unknown errors, login and challenges
never authorize automatic recovery.

The [development configuration](../config/sidecar.json) opts in with 8 s
spacing, up to 3 s added jitter, a half-viewport step, 1.4 s settle and
20–180 s temporary backoff. If `capture.behavior` is absent, pacing is off.
See the [fragment](../config/capture-behavior.example.json) and
[valid ranges](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/batch-behavior-policy.md).
Apply startup settings through a coordinated restart. Source limits,
challenge handling and zero-scroll recapture remain independent.

## What can the next claim spend?

For **prepared Bridge feeds** the checked-in config enables progressive v2
for LinkedIn, X and Instagram. The individual flags default off if omitted.
Facebook v2 is a fixture path. Visible, targeted, daily and recapture
requests retain their own contracts.

1. Start from persisted session creation. The batch objective is 95 seconds.
   Synchronous planning, evaluation and event resolution share a 90-second
   window with the final five seconds left for composition. Resume never
   renews it. Earlier cancellation and provider deadlines still win.
   Cleanup and writes can run longer.
2. [Serialized admission](../internal/capturebudget/admission.go) replays
   settled claims including failures. Protect up to 12 seconds and two
   slots per unstarted peer within 45 seconds and 12 distinct keys across
   the measured batch. Queue time spends elapsed time only. An open browser
   claim blocks another. Narrow the offer to the remaining grant and
   deadline. Charge actual overruns and return unused capacity once.
3. Check measured model cost against the smallest of initial daily and
   automatic headroom and 100,000 tokens. Protect up to 25,000 for shared
   work. Missing counters block a budgeted claim. Unfinished calls have
   no final cost yet. This mechanism cannot reserve provider capacity.
4. Validate [each frame](../internal/capturebudget/contract.go) against
   `adapterGrant`, source, one-based sequence, cumulative time and keys,
   `adapterDelivery.expiresAtMs` and `remainingKeys`. A stale grant, gap,
   replay, regressing counter or missing negotiated frame fails. A late
   initial offer already past the deadline can fail unclaimed.
5. Continue only from a verified frontier under a new claim. Spend slots
   on unique discoveries even if continuity later removes them. Stop on
   no gain, exhaustion, expiry, failed overlap or guard refusal. Keep the
   valid prefix when a later capture fails. Cancellation invalidates
   outstanding results.

LinkedIn requires a productive last snapshot and usable anchor. X needs a
new final candidate or verified unseen post ahead, plus native overlap on
return. Instagram checks for another mounted, unseen post. An absent probe
means unknown. Stream sequences can exceed the legacy one- or two-round
planner cap. A non-streaming LinkedIn offer retains its limited compatibility
path. Drain in-flight commands before changing the flags.

X and LinkedIn project pacing before queueing, then recheck at claim.
X requires at least five seconds and enough time for settles plus one
second. Inspect `spacingWaitMs`, `minimumCaptureMs`, `x_peer_window_estimate`
and `adapterAdmissionStop`. Prepared New and Personal Value X streams can
evaluate each nonempty delta while the next capture proceeds. Other
streams can overlap first-prefix evaluation. Wait for both before selection.
At `batch_ai_deadline` retain the evaluated prefix and count deferred keys.
With no usable evaluation, fail that source. An ordinary interrupted
evaluation requires explicit retry. See [the full budget examples](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/capture-budget.md).

### Target one post

An authenticated `POST /api/updates` may include
`"captureTarget":{"source":"x","permalink":"https://x.com/author/status/123456789"}`
alongside `intent`. Require normal access and a canonical HTTPS X status.
Reject native daily routes. Freeze the target for one zero-scroll,
`preserve_target`, `detect_only` command. Verify the landing and exact primary
permalink. A quote or neighbor cannot stand in. Keep quote timestamps
independent. Normal evaluation, cooldown and selection still apply. This
offers neither backfill nor a guaranteed Timeline entry.

## Close the correct surface

The Bridge journal binds role, lease, tab, window and browser generation
at creation. A URL or recycled ID cannot prove ownership. Verify absence
through scoped inventory. Keep failed or ambiguous cleanup pending.
When a terminal release can prove that the only remaining discrepancy is
an off-feed navigation, isolate the binding and preserve the tab.

`aku.surface-cleanup.v1` must echo lease and source. Balance expected
against closed, transferred, retained, pending and isolated counts. Require
complete and zero pending. A source can retain a shared placeholder.
A terminal release leaves no batch-owned surface. A known owner without
Bridge surfaces can supply a bound zero-count receipt. Missing output
cannot stand in for it.

At 4,096 live journal records use **Capture journal full** to preview.
Archive only confirmed closed leases with no matching inventory or live
binding. Reconfirm changed previews. Preserve retained and unresolved
records. Verify `akuBridgeSurfaceCleanupJournalBackupLatest` before the
atomic archive. Older builds cannot read the upgraded format. For policy
mismatches check the imported worker fingerprint, build and new heartbeat
together. See the [receipt and migration rules](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/capture-surface-lifecycle-contract.md).

### Windows containment and explicit reading

On Windows split launches, the monitor observes capture-job windows and
uses a 250 ms fallback scan. Revalidate ownership, an unchanged foreground
anchor and the reader exemption before a non-activating lower request.
Unknown ownership means no write. Compare attempted, applied and readback
separately. A successful correction cannot exclude transient paint.

Only a trusted **Open native post** click can bind a short-lived helper
to the matching action, source and URL. Check the pipe client's image,
direct UI parent, Job Object and age. A temporary marker must identify one
exact reader window. Remove it after binding a reused reader. Bind a cold
reader before navigation. A single-use ticket expires in five seconds.
The helper checks foreground again, with at most 500 ms for activation
readback. Sidecar independently verifies the result. On a foreground
switch or uncertain ownership, fail without retries, fallback windows,
input injection or profile copies. Release the exemption after that attempt.
See [native readback and packaging evidence](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/windows-capture-containment.md).

## Concurrent collectors

The checked-in configuration uses exclusive X, Browser Instagram and a
disabled Instagram trial. Optional Windows development composition can
use `capture.xMode=concurrent` with `capture.xReaderSource=main` for the
existing reader profile. Do not supply `xReaderProfile` in main mode.
Use the same profile directory in place. No profile copy, second owner,
external browser adoption or direct cookie database reader is permitted.

1. Separate mode selection, remembered source/profile permission, live
   owner and current batch authority. The preference keeps an enabled bit
   and profile fingerprint. A changed profile, invalid state or
   [maintenance hold](../README.md#session-transfer) cannot restore an owner.
   Stop revokes permission before ending work. Shutdown alone preserves it.
2. Require fresh reader and collector account, login and session proofs
   every attempt. The original maximum of 60 seconds includes startup.
   A cache read, worker claim, follow-up or acknowledgement cannot renew
   identity or the deadline. Reject stale owner, document, target, role,
   revision, generation or evidence. The temporary collector may receive
   only the [explicitly disclosed session fields](https://github.com/abangkis/AkuBrowser/blob/main/PRIVACY.md).
3. Use the [daily controller](../internal/engine/source_daily.go) and
   sealed provider factories. X keeps its specialized `main_x` verifier.
   Instagram's `main_source` recipe remains experimental. The private
   transport alone can supply a provider. Never accept factories, arbitrary
   evaluators, cookie manifests or qualification flags in a request.
4. [Store](../internal/store/manual_pilot.go) checks the exact queued
   command and permit, commits a claim and receipt together and issues one
   dispatch handle. Match that handle when committing the observation and
   result receipt. Check authority immediately before commit. Equality
   with expiry rejects. A commit can finish later. `AlreadyCommitted`
   cannot grant a second dispatch. `RejectedNoMutation` describes this
   attempt only. Reconcile `Indeterminate` from receipts without recapture.
5. Keep the first failure distinct from cleanup. Restore both sets of
   controls and retire the collector, enrollment, attachments and exact
   bootstrap target independently. All six outcomes must be verified
   or unnecessary. Prove process exit before releasing profile pins.
   A shared three-second deadline bounds Home inventory, one close and
   absence verification. Preserve the borrowed browser and user readers.
   A committed capture can later record a reasoning failure under the
   original matching receipt without reopening the permit.

For a confirmed transport timeout or network failure only,
[retry policy](../internal/engine/source_daily_retry.go) allows two
additional attempts, after 30 and 60 seconds. Require verified cleanup,
permit revocation, reconciliation and fresh provider eligibility. A later
normal update creates a new run, generation and proofs. No extra batch
is scheduled. Success plus cleanup resets the counter. Stop or shutdown
cancels waiting. Never retry login, challenge, ownership change, unknown
failure, cancellation or uncertain cleanup automatically.

A privately confirmed Instagram `evidence/document_changed` can have a
separate explicit re-arm after both owners verify cleanup, the reader,
permission, Store state and remaining allowance. A lost response consumes
the attempt. A generic fetch error is insufficient. See [retry outcomes](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/daily-source-retry-policy.md)
and the [source-provider contract](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/native-source-provider-contract.md).

## Isolated QA

Keep the three package inputs at these paths. Their examples and receipts
apply to their named builds. Current development uses the [ordinary stable
executable](../README.md#choose-a-lifecycle-operation). A past authorization
or a generated package never grants a new native test.

| Package input | Boundary |
| --- | --- |
| [Application QA plan](x-application-native-qa-run-plan.md) | Isolated plan, retained-profile lease, separate database, read-only status and marker on a non-11122 port. One-use start consent. |
| [Development pilot](x-development-pilot-activation.md) | Sealed pilot preparation, verification and separately approved handoff or rollback. |
| [Daily development](x-daily-development-activation.md) | Ordinary build checks plus earlier sealed-package migration and rollback details. |

Manual QA admission is distinct from daily reuse. The selected
development-only start needs the current epoch, explicit acknowledgement
and one-attempt consent. No profile or authority comes from the request.
No retry inherits it. Use [synthetic fixtures](../README.md#authentication-fixtures)
first. For an older run consult the [native startup record](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/x-native-manual-pilot.md),
[original manual entry](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/x-manual-development-entry.md),
[Store reconciliation](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/x-manual-pilot-store-contract.md) and [identity ledger](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/x-identity-freshness-cache-design.md)
for the exact build in question.

The separate [Instagram reader diagnostic](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/instagram-reader-diagnostic.md)
requires an authorized idle Windows development split host, retained main
profile, trial configuration, both maintenance holds, the active epoch
and both acknowledgements. One admitted attempt per process, no automatic
retry, no account grant. Keep document and wire evidence distinct.
A disconnect cannot skip cleanup.

## Compare a forecast without changing live work

`captureBudgetStart` records admission headroom. `captureBudgetShadow`
compares recorded claims after publication. Inspect the [budget comparison](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/capture-budget-shadow.md)
and [resolver forecast](../internal/capturebudget/resolver_shadow.go)
separately from live decisions. An estimated stop does not establish
savings. Subtract overlapping evaluation before interpreting elapsed time.

[Capture shadow](../cmd/capture-shadow/) reads compatible earlier completed
runs to compare the first proposed source with the actual first claim.
`as_of` lacks historical pause and authorization state. `prospective` is
conditional on permission and can report `not_ready` or `no_sample`.
Compare `same` and `different` only for comparable terminal samples.
Protect the original first source when a proposed promotion cannot fit
historical key or browser demand. Keep Instagram recovery after dry runs
separate from ordinary low yield. [Profiles and comparisons](../internal/captureschedule/)
cannot change dispatch order.

**Next** · [From an accepted observation to a recommendation](RECOMMENDATION.md)
