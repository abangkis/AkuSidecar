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
