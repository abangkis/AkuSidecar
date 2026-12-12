# Reading one scheduled Headless X run

> Historical evidence only. The legacy collector and its scheduled qualification fixtures were retired. Use [Quiet verification](quiet-package-startup-verification.md) for current checks.

Use this checklist during the separately authorized X idle qualification pilot.
It follows one ordinary scheduled X home-feed capture from a verified Chrome
exit to the result recorded for its Timeline batch. The fixture invokes the
scheduler's update decision directly with a disposable store, a real Node worker,
an injected Chrome launcher and one synthetic X post.

| Step | Evidence to retain | Match required |
| --- | --- | --- |
| Scheduler decision | From `GET /api/auto-update/status`, record the `id` and `sessionId` of the `autoUpdate.schedulerReceipts[]` entry with `outcome=started`. | Read `GET /api/sessions/{sessionId}`. Select its X run and retain the run ID. Check the scheduled trigger and prepared delivery policy. |
| Owned Chrome exit | From `sidecar_activity`, retain the `detail.browser_lifecycle_id` of `headless_worker / idle_close / verified`. | This ID refers to the retired Chrome instance. A timer firing alone provides no exit receipt. |
| Capture after idle | Find `headless_capture / browser_lifecycle / cold_resume` with that X `run_id`, `trigger=scheduler` and `collector=headless`. Retain its `command_id` and both lifecycle IDs. | Its `previous_browser_lifecycle_id` must equal the retired ID. Its current ID must be present and different. Check that the persisted `collect_visible` command belongs to the same run and uses the Headless collector for the initial home-feed capture. |
| Observations and evaluation | Count X observations using both `observations.run_id` and `observations.command_id`. Read `GET /api/inbox/runs/{runId}/trace?view=outcome`. | Record capture status, counts of stored observations and assessed/selected candidates, `furthestObserved` and `firstFailure`. The trace totals cover the run, which can include additional capture rounds. |
| Timeline delivery | Record `deliveredItems` and `furthestObserved` before reveal. If the pilot includes revealing the prepared batch, read the same run again afterward. | In the one-item fixture, one observation is assessed and selected. Before reveal the result is `timeline_stored` with zero delivered. After reveal it is `timeline_delivered` with one delivered. |

### Incomplete evidence

A `warm_reuse` receipt identifies a continuing browser. A missing receipt,
an `unknown` outcome, a late reply for a canceled request or a reply for a
different command leaves the cold resume unverified. Joining by the nearest
timestamp can assign another command's Chrome instance to the run.

In the saturated-sink fixture, older records fill all 16 slots before the
scheduled capture. The new capture receipt drops. The exact run still stores
and delivers its item. Report those durable outcomes and leave its browser
transition unknown. Likewise, zero observations without explicit empty-feed
evidence leave the feed unverified.

Retain identifiers only for this evidence packet. Keep post text, page URLs,
profile data and raw worker output out of it. The worker stderr forwarder caps
each input line at 1 KiB and each launcher at 16 forwarded events per minute.
Its diagnostics are best effort. Ordinary worker captures omit lifecycle
metadata unless the caller requests it.

### Reproduce locally

Run these from the AkuSidecar checkout with Node on PATH. The first two
commands check the synthetic capture, negative controls and outcome readback.

```powershell
go test -count=1 -tags legacy_headless -run 'TestScheduledHeadless|TestCaptureLifecycleIgnoresMissingStaleAndLateEvidence|TestIdleReleaseDiagnosticOnlyAcceptsOwnedBrowserLifecycle|TestWorkerDiagnosticsCapsOutputPerWindow|TestInboxRunOutcome' ./internal/engine ./internal/collection/headless ./internal/httpapi
node --test internal/collection/headless/worker/test/worker-idle-lifecycle.test.mjs
```

For independent verification of actual Chrome exit and session persistence on
a disposable localhost profile, run the [machine test](headless-idle-resources.md#verification).
The live pilot still needs its own scheduler, capture and delivery receipts.
