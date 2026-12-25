# Timeline visual review

Compared the embedded UI at 0608a73b and 985b1eaf with AkuBrowser's A and C references on 25 December 2026. The candidate is local. Screenshots containing private post text stay outside the repository.

## Reading

At 1366 × 768 with Comfortable selected, the desktop feed spans 984 pixels (72%) instead of 760. The first card begins at 194 pixels instead of 237. Its author and time appear before the body. The neutral AI control and Hide are available through the overflow button. Related context remains an inline action. The check summary, separate check action, status disclosure and batch markers still differ from A.

Chrome headless rendered 12 cards with no horizontal page overflow at 320, 390, 768, 1024 and 1366 pixels. At 320, 390 and 1366, the panel fit horizontally, the Hide button passed a pointer hit test and Enter restored the card. Escape returned focus from related context. Both presentation modes remained accessible.

## Investigation

At 1366 pixels, the feed ended at x=777 and the panel started at x=805. At 390 pixels the dialog was modal. The initiating button regained focus after Escape or Back. Desktop scroll offset shifted by 27 pixels as layout changed. The panel retains more search and privacy controls than C. No provider analysis or save was performed.

## Queue and test limits

The empty feed had no visible finish line. With 12 visible posts the end offered Check for updates or Continue below (1) according to queue state. One snapshot supplied all six simulated loads. Each click emitted one reveal. Baseline totals were 54, 59 and 50 ms. Candidate totals were 56, 49 and 51 ms. External media was blocked and simulated Timeline reads took zero time. These figures cannot establish live latency during refill.

Nine targeted Go tests passed. Node reported 271 passes, one skipped optional conversation fixture and one failure in content-context-cues.test.mjs. The same unsupported-source case failed independently on 0608a73b.
