# Capture budget and adapter contract

## Prepared batch AI deadline

The synchronous planner, candidate evaluations (including progressive
deliveries) and semantic resolver share a cutoff 5 seconds before the
95-second batch target. Queueing and provider execution use the same
remaining interval, measured from the persisted session creation time.
Resuming a batch cannot renew the allowance. Earlier caller cancellation
and provider timeouts still apply.

The reserve leaves time for local composition and persistence. It is a
target, since capture, cancellation cleanup and local writes can also take
time. A provider must honor context cancellation. Visible updates, background
work after finalization and the global provider timeout are unchanged.

An expired evaluation with no usable result fails that source. If only the
delta expires, keep the validated prefix and report deferred keys in
`progressiveDelivery`. Never record assessments for skipped keys. An
expired semantic resolver uses the local path before invocation or records
a failed invocation if already running. Timeline composition keeps its
original context. Look for `batch_ai_deadline` in the run failure, progressive
receipt or semantic trigger reason. This cutoff does not reserve tokens.

## A and B — shared host contract and allocation

Sidecar owns the batch objective, eligible sources, deadline, resource limits,
permissions, pacing, cancellation, browser leases and AI spending. The adapter
owns source extraction, navigation and its progress signal. LinkedIn, X and Instagram decide
whether another delivery is useful under the remaining grant. A sequence number orders results and carries no
authority to spend more.

| Path | Claim policy in this change | Continuation owner today |
| --- | --- | --- |
| Prepared LinkedIn Bridge with v2 enabled | Cumulative grant, deadline and slots, checked at every claim | LinkedIn reports progress at each productive frontier, Sidecar rechecks admission |
| Prepared X Bridge with v2 enabled | Cumulative grant, deadline and slots at every claim | X requires a complete, productive frontier and verified overlap on return |
| Prepared X Bridge with v2 disabled | Existing timeout capped only on the follow-up | Local or model planner in Sidecar |
| Prepared Instagram Bridge with v2 enabled | Cumulative browser time, slots and deadline | Instagram checks for an unseen mounted post before requesting progress |
| Instagram with v2 disabled, Facebook, other legacy paths | Existing behavior, no new grant | Existing source policy |

Visible sessions, targeted actions, Daily workers and recapture do not opt in
through this change. The same Go contract can be tested for all four sources.
The paired Sidecar and Bridge v178 candidate includes Instagram DOM v9.
No database migration is required.

### A — fields on an admitted command and observation

[Grant, Delivery and Frame](../internal/capturebudget/contract.go) define the
common budget fields. This example shows the first claim with three sources.
The first two objects are command fields and the last sits in observation coverage.

```json
{
  "adapterGrant": {"version":2,"grantId":"g","source":"linkedin","deadlineMs":1700000095000,"browserMs":21000,"maxKeys":8},
  "adapterDelivery": {"seq":1,"usedMs":0,"usedKeys":0,"final":false,"expiresAtMs":1700000021000,"remainingKeys":8},
  "adapterFrame": {"version":2,"grantId":"g","seq":1,"browserMs":7000,"stop":"progress","stream":true}
}
```

Deadlines and expiry are Unix milliseconds. Browser durations are cumulative
milliseconds within the grant. The queue supplies sequence, prior use and finality.
The host adds per-command expiry and remaining slots at claim. Identity overlap
and navigation fields remain in the transport. The source must match the run.
Reject a different grant, sequence gap, regressing counter or progress on a
final command. The first missing frame permits legacy fallback. Once negotiated,
a missing frame fails. Terminal frames are `complete`, `no_gain` and
`exhausted`. Command failures use existing failure handling. Keep accepted
evidence when a continuation is denied. Recheck ownership before every claim.

### B — allocation and return

[Batch.Claim](../internal/capturebudget/claim.go) runs on a transaction-local
snapshot after the pacing and single-claim checks. A planning estimate reserves
nothing. The live calculation uses the protected profile only. The
[shadow observer](capture-budget-shadow.md) compares both profiles after completion.

After a long system suspend, a later source may receive its first offer
after the 95-second batch deadline. The store records that expired Bridge
offer as an unclaimed failure in the transaction that creates it. The engine
then advances or finalizes without waiting for the next browser poll.
This check can only reject a new, bound initial offer. Live offers still
require claim-time admission. Follow-ups retain their accepted observations.

1. Charge completed browser intervals including failures. Count distinct keys
   once per source. An open claim blocks dispatch. Queue time reduces elapsed
   time only. A peer awaiting its first grant keeps its minimum.
2. Clip the next allowance to the shared remainder, batch deadline and the
   existing offer. For a cumulative offer, subtract the larger of measured and
   reported duration and subtract prior discovery slots. Reject a window below
   the transport minimum. Preserve the original timeout for legacy X as an upper bound.
3. Persist the narrowed limits with the claim. When it ends, the ledger records
   actual use. Replaying the ledger releases unused capacity without a second
   credit. Overruns remain charged. A live offer has no realized return yet.

For example, with three sources, the first can receive 21 s and eight slots
while each peer keeps 12 s and two slots. If the first uses 7 s and one slot,
the next source can receive 26 s and nine slots before tighter limits apply.
The first source cannot reclaim more than the remainder of its own grant.

AI admission uses measured source and shared costs and the existing daily and
automatic headroom. Unknown usage blocks a budgeted claim. In-flight AI calls
have no reservation here. Compare the sum of source and shared usage to the
effective limit separately from the source reserve check. Hard provider
reservations and adaptive allocation remain outside A and B.

## C — adapter-controlled progressive delivery

The Sidecar receiver supports a sequence of deliveries under one grant.
The two-command LinkedIn pilot remains the compatibility path for an unflagged frame.

An adapter opts in with `stream: true` on the first v2 frame. Sidecar pins that
choice in each subsequent `adapterDelivery` and requires matching frames.
A legacy LinkedIn first frame with no flag retains a final second command. The
sequence is one-based. From the initial offer, `acquisitionRound` mirrors the
sequence for diagnostics and `maxAcquisitionRounds` is omitted.
Each continuation requires a fresh command claim under the same grant.
The next cursor comes from the latest observation. Charge all discoveries
across the run, including those removed later by continuity filtering.
Stop on a terminal frame, no additional discovery, missing continuation,
insufficient budget, expired deadline or refusal by an existing guard.

An empty first prefix has an explicit empty checkpoint. Except for prepared
New X streams, only the first prefix is evaluated while capture continues.
Sidecar evaluates outstanding keys at the end, after reconciliation,
ad separation and continuity filtering.
Repeated keys do not generate new assessments. A failed follow-up preserves
accepted evidence. Cancellation invalidates the checkpoint and subsequent
results. A replayed command is rejected without adding another observation.
A pending or interrupted prefix cannot authorize a further continuation.

Run `go test ./internal/engine -run TestProgressiveStream` for four deliveries,
overlap, sequence gaps, replay, cancellation, partial failure and exhaustion.

## G — Legacy round limits

For prepared Bridge feeds, each source's progressive flag controls the
initial grant. A negotiated stream can continue past sequence two even
when `capture.maxAcquisitionRounds` is one. Remaining time, key budget,
verified progress and adapter stop signals govern continuation.

Keep the required setting for the legacy planner (including visible updates,
disabled flags and LinkedIn declining the offer) and the non-streaming
LinkedIn pilot. One suppresses their follow-up and two allows it. The
legacy Bridge payload retains its fixed two-command format. Target and
recapture commands keep their single-command limits. Daily capture still
bypasses follow-up planning.

## F — Prepared Instagram capture and Facebook contract fixtures

The development configuration enables `capture.instagramProgressiveV2`.
The default is false when absent. With the flag enabled, prepared Bridge
feeds receive a grant at the first claim. A missing stream
frame fails validation. The AI acquisition planner is bypassed for this path.
Candidate evaluation, continuity, ad separation and the separate vision
queue retain their roles. Drain active work before disabling the flag for
new sessions. This restores the previous planning path.

Before restoring the feed, Instagram checks the viewport for another mounted,
identified post below it. A native shortcode seen in an earlier snapshot or
delivery is not new. Progress requires a complete DOM capture, movement,
a new final-viewport candidate, a native anchor and an unseen next post.
The next claim must fit the continuation and scroll settles plus one second.
An inaccessible anchor ends the continuation without admitting unrelated
evidence. Bootstrap JSON is terminal, limited to the initial allocation and
cannot replace a DOM continuation. Late hydration can hide an unseen post
at decision time. Check missed relevant posts in live comparisons.

### Planning evidence and limits

The local development ledger contained 109 Instagram runs with a batch
budget receipt from 2026-12-17 01:51 through 2026-12-19 10:07 UTC
(108 completed, one failed). The 33 acquisition planning calls used
686,562 input plus output tokens and 177.168 aggregate invocation seconds.
All 13 stops had no movement. All 20 requests had a complete capture and
a productive final viewport. Those continuations consumed 85.535 browser
seconds. One added a candidate, which was not selected.

Replaying the recorded observations with the protected profile and measured
claim durations reproduced all 13 stops. For the other 20, the decision
depended on the unseen-post check. Historical observations do not retain
offscreen DOM identities. These totals are historical costs, not measured
savings. Compare actual v178 grants, stops, additional selections, time and
tokens with v177. Reconsider model planning if deterministic stops miss
valuable posts and the model can recover them within budget.

Facebook remains outside live delivery. The offline contract fixture
checks an initial allocation, cumulative time, overlap, replay rejection,
terminal no-gain and key exhaustion. A separate engine test rejects live
Facebook frames. No Facebook browser or account is required.

## X3 — Offline replay of X continuation opportunities

Run from the Sidecar root with an explicit local database. The replay uses
one read-only snapshot and prints aggregate counts and milliseconds only.
Omit the optional UTC cutoff to include earlier New batches.

```powershell
$env:AKU_X_REPLAY_DB = (Resolve-Path -LiteralPath ./runtime/aku-sidecar.db).Path
$env:AKU_X_REPLAY_SINCE = '2026-12-23T18:23:00Z'
go test -count=1 -v ./internal/store -run '^TestXOpportunityReplayHistory$'
```

Compare the same completed X runs in prepared New sessions, including partial
sessions. Each scenario stops at most once. `negative` stops at queue time
on an explicit false from the previous observation. `combined` uses the P1/P2
forecast at queue and claim with 13, 14 or 15 seconds reserved.
`combined_negative` requires both conditions. Missing signals remain unknown.
The forecast keeps the original evaluation estimate fixed across scenarios.

Evaluated and selected counts cover keys first seen from the stop onward.
Unmatched keys lack a known first observation. Wait runs from queue to claim
or retirement, and capture from claim to completion. A claim-time stop
excludes the preceding wait. Overlap counts the union of X evaluation
intervals estimated from invocation completion and duration. Other sources,
reranking and resolver work may also affect latency.

In the first six v189 batches, nine follow-ups included one unclaimed command.
Six signals were negative and three positive. Stopping on negative alone
exposed one delivered item. All three combined reserves with a negative
signal stopped the same fourth capture, exposing zero selected keys.
Of 14.842 seconds in that command, 10.082 overlapped evaluation.
The remaining 4.760 seconds are observed exposure, not measured savings.
Do not use this small sample to enable a runtime gate.

## E — Prepared X stream and pacing

The development configuration enables `capture.xProgressiveV2`. The flag
defaults to false. With the flag enabled, a prepared X Bridge feed uses
the v2 grant from its first claim. X
must return a stream frame on each claim. A missing frame cannot start a
separate planner path. Drain outstanding work and disable the flag to use
the previous local or model planner for new sessions.

X asks to continue only after a complete capture with successful scrolling,
a native anchor, remaining budget and a fresh final candidate or a verified
unseen post ahead. The optional X probe also runs on productive final
viewports. A false `frontier.unseenAhead` means the bounded scan found no
match. An absent field means unknown. Neither vetoes a fresh candidate.
The next capture checks overlap before admitting evidence. Repeated native
IDs cost no additional slots. Separate status IDs with identical text remain
distinct. A depleted allowance stops scrolling. The host can still decline a
request at queue or claim time. The sequence is independent of the legacy
round cap once a stream starts.

For prepared New and Personal Value X streams, Sidecar stops before a third
capture if every identity in the first two frames was classified as unchanged
and skipped, and the second frame explicitly reports `unseenAhead=false`.
The receipt records `x_unchanged_no_unseen_ahead`. Missing evidence, a pending
evaluation, or an unclassified identity prevents this stop. A negative probe
alone never rules out a second capture.

Before queuing an X stream continuation, Sidecar checks the remaining
cumulative grant and the shared budget at the earliest allowed claim. An
active capture contributes only its elapsed cost. If an older queued peer
can start first, Sidecar estimates its cost using the shortest of at least
two successful captures by that source in this batch. The peer must have
enough grant for that estimate. If this leaves less than the X minimum,
the receipt records `x_peer_window_estimate` and `peerEstimateMs`. This
forecast can be wrong if the peer finishes faster or never runs. It neither
reserves time nor replaces admission at dispatch.

For prepared New and Personal Value X streams, Sidecar marks the checkpoint pending in the
same transaction that queues each continuation with eligible evidence.
The run worker evaluates only outstanding keys while the browser can claim
the next command. Each nonempty delta can add one AI call. Current retains
first-prefix overlap only. Final selection waits for both paths. A failed
capture keeps assessed evidence. A failed or interrupted evaluation fails
closed until explicit retry. At the batch deadline, only the final pass
counts unassessed keys as deferred.
Visible, targeted, daily and non-Bridge X capture paths retain their previous
behavior.

Before queuing progressive X or LinkedIn follow-ups, Sidecar projects the
earliest claim from the source pacing policy, including deterministic jitter
and temporary backoff. The planning receipt records spacingWaitMs and
minimumCaptureMs. Waiting consumes elapsed time only. Projection reserves
nothing and an active peer's final cost remains unknown until claim.
Insufficient time ends planning with insufficient_capture_window.

The X minimum is the larger of five seconds and the configured continuation
and scroll settles plus one second. Two baseline captures took about 4.3 s.
LinkedIn keeps its adaptive recovery with a one-second minimum. At claim
the protected budget is recalculated. Legacy X receives a reduced captureTimeoutMs
when necessary. The stream uses expiresAtMs and remainingKeys. Browser work
already in progress and concurrent AI usage may still be outstanding at claim.
Drain in-flight work before rollback.

Offline comparison on the first three prepared v176 batches on 2026-12-19
(08:25–08:29 UTC) used stored snapshots and projected claim limits. The new
policy reproduced the one continuation and two initial stops. It retained
all recorded evidence. The historical continuation used 4,350 ms of browser
time and added two keys. One matched a stored candidate assessment and
neither was selected. The second evaluation used 25,893 tokens. These are
historical costs. Replay cannot measure new latency, relevance or model usage.

The wider replay used 99 completed X runs with settled, fitting claims from
2026-12-17 01:51 through 2026-12-19 08:28:45 UTC. It applied the v177 key
counter and frame policy to recorded snapshots using the protected profile's
projected limits and recorded claim durations. It did not simulate new pages,
provider calls, pacing or the host's final admission decision.

- The old path used 949.47 browser seconds and 2,266,742 X tokens overall.
  Its 32 follow-ups used 136.90 browser seconds, added 29 distinct keys,
  and had 13 matching assessments, seven selected.
- Of 67 single-command runs, 55 still stopped. Twelve requested progress
  where the old host skipped planning after continuity filtering.
- All 32 recorded follow-ups remained reachable at the adapter decision
  level. Eight indicated progress again, 23 reported no gain and one ran
  out of allowance. No recorded blocks were dropped by the slot filter.
- Verify actual incremental selections, claim duration and token use on
  live runs, especially when the first eligible set is empty.

On 2026-12-15 between 00:00 and 18:32 Jakarta time, 6 of 13 historical
prepared X continuations added zero candidates. For those six, the mean
of min(evaluation duration, queue wait + follow-up capture) was 11.46 s.
This estimates possible overlap under the old workload. It does not measure
batch speedup. Compare claim times, progressiveDelivery counts, evaluation
usage and final item counts on matched runs after activation.

## D — LinkedIn Bridge stream

On a claimed initial delivery with a live allocation, Bridge v176 opts in.
Each nonterminal command can advance again only after scrolling, discovering
new evidence at the last snapshot and saving a usable anchor. The adapter
checks the remaining slots and time again before sending progress. A repeat
without gain ends discovery. The sequence orders checkpoints and does not
extend the grant.

Only the preceding command supplies anchor positions. Earlier identity
signatures remain private to the document to recognize overlap across gaps.
Each checkpoint binds the next sequence. Skips, replays and an unverified
first snapshot cannot authorize new evidence.

`capture.linkedInProgressiveV2` is enabled in the development config and
defaults to false when absent. It applies to prepared updates (scheduler and
Prepare) using LinkedIn Bridge.
Existing target, calibration, permission and daily acquisition gates apply.
Drain in-flight commands before replacing either component. Disable the flag
for new sessions to roll back.

The queued grant is a ceiling. Inside the serialized claim transaction,
Sidecar computes a live allocation using the protected profile (12 seconds
and two slots per unstarted peer, scaled down when necessary). The ledger
charges settled claim intervals including failures and distinct observed
keys per source. Queued work spends elapsed time only. Active browser claims
prevent dispatch. The allowance cannot exceed 45 seconds and 12 keys across
the measured batch, the original grant remainder or the remaining 95-second
batch window. These bounds apply to negotiated streams.

Admission checks recorded model usage against the smaller of the starting
daily allowance, automatic allowance and 100k token ceiling, protecting up
to 25k for shared work. Missing provider counters block admission. Calls still
in flight have no final usage yet. This is not a token reservation system.

The persisted claim payload carries a cumulative `adapterGrant` and per-command
`adapterDelivery.expiresAtMs` (Unix milliseconds) and `remainingKeys`. Prior
native identities can repeat for overlap without consuming another slot.
Bridge checks time before and after readiness and between snapshots. It stops
scrolling when the next settle cannot fit or slots are exhausted. Work already
in progress, focus restoration and cleanup can finish beyond the allowance.
The ledger charges actual elapsed browser time. A denied continuation records
`adapterAdmissionStop` and finalizes the accepted evidence without a new claim.

LinkedIn v2 uses one discovery counter for slot accounting and progress.
A unique exact match on normalized author and substantial text can link a
text-only observation to a native post. Conflicting native IDs stay separate.
The original evidence remains intact for Sidecar reconciliation.

Bridge holds a short-lived checkpoint in the isolated feed document. A
continuation consumes it once and checks the grant, lease, URL, scroll root
and requested anchor. The overlap position can be zero. Passive probes at
the requested position and nearby viewports share the remaining time and
scroll allowance. Only a verified first snapshot admits the follow-up.
The LinkedIn continuation trace records positions, counts, readiness, match
type and stop reason without post content. Check `coverage.linkedInContinuation`
on success and `details.linkedInContinuation` for anchor failures. Existing
tab ownership and navigation checks still apply.

The transport carries one observation per command. Only the unflagged
compatibility path is limited to two deliveries. The envelope `adapterDelivery` provides the expected sequence,
previous cumulative browser time, used keys and final flag. The adapter sends
`coverage.adapterFrame` with version, grantId, seq, cumulative browserMs and stop.
The validated observation supplies evidence and the existing frontier supplies
navigation. The adapter reports progress only on a productive frontier with an
anchor. A missing first frame uses the legacy planner. After negotiation a
missing, mismatched or regressing frame is rejected. Command claims fence replay.

When progress is admitted, the follow-up command and pending evaluation marker
commit together. An unchanged first delivery may continue on progress.
An empty eligible prefix is recorded as a completed empty result in the queue
transaction. A null checkpoint means a pending or interrupted evaluation.
AI can evaluate the first eligible evidence while Bridge continues. A private SQLite checkpoint survives until successful selection or
cancellation. Final evaluation uses remaining keys after identity reconciliation
and continuity filtering. No new keys means no extra AI call. A failed browser
continuation can finalize the prefix. An interrupted initial evaluation fails
closed after browser retirement and requires explicit retry. A successful prefix
is retained across a failed delta. Selection and publication still happen once.

Check `acquisitionPlanning.mode` for `adapter_v2`, and `progressiveDelivery`
for initialKeys and additionalKeys on incremental runs. Compare wall time,
provider invocations, tokens, unique evidence and delivered items with legacy
batches before widening rollout. Overlap alone does not prove a latency win.

## Objective and units

Maximize distinct, relevant information delivered across enabled sources within
a common deadline. Track selected organic evidence as an observable proxy,
then check novelty, event merges, source coverage, failures and user feedback.
Do not reward raw volume or require a source to fill an allowance.

| Per batch | Target | Simulation ceiling | Meter |
| --- | ---: | ---: | --- |
| Time | 55 s | 95 s | Elapsed from session creation through finalization, including queues and AI |
| Capture | 35 s | 45 s | Sum of claimed browser command intervals across sources, including failures |
| Capture slots | 8 | 12 | Distinct normalized evidence keys per source run, summed across the batch |
| Intelligence | 50k | 100k | Input + output + reasoning output, following internal/store/auto_update_usage.go |

Use a monotonic batch deadline in production. Parallel work shares elapsed time
but consumes separate browser and model resources. Queueing consumes time only.
A timeout must still release or safely reconcile the browser lease. Never skip
cleanup to meet the deadline. Meter real use even for rejected or late results.

An unchanged repeat within a run consumes browser time but no additional slot.
An unchanged item from earlier batches consumes a discovery slot on first sight
in this batch. Apply continuity checks before evaluation. Fresh and changed
evidence may proceed. Edits under an already accepted key update evidence without
a second evaluation in that run. Defer conflicting classifications for review.
Route confirmed labels to Ads using the platform evidence rule in
internal/httpapi/web/timeline-rendering.js. They consume discovery and actual AI
cost, contribute zero organic yield and stay separate from organic evaluation
in the proposed protocol. Never infer ads from text alone.

## Initial allocation for shadow testing

For the measured three eligible sources, reserve 12 s and two slots each,
leaving 9 s and six slots shared. Each source may draw from the pool while its
peers retain their unused minimum. A minimum protects an opportunity, not a
guarantee of successful capture. Release unused protection on terminal return.
Do not transfer unused time past the batch deadline. For fewer eligible sources
return the unused share to the pool. For larger sets, scale minima to fit before
admission and rotate priority across batches when even one slot each cannot fit.
The replay is scoped to three sources.

Protect 25k tokens for event resolution and detection. Initially at most 75k are
available for source reasoning and planning together. Shared work can use any
unused source allowance after settlement. If its estimate still exceeds the
remaining batch quota, defer optional work and report unresolved items without
asserting a merge. Existing daily, automatic and manual reserve checks always
take precedence. Reserve once per operation ID, reconcile with measured usage once,
and hold unknown costs pending reconciliation. Never reset a quota on retry.

## Target protocol for later migration and offline replay

Sidecar binds a grant to one session, run, source, adapter capability, browser
lease and document. Browser ownership, permission, pacing, cancellation, access
challenges and any user pause are authoritative before every dispatch or renewal.
The adapter chooses discovery, scroll, retry, continuation and when to stop.
No command count, round number or source-specific selector is part of v2.

The offline receiver models the following subset, with times in milliseconds.
The binding and token ledger live on the Sidecar side. The adapter cannot call a
provider directly or increase the grant. The goal is fixed to novel feed evidence.

```json
{"version":2,"grantId":"g","source":"x","deadlineMs":95000,"browserMs":12000,"maxKeys":2}
{"version":2,"grantId":"g","seq":1,"browserMs":4000,"entries":[{"key":"k","ad":false}],"stop":"progress","cursor":null}
{"version":2,"grantId":"g","seq":2,"browserMs":7900,"entries":[],"stop":"exhausted","cursor":"local"}
```

- Negotiate v2 explicitly. Absent capability keeps the existing legacy planner
  and Observation path. Version 1 here is a local normalization wrapper for that
  path, not an existing wire version. Never downgrade and repeat an in-flight job.
- Sidecar derives keys and ad flags from validated evidence. Entries reference
  accepted blocks, never arbitrary adapter-selected IDs. Time uses the same
  origin as the local grant clock. Validate cumulative browser usage against
  Sidecar measurements. Keep each grant serialized within the source run.
- Sequence starts at one. Exact retries have no effects. Reject conflicting
  retries, gaps, regressions and overspending atomically. Persist accepted keys
  and evaluation intent in one transaction in production. The fixture uses an
  in-memory map shared across continuation grants. Evaluation means eligibility
  for continuity filtering, never an automatic model call.
- A progress frame retains its reservation. Terminal outcomes are complete,
  no_gain, exhausted, blocked or failed. Preserve accepted partial evidence,
  release unused allowance once and expose the reason. Only exhausted can offer
  an opaque cursor. Bind it to the original run and document, consume it once
  under a fresh grant after rechecking admission. Expired or revoked work cannot
  add evidence. Reconcile actual outstanding charges independently.
- In the example 4,100 browser ms and one slot return. The second frame reports
  cumulative usage of 7,900 ms. The first 4,000 ms are already included.

## Reproducing the assessment

From AkuSidecar with Node 24 and an explicit local ledger path, run

```powershell
node --test scripts/capture-budget.test.mjs
node scripts/capture-budget-replay.mjs <database-path> 2026-12-15T08:53:00Z
```

The script uses read-only SQLite with a single consistent snapshot and prints
aggregates only. It selects completed, partial and failed scheduler batches with
exactly one run each for Instagram, LinkedIn and X. The last 48 hours are a
subset of seven days, not an independent test. Later retention can change counts.
The ledger spans multiple runtime versions. Legacy observations and simulated
per-snapshot v2 frames agreed on ordered evaluation keys, ads and key counts for
706 observations including 248 in the shorter window. No live transport tested.

| Policy | Capture fits 7d / 48h | All budgets fit 7d / 48h | Organic keys exposed by capture 7d / 48h |
| --- | ---: | ---: | ---: |
| Equal partitions, 15 s and 4 slots | 62 / 32 | 48 / 31 | 96 / 26 |
| Protected 12 s and 2 slots, no return | 162 / 71 | 111 / 61 | 19 / 2 |
| Protected 12 s and 2 slots, return | 169 / 72 | 115 / 62 | 18 / 2 |
| Protected 10 s and 2 slots, return | 182 / 74 | 124 / 64 | 22 / 1 |
| Protected 12 s, return and 25k AI reserve | 169 / 72 | 115 / 62 | 18 / 2 |
| Pool without minimum | 184 / 76 | 126 / 66 | 22 / 1 |
| Targets as ceilings, protected 10 s and 2 slots | 23 / 11 | 4 / 3 | 114 / 28 |

Denominators are 259 and 81 batches. Selected evidence counts were 261 and 82,
including two and one labeled ads respectively. The 25k shared reserve covered
134/141 and 50/50 nonempty shared charges before returns. A 20k reserve covered
6/141 and 2/50. A 30k reserve covered all but constrained source spending more.
The 95 s elapsed limit alone fit 146/259 and 72/81 batches.

Replay preserves observed claim order. It uses hindsight for each indivisible
command cost and the last completion of each source. A denied prefix blocks later
commands for that source. Unclaimed commands have zero browser time. Failed claims
can include long stalls. Original elapsed and AI costs are held constant even
when capture would change. A fit can include historical failures. Exposure counts
selected organic keys first found in denied commands. It does not predict lost
items, reranking, time saved or additional discoveries. The 12 s option exposes
fewer keys over seven days. The 10 s option fits more batches and exposes fewer
keys over 48 hours. Compare both in shadow mode before choosing a default.

For the next migration, verify replay and cancellation across more than two
deliveries before enabling any additional source. Compare cost, starvation,
time to first useful result and final latency on matched batches. Keep the
current transport and deployment unchanged until separately approved.
