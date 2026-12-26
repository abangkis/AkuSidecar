import test from "node:test";
import assert from "node:assert/strict";
import { resolveVideo } from "../internal/httpapi/web/video-playback-resolver.js";
import { createPlaybackRecoveryQueue } from "../internal/httpapi/web/playback-recovery-queue.js";

const identity = (assetRef, candidateRef, generation = 1) => ({
  version: 1, recoveryVersion: 1, assetRef, candidateRef, generation, strength: "native", role: "primary",
});
const xStream = (stream, asset = "12345") => ({
  kind: "video", playbackMode: "inline", posterUrl: "https://pbs.twimg.com/ext_tw_video_thumb/12345/img/poster.jpg",
  playbackUrl: "https://video.twimg.com/ext_tw_video/" + asset + "/pu/" + stream,
  videoIdentity: identity(asset, stream),
});
const mp4 = url => url?.startsWith("https://video.twimg.com/") && url.endsWith(".mp4") ? url : null;

test("resolver prefers progressive and admits only one same-asset HLS alternative", () => {
  const hls = xStream("pl/master.m3u8"), video = xStream("vid/video.mp4");
  const result = resolveVideo(hls, [video, hls], "x", mp4);
  assert.equal(result.inlinePlaybackUrl, video.playbackUrl);
  assert.equal(result.alternative.hlsPlaylist.url, hls.playbackUrl);
  assert.equal(result.alternative.target.candidateRef, "pl/master.m3u8");
  for (const other of [xStream("pl/master.m3u8", "23456"),
    { ...hls, videoIdentity: { ...hls.videoIdentity, role: "quote" } },
    { ...hls, videoIdentity: { ...hls.videoIdentity, generation: 2 } },
    { ...hls, playbackUrl: hls.playbackUrl.replace("12345", "98765") }]) {
    assert.equal(resolveVideo(video, [other], "x", mp4).alternative, null);
  }
});

test("tweet video filenames require an exact case-sensitive asset match", () => {
  const m = { ...xStream("tweet"), posterUrl: "https://pbs.twimg.com/tweet_video_thumb/Ab-_9.jpg?name=small",
    playbackUrl: "https://video.twimg.com/tweet_video/Ab-_9.mp4" };
  assert.equal(resolveVideo(m, [], "x", mp4).inlinePlaybackUrl, m.playbackUrl);
  for (const playbackUrl of [m.playbackUrl.toLowerCase(), m.playbackUrl + "/other.mp4"]) {
    assert.deepEqual(resolveVideo({ ...m, playbackUrl }, [], "x", mp4).rejected, ["ownership_conflict"]);
  }
});

test("rechecks expiry and rejects malformed, foreign or unbound streams", () => {
  const value = { playbackMode: "inline", playbackUrl: "https://s.fbcdn.net/v.mp4?oe=50000000", videoIdentity: identity("b", "b1") };
  const expires = 0x50000000 * 1000;
  const allowed = url => url === value.playbackUrl ? url : null;
  assert.equal(resolveVideo(value, [], "instagram", allowed, expires - 1).stale, false);
  assert.equal(resolveVideo(value, [], "instagram", allowed, expires).stale, true);
  for (const candidate of [{ ...value, playbackUrl: "invalid" }, { ...value, playbackUrl: "https://evil.invalid/v.mp4" },
    { ...value, videoIdentity: identity("b", "") }]) {
    assert.deepEqual(resolveVideo(candidate, [], "instagram", allowed).rejected, ["invalid_stream"]);
  }
});

test("A and B survive busy collection, share dispatch budget, active duplicates cannot replay", async () => {
  const calls = [], phases = [];
  const request = assetRef => ({ id: "card", source: "instagram", target: identity(assetRef, assetRef),
    playbackUrl: "shared", onPhase: phase => phases.push([assetRef, phase]) });
  let ready = false, now = 0;
  const queue = createPlaybackRecoveryQueue({ isReady: () => ready, now: () => now,
    resolveEntry: req => req, recover: async (req, target, accepted) => {
      assert.equal(queue.enqueue(request(target.assetRef)), false);
      calls.push(target.assetRef);
      accepted();
      return true;
    } });
  for (const asset of ["A", "B", "C"]) assert.ok(queue.enqueue(request(asset)));
  assert.equal(queue.enqueue(request("B")), false);
  await queue.drain();
  assert.deepEqual(calls, []);
  ready = true;
  await queue.drain();
  assert.deepEqual(calls, ["A", "B"]);
  assert.deepEqual(phases.at(-1), ["C", "limited"]);
  now += 600001;
  assert.ok(queue.enqueue(request("C")));
  await queue.drain();
  assert.deepEqual(calls, ["A", "B", "C"]);
});

test("one restored X slot has a distinct candidate for its admitted master", async () => {
  const {videoCandidates}=await import("../internal/httpapi/web/video-playback-resolver.js");
  const main=xStream("vid/video.mp4"), master=xStream("pl/master.m3u8");
  main.videoIdentity.alternative={playbackUrl:master.playbackUrl,candidateRef:"alt"};
  const slot=JSON.parse(JSON.stringify(main));
  const result=resolveVideo(slot,[slot],"x",mp4);
  assert.equal(result.inlinePlaybackUrl,main.playbackUrl);
  assert.equal(result.alternative.hlsPlaylist.url,master.playbackUrl);
  assert.deepEqual(result.alternative.target,{assetRef:"12345",generation:1,candidateRef:"alt"});
  assert.equal(videoCandidates(slot).length,2);
  slot.videoIdentity.alternative.playbackUrl=master.playbackUrl.replace("12345","99999");
  assert.equal(resolveVideo(slot,[slot],"x",mp4).alternative,null);
});
