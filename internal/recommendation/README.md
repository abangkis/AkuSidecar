# Current reference cases

Stage A uses the same local fixtures before and after the policy boundary.
The reference is AkuSidecar `728c118` (production code at `2c9de2f` with the
knowledge-read failure expectation aligned to the observed stage write).

| Input | Expected observation | Reference tests |
| --- | --- | --- |
| Empty | Complete without a candidate evaluation or a new item. | TestEngineEmptyCandidateCompletionCharacterizationEffects |
| Mixed | Keep source order at cold start. Under guarded feedback promote the eligible candidate and suppress the ordinary negative match. | TestColdStartPreservesSourceOrderAndFiniteBudget, TestGuardedLiveCanPromoteReplaceAndSuppressOrdinaryCandidates |
| Partial | Preserve usable items for calibration when a source fails. | TestPartialFirstUpdateStillSuppliesCalibration |
| Repeated | Add zero items for unchanged delivered evidence. Respect explicit resurfacing. | TestRepeatedExactEvidenceProducesZeroAdditions, TestEngineCandidateEvaluationCharacterizationSelection |
| Cancelled | Stop continuation and prevent a cancelled evaluation from publishing. | TestProgressiveDeliveryCancellation, TestEngineCandidateEvaluationCharacterizationEffects |
| Timeout | Preserve the evaluated prefix, defer the delta and release the worker. | TestBatchAIDeltaTimeoutKeepsPrefix, TestBatchAIQueueTimeoutReleasesWorker |

The host still owns acquisition and checks adapter grants. Expiry of an AI or
browser budget stops that work. Local selection uses the parent run context.
Publication rechecks the session, run, source and evaluation stage in the same
transaction that writes the assessments and items.

Run the additional boundary checks with
`go test ./internal/engine -run 'Test(CurrentRecommendation|RecommendationHost)'`.
They compare complete ordered decisions to the original selector, exercise
invalid proposals, and check one capture command and one inference with
synthetic usage of 101 input and 17 output tokens. These are accounting
fixtures, not measurements of live cost or latency.

New is the default for new sessions without a saved choice, including after
a full reset. Current is deprecated and retained for explicit rollback,
historical sessions and passive comparisons. Existing choices, including
Current, survive upgrades. Removal requires a separate decision.

## Stage D switch

Settings offers a separate action for the next batch. PUT
`/api/recommendation/next` takes a single version, `current-v1` (the original
selection-v1 policy) or `new-repeated-v1`. The saved choice survives restart.
A pending choice can be replaced before the next admission. The engine serializes
the write with session creation. Only one session can be admitted, so a switch
takes effect when the running session finishes or the reader cancels it.
Session coverage records version and eligibility mode. Legacy sessions use Current.
The queue shows original versions in preparation order. Switching does not reveal
or rerank anything, change discovery, or update provider or source settings.

New fits canonical feedback per source and never reads or writes Current's profile.
The host checks proposals before normal publication. New shares the two worker
slots and 100 ms deadline with passive evaluation. A failure ends that selection
without automatic retry under Current. Choose Current for subsequent batches.
Passive diagnostics require explicitly selecting Current first.

## Stage C development comparison

Use the development API only after the owner opts into a real prepared batch.
Every request below requires the header `X-Aku-Compare: new-repeated-v1`.
No saved flag enables this on subsequent checks.

* POST `/api/diagnostics/recommendation-comparison` starts one ordinary Prepare
  with its existing budget and buffer checks. Save the returned session ID.
  Do not retry an ambiguous start. Check the active session first.
* GET the same path with `?sessionId=<id>` to inspect aggregate counts per
  source. Check session status separately. A missing source may still be
  running or may have failed before selection. Only `compared` has measured
  counts. `empty` skipped text reasoning. Treat `capacity`, `timeout`, `failed`
  and `invalid` as missing comparisons, never as agreement.
* DELETE with the same ID cancels diagnostics and discards the report. It
  leaves the prepared batch alone. A new opted-in session, cancellation,
  learning reset, database cleanup, shutdown or 15-minute expiry also clears
  the report. The worker cannot reinsert a deleted report.

After a successful Current commit, the host copies the original candidate
pool, masks, feedback and decisions. New fits its own model and returns counts
only. No second capture, provider request, feedback, notification or publication
is available to it. Counts describe source selection before final composition.
`snapshotUs` measures the synchronous copy and admission check. `elapsedUs`
also includes scheduling and comparison. Neither measures end-to-end latency.

There are two slots per engine and no waiting queue. Results arriving after
100 ms are discarded. Only returning workers release slots. A worker that
ignores cancellation can retain its private copy until it exits. This limit
is appropriate for the trusted, pure comparison experiment. Use process
isolation before running code that requires forced termination, guaranteed
memory reclamation or independent crash containment.

## Post visibility and Personal Memory

Hide post replaces one Timeline card with an Undo control in the current
document. The same Timeline ID remains hidden across redraws, including in
AI Signals. Reload, Undo or eviction from the bounded Timeline clears it.
This is a presentation choice. It does not reclaim a slot, filter future
captures, update the preference ledger, change Personal Memory or contact
the source. Ads and automatic AI filtering keep their own controls.

Routine More on a surviving post from a completed or partial batch writes
a local recall reference in the same transaction as feedback. A forgotten
identity blocks recreation. Less after More retracts that post's contribution.
Saved membership, a full copy or other independent retention keeps the item.
Retraction alone creates no tombstone, so another More can restore a reference.

## Reader rules in New

Only explicit rules in the local editor and the optional Timeline correction
control enter this layer. A rule grants one use, local ranking in New on the
specified feed or all three supported feeds. No connector, reading history,
provider, notification or native action has a grant. Current, historical replay
and passive comparison keep their original inputs. More/Less retains its
canonical meaning. A local correction never appends a feedback event.

The engine resolves rules after provider evaluation and before scoring.
Writes serialize with local selection through the run receipt. A prepared
batch keeps its order. A stale editor must reload after another write or
reset. Learning reset removes rules in the same transaction as feedback.
Expired rules stay visible for inspection until forgotten. Earlier stored
decisions and backups are not retroactively changed.

Match exact topic tags after case and whitespace normalization. Source
overrides take precedence, including a pause. Expiration restores any broader
rule. Project and temporary rules require an end date. A project is a manual
time window, never an inferred SI project. More/Less rates a post and can
influence similar posts. The separate Timeline rule preview fixes a seven-day
window at review time and shows the local end time before saving. Cancel
discards the draft. Undo requires the exact saved revision, so it cannot
overwrite intervening edits. A matching tag on another source is independent.
An existing same-source rule, including an expired one, must be edited or
forgotten in Settings. Experimental rank adjustments average distinct matching tags (+0.12
or −0.12 with an additional −0.08 for familiar topics below 0.5 novelty).
Locked matches take precedence over unlocked hints. A positive lock sets a
floor on the preference score and cancels a learned veto. A negative lock
sets a ceiling and cancels a learned promotion. Both keep stronger feedback
in the requested direction and preserve the original discovery alignment.
A neutral lock clears learned ranking, including promotion and suppression.
Familiarity can still lower the score of low-novelty content. Tied opposing
locks with zero net adjustment are neutral. During cold start only the local
adjustment changes source order. Negative adjustments do not demote protected
updates. Existing evidence, continuity and capacity limits apply. These
weights are hypotheses pending evaluation.

## Presentation and delivery

Timeline explains the original selection from a retained decision code or an
active Inbox correction. Missing records stay unknown. The brief labels the
optional interpretation separately. Platform actions use the existing manual
source link. Corrections and More/Less remain local.

New bounds missed-post review and failed-run retries by KnowledgeRetentionDays
from capture run creation. The check uses the session's pinned policy, even
after rollback. It does not change deletion schedules or prevent undo.

PreviewDelivery is an offline policy simulation. No scheduler, notification
sender, permission grant or delivery history is installed. Both channels
require separate approval and opt-in. Quiet hours suppress both. A verified
urgent alert takes precedence over a due digest for the same resolved event.
Future integration must supply local time and confirmed delivery IDs.

## X resolver timing shadow

After terminal commit, the existing best-effort capture budget writer adds
`coverage_json.captureBudgetShadow.resolver` to prepared New sessions with
an X adapter v2 run. No follow-ups means no decisions. Missing telemetry
does not imply a successful forecast. No change is made to Bridge, admission,
AI calls, the 90-second AI window or the five-second Timeline reserve.

Version 1 freezes the medians from 52 historical batches. At queue time
subtract the remaining part of 9,857 ms since the previous capture ended
and 5,000 ms for capture (the X minimum exceeded the observed median).
At claim time the actual elapsed time already includes the wait. P1 tests
13, 14 and 15 seconds of resolver time. P2 prices an additional 11,305 ms
for evaluation with no resolver reserve. The combined policies apply both.
Each policy reports the first hypothetical stop or continues. Equality fits.

`remainingMs` is signed forecast headroom before the reserve. Compare
against the actual resolver invocation and diagnostics using the session ID.
`risk` counts assessments and selections whose first X observation would
be skipped. Unmatched keys, or absent risk on a stop, preclude a loss-free
conclusion. A forecast cannot establish whether inference would succeed.

To replay locally, point `AKU_RESOLVER_SHADOW_REPLAY_DB` at an existing
Sidecar database and run `go test -count=1 -v ./internal/store -run
^TestResolverShadowReplayHistory$`. This opt-in test opens the database
read-only and prints aggregate counts. It separates resolver timeouts
from deadlines reached before a call could start.

## Resolver admission

Prepared New sessions check the AI deadline after local matching and
shortlisting. If fewer than seven seconds remain, the comparison is
bypassed with `insufficient_resolver_time`. An already expired window uses
`batch_ai_deadline`. Both keep `resolverInvoked=false`. A timeout after
dispatch is recorded as a failed invocation. Exact source replays and
reader corrections still apply. Unverified comparisons retain separate
reports with Possible overlap.

Seven seconds is a conservative initial floor based on 37 successful
calls (fastest 7.47 seconds) out of 44 on the observed dev profile.
Recheck the floor when model latency changes. The 13–15 second capture
forecasts remain observational and do not control resolver admission.
