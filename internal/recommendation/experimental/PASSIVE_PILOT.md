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
