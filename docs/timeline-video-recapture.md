# Timeline video recapture

See the [Timeline video playback investigation](video-playback-investigation.md) for cross-platform findings and open checks.

Capture can establish that a post contains a video while retaining only its
poster or blob-stream metadata. This is `unresolved_video`, distinct from
`missing_media` (no captured media) and `playback_error` (a saved inline URL failed).

The Timeline shows **Recapture video** for explicit video evidence without a
source-trusted inline playback URL. Rendering does not start a capture. Clicking
the button requests one background capture of the same native post through the
existing collector, ownership, and source-access controls. It never silently
opens a foreground window or closes user windows. The existing foreground option
still requires an unavailable background attempt with the same reason.

The API accepts `reason: "unresolved_video"` for X, Instagram, LinkedIn, and
Facebook. Image-only posts and posts already containing valid inline playback
do not qualify. Recapture succeeds only when the requested native post supplies
a source-trusted inline video URL; images and posters alone remain unavailable.
An empty unsuccessful capture preserves the saved poster and video expectation.
This verifies captured URL evidence, not decoder playback or future CDN validity.

X now declares playback-error recovery, using the existing serial, bounded UI
queue. Recovery requires progressive MP4 under the trusted `video.twimg.com`
paths. An error recovery must replace the failed URL rather than reuse it.

In the shared X resolver's explicit MP4 mode, the bounded scan collects posters
and progressive variants before applying the media output count. Matched videos
take output slots first, using the same Tweet ownership and media asset identity
checks. HLS variants do not consume MP4 output slots. The resolver's default
non-MP4 behavior is preserved.

An X video can also use a `pbs.twimg.com/media/` poster. In MP4 mode this
requires an explicit video/animated-GIF media entity in the owning Tweet, with
the poster and progressive MP4 variants bound inside that same entity. Nearby
images, sibling objects, quoted Tweets, replies, and HLS-only variants cannot
supply that binding. Conflicting video assets or poster mappings remain
unresolved. The headless validator accepts this generic poster path only with
the resolver's `same_video_media_entity` pairing evidence and an exact native
post/DOM poster match. Finding a valid URL still does not prove full playback.
The shared ownership check also recognizes flat legacy Tweet objects carrying
`id_str` and `full_text`, so nested quote/repost media cannot supply playback
for the owning poster. A media entity's own ID is not treated as a Tweet ID.

Validation covers UI click/poll behavior, API-to-store recapture, poster-only
results, unsafe/foreign media, reason and foreground gates, and the shared
resolver in Bridge and headless. Sidecar must be rebuilt/restarted to activate
the embedded UI and staged worker. Reload AkuBridge for extension-side changes.
