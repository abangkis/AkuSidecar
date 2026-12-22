# Passive selection on a synthetic batch

AkuBrowser run `e10d905a-681e-4170-9789-671c7a45ebc1` used the owner's text reply `3`. The threshold is a hypothesis for repeated negative feedback on one tag. The existing multi-tag rule is unchanged. All comparison code is test-only. Only Current returns a batch to the caller. No live publisher is invoked.

Run from the AkuSidecar root with Go 1.25 or later.

```sh
go test -v -run '^(TestPassive|TestIsolation)$' ./internal/recommendation/experimental
go test -run '^$' -bench '^BenchmarkPassive$' -benchmem -benchtime=250ms -count=5 ./internal/recommendation/experimental
```

| Synthetic case | Current | new-repeated-v1 |
| --- | --- | --- |
| Two matching negatives and a free slot | Suppressed | Returns |
| Two matching negatives and one occupied slot | Keeps weakly aligned incumbent | Returning candidate displaces incumbent |
| One discovery slot | Keeps neutral candidate | Same selection, discovery displaces returning candidate |
| Third matching negative | Suppressed | Suppressed |
| Positive promotion | Promoted | Promoted |

The comparison uses the same inputs before selection and joins results by evidence key. Failure, deadline expiry and cancellation preserve the full Current result and input. The tests discard partial and late results. Stopping the wait does not terminate an uncooperative worker. A real integration would need a bound on outstanding work.

On Windows amd64, i7-14700K, GOMAXPROCS=4, the two-candidate, three-signal case produced these medians over five samples.

| Path | ns/op | B/op | allocations/op |
| --- | ---: | ---: | ---: |
| Current | 1049 | 1576 | 20 |
| Current and comparison | 7060 | 5984 | 72 |
| Extra | 6011 | 4408 | 52 |

The extra time includes copying fixture data, scheduling a worker, fitting New and computing changes. No external calls, user data, persistent state, notifications or feedback writes are involved. These timings do not predict live throughput. Owner review is required before any real batch or rollout.

## C4 and C5 · Bounded local comparison

AkuBrowser run 3ab596dc-d8ef-4898-9f98-0ebe89fb65d9. C4 commit f331e70 builds on 578be07. The active publication of D-001 reserves publishing for Current. The owner confirmed revision 1 in chat. The client view omitted the revision. No replacement was visible.

The agent chose two nonblocking slots per experiment for this fixture. Acquire before copying or spawning. Only the worker returns a slot when its comparison ends. Caller cancellation alone cannot free it. A queue would retain stale inputs and waiting for a slot would delay Current. Spawning per request without a limit could accumulate stuck workers. Skipping New biases comparison coverage. Two permanently stuck workers suppress all further comparisons in this pool. Revisit capacity and process isolation if skips persist or before any live trial. Neither two slots nor the three-signal threshold is a rollout recommendation.

TestCapacityMatrix uses 2 and 128 unique synthetic candidates with three signals. For each size and each interruption (timeout or cancellation), eight cycles exercise failure, two blocked workers, 16 immediate skips and recovery. Each combination reached peak 2 with 128 skips and 8 recoveries. Normal and failed comparisons use one worker at a time with no skips. Current alone uses none. Full Current outputs and fixture inputs match the baseline throughout. No partial or late delta is consumed.

Only test files changed in the execution path. The worker receives cloned fixture fields and proposals, no delivery or storage handles. The comparison uses in-memory scoring and a local delta. No external service, publication, notification, feedback, memory store, operational data or real batch is involved. This is a code path check plus output assertions, not live instrumentation.

### Synthetic costs

Windows amd64, i7-14700K, Go 1.26.10, GOMAXPROCS=4. Per-column medians across three samples from go test -run '^$' -bench BenchmarkCapacity -benchtime=150ms -count=3 ./internal/recommendation/experimental.

| Candidates | Path | ns/op | B/op | allocs/op |
| ---: | --- | ---: | ---: | ---: |
| 2 | Current | 1761 | 1584 | 21 |
| 2 | Normal | 8710 | 5992 | 73 |
| 2 | Full | 1797 | 1584 | 21 |
| 2 | Failure | 3457 | 2832 | 32 |
| 2 | Timeout | 5555997 | 3163 | 37 |
| 2 | Cancel | 4055 | 2975 | 34 |
| 128 | Current | 38182 | 74464 | 147 |
| 128 | Normal | 93868 | 199248 | 329 |
| 128 | Full | 36857 | 74464 | 147 |
| 128 | Failure | 44259 | 106592 | 158 |
| 128 | Timeout | 5802971 | 106925 | 163 |
| 128 | Cancel | 45775 | 106736 | 161 |

Full preoccupies both slots outside timing. The matrix separately holds real workers. Timeout includes a 5 ms deadline and scheduling. Both interruption benchmarks include context setup and cleanup. Timings include Current selection. Small differences such as Full appearing faster than Current are noise. Short serial samples do not establish tail latency, throughput or an optimal capacity.
