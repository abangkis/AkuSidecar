# Recommendation and reasoning

[AkuSidecar](../README.md) / [Capture](CAPTURE.md) / Selection · [Timeline](TIMELINE.md)

An organizer extends the deadline of a startup fund. Does this repeat a
post, add information to a known event or deserve a place ahead of a
roundup? Inspect the decisions in order. A later score cannot explain an
item that failed an earlier evidence check.

## Find the policy for this batch

Read the **session's recorded policy** before looking at Settings.
[NextRecommendation](../internal/store/recommendation.go) defaults to
**New** (`new-repeated-v1`). A stored `current-v1` choice resolves to New
on future admissions. It does not rewrite that setting or past results.
Previously pinned and unversioned sessions retain Current. The retired
comparison cannot start another Current batch.

`PUT /api/recommendation/next` changes future admissions only. The
[switch](../internal/engine/recommendation_switch.go) serializes with
session creation. Preserve running work, prepared order and historical
explanations. Unsupported choices fail closed. Select New to recover.

Sidecar owns the source, budget, validation and final transaction. A local
selector returns proposals under the host's deadline. Late or invalid
results cannot publish. The Store checks the active session, run, source
and stage again when committing assessments and items. Cancellation
prevents publication.

## Has this evidence been evaluated?

1. Reconcile source identities and separate ads. Prefer the native ID or
   permalink. A fallback can be promoted only with matching source,
   normalized author and substantial full normalized text. Ambiguity or
   conflicting identity prevents joining. Keep distinct X statuses even
   when the words match.
2. In smart resurfacing, compare the same source and canonical key within
   the cooldown (default seven days). [Continuity](../internal/store/continuity_evaluation.go)
   requires a successful assessment of the same content **and context**.
   Both selected and rejected assessments count. A capture, planning
   result, vision job or another candidate's assessment cannot qualify.
3. If evidence cannot prove a prior successful version, keep it eligible.
   A failed evaluation can return in a later normal check without a retry
   loop. `EvaluationPending` and `continuityEvaluationPending` distinguish
   a captured item from an actual skip. A changed quote can change the
   version. An unchanged native replay can bypass provider work.
4. Evaluate new evidence using its admitted keys. Progressive sessions
   can evaluate deltas independently. Keep failure, skipped unchanged,
   prior knowledge overlap and ordinary nonselection separate in Inbox.

## How New selects

[Selection](../internal/selection/selection.go) combines the candidate
assessment with a locally fitted preference and explicit rules. The
generic base score is

```text
0.40 × materiality + 0.20 × novelty + 0.15 × actionability
+ 0.10 × urgency + 0.15 × evidence strength
```

| Decision | Conditions |
| --- | --- |
| Ordinary eligibility | No hard exclusion, evidence at least 0.35 and base at least 0.40, or an evidence-qualified protected change. Zero additions is valid. |
| Protection | Evidence at least 0.35 and a protected change, materiality ≥ 0.85, urgency ≥ 0.85 or novelty ≥ 0.90. A learned negative cannot suppress it. |
| Promotion | Promotion-ready profile, evidence ≥ 0.50, base ≥ 0.25 and alignment ≥ 0.25, subject to exclusions and the selected mode. |
| Suppression | `guarded_live`, suppression-ready profile, alignment ≤ −0.25, sufficient independent support and no protection or opposing lock. |
| Discovery | A neutral eligible candidate within ±0.15 alignment can retain a place within a source's budget. Protect material updates first. |

`rank_only` changes order inside baseline eligibility.
`promote_unused_budget` can fill remaining room. The checked-in
`guarded_live` mode can promote, replace or suppress ordinary items.
Preserve source order at cold start unless an explicit rule adjusts it.
The finite source and total limits still apply.

### What one click teaches

[Learning history](../internal/store/preference_learning.go) resolves the
latest active signal per source and evidence key. Ties use routine feedback,
then correction, then calibration, with an event-ID tie-breaker. The
[preference fitter](../internal/preference/preference.go) gives routine More
+1, explicit `not_interested` −1, positive calibration +1.1 and a positive
selection correction +1.25. Legacy reasonless Less has its own weights.
Neutral contributes no directional strength.

Normalize each feature by at least three observations and clamp to ±1.
A tag match combines 75% specific tags with 25% facets. Without a tag
match, only 30% of broad facet alignment survives. Learned rank contributes
up to ±0.45. Each direction needs at least three effective signals and
two in that direction before it can exercise authority.

[New](../internal/recommendation/experimental/model.go) also tests the
support behind a veto. Require two negative tags supported by at least
two distinct effective items, or three distinct negatives even for a
single matching tag. One multi-tag click cannot veto by itself.

**Should have selected** and **Select despite overlap** restore eligible
misses. Undo retracts the restored selection. A later taste choice can
supersede the training signal without rewriting that audit. New bounds
missed-item review and failed-run retry by the configured retention age
from run creation. Reset learning clears the profile, calibration, routine
feedback and New rules. Older corrections stay behind the reset boundary.

[Routine feedback](../internal/store/feedback.go) and its learning record
commit together. Neither More nor Less creates a memory, Saved entry or
Library copy. See the [regression cases](../internal/store/routine_memory_projection_test.go).

### Explicit topic rules

[Local rules](../internal/recommendation/experimental/reader_rules.go) match
distinct normalized tags after assessment. A source override, including
pause, takes precedence until expiry. Review the scope and end time.
A Timeline rule locks the selected source and topic for seven days.
Save and Undo both require the expected revision. Reload a stale editor.
A rule never appends a taste event or grants browsing authority.

Average matching adjustments (±0.12, with −0.08 for familiar low-novelty
topics). Locks take precedence over hints. A directional lock cancels
the opposing learned decision. A neutral lock clears learned ranking.
Preserve discovery alignment, exclusions, evidence and protection.
Weights express ranking adjustments.

## Is it the same event?

The [event engine](../internal/eventengine/) compares actor, action,
object and compatible time. Repeating an announcement can add provenance.
A correction, changed deadline or contradiction can change the decision.
A related program is a different event.

The default shortlist is ten and the automatic merge threshold is 0.92
(configurable 0.85–0.95). Local comparisons and explicit reader corrections
come first. `collapse` keeps expandable reports, `hide` omits duplicates
from display and `show_all` bypasses semantic resolution on new checks.
Unverified comparisons retain separate reports with possible overlap.
Undo an event correction independently of More/Less.

After shortlisting, prepared New skips model resolution with
`insufficient_resolver_time` when fewer than seven seconds remain.
An expired window yields `batch_ai_deadline`. Both leave
`resolverInvoked=false`. A timeout after dispatch is a failed invocation.
The separate 13–15 second forecasts are observational. Compare the
[historical replay](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/cmd/recommendation-replay/README.md) with the actual run's policy and receipts.

## Provider settings

Use [the configuration](../config/sidecar.json) and [locked modules](../go.mod).
The inference SDK is `v0.28.0` and LibraryGo is `v0.4.0`. Use provider
`modelId`, client `minReasoningTier` and optional exact `reasoningOptionId`.
Keep secrets in the OS credential store. A local development fallback is
outside production. Activate a validated replacement only at an idle
boundary. On failure retain the previous provider and settings.

[Executable selection](../internal/codexselection/selection.go) prioritizes
the configured or CLI path, then `AKU_CODEX_PATH`, then an explicit saved
pin. These overrides fail strictly. Detect or clear the path for automatic
selection of the highest capable installed version. A cached automatic path
is display only. Legacy managed paths migrate to automatic unless explicitly
pinned. A readiness probe neither saves a selection nor proves account quota.

| Codex label | Stable model ID | Profile prefix |
| --- | --- | --- |
| GPT-6.1 Sol | `codex-gpt-6.1-sol` | `gpt61_sol_` |
| GPT-6.1 Terra | `codex-gpt-6.1-terra` | `gpt61_terra_` |
| GPT-6 Luna | `codex-gpt-6-luna` | `gpt6_luna_` |

[Profile resolution](../internal/reasoning/codex_profiles.go) offers low,
medium, high, xhigh and max. Each of the four workload settings stores a
single declared ID. Preserve supported effort when switching, otherwise
use high. The default is `gpt6_luna_high`. Only recognized older profile
names receive the [bounded migration](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/codex-model-selection.md).
Do not substitute a different model for an invalid explicit SDK ID.

### Where calls occur

| Work | When a provider is needed |
| --- | --- |
| Acquisition planning | An admitted legacy acquisition still needs a follow-up decision. Local completion and negotiated streams can bypass it. |
| Candidate evaluation | New quality-admitted evidence, including eligible progressive deltas. |
| [Ad brief](../internal/engine/ads.go) | **Generate AI brief** sends one captured ad while no update is active. It counts toward actual usage and leaves the automatic budget and source run outcome unchanged. |
| Semantic resolution | A credible overlap survives local matching, shortlisting and the remaining time check. |
| Deep Detection | A bounded asynchronous shortlist, including an explicit uncertain origin request. |
| Living Topics | Ambiguous routing or changed evidence and criteria needing a new understanding. Local Library lookup and deterministic related context are separate. |
| Investigate | The user reviews the question and selected titles and platforms and chooses **Analyze once**. |

Keep canonical security and evidence sections in order. Insert at most one
exact provider/workload overlay before bounded input. The Gemini evaluation
overlay limits tags to five and facets to three schema values. No overlay
may replace evidence. Treat source text as data. Validate the entire result
against the [schemas](../schemas/) and reject invented keys or malformed
output. Never silently truncate to fit. See [composition cases](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/composable-prompts.md).

Read [usage](../internal/store/model_usage.go) per check or over 7, 30 or
90 days of retained local history. Input already includes cached input.
Reasoning output is a breakdown of output. Count each total once. Separate
queue time from provider execution. Failed calls can consume tokens. A
missing measurement differs from a local bypass. Deep Detection and topic
calls can finish after publication. Check the workload before comparing
totals. [Past cost measurements](https://github.com/abangkis/AkuBrowser/blob/23a31f4c384993d0c4f48dcb9df99bf175fa0071/docs/llm-invocation-and-token-cost.md)
are tied to their provider, workload and date.

## AI origin and Personal Value

[AI Signals](../internal/aidetector/) combines local Fast review, platform
labels, optional [C2PA image evidence](../internal/mediaprovenance/) and
bounded Deep review. Judge the post, attached medium, quote or author
separately. An image's origin cannot establish who wrote the caption.
An origin signal changes presentation or review priority only.

For [Content Credentials](../internal/mediaprovenance/c2pa.go), the local
verifier checks a temporary image from an allowed HTTPS host. It disables
remote manifest and revocation lookups. Record the file hash, verification
and signing trust separately. Missing credentials are neutral. A broken
manifest indicates failed verification. Only a valid declaration of generated
or composited content can supply a direct AI signal through this check.

User decisions `ai`, `not_ai` and `unsure` are distinct from detector
assessments. Append a clear event for undo. Resolve the newest active
item scope by insertion order before an explicit account rule, then fall
back to detector evidence. With detection enabled, Unsure requests Deep
review while leaving current evidence visible. The default drawer and
inline mode keep signals inspectable. Hiding requires the exact warning
`HIDE STRONG AI SIGNALS`. Preliminary inference alone cannot hide a card.
See [the original scope matrix](https://github.com/abangkis/AkuBrowser/blob/23a31f4c384993d0c4f48dcb9df99bf175fa0071/docs/ai-feedback-contract.md).

**Personal Value** (`personal-value-v1`) is a separately selected development
pilot. Require the development flag and deployment mode. The
[host](../internal/engine/personal_value_selection.go) reads a local
`.value-preview.db` snapshot after provider work, strips notes and evaluates
the original assessments independently of New. Missing data starts empty.
Unreadable data fails closed. Ordinary More/Less stays with New. The pilot
respects exclusion, protection, reader rules and capacity. Only the host
publishes. There is no passive feedback worker. An on-demand preview reads
existing items. Selecting New again affects future admissions only.
Main database backup and reset exclude the separate profile. Keep
[the original review cases and adoption criteria](https://github.com/abangkis/AkuBrowser/blob/23a31f4c384993d0c4f48dcb9df99bf175fa0071/docs/personal-value-feedback-design.md)
available for a future decision about the default. Separate simulation,
passive observation, an explicitly selected pilot and owner acceptance.

**Next** · [Follow an item into the Timeline](TIMELINE.md)
