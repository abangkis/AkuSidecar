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

Only Current is wired for production. The in-process interface isolates data
and exposes no host services. It does not sandbox arbitrary Go code. A future
policy must isolate its fitted state before live use.
