# Sidecar capture budget shadow v1

See the [shared budget contract](capture-budget.md) for the live claim gates.
This observer covers scheduled and Prepare batches with a starting budget.
Direct visible sessions have no additional capture budget fields. The observer
does not issue grants. A projected grant does not establish that an adapter
received it.

## Observation boundary

Admission copies the existing daily and automatic quota headroom into
`sessions.coverage_json.captureBudgetStart`. The automatic limit already
excludes the manual reserve. After terminal commit or explicit engine cancellation,
Sidecar replays the recorded claims in time order for both profiles. The existing
session coverage receives one `captureBudgetShadow` receipt, with no evidence
keys, text, URLs or command IDs. The observer is synchronous after publication
with a 250 ms context timeout. Failure is diagnostic only. An interrupted process,
an invalid interval, missing initial counters or an out-of-band cancellation can
leave no receipt. Do not count missing receipts as successful projections.

Each decision uses the elapsed deadline and preceding reservations at claim time.
The first request can draw its minimum and all free capacity. The 10 s and 12 s
profiles both protect two keys per source, scaled down to fit larger source sets.
An outstanding claim holds its grant. On completion replace the hold with measured
usage, including overruns. Each source's unused minimum becomes shared at the end
of its first command. A later request can reuse that capacity. This command
boundary approximates an adapter return until v2 terminal frames exist.
Normalized keys are counted once per source across all snapshots and commands.
Queue time uses creation through claim or unclaimed completion. Actual aggregate
browser time is the sum of claimed intervals, even when concurrent.

- Compare `grantMs`, `grantKeys`, `usedMs` and `usedKeys`. A partial decision
  means actual consumption exceeded at least one grant. It does not assert loss.
- `poolUsedMs` and `poolUsedKeys` measure admitted use beyond initial protection.
  Returns are reusable capacity. Never add all returns to estimate savings.
- `commandStatus` is the real outcome. `reason` is the projected decision or a
  recognized recorded guard. A failed command can still fit its resource grant.
  No grant is simulated for an unclaimed command. Polls blocked before a command
  exists leave no ledger row. The observer cannot infer their cause.
- The maximum is 95 s elapsed, 45 s claimed and 12 keys. The token ceiling is
  the minimum of 100k and both admission headrooms. Protect up to 25k for shared
  work. Resolution and detection can draw unused source allowance. Token checks
  use totals at terminal observation, excluding any later background charges.
  Unknown provider usage stays unknown. Local-only and bypassed work follow
  the existing model usage rules. No provider reservation is made.

## Offline comparison for A and B

The 57 scheduler sessions created between 2026-12-16 01:00:00 UTC and
2026-12-17 00:59:00 UTC had 57 shadow receipts. Thirteen crossed the source
reserve threshold. Twelve exceeded the combined 100,000-token ceiling, with
a peak of 166,143 tokens. These groups overlap.

Reconstruct each prefix in claim order using the original timestamps and
the protected profile's distinct key counts per command. Ignore unclaimed
commands. For LinkedIn, start with the full queued ceiling, carry the first
narrowed grant into the next delivery and compare incremental milliseconds
and slots with the persisted grant less prior use. All 78 claims matched
(57 initial and 21 follow-ups). The 17 X follow-ups retained their stored
timeout when used as an upper bound. The original uncapped X request was
unavailable. The replay isolated browser capacity with full token headroom
and synthetic keys. It cannot establish historical in-flight AI usage,
eligibility of rejected commands, or a change in live performance.

## Readback after activation

Use a read-only connection. Check both triggers separately. Compare coverage
before aggregating pressure or interpreting source differences.

```sql
SELECT json_extract(coverage_json,'$.trigger') AS origin,
       count(*) AS terminal,
       count(json_extract(coverage_json,'$.captureBudgetShadow.version')) AS measured
FROM sessions
WHERE completed_at IS NOT NULL AND json_type(coverage_json,'$.captureBudgetStart')='object'
GROUP BY origin;

SELECT json_extract(s.coverage_json,'$.trigger') AS origin,
       json_extract(p.value,'$.floorMs') AS floor_ms,
       json_extract(d.value,'$.source') AS source,
       json_extract(d.value,'$.reason') AS reason,
       count(*) AS commands,
       sum(json_extract(d.value,'$.poolUsedMs')) AS pool_ms
FROM sessions s, json_each(s.coverage_json,'$.captureBudgetShadow.profiles') p,
     json_each(p.value,'$.decisions') d
GROUP BY origin,floor_ms,source,reason;
```

Count total token overruns once per receipt. A source reserve breach alone
does not establish a total overrun. A missing receipt or unknown counter must
remain separate. The query groups by trigger and reports the measured peak.

```sql
WITH budget AS (
  SELECT json_extract(coverage_json,'$.trigger') AS origin,
         json_extract(coverage_json,'$.captureBudgetShadow') AS receipt
  FROM sessions
  WHERE completed_at IS NOT NULL
    AND json_type(coverage_json,'$.captureBudgetStart')='object'
), usage AS (
  SELECT origin, json_extract(receipt,'$.intelligence') AS state,
         json_extract(receipt,'$.tokenLimit') AS ceiling,
         json_extract(receipt,'$.reasoningTokens') +
         json_extract(receipt,'$.sharedTokens') AS total
  FROM budget
)
SELECT origin, count(*) AS terminal,
       count(*) FILTER (WHERE state IS NULL OR state='unknown') AS unmeasured,
       count(*) FILTER (WHERE state='source_limit') AS source_pressure,
       count(*) FILTER (WHERE state!='unknown' AND total>ceiling) AS over_limit,
       max(total) FILTER (WHERE state!='unknown') AS peak_tokens
FROM usage GROUP BY origin;
```

Compare the same sessions across profiles. Check real failures and protected
sources before interpreting projections. Never add actual costs across profiles.
