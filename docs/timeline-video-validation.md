# Native Timeline video verification

## 01. Independent baseline

Started 2026-12-26 UTC from the integrated adapter rewrite. AkuBrowser f43f5a7, AkuBridge 1324b58 (0.9.81, source-adapters-v208), AkuSidecar a87a9d6a (0.9.0). Local runtimes were Node 24.16.0, Go 1.26.10 and Google Chrome 159.0.8154.108 on Windows. The app repository revision is the source baseline. The running dev deployment reported the Bridge revision and Sidecar version.

### Count source assets before inspecting Timeline

Run `node test/video-source-sample.mjs` in AkuBridge. The test uses the registered Browser scripts and a synthetic DOM. Each source has four separate posts in a fixed sequence. Each post contains one independently specified video. No inference depends on an existing Timeline card, a successful network load or a historical investigation.

| Source | Known videos | Detected | Expected stream selected | Foreign streams |
| --- | ---: | ---: | ---: | ---: |
| X | 4 | 3 | 1 | 0 |
| Instagram | 4 | 3 | 1 | 0 |
| LinkedIn | 4 | 3 | 1 | 0 |

Each direct video succeeded. A blob with no usable alternative retained only the poster as expected. An unsupported HTTPS current source hid the valid MP4 in a child source element. A player with no poster was filtered before stream admission. These are controlled cases, not estimates of prevalence. A URL alone cannot establish ownership. An asset with insufficient identity must remain unresolved.

### Exercise actual decoding independently

From AkuSidecar, set `AKU_VIDEO_CHROME` to an installed Google Chrome executable and `AKU_VIDEO_FFMPEG` to FFmpeg with libx264 and AAC. Run `node scripts/timeline-video-lab.mjs`. The lab uses an isolated headless Chrome profile, a loopback page, the Timeline renderer, URL validation, HLS loader and generated media. The launcher blocks external DNS. Requests for synthetic provider URLs are fulfilled in memory. No account is needed.

| Source | Case | Attempts | First frame ms | Frames | Last frame s | Ended |
| --- | --- | ---: | ---: | ---: | ---: | --- |
| X | Primary MP4 | 1 | 283 | 24 | 1.533 | yes |
| X | Quoted HLS | 1 | 46 | 24 | 1.554 | yes |
| Instagram | MP4 | 1 | 12 | 24 | 1.533 | yes |
| LinkedIn | MP4 | 1 | 11 | 24 | 1.533 | yes |

All four paused and resumed. Each decoded audio with the element muted. The test did not check audible output. The X ownership conflict and Instagram missing stream showed a fallback with zero video requests. These projected test records isolate playback. Do not multiply the capture and playback rates or interpret them as a single end-to-end test. Separate store tests for identity and targeted recovery passed. No latency threshold is inferred from a single run.

### Live sample

A single authorized Browser Update ran 18:19:36–18:20:05 UTC on 2026-12-26 (session c853376f). The dev settings allowed up to five posts per source, ten overall and two scrolls. Take every block in capture order across consecutive snapshots for each source, keep the first occurrence of each post identity and examine subsequent evidence for the same post. Count primary and quoted media separately, before Timeline selection.

| Source | Snapshots | Block appearances | Unique posts | Video entries | New cards |
| --- | ---: | ---: | ---: | ---: | ---: |
| Instagram | 1 | 1 | 1 | 0 | 0 |
| LinkedIn | 3 | 2 | 1 | 0 | 0 |
| X | 3 | 5 | 2 | 0 | 0 |

The captures completed. Zero video entries yielded zero playback attempts. The independent video denominator is known for the synthetic DOM only. The live API retains extracted blocks, so it cannot rule out a player missed before extraction. Stream acquisition, storage, selection, load, decoding, elapsed playback and completion for live video remain unmeasured. This sample is not evidence of either success or failure of live playback. No private post, token, cookie or signed media URL is included.

## 02. Storage through rendering

Compare the JSON from AkuBridge `node test/video-source-sample.mjs --contract` to AkuSidecar `test/fixtures/video-source-contract.json`. The three post envelopes are synthetic. Four media records come from the registered Browser DOM extractors. Only X quote placement is supplied externally in this sample. The store test uses SaveObservation and CompleteRun with deterministic selection, closes and reopens SQLite, then compares each card and all four independent references. It bypasses live recommendation ranking.

The current lab runs TestTimelineVideoPipeline with Go before launching Chrome. It renders the reopened records, including different X primary and quote asset IDs. Each candidate is scoped by card, source, owner, role, asset and generation. A stamp on the candidate also binds the URL. Instagram and LinkedIn in this simple DOM sample only provide single-video identity. An observed URL never grants authority to replace a neighboring asset.

All four videos reached the end after pause and resume. Conflict, missing stream and a generation change before click produced no video request. The extra removal test found that retiring a running MP4 unregistered visibility observers but left the element playing with its source intact. The new cleanup stops and resets that element once, with no stale recovery or side effects on the next card. The same Chrome case failed before the fix and passed afterwards. All 82 selected UI tests and the targeted Go store suite passed. Synthetic evidence does not establish delivery or live site compatibility.

## 03. X primary and quoted video

The DOM extractor stopped at the first HTTPS string, even when it was from an unsupported host or another asset. It now considers the bounded source list for an identified X poster, preferring a matching progressive file and retaining at most one matching HLS master. A generic poster cannot authorize a new guess. The adapter contract now exercises that alternate path, and its output still matches the checked-in input to SQLite.

A separate gap affected tweet_video filenames. Bridge recognized an alphanumeric ID but the stored quote could lose its asset reference. Projection and playback now match the exact case-sensitive MP4 filename. A case change or extra path segment fails. No new CDN hosts were added.

62 selected Bridge tests and 93 selected worker and Timeline tests passed, plus Go storage and quote tests. The lab played the X MP4 and the distinct X quote HLS from the same reopened card, then each role alone. Every run reached frame 24 and ended. These are local results. No new live X video was available in the baseline Update.

## 04. Instagram account, post and carousel slide

The DOM path accepts a valid current stream or one unambiguous supported MP4 from the same player. The Browser and worker use the same adapter decision. Main-world feed and targeted media extraction both reject a child with a contradictory account. Two bound slides may share a poster. The feed previously collapsed those slides and allowed a foreign child to fall back to an unbound video.

The store test reopens a five-slide post with three images and two videos. A partial refresh through a different Instagram route updates only the expired second video with matching account, shortcode, parent and child. The Chrome test selects that fourth slide, renders the card again and verifies the selected stream, pause, resume, decoded audio and completion (24 frames). The simple single-video contract still matches the adapter output. All 157 selected JS tests and the targeted Go tests passed. Missing asset identity cannot authorize a slide replacement. Live Reel and carousel coverage depend on the approved sample.

## 05. LinkedIn player ownership

A supported host alone did not establish which video belonged to a player. The adapter now compares the case-sensitive cover key with the player's bounded list of progressive renditions. A blob or unsupported URL can yield to a matching MP4. Contradictory assets yield no stream. An adapter-owned pairing hook recognizes a different thumbnail representation of the same cover during hydration. The Browser and worker both use this rule. A deferred result cannot displace a complete player with a different asset on the same post.

Projection and both recovery paths treat a conflicting CDN key as a veto. The key does not prove a durable native video ID. Recovery is still limited to one video with the same post identity and permalink. Ambiguous, contradictory or recycled evidence cannot replace it. The original text and poster remain visible.

The positive worker fixture had an unrelated synthetic MP4 key beside a persisted cover. The test now uses a matching synthetic rendition and rejects the mismatched case separately. 303 selected JavaScript tests passed, including two visible players in both orders, reposts, delayed results, poster-only and changing owners. Targeted Go tests rejected an inconsistent stored pair and a changed asset on the same post. The reopened contract clip reached frame 24 with pause, resume and decoded audio in isolated Chrome. Signed-in feed and speaker output remain separate checks.

## 06. v209 verification and delivery boundary

The development candidate pairs AkuBridge 0.9.82 (Chrome 0.9.82.0, source-adapters-v209) with AkuSidecar 0.9.0. The release manifest and installer are unchanged.

The registered Browser DOM extractor was rerun on the same four known videos per source. Each set comprises a direct MP4, a blob without an alternative, an unsupported current URL with a matching MP4 child and a player without a poster.

| Source | Detected / known | Correct MP4 / known, baseline → candidate | Foreign / known | Reopened primary / selected alternate | Play / reopened | Moving frames / Play | Ended / Play |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| X | 3/4 | 1/4 → 2/4 | 0/4 | 1/1 | 1/1 | 1/1 | 1/1 |
| Instagram | 3/4 | 1/4 → 2/4 | 0/4 | 1/1 | 1/1 | 1/1 | 1/1 |
| LinkedIn | 3/4 | 1/4 → 2/4 | 0/4 | 1/1 | 1/1 | 1/1 | 1/1 |

Only the alternate case from each set enters this final SQLite and rendering sample. The baseline direct case produced the same contract. These clips are 1.6-second generated test patterns with a generated tone. Each test verifies advancing frames, native controls, pause and resume, audio decode while muted and the ended event. Extra passes cover one X HLS quote and one refreshed Instagram child. No raw cross-source or account data is needed to run these tests. The worker has separate adapter parity tests. This table cannot measure live coverage, audible output, or new-post yield.

For each primary, Chrome interception also returns HTTP 403 for the selected clip. The real player and queue dispatch one simulated recovery against the original candidate. The stub returns failure. All three cases preserve the neighbor, non-zero scroll offset and original link, with one media request and no automatic retry loop. X and LinkedIn originally restored the link without explaining the error. The card now displays a reason. A missing link, conflicting evidence and a stale generation make zero requests.

The full local UI suite also reproduced an unrelated pre-existing failure at test/content-context-cues.test.mjs:26 on the clean a87a9d6a baseline. That assertion concerns a Facebook reply label. Facebook is outside this change.

Live evidence must identify the running build and distinguish newly captured posts from historical cards. Do not infer missing denominators from the number of selected cards. A provider link, a poster, an accepted URL, a successful fixture or an unverified audio stream is insufficient for live sign-off.

### Bounded live Browser capture, 2026-12-26 UTC

AkuBridge 618b87e and AkuBrowser fb03478 were paired with AkuSidecar 3d5d6298. The dev binary matched its clean source receipt. Supervisor confirmed the cooperative reload and the expected v209 heartbeat. The approved three Updates ran from 18:57 to 19:02 UTC using Browser capture, adaptive_fidelity, a maximum of five items per source, ten total and two scrolls per Update. There was no authentication prompt. Stored selections and prior feedback were left in place.

| Source | Distinct posts | Posts with video evidence | Accepted links / detected videos | Selected posts | Video cards / detected | Desktop Play / video cards | Moving frames / Play | Ended / Play |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| X | 4 | 0 | 0/0 | 2 | 0/0 | 0/0 | 0/0 | 0/0 |
| Instagram | 2 | 1 | 1/1 | 0 | 0/1 | 0/0 | 0/0 | 0/0 |
| LinkedIn | 1 | 0 | 0/0 | 1 | 0/0 | 0/0 | 0/0 | 0/0 |

A zero denominator indicates no eligible sample. The seven unique posts come from 11 per-run observations after deduplicating post identities. These counts cannot estimate detection recall because source posts were not independently labeled. The Instagram post supplied a bound MP4 with the matching shortcode. The active UI URL policy accepted it. Its selection decision was below_admission. The other sources did not yield a video in these Updates. No desktop playback, matching image or audible sound can be certified from this sample for any source. The earlier v208 Update is reported separately in section 01.

### LinkedIn cover-only recovery discovered during verification

Existing Timeline records supplied a separate reproduction shape, excluded from the preceding counts. A video can have only a single cover in the image list with no video element. Before this change, a card-level retry could replace the entire post and bypass the asset check. A synthetic mismatch reproduced the lost adjacent image and changed text.

Projection now recognizes an explicitly expected video with a trusted LinkedIn thumbnail or video cover, without writing to the original capture. An older card-level request is pinned to the same target. The normal player recovery path then verifies the key and only updates that media slot. A plain image, a cover URL without evidence of video, duplicate covers, a different owner and a different asset cannot create a playable target. The recovered test clip reached 24 frames in Chrome with native controls, pause, resume and decoded audio. This additional test is independent of the three live Updates.

The separate Go bootstrap check TestHealthAndBootstrapExposeGoBoundary also failed on both the clean baseline and the candidate because its side-pane source marker was absent. The video-specific checks, domain and store suites passed. Neither unrelated failure was suppressed or fixed by this change.

### Local v210 candidate for a single LinkedIn cover

This follow-up keeps the v209 observations above separate. It affects the
Browser collector and one explicit background **Recapture video** job. A
primary UGC video post must have an `embed_urn` permalink, a single recognized
cover, no stream, a generation-one target and complete text with
`no_collapse_observed`. Reposts, quoted posts, ambiguous media, legacy
card-only requests and playback-error retries receive no public Embed scope.

AkuSidecar computes a comparison value for the slot from the policy version, asset
reference, generation, original post ID, case-sensitive cover key, author and
full text. The adapter gets the digest without any additional post text or
media URL. It may compare one credential-free, unredirected Embed document if
ordinary detail capture is blocked by an existing menu. The public activity
ID stays in the observation. No permanent UGC-to-activity mapping is created.

Before writing, the store reads the current evidence inside the completion
transaction. It checks the collector, target, page, original fingerprint,
activity identifiers, author, message, poster and progressive MP4 again.
Only the original slot can advance one generation. A failed cross-check leaves
the saved card intact. The receipt is evidence from the trusted adapter. The
store does not independently fetch the document.

Run `go test ./internal/store -run '^TestLinkedIn(Embed|CoverOnlyRecovery|Video)'`
with the synthetic adapter tests. The shared example exercises Unicode and
whitespace normalization across the two implementations. Local Chrome tests
also exercised a synthetic response through the registered Bridge content
scripts, SQLite override and Timeline player. A local build or fixture pass
does not qualify the candidate for live desktop playback.
