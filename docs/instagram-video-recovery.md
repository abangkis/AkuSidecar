# Instagram video recovery

See the [Timeline video playback investigation](video-playback-investigation.md) for cross-platform findings and open checks.

Inline playback stores a source-owned MP4 URL, not a local video copy. Instagram
CDN URLs can expire after capture. A poster with a native-post link remains the
fallback when playback or capture cannot recover the video.

## Playback recovery

The first Play uses the projected source URL directly. A visible player can
make one same-slot range attempt when Chrome rejects a signed Instagram MP4
before loading metadata. This requires media error 4 or a matching
`NotSupportedError`, zero elapsed media time and a current Play intent.
An available alternate candidate takes precedence. Losing visibility, pausing
or switching to another card cancels the pending range attempt. An expired
locator goes directly to the existing recovery path.

### Same-slot MP4 ranges

The local media URL carries the Timeline ID, `assetRef`, `generation` and
`candidateRef`. Only same-origin native video GETs may use it. The route
accepts one byte range and no caller-supplied destination. AkuSidecar reads
the current evidence and any committed override. It rebuilds the primary
asset from the post, shortcode, account, parent and child using the existing
Instagram binding. Missing or conflicting evidence, quotes, legacy fallback
identity, duplicate streams and stale references cannot open the route.

The server requests at most 8 MiB at a time, with three concurrent ranges and
a 60 second context per request. Only an unchanged, unexpired HTTPS MP4 on
an admitted Instagram FNA media host qualifies. The client uses public
addresses, no proxy, no browser credentials and no redirects. It accepts only
a direct [206 Partial Content](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.7)
with matching byte bounds, size, MP4 type and explicit
[Cross-Origin-Resource-Policy](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Cross-Origin-Resource-Policy)
of `cross-origin`. It checks the stored binding again before sending bytes.
No provider response headers other than the validated range and size are
copied. Media is streamed with `no-store`. The browser keeps native controls
and its existing security settings.

### Recovery queue

If the eligible range fails, the queue still uses the original signed source
and target. It never recaptures a localhost URL. An automatic resume that
fails stops with the native link. Other eligible playback failures after the
user's Play action queue a background recapture.
The UI waits for the update session, capture leases, another recapture, native
reader ownership, calibration, and runtime readiness before dispatching it.
The existing two-second runtime poll and UI state transitions drain the queue.

The queue holds at most 64 post/URL requests and processes one job at a time.
It deduplicates the failed URL, drops requests whose Timeline evidence has been
removed or refreshed, and allows a newly refreshed URL to have its own attempt.
The queue is scoped to the current UI page; reloading it clears pending requests.
After Play, the UI can resume a recovered Instagram video automatically within
two minutes when the same request is current, the document is visible and the
matching control is in view. The replacement URL must differ from the failed
URL and pass the expiry check. After two minutes, the refresh can continue.
The card asks the reader to select Play when ready. A failed refresh offers
Retry subject to limits and retains the native link. Recovery does not close
user windows.

## Headless capture retry and diagnostics

An Instagram post with an expected video and no playback URL can receive one
additional resolver attempt after an empty exact-candidate `no_match` result.
There are at most four retried candidates per resolver invocation, with a short
hydration wait inside the existing capture deadline. If the first resolver
explicitly reports a scan bound, retry may use its existing larger safe limits.
Foreign candidates, ambiguous identity, unsafe media, and unavailable resolvers
do not qualify for retry. Exact native identity and the CDN allowlist still apply.

Per-post evidence and snapshot coverage retain bounded resolver counters and
attempt/retry outcomes. Unknown counters stay null; known zero stays zero.
Diagnostics do not retain source JSON, signed media URLs, or exception payloads.
This does not certify that a captured URL will remain playable indefinitely.

Validation uses the actual UI recovery functions with a controlled API transport,
queue concurrency cases, and the headless resolver/observation regression suites.
Runtime activation requires the normal Sidecar rebuild and restart.
