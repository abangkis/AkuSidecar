import { readFrontendAppSource } from "./fixtures/frontend-source.mjs";
import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import vm from "node:vm";
import { videoPlaybackMissing } from "../internal/httpapi/web/video-recapture-policy.js";

const app = readFrontendAppSource();
function fixture() {
  const calls = []; const buttons = [];
  const context = vm.createContext({ URL, videoPlaybackMissing,
    state: { session: null, mediaRecaptureActive: false, bootstrap: { collectionRuntime: { state: "ready" } } },
    sourceDescriptor: () => ({ playbackRecoveryCapability: "native_post_recapture" }),
    safeSourceUrl: (url) => url?.startsWith("https://x.com/") ? url : null,
    collectionModeState: () => ({ canCollect: true }),
    recaptureMedia: (...args) => calls.push(args),
    document: { createElement: () => { const button = { addEventListener: (name, fn) => { button[name] = fn; } }; buttons.push(button); return button; } },
  });
  for (const [start, end] of [["function safePlaybackUrl(", "async function api("],
    ["function mediaRecaptureReasonForEntry(", "function buildForegroundRecaptureOffer("]]) {
    vm.runInContext(app.slice(app.indexOf(start), app.indexOf(end)), context);
  }
  return { context, calls, buttons };
}

test("poster-only X exposes explicit unresolved_video recapture without a passive capture", () => {
  const f = fixture();
  const entry = { id: "espn", source: "x", item: { sourceUrl: "https://x.com/ESPNAsia/status/2108207027298435417" },
    evidence: { contentKind: "video", media: [{ kind: "video_poster", sourceKind: "blob" }], mediaRecovery: { expected: ["image", "video"], outcome: "unresolved" } } };
  assert.equal(f.context.mediaRecaptureReasonForEntry(entry), "unresolved_video");
  const button = f.context.buildMediaRecaptureButton(entry);
  assert.equal(button.textContent, "Recapture video");
  assert.equal(f.calls.length, 0);
  button.click();
  assert.equal(f.calls.length, 1);
  assert.equal(f.calls[0][3], "unresolved_video");
  assert.equal(f.calls[0][2], "background");
});

test("source-specific playable URLs suppress unresolved-video recovery; images and foreign source links do not qualify", () => {
  const f = fixture();
  for (const [source, url] of [["x", "https://video.twimg.com/ext_tw_video/12345/pu/vid/clip.mp4"],
    ["instagram", "https://s.cdninstagram.com/clip.mp4"], ["facebook", "https://s.fbcdn.net/clip.mp4"],
    ["linkedin", "https://dms.licdn.com/playlist/vid/v2/example/mp4-720p-30fp-crf28/example/0/1"]]) {
    const evidence = { mediaRecovery: { expected: ["video"] }, media: [{ kind: "video", playbackMode: "inline", playbackUrl: url }] };
    assert.equal(videoPlaybackMissing(evidence, source, f.context.safePlaybackUrl), false);
    evidence.media[0].playbackUrl = "https://evil.test/clip.mp4";
    assert.equal(videoPlaybackMissing(evidence, source, f.context.safePlaybackUrl), true);
  }
  assert.equal(videoPlaybackMissing({ media: [{ kind: "image" }] }, "x", f.context.safePlaybackUrl), false);
  assert.equal(f.context.safePlaybackUrl("https://video.twimg.com/ext_tw_video/12345/master.m3u8", "x"), null);
  assert.equal(f.context.mediaRecaptureReasonForEntry({ source: "x", item: { sourceUrl: "https://evil.test/status/12345" }, evidence: { contentKind: "video" } }), "missing_media");
});

test("Sidecar and Timeline share the same read-only video decisions", async () => {
  const {currentVideoCandidate,resolveVideo}=await import("../internal/httpapi/web/video-playback-resolver.js");
  const {readFileSync}=await import("node:fs");
  const f=fixture();
  for(const row of JSON.parse(readFileSync(new URL("./fixtures/video-decisions.json",import.meta.url)))) {
    const m=row.media[0];
    if(!m){assert.equal(row.action,"missing");continue;}
    const id={version:1,recoveryVersion:1,generation:m.videoGeneration,assetRef:"owner",role:"primary",strength:"native",candidateRef:m.playbackUrl?"choice":undefined};
    m.videoIdentity=id;
    const choice=resolveVideo(m,row.media,"x",f.context.safePlaybackUrl);
    const missing=videoPlaybackMissing(row,"x",f.context.safePlaybackUrl);
    const got=choice.rejected.includes("ownership_conflict")?"native":
      !currentVideoCandidate(row.media,{...id,generation:1})?"reload":missing?"recapture":"play";
    assert.equal(got,row.action,row.name);
    assert.equal(!!(choice.hlsPlaylist||choice.inlinePlaybackUrl),!missing);
  }
  assert.equal(f.calls.length,0);
});
