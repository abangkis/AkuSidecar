# Timeline reading verification, 25 December 2026

This local comparison covers AkuSidecar c3d0fddc and 8ad9d653. The companion design is in AkuBrowser 69f98fa. No candidate was deployed.

## Reading and loading

Headless Google Chrome used an isolated profile and the same snapshot of 12 cards with one ready batch at 1366 × 768. The fixture simulated reveal responses, blocked external media and alternated baseline, candidate, candidate, baseline, baseline, candidate. All six clicks rendered with one reveal request each.

| Observation | Baseline | Candidate |
| --- | --- | --- |
| First card top in CSS pixels | 489 | 237 |
| Click through frame opportunity in ms | 29, 26, 28 | 27, 27, 28 |
| Render portion in ms | 17, 15, 16 | 15, 15, 16 |

The first card gains 252 pixels of viewport space. The 1 ms median difference is inconclusive. Simulated reads take zero time and exclude live database latency and media delivery.

## Interaction checks

- At 1366, 1024, 768, 390 and 320 pixels the document fit the viewport. The empty fixture had no finish line. At 320 pixels the first card still starts 479 pixels down.
- Investigate opened alongside the post at 1366 and across the screen at 390. Escape or Back returned focus to the originating control. No topic was followed and no AI request was made.
- Checked keyboard activation, visible focus after hiding statistics and Escape from Ads and Related context. Chrome exposed a polite status without announcing the entire feed. Spoken screen reader output remains untested.
- Nine targeted Go tests passed. Across 25 Node suites, 249 tests passed, one skipped without AKU_REPLY_FIXTURE_TIMELINE and one failed. The synthetic Facebook replies_to case in test/content-context-cues.test.mjs:26 also fails on c3d0fddc. It emits “Reply to post” where the test expects no cue. Source eligibility was left unchanged.

## Passive observations on the existing dev build

At 21:26 WIB a two-item load took 262 ms. The next collection started 164 ms after reveal. At 21:47 a one-item load took 203 ms. Neither click tests a refill already running at click time. Keep that case and larger batches separate from the simulated comparison.
