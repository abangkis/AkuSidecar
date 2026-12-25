# Investigate compared with concept C

On 25 December 2026, isolated headless Chrome loaded V5 (5d2a6951) and the candidate (0fa0711c) against the same 12-card snapshot. The a16z Speedrun post seeded both local searches. Only the local discovery and topic list requests reached dev after bootstrap. External media was blocked. No AI analysis, topic save, Library write or batch reveal ran.

## First screen

Positions are CSS pixels from the panel top. V5 measures the first full evidence card. The candidate measures the first preview linked to its evidence. The detailed list is still available through All evidence.

| Viewport | V5 first card | First preview | Third preview | Review evidence |
| --- | ---: | ---: | ---: | ---: |
| 1586 × 992 | 1148 | 251 | 438 | 602 |
| 1366 × 768 | 1169 | 268 | 455 | 619 |
| 390 × 844 | 1363 | 268 | 481 | 638 |
| 320 × 740 | 1555 | 293 | 506 | 707 |

All widths fit horizontally. At 320 × 740 the bottom of the review button needs a small scroll. Escape on desktop and Back to post on mobile restored focus and trigger position in both builds. The desktop page offset changed by 27 pixels at 1366 in both builds while the trigger stayed anchored.

## Discovery quality

The 164-character automatic question previously found one post. The 59-character funding question found 23 posts in 22 groups. The first three groups concerned a 16VC grant, a 1984 Ventures application route and the Sage Impact Entrepreneurship Program. These are distinct leads to investigate. Their eligibility, availability and fit were not verified. All three previews came from X. This example cannot establish general ranking quality. Non-funding posts use a short excerpt as a fallback.

Compared with C, the preview titles remain excerpts. The local privacy notice, explicit search control and separate path to review other destinations remain visible. The existing Startup Funding Opportunities topic appeared automatically. Opening review left submission disabled pending approval. Keyboard expansion, refinement, undo, jumping to evidence and focus return worked.

## Regression checks

Nine targeted Go tests passed. Node reported 274 passes, one skipped optional conversation fixture and one failure in content-context-cues.test.mjs that also occurs on 5d2a6951. Local screenshots stay outside Git.
