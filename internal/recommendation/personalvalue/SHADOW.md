# Personal Value shadow review (historical)

G3 retired the live worker, endpoint and controls. The comparison protocol
below records the former experiment. The development pilot now runs only
the selected policy. See [the pilot guide](../README.md#personal-value-development-pilot-g3).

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

## Local topic comparison and independent replay

These opt-in tests run on the local assessment ledger and the matching
`.value-preview.db` sidecar. Both databases must already exist. With permission
to use the local preview profile, set `AKU_PERSONAL_VALUE_REPLAY_DB` in the
test process to the absolute path of the dev ledger and run
`go test ./internal/store -count=1 -run '^TestPersonalValue.*Replay$' -v`.
The tests open both files read-only and log aggregate counts. No AI, capture,
provider calls, writes, dev restart or passive session are required.

- P10 measures reach on up to 1,000 visible organic Timeline rows, keeping
  the newest assessment per evidence key. It compares the original Personal
  Value score with an experimental one-hop match on the same platform. The
  local list in `topic_comparison.go` matches whole normalized tags. Only
  explicit positive topic choices can contribute. The strongest applicable
  link gets half the adjustment of one equally recent direct vote. Links never
  stack or replace an existing effect. This weight is a hypothesis.
- P11 takes up to 10,000 assessments from completed runs, including candidates
  rejected before publication. It excludes known Timeline ads, uses the
  current rules and feedback snapshot, and drops unlinked votes. Any shared
  evidence key, continuity fingerprint or resolved event ID joins a group.
  Quarantine groups containing a rated item. Keep the earliest verifiable
  candidate per remaining group. This conservative check can group distinct
  developments together and miss paraphrases without a shared identifier.
  The mutable continuity index reflects the latest known fingerprints.
- Only candidates first seen and assessed after the last accessible vote
  enter the later cohort. A candidate with unknown first-seen time stays in
  the historical comparison. Each cohort uses chronological windows of up to
  12 candidates with three slots, including a final partial window. These are
  synthetic choices, independent of actual batch boundaries. Compare the
  same policy without feedback, with exact feedback, and with related topics.
  Distinct platform and topic counts are summed across windows. Count protected
  losses by identity. The eleven shifted partitions test sensitivity to the
  first window size. They reuse the same candidates and supply no extra samples.

Scoring changes, exposure and diversity cannot establish reader benefit.
Report the number of windows with more eligible candidates than slots.
Zero competitive windows or missing independent reader judgments leave
utility unmeasured. Keep these results separate from the empty-profile
New comparison and from any decision about G3.
