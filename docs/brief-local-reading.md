# Brief on the organic Timeline

Brief is a presentation of a selected post. The reader can choose it for one
post or set the initial layout in **Reading & Appearance**. The code does not
change the stored default, selection policy, feedback signals or candidate
evaluation contract. This document describes the local B1–B5 implementation.

## How to read a card

- The byline, source, time, selection explanation and explicit actions travel
  with the layout. Switching preserves focus, the Source subtree and its text
  expansion. A short question can be more useful verbatim.
- **View evidence** reveals the captured passage and any separately attributed
  earlier report. **Capture details** identifies the source for verbatim or
  unavailable text. A limitation describes missing evidence. The badge does
  not certify the underlying claim.
- **Why this?** uses the original selection receipt or manual inclusion.
  A current topic link is an independent observation.
- **Investigate** starts with local discovery. The reader can inspect the
  question and the proposed posts before separately choosing **Analyze once**.
  Saving, adding evidence, following a topic and recording feedback require
  their respective actions. **Generate AI brief** belongs to the separate Ads
  flow. Opening an organic Brief never invokes either analysis.

## Evidence rules (B1–B3)

[Evidence selection](../internal/httpapi/web/brief-evidence.js) gives priority
to a reader correction, then the final event relationship. An unresolved
comparison keeps its warning. A preliminary material update cannot turn an
unrelated post into a follow-up. An initial local event does not establish that
something just happened. A missing capture can retain a labelled, nonnumeric
sentence from the stored summary. It cannot support a new structured claim.

[Local presentation](../internal/httpapi/web/brief-patterns.js) uses captured
text and the existing content type. The saved summary can help select a passage.
A source excerpt is preferable to filling a gap. Structured analysis is bounded
to 12,000 characters and 100 passages. Verbatim display and the evidence
disclosure can use the complete captured text. Partial captures suppress
structured comparisons. Detection is conservative, primarily English with
some Indonesian cues.

| Form | Evidence constraint |
| --- | --- |
| Opportunity | Keep stage, terms and timing attributable to this post. One attached job card can supply the listing text. The Brief does not follow its link. |
| News | A changed time needs clear ordering and a supported transition. Omit uncertain comparisons. |
| Release | Isolate explicit exclusions from capabilities, setup and testing status. Preserve conditional wording. |
| Research | A chart needs the same metric, cutoff, population and denominator. Check both rounded rates against the reported counts. Other reports stay textual. |
| Tutorial | Use consecutive instructions, show up to three and identify remaining steps. A caption cannot establish unseen instructions. |
| Opinion | Keep the author's wording and stated rationale. |
| Personal story | Keep the named period, approximations and limitations. Show paired durations only in a supported account. No inferred speedup or causal claim. |
| Question | Keep the original short question without generating an answer. |

[The reader](../internal/httpapi/web/brief-reader.js) constructs no Brief
body for an ordinary Source card until the reader opens it. For the Brief
default it batches the first visibility checks before paint and shares a
viewport observer. Reopening a card can reuse the local body while its input
tuple is unchanged. Eviction releases the card. There is no persistent Brief
cache or background AI work. The stylesheet and modules are shared by both
defaults, so rendering still has a local cost.

### Optional reads and privacy (B3–B4)

Both [HTTP projections](../internal/httpapi/brief.go) are bounded, no-store
GETs. [The store](../internal/store/brief.go) checks visibility, canonical
evidence identity and ad status. Each read uses a transaction. No schema
migration is required.

| Endpoint | Display and lifetime |
| --- | --- |
| `/api/timeline/{id}/brief-history` | One supporting post at most. Require a resolved relationship or an applicable correction. Check earlier order, evidence, corrections and retention. For separate founder offers also require an exact organizer, another event and a different author with a literal application target and grant. |
| `/api/timeline/{id}/brief-topics?scope=this-post` | An explicit click inside the evidence disclosure requests at most three names from exact active memberships. The query parameter expresses one-post scope. It is not a replacement for the normal Sidecar security boundary. No fuzzy search or private excerpts. |

History looks at up to three candidate reports. The separate-offer path first
bounds the event alias search to the 256 most recent eligible events. A
supporting quote lives at most five minutes and expires earlier at its
retention boundary. A comparison is omitted on unsupported phrasing, loss of
the earlier source or a failed lookup. The grant in another author's report
stays inside that author's disclosure.

[Optional context](../internal/httpapi/web/brief-context.js) stays out of the
reusable body. Closing the disclosure, revoking access, leaving the card,
losing focus or reaching one minute clears private names. Aborted requests
and late replies cannot restore revoked context. Relevant successful writes
in this page invalidate the optional projections. Reopening rechecks the
store. Out-of-band changes do not have a live push channel.

## Reproduce the checks (B5)

Use a project-local temporary directory, the project's pinned Node runtime
and a verified Google Chrome executable. Use the Go test launcher with fresh
isolated Chrome profiles. No personal browser, provider key, active dev
process or social account is required.

```powershell
node --no-warnings --test test/brief.test.mjs test/event-overlap.test.mjs test/recommendation-explanation.test.mjs test/timeline-background-refresh.test.mjs
go test -count=1 -run '^TestBrief' -skip Chrome ./internal/httpapi
```

For the UI comparison set `AKU_OFFLINE_CHROME` to verified Chrome,
`AKU_BRIEF_ARTIFACTS` to a new, absolute fixture output directory and
`AKU_BRIEF_REFERENCE_WEB` to an isolated export of `internal/httpapi/web`
at `23800886a36c4ba52a174cc586f459c635e39fc1`. The same synthetic data and
test server setup are used for both versions. Run the reading study after
the two screenshot suites. Use new output paths for the standalone reports.

```powershell
go test -count=1 -timeout 225s -v ./internal/httpapi -run '^TestBrief(Offline|Matched)Chrome$'
go test -count=1 -timeout 120s -v ./internal/httpapi -run '^TestBriefReadingStudyChrome$'
go test -count=1 -timeout 160s -v ./internal/httpapi -run '^TestRetainedUIOfflineChrome$/^(timeline-layout|timeline-value|embedded-frontend)$'
node scripts/brief-review.mjs "$env:AKU_BRIEF_ARTIFACTS" "$env:AKU_BRIEF_ARTIFACTS/review.html"
node scripts/brief-review.mjs "$env:AKU_BRIEF_ARTIFACTS" "$env:AKU_BRIEF_ARTIFACTS/matched.html" --matched
```

The exercise embeds only synthetic Chrome screenshots, questions and aggregate
fixture timings. A participant sees one layout per example. The matched round
allocates one release and one story per layout. The clock starts with the
rendered card, pauses when the tab becomes hidden and includes answer selection.
Answers remain in page memory. Automated answer-key checks are separate from
reader measurements.

For a permitted historical replay, run `node --no-warnings scripts/brief-replay.mjs <existing-database-path>`.
The tool opens SQLite read-only, emits aggregates and compares the design
sample's longest matching block with the current override, first observation
and retention snapshot priority. The replay uses the original UTC window from
24 December 2026 through 27 December 2026 13:28:19, exclusive. Retention can
change the available records. A numeric mismatch can reflect notation, a
converted date, media or other context. A matching passage confirms textual
origin only. Neither check measures truth, comprehension or cash savings.

The five-load comparison uses 12 synthetic posts, a fresh page per load and
disabled network cache. Initial readiness uses two animation callbacks after
the first card body is present. Switch timing includes two callbacks after
the click. Capture synchronous layout separately. The renderer thread time
and JavaScript heap after garbage collection omit GPU and full process costs.
A local history read may finish after the first frame. Keep shared candidate
evaluation, manual analysis and Brief-only costs separate.
