# Shared evidence and topic rotation rehearsal

The offline runner reads local historical decisions in query-only mode.
It prints aggregate metrics only. The vocabulary and cutoff belong to one
historical topic and must not be used as global routing defaults.

## Evidence boundaries

A caller must supply the current source key, evaluation revision, authority and expiry.
Event links are relationships, never aliases. The confidence threshold of 0.8 is
experimental. A reader owns one in-memory index. Do not share an assessment batch
across purposes, identities, revisions or permissions. Drop the batch when permissions
change. Feed records must be sourced from authorized Timeline evidence. Refresh
membership from the store and withdraw derived references on correction, revocation
or Forget before reading a snapshot. Window state is a single-owner prototype.
Protected membership does not override privacy or expiry. Keep and Saved are
independent of topic rotation. The signal matrix never grants database ownership.

## Reproduce from the AkuSidecar root

    go test ./internal/sharedevidence ./internal/recommendation/... ./internal/preference ./internal/selection
    go run ./cmd/topic-replay -db runtime/aku-sidecar.db

The fixed cutoff is 2026-12-24 13:33:24 UTC. Availability can change with retention.
Only retained items with recorded verdicts and metered routing calls qualify.
The replay uses prior candidate tags, evidence strength and summaries. It never
feeds the historical verdict into the local decision. Review uses that verdict
as a proxy for the fallback model. Prior event relationships were not reconstructed
retroactively. Semantic matches without shared words were tested on synthetic data.
The topic vocabulary was chosen after seeing this sample, so this is not a holdout.

| Strategy | Projected calls | Input tokens | Output tokens | Sum of provider invocation durations (ms) | Misses vs historical positives |
| --- | ---: | ---: | ---: | ---: | ---: |
| Historical | 965 | 18061551 | 70444 | 4897426 | 0 |
| Exact topic tag only | 0 | 0 | 0 | 0 | 1 |
| Confirm strong, review all others | 962 | 18017776 | 70248 | 4884273 | 0 |
| Confirm strong, review uncertain, skip unrelated | 508 | 9515642 | 38006 | 2552424 | 0 |

For the 224 New candidates the final strategy would retain 123 calls, 2536299
input tokens, 8650 output tokens and 693857 ms of accumulated invocation duration.
Only one of those candidates had a positive verdict. Across all 965, three positives
were automatic and one used fallback. No false positives against the recorded
decisions. Manual inspection of the four positives and six samples per negative
route found no obvious contradictions in the stored summaries. These labels
are not independent ground truth. The four positives do not establish recall on
other topics. Duration totals are not end-to-end latency or a financial estimate.

## Review before P4c

Current P0 skips full topics entirely. Rotation could add cost versus that baseline.
First use a disabled-by-default comparison with no live membership changes,
no new AI calls, and a sample of skipped evidence reviewed independently.
Compare actual pipeline p95 and tokens per batch on equivalent supply with P2.
Stop on privacy, Locked, protected-evidence or ownership regressions. Do not
enable the vocabulary from this fixture globally. A production pilot needs
authoritative membership refresh, invalidation hooks, status UI and rollback to P0.
P5 and P6 are outside this run.
