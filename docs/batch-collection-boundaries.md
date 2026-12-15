# Scheduled batch collection

## Boundaries

- [Admission](../internal/engine/auto_update_admission.go) owns cadence, trigger, retry, capacity and capture guards. Keep the final admission check here even if the status view already allowed a run.
- [Scheduler status](../internal/engine/auto_update.go) presents the current decision. [Quota](../internal/engine/auto_update_quota.go) computes the daily ceiling and automatic share after the manual reserve. Status, admission and deep detection use the same inclusive limits with their own estimates. Per-source capture allocation remains out of scope.
- [Usage](../internal/store/auto_update_usage.go) reads aggregate token counts and session estimates. [Prepared batches](../internal/store/prepared_batches.go) owns expiry, listing, reveal and vacancy. Keep final session and batch state changes in the same transaction. Cancellation must leave no new preparing batch. Four historical anomalies were left untouched.
- Dispatch may signal a committed command. The regular polling and claim path still enforces ownership and pacing. Ranking reuses tokenization with the existing shortlist and merge thresholds.
- AkuBridge owns window leases, document checks and render probes. A paint sample is diagnostic. Capture still requires independent readiness. A managed cold LinkedIn feed may use one move with more than one second remaining. Do not retry terminal access errors or move reader tabs.

## Evidence on 2026-12-15

Scheduler sessions joined to auto_update_batches, three sources per session. UTC starts from Dec 12 17:00 to Dec 15 06:00 for baseline, Dec 15 06:18:59 for A/B and 06:51:35 for C/D. Cut off completions at 07:23:08 UTC. Duration uses session creation through completion, P90 uses nearest rank. Tokens sum recorded input, output and reasoning output across reasoning, detection and event resolution. Yield counts persisted timeline_items per session. Failures count failed source runs in LinkedIn, Instagram, X order.

| Live cohort | Batches | Median s | P90 s | Tokens/batch | Items/batch | Failed runs by source |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| Baseline | 85 | 64.214 | 101.426 | 47596.8 | 1.012 | 12 / 6 / 2 |
| A/B v155 | 2 | 70.600 | 73.069 | 80317 | 2 | 0 / 0 / 0 |
| C/D v156 | 2 | 75.100 | 78.763 | 76918 | 2 | 0 / 0 / 0 |

Small follow-up samples, different content and varying baseline versions preclude a speedup claim. The exploratory 55 s median and 30% matching token reduction remain unproven. The two first Instagram claims took 99 and 218 ms on v156. The same-data status queries took 21.78 vs 1.90 ms. Fixed ranking replay over 850 sessions took 68.30 vs 20.22 s. Adaptive shortlists saved an estimated 7.56% of prompt size but lost two of 232 relationships. Guarded selection kept all 232 with 1.65% estimated savings. Both retained all 49 duplicates. Keep fixed selection.

## Local E/F verification

Nine of 85 baseline LinkedIn runs failed readiness with hidden candidates. Eight still failed after moving. To compare workers, run exerciseColdFeed in test/linkedin-adaptive-readiness.test.mjs against AkuBridge 2268984 and 5c9f8db using the same simulated clock and the following inputs. Times include failed waits.

| Simulated feed | Before ms | After ms |
| --- | ---: | ---: |
| Hidden at 0, renders on move | 1800 | 1800 |
| Hidden at 4250, renders on move | 18000 failed | 4550 |
| Hidden at 13500, renders on move | 18000 failed | 13800 |
| Hidden at 0, stays hidden | 18050 failed | 18000 failed |
| Shell until visible at 4750 | 4750 | 4750 |
| Hidden at 17500, visible at 17750 | 17750 | 17750 |

Failures fell from 3/6 to 1/6 under the simulated render assumption. Median elapsed time went from 17875 to 9275 ms. This does not predict recovery for persistent hidden feeds. Scoped regression tests passed in Bridge (214) and Sidecar (364, five opt-in tests skipped). After activation repeat the scheduler comparison, separating eligible cold starts from reused tabs. Report readiness failures, wait percentiles, persisted yield and token counts. Verify no extra window exposure or focus changes before attributing live improvement.
