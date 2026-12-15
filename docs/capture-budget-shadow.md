# Sidecar capture budget shadow v1

The [budget proposal](capture-budget.md) describes the offline comparison.
The runtime observer covers newly admitted scheduled and Prepare batches.
Direct visible sessions have no additional capture budget fields. No adapter
protocol, settings, browser permissions or dispatch behavior change.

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

Compare the same sessions across profiles. Check real failures and protected
sources before interpreting projections. Never add actual costs across profiles.
