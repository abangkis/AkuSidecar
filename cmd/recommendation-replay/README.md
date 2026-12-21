# Offline recommendation replay

Stage B compares **per-source selection** before Timeline composition. The command reads eligible candidate assessments, including rejected ones. It never starts Sidecar. Current remains the only live policy.

## Finding

Carry **new-repeated-v1** into passive comparison first. It restored 161 previously suppressed candidates, including 141 with one recognized tag. It kept all 35 promotions and displaced one ordinary X candidate at capacity. It respects repeated negative evidence that the broader variant ignores. This is a trial recommendation. The threshold of three is an experimental choice.

| Selection metric | Current | new-sparse-v1 | new-repeated-v1 |
| --- | ---: | ---: | ---: |
| Selected on Instagram | 266 | 318 | 290 |
| Selected on LinkedIn | 434 | 574 | 503 |
| Selected on X | 672 | 771 | 739 |
| Total selected | 1,372 | 1,663 | 1,532 |
| Preference vetoes | 567 | 137 | 309 |
| Restored relative to Current | — | 292 | 161 |
| Current selections displaced | — | 1 | 1 |
| Current promotions retained | 35 | 35 | 35 |
| Protected selections lost | — | 0 | 0 |
| Sessions with candidates but no selections | 185 | 127 | 157 |

Current replay matched **2,692 of 2,692** stored selected flags across 904 prepared sessions and 1,479 completed source runs. The no-preference selector admitted 1,725. Of 389 Current vetoes on candidates selected by this baseline, 262 involved exactly one known tag. Of those 262, the negative support came from one distinct item in 104 cases, two in 37 cases and at least three in 121 cases.

The two variants restore 58 and 28 previously empty sessions respectively. Both variants preserve the existing ranking signal. Removing a veto still leaves evidence checks, baseline admission and capacity constraints in force. For example, the repeated variant removes 258 vetoes but only 161 turn into admissions.

### How to interpret disagreements

- A single Less on one item tagged with two topics counts as one observation. Both variants let the preference change rank while withholding the veto.
- Three distinct Less items for one topic can sustain a veto in the repeated variant if the original negative alignment threshold is met. A shared tag may still cover several unrelated interests.
- The single displacement was an ordinary X admission with no known tag. A restored candidate took the last slot. Check this trade-off during passive review alongside the LinkedIn additions.
- Historical feedback is biased toward displayed items. An added candidate is an opportunity to review relevance. The counts cannot establish reader benefit, observed false positives, later provider cost or final published yield.

## Method and boundaries

The reference is AkuSidecar `183c4e5`. The local run used complete days from 22 November through 19 December 2026 in Jakarta. Retention had removed the beginning of the earlier 2,868-assessment audit. The narrower window retains its original end date. No expired records were recovered.

1. Open a single local SQLite read transaction with `mode=ro`, `query_only` and in-memory temporary tables. Read the active learning ledger directly. Skip live model loading, ledger synchronization and all application services. Output aggregate counts only.
2. Use completed source runs from completed or partial prepared sessions, with decisions before the cutoff. Require an eligible continuity occurrence. The input is already downstream of capture and continuity. This window had no recorded previously-delivered rejection. The recorded flag is used only for the mismatch check. A different window with mismatches needs investigation before interpretation.
3. Freeze context at session start. Only earlier events qualify. Keep the latest active event per source and evidence identity with routine, correction and calibration precedence for ties. Reject windows crossing a reset. Fit separate in-memory models for each event position (41 in this sample). The New support schema is `new-support-v1`. No derived state survives the command.
4. Use the recorded per-source cap, assessed evidence and material updates, with `guarded_live` fixed for every policy. Break ties by evidence key because stored insertion order already reflects Current. The existing discovery lane is deterministic. No random draw is needed. The parity check covers membership, not original rank, later corrections or cross-source composition.
5. Both variants use the same strength calculation as Current. Confidence here measures distinct negative tags and distinct supporting items. Sparse permits a veto only with at least two of each. Repeated also permits a veto with three distinct negative items supporting one negative tag. Both still require Current's veto conditions. Neither changes promotions.

## Reproduce locally

Run from the repository root with the Go dependencies already cached. Use a local file and whole UTC seconds. The end is exclusive. Retention and later feedback deletions can change a future replay even at the same cutoff.

```powershell
$env:GOPROXY = 'off'
$window = @('-db', 'runtime/aku-sidecar.db', '-from', '2026-11-21T17:00:00Z', '-until', '2026-12-19T17:00:00Z')
go run ./cmd/recommendation-replay @window
go run ./cmd/recommendation-replay @window -respect-repeated
go test ./cmd/recommendation-replay ./internal/recommendation/... ./internal/preference ./internal/selection
```

On the reference run, two executions of each variant returned identical JSON. Automated fixtures cover time boundaries, replacement of feedback, independent support, rank and discovery parity, read-only access, reset handling and output minimization.
