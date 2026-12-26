// Opt-in, local-only Timeline player exercise. Generate test patterns, never fetch provider content.
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { once } from "node:events";
import { mkdir, mkdtemp, readFile, realpath, rm } from "node:fs/promises";
import { createServer } from "node:http";
import { basename, dirname, join } from "node:path";
import { setTimeout as delay } from "node:timers/promises";
import { fileURLToPath } from "node:url";
import { launchFixtureChrome } from "./auth-session-fixture/chrome.mjs";

const root = fileURLToPath(new URL("../build/", import.meta.url));
const web = new URL("../internal/httpapi/web/", import.meta.url);
const x = "https://video.twimg.com/ext_tw_video/12345/pu/";
const sources = [
  ["x", "primary", x + "vid/fixture.mp4"],
  ["x", "quote", x.replace("12345", "45678") + "pl/master.m3u8"],
  ["instagram", "primary", "https://s.cdninstagram.com/fixture.mp4"],
  ["linkedin", "primary", "https://dms.licdn.com/playlist/abc/mp4-720p/fixture.mp4"],
];
const checkOptions = { windowsHide: true, encoding: "utf8", timeout: 15000 };
function windows(command, extra = {}) {
  return execFileSync("powershell.exe", ["-NoProfile", "-NonInteractive", "-Command", "$ErrorActionPreference='Stop';" + command],
    { ...checkOptions, env: { ...process.env, ...extra } }).trim();
}

function makeClips(ffmpeg, cwd) {
  function run(...args) {
    execFileSync(ffmpeg, ["-nostdin", "-v", "error", ...args], { ...checkOptions, cwd });
  }
  run("-f", "lavfi", "-i", "testsrc2=size=160x96:rate=15", "-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000",
    "-t", "1.6", "-c:v", "libx264", "-profile:v", "baseline", "-pix_fmt", "yuv420p", "-g", "15", "-c:a", "aac",
    "-movflags", "+faststart", "fixture.mp4");
  run("-i", "fixture.mp4", "-c", "copy", "-f", "hls", "-hls_time", "1", "-hls_segment_type", "fmp4",
    "-hls_playlist_type", "vod", "level.m3u8");
}

async function serve(req, res) {
  if (req.url === "/") return res.end('<!doctype html><meta charset="utf-8"><title>Timeline video lab</title><main></main>');
  if (!/^\/(?:[a-z0-9-]+\.js|vendor\/hls\.mjs)$/.test(req.url)) return res.writeHead(404).end();
  try {
    res.setHeader("Content-Type", "text/javascript");
    if (req.url === "/lab-policy.js") {
      const app = await readFile(new URL("app.js", web), "utf8");
      const section = app.slice(app.indexOf("function safeMediaUrl("), app.indexOf("async function api("));
      assert.match(section, /function safePlaybackUrl\(/);
      return res.end(section + "\nexport { safeMediaUrl, safePlaybackUrl };");
    }
    res.end(await readFile(new URL(req.url.slice(1), web)));
  } catch { res.writeHead(404).end(); }
}

function projectCards(dir) {
  const cwd = fileURLToPath(new URL("../", import.meta.url));
  const output = execFileSync("go", ["test", "./internal/store", "-run", "^Test(TimelineVideo(Pipeline|Carousel)|LinkedInCoverOnlyRecovery)$", "-count=1", "-v", "-timeout=120s"],
    { ...checkOptions, cwd, timeout: 150000, env: { ...process.env, AKU_VIDEO_LAB_PROJECT: "1",
      TEMP: dir, TMP: dir, GOTMPDIR: dir, GOCACHE: join(cwd, ".go-build"), GIT_TERMINAL_PROMPT: "0", GCM_INTERACTIVE: "0" } });
  const cards = JSON.parse(output.match(/SYNTHETIC_CARDS=(.+)/)?.[1] ?? "null");
  assert.equal(cards?.length, 3);
  const carousel = JSON.parse(output.match(/SYNTHETIC_CAROUSEL=(.+)/)?.[1] ?? "null");
  assert.equal(carousel?.media.length, 5);
  const cover = JSON.parse(output.match(/SYNTHETIC_LINKEDIN_COVER=(.+)/)?.[1] ?? "null");
  assert.equal(cover?.media[0]?.videoIdentity?.generation, 2);
  cards.push(carousel, cover);
  return cards;
}

async function runCase(source, role, url, mode, evidence) {
  const { createTimelineMedia } = await import("/timeline-media.js");
  const { safeMediaUrl, safePlaybackUrl } = await import("/lab-policy.js");
  if (mode === "only") {
    if (role === "quote") evidence.media = [];
    else delete evidence.quotedPost;
  }
  const media = (role === "quote" ? evidence.quotedPost : evidence).media;
  if (media[mode === "carousel" ? 3 : 0].playbackUrl !== url) throw new Error("unexpected projected candidate");
  if (mode === "missing") delete media[0].playbackUrl;
  if (mode === "conflict") media[0].videoConflict = true;
  const entry = { id: "fixture-" + source, evidence };
  const notices = [];
  const renderer = createTimelineMedia({ safeMediaUrl, safePlaybackUrl, sourceLabel: s => s, recordUIActivity() {},
    configureNativePostLink() {}, showNotice: text => notices.push(text), state: { timelineItems: [entry], timelineCarouselIndexes: new Map() } });
  const panel = document.querySelector("main");
  const card = renderer.buildMedia(media, source, "video", "https://example.invalid/post", entry, role);
  panel.replaceChildren(card);
  if (mode === "carousel") {
    const next = panel.querySelector(".source-layout-media-carousel-next");
    for (let i = 0; i < 3; i++) next.click();
    panel.replaceChildren(renderer.buildMedia(media, source, "video", "https://example.invalid/post", entry, role));
    if (panel.querySelector(".source-layout-media-carousel-status").textContent !== "4 of 5") throw new Error("selection changed");
  }
  const play = panel.querySelector("button.is-video-poster");
  const result = { source, role, mode, play: !!play, notices };
  if (!play) {
    const link = panel.querySelector("a.is-video-poster");
    const reason = mode === "conflict" ? "Video unverified" : "Video link unavailable";
    return { ...result, fallback: !!link, explained: link?.textContent.includes(reason) && link.getAttribute("aria-label")?.includes(reason) };
  }
  const start = performance.now();
  // Mute this synthetic element at insertion. The audio decoder still processes the test tone.
  const observer = new MutationObserver(() => {
    const v = panel.querySelector("video");
    if (v) v.muted = true;
  });
  observer.observe(panel, { subtree: true, childList: true });
  try {
    if (mode === "stale") media[0].videoIdentity.generation++;
    play.click();
    const v = panel.querySelector("video");
    if (!v) return { ...result, refused: true };
    if (url.endsWith(".mp4") && v.src !== url) throw new Error("unexpected progressive source");
    v.muted = true;
    if (!v.controls || !v.playsInline) throw new Error("missing native controls");
    let paused = false;
    const frame = (_, data) => {
      result.firstFrameMs ??= Math.round(performance.now() - start);
      result.lastFrameTime = data.mediaTime;
      if (!v.ended && v.isConnected) v.requestVideoFrameCallback(frame);
    };
    v.requestVideoFrameCallback(frame);
    while (!v.ended && !v.error && v.isConnected && performance.now() - start < 9000) {
      if (mode === "retire" && v.currentTime > 0.2) {
        renderer.stopObservingInlineVideoVisibilityWithin(panel);
        return { ...result, released: v.paused && !v.hasAttribute("src") };
      }
      if (!paused && v.currentTime > 0.35) {
        v.pause();
        const position = v.currentTime;
        await new Promise(r => setTimeout(r, 80));
        paused = v.paused && Math.abs(v.currentTime - position) < 0.05;
        await v.play();
      }
      await new Promise(r => setTimeout(r, 40));
    }
    return { ...result, paused, ended: v.ended, time: v.currentTime, frames: v.getVideoPlaybackQuality().totalVideoFrames,
      audioDecoded: v.webkitAudioDecodedByteCount > 0, error: v.error?.code ?? null };
  } finally {
    observer.disconnect();
    renderer.stopObservingInlineVideoVisibilityWithin(panel);
    panel.replaceChildren();
  }
}

async function runFailure(source, evidence, neighbor) {
  const { createTimelineMedia } = await import("/timeline-media.js");
  const { createPlaybackRecoveryQueue } = await import("/playback-recovery-queue.js");
  const { safeMediaUrl, safePlaybackUrl } = await import("/lab-policy.js");
  const [m] = evidence.media;
  const expected = m.videoIdentity;
  const entry = { id: "fixture-" + source, evidence };
  const adjacent = { id: "fixture-neighbor", evidence: neighbor };
  const state = { timelineItems: [entry, adjacent], timelineCarouselIndexes: new Map(),
    bootstrap: { onboarding: { status: "completed" }, bridge: { compatible: true } } };
  const attempts = [];
  const queue = createPlaybackRecoveryQueue({
    isReady: () => true,
    resolveEntry: request => state.timelineItems.find(item => item.id === request.id),
    recover: async (item, target, dispatch) => {
      dispatch();
      attempts.push([item.id, target?.assetRef, target?.generation, target?.candidateRef]);
      return false;
    },
  });
  const renderer = createTimelineMedia({ state, safeMediaUrl, safePlaybackUrl, safeSourceUrl: url => url,
    sourceLabel: s => s, configureNativePostLink: (el, url) => { el.href = url; },
    getPlaybackRecovery: () => queue, sourceDescriptor: () => ({ playbackRecoveryCapability: "native_post_recapture" }),
    showNotice() {}, recordUIActivity() {} });
  const panel = document.querySelector("main");
  const other = renderer.buildMedia(neighbor.media, source === "x" ? "linkedin" : "x", "video", neighbor.permalink, adjacent);
  const card = renderer.buildMedia(evidence.media, source, "video", evidence.permalink, entry);
  panel.style.cssText = "padding:850px 0 1400px";
  panel.replaceChildren(card, other);
  const saved = other.outerHTML;
  scrollTo(0, 760);
  const position = scrollY;
  try {
    card.querySelector("button.is-video-poster").click();
    const player = card.querySelector("video");
    const controls = player?.controls && player.playsInline;
    if (player) player.muted = true;
    for (let i = 0; i < 60 && !attempts.length; i++) await new Promise(r => setTimeout(r, 50));
    await queue.drain();
    await new Promise(r => setTimeout(r, 250));
    const link = card.querySelector("a.is-video-poster");
    return { source, mode: "terminal", controls, attempts: attempts.length,
      sameAsset: JSON.stringify(attempts) === JSON.stringify([[entry.id, expected.assetRef, expected.generation, expected.candidateRef]]),
      restored: !card.querySelector("video") && !player?.hasAttribute("src") && link?.href === evidence.permalink,
      explained: Boolean(link?.textContent.includes("Playback failed") || card.textContent.includes("Video refresh failed")),
      otherUnchanged: other.isConnected && saved === other.outerHTML,
      positionKept: position > 0 && scrollY === position };
  } finally {
    renderer.stopObservingInlineVideoVisibilityWithin(panel);
    panel.replaceChildren();
    panel.removeAttribute("style");
    scrollTo(0, 0);
  }
}

async function exercise(browser, origin, dir, cards) {
  const { browserContextId } = await browser.send("Target.createBrowserContext");
  const page = await browser.page(origin, browserContextId);
  await browser.send("Target.activateTarget", { targetId: page.targetId });
  const { sessionId } = await browser.send("Target.attachToTarget", { targetId: page.targetId, flatten: true });
  const send = (name, params) => browser.sendSession(sessionId, name, params);
  const assets = new Map();
  const mp4 = await readFile(join(dir, "fixture.mp4"));
  for (const [, , url] of sources) if (url.endsWith(".mp4")) assets.set(url, mp4);
  const refreshed = "https://s.cdninstagram.com/refreshed.mp4";
  assets.set(refreshed, mp4);
  const recoveredCover = "https://dms.licdn.com/playlist/vid/v2/example/mp4-720p/0/video";
  assets.set(recoveredCover, mp4);
  const hls = sources[1][2];
  assets.set(hls, Buffer.from("#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=500000,RESOLUTION=160x96\nlevel.m3u8\n"));
  for (const name of ["init.mp4", "level.m3u8", "level0.m4s", "level1.m4s"]) {
    assets.set(new URL(name, hls).href, await readFile(join(dir, name)));
  }
  const errors = [];
  let requests = 0;
  const requested = [];
  let denied;
  async function fulfill({ requestId, request }) {
    const bytes = assets.get(request.url);
    if (!bytes) return send("Fetch.failRequest", { requestId, errorReason: "BlockedByClient" });
    requests++;
    requested.push(request.url);
    if (request.url === denied) return send("Fetch.fulfillRequest", { requestId, responseCode: 403, body: "" });
    const type = request.url.endsWith(".m3u8") ? "application/vnd.apple.mpegurl" : "video/mp4";
    return send("Fetch.fulfillRequest", { requestId, responseCode: 200, responseHeaders: [
      { name: "Access-Control-Allow-Origin", value: "*" }, { name: "Content-Type", value: type },
      { name: "Content-Length", value: String(bytes.length) },
    ], body: bytes.toString("base64") });
  }
  browser.subscribeProtocol(event => {
    if (event.method === "Fetch.requestPaused" && event.sessionId === sessionId) {
      fulfill(event.params).catch(e => errors.push(e.message));
    }
  });
  await send("Fetch.enable", { patterns: [{ urlPattern: "https://*" }] });
  for (const args of [...sources.map(s => [...s, "play"]), [...sources[0], "conflict"], [...sources[2], "missing"],
    [...sources[0], "stale"], [...sources[3], "retire"], [...sources[0], "only"], [...sources[1], "only"],
    ["instagram", "primary", refreshed, "carousel"], ["linkedin", "primary", recoveredCover, "cover"]]) {
    const extra = { carousel: 3, cover: 4 };
    args.push(cards[extra[args[3]] ?? ["x", "instagram", "linkedin"].indexOf(args[0])]);
    const before = requests;
    const expression = "void (" + runCase + ")(..." + JSON.stringify(args) +
      ").then(r => window.lab = r, e => window.lab = { failure: String(e), stack: e.stack })";
    await send("Runtime.evaluate", { expression: "window.lab=null;" + expression, userGesture: true });
    let r;
    for (let n = 0; n < 120 && !r; n++) { await delay(100); r = await page.evaluate("window.lab"); }
    console.log(JSON.stringify({ ...r, requests: requests - before }));
    assert.ok(r && !r.failure);
    if (["play", "only", "carousel", "cover"].includes(r.mode)) {
      assert.ok(r.play && r.firstFrameMs >= 0 && r.lastFrameTime > 1 && r.ended && r.paused && r.frames > 10 && !r.error);
      assert.ok(r.audioDecoded);
      const current = requested.slice(before);
      if (args[2] === hls) {
        assert.ok(current.includes(hls) && current.every(url => url.startsWith(new URL(".", hls).href)));
      } else assert.deepEqual(current, [args[2]]);
    } else if (r.mode === "stale") {
      assert.ok(r.refused && r.notices.length);
      assert.equal(requests, before);
    } else if (r.mode === "retire") {
      assert.ok(r.released, "a removed card must release its MP4");
    } else {
      assert.ok(!r.play && r.fallback && r.explained);
      assert.equal(requests, before);
    }
  }
  await send("Network.enable", {});
  await send("Network.setCacheDisabled", { cacheDisabled: true });
  const failures = [];
  for (const [i, [source, , url]] of [sources[0], sources[2], sources[3]].entries()) {
    const evidence = cards[i];
    denied = url;
    const before = requests;
    const expression = "(" + runFailure + ")(..." + JSON.stringify([source, evidence, cards[i === 0 ? 2 : 0]]) + ")";
    const response = await send("Runtime.evaluate", { expression, awaitPromise: true, returnByValue: true, userGesture: true });
    if (response.exceptionDetails) throw new Error(response.exceptionDetails.exception?.description);
    const result = { ...response.result.value, requests: requests - before };
    console.log(JSON.stringify(result));
    failures.push(result);
  }
  for (const r of failures) {
    assert.ok(r.attempts === 1 && r.sameAsset && r.restored && r.explained && r.otherUnchanged && r.positionKept && r.controls);
    assert.equal(r.requests, 1);
  }
  assert.deepEqual(errors, []);
}

async function main() {
  if (process.platform !== "win32") throw new Error("This runner verifies Google Chrome and profile ownership on Windows.");
  const executable = await realpath(process.env.AKU_VIDEO_CHROME);
  const ffmpeg = await realpath(process.env.AKU_VIDEO_FFMPEG);
  assert.equal(basename(executable).toLowerCase(), "chrome.exe");
  assert.equal(windows("(Get-Item -LiteralPath $env:LAB_CHROME).VersionInfo.ProductName", { LAB_CHROME: executable }), "Google Chrome");
  await mkdir(root, { recursive: true });
  const parent = await realpath(root);
  const dir = await realpath(await mkdtemp(join(parent, "video-lab-")));
  assert.equal(dirname(dir), parent);
  const server = createServer(serve);
  let browser, timer;
  const ids = new Set();
  try {
    const cards = projectCards(dir);
    makeClips(ffmpeg, dir);
    server.listen(0, "127.0.0.1");
    await once(server, "listening");
    browser = await launchFixtureChrome(executable, dir, "collector");
    ids.add(browser.pid);
    console.log(JSON.stringify({ pid: browser.pid, profile: browser.profile, product: browser.product }));
    assert.match(browser.product, /^Chrome\//);
    await Promise.race([exercise(browser, "http://127.0.0.1:" + server.address().port, dir, cards),
      new Promise((_, reject) => { timer = setTimeout(() => reject(new Error("video_lab_timeout")), 90000); })]);
  } finally {
    clearTimeout(timer);
    server.close();
    server.closeAllConnections();
    if (browser) {
      const processes = await browser.send("SystemInfo.getProcessInfo").catch(() => null);
      for (const proc of processes?.processInfo ?? []) ids.add(proc.id);
      await browser.close();
      assert.ok(browser.isExited());
    }
    const active = windows("$ids=$env:LAB_IDS -split ','; Get-CimInstance Win32_Process -Filter \"Name='chrome.exe'\" | Where-Object { ($ids -contains [string]$_.ProcessId) -or ($_.CommandLine -and $_.CommandLine.Contains($env:LAB_PROFILE)) } | Select-Object -ExpandProperty ProcessId",
      { LAB_IDS: [...ids].join(","), LAB_PROFILE: join(dir, "collector") });
    assert.equal(active, "", "Chrome still running, retained " + dir);
    assert.equal(await realpath(dir), dir);
    assert.ok(dirname(dir) === parent && basename(dir).startsWith("video-lab-"));
    await rm(dir, { recursive: true, maxRetries: 3 });
    console.log("Verified exit and removed isolated fixture directory", ids.size, "tracked processes");
  }
}

await main();
