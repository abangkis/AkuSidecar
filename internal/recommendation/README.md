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

## Next-batch policy and historical receipts

New (`new-repeated-v1`) is the default. A stored `current-v1` choice resolves
to New for future admissions without rewriting the settings row or past
receipts. Unversioned sessions retain Current. Only sessions already pinned
to Current can finish on it. The old Current comparison cannot start a batch.
Calibration calls the shared preference fitter independently.

PUT `/api/recommendation/next` changes only future admissions. The engine
serializes the change with session creation. A running session, prepared
items and their reveal order keep their original versions. Unsupported or
unavailable choices fail closed. Select New explicitly to recover.

## Personal Value development pilot (G3)

The ordinary development host requires both the dev flag and deployment
mode `development` to expose `personal-value-v1`. Other deployments and the
isolated manual database retain their own startup paths. Opening the store
does not switch a reader's choice. Use Settings → Recommendations → Timeline
recommendations to select Personal Value or return to New for future batches.
The saved selection survives restart. New remains the default for a clean
installation. Rolling back changes no profile or prepared batch.

The one-shot and passive Personal Value shadow workers, endpoint and UI
have been retired. Each source runs a single selector. The on-demand
preview of recent posts uses the local feedback profile and existing items.
It never subscribes to upcoming captures.

Personal Value scores original source assessments before New's filtering.
It reads a local snapshot of the C3 sidecar after provider work. A missing
profile starts empty. Unreadable data fails selection without a fallback.
Private notes are discarded. More/Less stays with New. Source selection enforces exclusions,
protection, explicit reader rules and capacity. Global composition keeps
protected Personal Value picks ahead of ordinary ones at the same budget,
with the existing separate duplicate limits. Only the host publishes.

The C3 profile remains in the existing `.value-preview.db` file beside the
main database. The pilot keeps that profile in place. A main database
backup or reset does not include this file. Restoring or migrating feedback
between installations is outside this pilot.

There are two slots per engine and no waiting queue. Results arriving after
100 ms are discarded. Only returning workers release slots. A worker that
ignores cancellation can retain its private copy until it exits. This limit
is appropriate for the bounded local selectors. Use process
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
control enter this layer. A rule grants one use, local ranking in New and the gated Personal Value policy on the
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
