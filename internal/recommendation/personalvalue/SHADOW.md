# Personal Value shadow review

Proposed acceptance thresholds for owner review before G3. These are engineering
defaults for evaluation, not results, permissions or an automatic rollout.

## Scope and input

In development, arm a single comparison for up to 15 minutes. No session is
started. The first successful New source selection observed after arming wins.
Other sources and subsequent batches are outside that sample. Current is not
a substitute. A source without an evaluation produces no pair. Empty, incomplete,
expired and timed out attempts supply no comparison evidence.

Separate development consent `compare-30-new-evaluations-24h` on the preview
endpoint observes regular New runs across batches. Stop after 30 paired source
evaluations with at least one non-excluded candidate or after 24 hours.
Counts expire 24 hours from consent, on restart, reset or explicit clear.
No candidate examples are retained in this mode. Protected and urgent totals
count New selections. Urgent is the subset with urgency at least 0.85.
Empty or fully excluded inputs, incomplete pairs, timeouts and busy skips do
not count toward the target. An unevaluated source creates no observation.

Use the organic assessment array supplied to New, including rejected candidates,
the same prior-delivery exclusions, source limit, rule scope and clock. Match by
evidence key, never by order. Reuse the committed New decisions, including
learned preferences, without giving those preferences to Personal Value.
Run the isolated cold-start policy with an empty profile, no historical activity,
goals, inferred discovery labels or recent admissions. No extra collection,
provider request, recommendation write, feedback or adoption of a new policy.

Each report covers selection before event resolution and final Timeline
composition. Count distinct normalized topic tags among selected items as a
coverage proxy. Missing tags can understate coverage. A lost protected item
means a New selection carrying a material-change flag or reaching New's
materiality, urgency or novelty protection threshold was absent from the
alternative. The comparison deliberately preserves policy differences.
Keep at most three anonymous examples, prioritizing disagreements. A candidate
position is local to this input. No author, raw key, content, topic names,
profile, model reasoning or query is retained in the report.

## Proposed gates

| Question | Check | When |
|---|---|---|
| Safety | Zero unexplained protected losses, explicit block violations, extra captures, AI requests, learning writes or duplicate publications. Investigate each loss before pilot. | Fixtures and each available pair |
| Latency | Across at least 30 pairs, p95 synchronous snapshot below 5 ms and total below 100 ms. Count timeouts separately as failures. No shadow work on reveal. | Before pilot |
| Missed value | Blindly review at least 20 differing candidates from each side with reader consent. No more than one confirmed valuable loss per 20 New-only candidates. | Before default |
| Utility | At least 30 rated exposures per policy. Aim for five percentage points more explicit Valuable responses among rated exposures. Report counts, rating coverage and uncertainty. | Before default |
| Diversity | On matched eligible pools, retain at least 90% of New's aggregate distinct-topic count summed over pairs with tags. Report per source, missing tags and empty pairs. | Before default |
| Cost and reading | No additional AI or capture in shadow. During an authorized pilot, compare provider calls and p95 reveal latency on comparable batch sizes, with no more than 5% regression. | Before default |

Do not treat zero denominators, sparse reader labels or missing source coverage
as success. Shadow does not collect ratings, expose posts for review, or persist
cross-run history. Utility, actual missed value, total cost and reading latency
require separate evidence. Keep New active if evidence is insufficient.

## Urgent selection regression

TestValuePreviewUrgencyProtected uses urgency 0.95 and evidence 0.50 with
no other value features. Both policies now protect it despite the ordinary
score floor. Prior delivery, explicit blocks, Ads, expiry and the evidence
floor still apply. When protected supply exceeds capacity, selection can
differ. Count those losses and review them before G3.
