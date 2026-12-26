import test from "node:test";
import assert from "node:assert/strict";
import { instagramExpiryHint, observeInstagramPlayback, instagramPlaybackEvents } from "../internal/httpapi/web/instagram-playback-diagnostics.js";
import { createDiagnosticsUi } from "../internal/httpapi/web/diagnostics-ui.js";
import { createTimelineMedia } from "../internal/httpapi/web/timeline-media.js";

function videoFixture() {
  return Object.assign(new EventTarget(), {
    src: "https://cdn.example/private.mp4?token=secret",
    readyState: 0, networkState: 2, played: { length: 0 },
  });
}

test("media progress requires a played range and later errors retain the recovery context", () => {
  const video = videoFixture();
  const reject = observeInstagramPlayback(video, { reason: "playback_error", outcome: "recovered" });
  const fire = type => video.dispatchEvent(new Event(type));
  fire("playing");
  fire("timeupdate");
  assert.equal(instagramPlaybackEvents().at(-1).progressed, false);
  video.played = { length: 1, start: () => 0, end: () => 0.2 };
  fire("timeupdate");
  fire("timeupdate");
  video.error = { code: 3, message: "secret" };
  fire("error");
  reject(new Error("secret"));
  const events = instagramPlaybackEvents();
  assert.deepEqual(events.map(e => e.phase), ["attempt", "playing", "progress", "error"]);
  assert.ok(events.every(e => e.afterRecovery && e.attempt === events[0].attempt));
  assert.equal(events.at(-1).mediaError, "decode");
  assert.equal(events.at(-1).progressed, true);
  assert.doesNotMatch(JSON.stringify(events), /private|secret|https/);
});

test("only current video requests with exposed HTTP status are reported", t => {
  const video = videoFixture();
  const entries = [
    { initiatorType: "video", startTime: -1, responseStatus: 200 },
    { initiatorType: "fetch", startTime: Infinity, responseStatus: 404 },
    { initiatorType: "video", startTime: Infinity, responseStatus: 0 },
  ];
  t.mock.method(performance, "getEntriesByName", () => entries);
  observeInstagramPlayback(video)({ name: "secret" });
  assert.equal(instagramPlaybackEvents().at(-1).rejection, "other");
  assert.equal(instagramPlaybackEvents().at(-1).httpStatus, undefined);
  entries.at(-1).responseStatus = 403;
  observeInstagramPlayback(video)({ name: "NotAllowedError" });
  assert.equal(instagramPlaybackEvents().at(-1).httpStatus, 403);
  assert.equal(instagramPlaybackEvents().at(-1).afterRecovery, false);
});

test("Timeline records Instagram errors before replacing the player and ignores other sources", t => {
  const { window, document, HTMLVideoElement } = globalThis;
  t.after(() => { Object.assign(globalThis, { window, document, HTMLVideoElement }); });
  globalThis.window = {};
  globalThis.HTMLVideoElement = EventTarget;
  let video;
  globalThis.document = { createElement: tag => {
    const element = { setAttribute() {}, append() {} };
    if (tag !== "video") return element;
    video = Object.assign(videoFixture(), element, {
      isConnected: true, play() {}, pause() {}, removeAttribute() {}, replaceWith() {},
    });
    return video;
  } };
  const renderer = createTimelineMedia({ sourceLabel: s => s, sourceDescriptor: () => ({}) });
  const shell = { querySelector: name => name === ".source-layout-media-item" ? { replaceWith() {} } : null };
  const before = instagramPlaybackEvents().length;
  for (const source of ["x", "instagram"]) {
    renderer.activateInlineVideo(shell, {
      source, playbackUrl: "https://example.com/secret.mp4",
      entry: { evidence: { mediaRecovery: { reason: "playback_error", outcome: "recovered" } } },
    });
    video.error = { code: 2 };
    video.dispatchEvent(new Event("error"));
  }
  const added = instagramPlaybackEvents().slice(before);
  assert.deepEqual(added.map(row => row.phase), ["attempt", "error"]);
  assert.equal(added[1].mediaError, "network");
  assert.equal(added[1].afterRecovery, true);
});

test("diagnostics export includes bounded, time-filtered playback records without URLs", async t => {
  for (let i = 0; i < 140; i++) observeInstagramPlayback(videoFixture());
  assert.equal(instagramPlaybackEvents().length, 128);
  assert.deepEqual(instagramPlaybackEvents("2999-01-01"), []);
  assert.deepEqual(instagramPlaybackEvents("", "2000-01-01"), []);
  const { window, document } = globalThis;
  t.after(() => { globalThis.window = window; globalThis.document = document; });
  let exported;
  globalThis.window = { URL: { createObjectURL(blob) { exported = blob; }, revokeObjectURL() {} } };
  globalThis.document = { createElement: () => ({ click() {}, remove() {} }), body: { appendChild() {} } };
  const ui = createDiagnosticsUi({ $: () => ({}), api: async () => new Blob(['{"piiRedacted":true}']) });
  await ui.exportDiagnostics();
  const report = JSON.parse(await exported.text());
  assert.equal(report.piiRedacted, true);
  assert.equal(report.instagramPlayback.length, 128);
  assert.doesNotMatch(JSON.stringify(report), /private|secret|https/);
});

test("expiry hint accepts only an unambiguous hexadecimal timestamp at or before Play", () => {
  const url = "https://s.cdninstagram.com/clip.mp4?";
  const now = 0x7000000a * 1000;
  assert.equal(instagramExpiryHint(url + "oe=7000000A", now), true);
  assert.equal(instagramExpiryHint(url + "oe=7000000a", now - 1), false);
  for (const query of ["", "oe=", "oe=00000000", "oe=7000000Z", "oe=123", "oe=70000000&oe=80000000"]) {
    assert.equal(instagramExpiryHint(url + query, now), false);
  }
  assert.equal(instagramExpiryHint("bad url", now), false);
});

function playbackFixture(t, rejectPlay = false) {
  const { window, document, HTMLVideoElement } = globalThis;
  t.after(() => Object.assign(globalThis, { window, document, HTMLVideoElement }));
  globalThis.window = {};
  globalThis.HTMLVideoElement = EventTarget;
  let current;
  const plays = [], assignments = [], queued = [], notices = [];
  Object.assign(globalThis.window, { innerHeight: 720, innerWidth: 1280 });
  function element(tag) {
    const el = Object.assign(new EventTarget(), {
      tagName: tag.toUpperCase(), dataset: {}, setAttribute() {},
      append(child) { if (this.className === "source-layout-video-shell" && child.className !== "instagram-recovery") current = child; },
      querySelector(selector) { return shell.querySelector(selector); },
      getBoundingClientRect() { return { width: 300, height: 200, left: 0, top: 0, bottom: 200, right: 300 }; },
      replaceWith(next) { this.isConnected = false; current = next; next.isConnected = true; },
    });
    if (tag === "video") {
      Object.assign(el, { readyState: 0, networkState: 0, pause() {}, removeAttribute() {},
        play() {
          plays.push(this);
          if (rejectPlay) return Promise.reject(new DOMException("blocked", "NotAllowedError"));
        }, played: { length: 0 } });
      Object.defineProperty(el, "src", { set(value) { assignments.push(value); } });
    }
    return el;
  }
  globalThis.document = { createElement: element, querySelectorAll: () => [current] };
  const shell = { querySelector: selector => selector.startsWith("video")
    ? current?.tagName === "VIDEO" ? current : null : current };
  const recovery = { enqueue: r => { queued.push(r); return true; }, drain: async () => {} };
  const state = {};
  const ui = createTimelineMedia({
    state, recordUIActivity() {}, sourceLabel: s => s, safeSourceUrl: x => x, safePlaybackUrl: x => x,
    configureNativePostLink: (a, url) => { a.href = url; },
    sourceDescriptor: () => ({ playbackRecoveryCapability: "native_post_recapture" }),
    getPlaybackRecovery: () => recovery, showNotice: s => notices.push(s),
  });
  const nativePostUrl = "https://www.instagram.com/p/fixture/";
  const entry = { id: "ig", item: { sourceUrl: nativePostUrl }, evidence: {} };
  const play = playbackUrl => {
    current = element("button");
    ui.activateInlineVideo(shell, { source: "instagram", entry, nativePostUrl, playbackUrl });
  };
  const expired = "https://s.cdninstagram.com/clip.mp4?oe=50000000&token=secret";
  const fresh = "https://s.cdninstagram.com/new.mp4?oe=ffffffff";
  function render({ id = entry.id, url = fresh, index = 0, outcome = "recovered" } = {}) {
    const updated = { ...entry, id, evidence: { mediaRecovery: { reason: "playback_error", outcome } } };
    ui.buildVideoMedia({ inlinePlaybackUrl: url, mediaIndex: index }, "instagram", nativePostUrl, updated);
    return current;
  }
  return { ui, state, shell, element, plays, assignments, queued, notices, entry, play, expired, fresh, render, nativePostUrl,
    get current() { return current; } };
}

test("Play skips the expired CDN URL, retains the native link and verifies only replacement progress", t => {
  const f = playbackFixture(t);
  const { plays, assignments, queued, notices, entry, play, expired, nativePostUrl } = f;
  play(expired);
  assert.deepEqual(assignments, []);
  assert.equal(plays.length, 0);
  assert.equal(f.current.href, nativePostUrl);
  assert.equal(queued.length, 1);
  assert.equal(queued[0].playbackUrl, expired);
  assert.equal(instagramPlaybackEvents().at(-1).phase, "expired_hint");
  entry.evidence.mediaRecovery = { reason: "playback_error", outcome: "recovered" };
  play("https://s.cdninstagram.com/new.mp4?oe=ffffffff");
  assert.equal(plays.length, 1);
  const video = plays[0];
  video.dispatchEvent(new Event("playing"));
  video.dispatchEvent(new Event("timeupdate"));
  assert.equal(instagramPlaybackEvents().at(-1).recoveryPlayback, "unverified");
  assert.ok(!notices.some(n => n.includes("verified")));
  video.played = { length: 1, start: () => 0, end: () => 0.25 };
  video.dispatchEvent(new Event("timeupdate"));
  video.dispatchEvent(new Event("timeupdate"));
  assert.equal(instagramPlaybackEvents().at(-1).recoveryPlayback, "verified");
  assert.equal(notices.filter(n => n.includes("verified")).length, 1);
  video.error = { code: 4 };
  video.dispatchEvent(new Event("error"));
  assert.equal(f.current.href, nativePostUrl);
  assert.equal(instagramPlaybackEvents().at(-1).recoveryPlayback, "failed");
  assert.equal(queued.length, 2);
  assert.doesNotMatch(JSON.stringify(instagramPlaybackEvents()), /secret|https/);
});

test("one click resumes only the refreshed card and cannot trigger another recovery on error", t => {
  const f = playbackFixture(t);
  f.play(f.expired);
  f.render();
  const { onRecovered, id, playbackUrl } = f.queued[0];
  onRecovered(id, playbackUrl);
  onRecovered(id, playbackUrl);
  assert.deepEqual(f.assignments, [f.fresh]);
  assert.equal(f.plays.length, 1);
  assert.equal(instagramPlaybackEvents().at(-1).automatic, true);
  const video = f.plays[0];
  video.error = { code: 4 };
  video.dispatchEvent(new Event("error"));
  assert.equal(f.current.href, f.nativePostUrl);
  assert.equal(f.queued.length, 1);
});

test("automatic playback respects visibility, current media, replacement and newer clicks", t => {
  const f = playbackFixture(t);
  f.play(f.expired);
  const { onRecovered, id, playbackUrl } = f.queued[0];
  for (const options of [{ id: "other" }, { index: 1 }, { outcome: "unavailable" },
    { url: f.expired }, { url: f.expired + "&changed=1" }]) {
    f.render(options);
    onRecovered(id, playbackUrl);
  }
  f.render();
  document.hidden = true;
  onRecovered(id, playbackUrl);
  document.hidden = false;
  f.current.getBoundingClientRect = () => ({ width: 120, height: 100, top: 780, bottom: 880 });
  onRecovered(id, playbackUrl);
  assert.equal(f.plays.length, 0);
  f.play("https://s.cdninstagram.com/other.mp4");
  f.render();
  onRecovered(id, playbackUrl);
  assert.equal(f.plays.length, 1);
});

for (const elapsed of [119000, 121000]) {
  test("one click measures the resume deadline from Play at " + elapsed + "ms", t => {
    let now = 0;
    t.mock.method(performance, "now", () => now);
    const f = playbackFixture(t);
    f.play(f.fresh);
    now = 30000;
    f.plays[0].error = { code: 2 };
    f.plays[0].dispatchEvent(new Event("error"));
    now = elapsed;
    f.render({ url: f.fresh + "&new=1" });
    f.queued[0].onRecovered("ig", f.fresh);
    assert.equal(f.plays.length, elapsed < 120000 ? 2 : 1);
  });
}

test("decoder failures try only one alternative, then retain the native link", t => {
  const f = playbackFixture(t);
  f.ui.buildVideoMedia({ inlinePlaybackUrl: f.fresh, alternative: { playbackUrl: f.fresh + "&alternate" } },
    "instagram", f.nativePostUrl, f.entry);
  f.current.dispatchEvent(new Event("click"));
  for (let i = 0; i < 2; i++) {
    f.plays[i].error = { code: 4 };
    f.plays[i].dispatchEvent(new Event("error"));
  }
  assert.deepEqual(f.assignments, [f.fresh, f.fresh + "&alternate"]);
  assert.equal(f.current.href, f.nativePostUrl);
  assert.deepEqual(f.queued, []);
});

test("a paused or superseded player cannot trigger recovery on a late error", t => {
  const f = playbackFixture(t);
  f.play(f.fresh);
  f.plays[0].dispatchEvent(new Event("pause"));
  f.plays[0].error = { code: 2 };
  f.plays[0].dispatchEvent(new Event("error"));
  f.play(f.fresh);
  f.play(f.fresh + "&second=1");
  f.plays[1].error = { code: 3 };
  f.plays[1].dispatchEvent(new Event("error"));
  assert.deepEqual(f.queued, []);
});

test("targeted resume follows B across reorder, rejects A and respects autoplay Never", t => {
  const f = playbackFixture(t);
  const target = { assetRef: "B", generation: 1, candidateRef: "old" };
  const updated = { ...target, generation: 2, candidateRef: "new" };
  f.ui.buildVideoMedia({ inlinePlaybackUrl: f.expired, stale: true, target, mediaIndex: 1 }, "instagram", f.nativePostUrl, f.entry);
  assert.deepEqual(f.assignments, []);
  f.current.dispatchEvent(new Event("click"));
  assert.deepEqual(f.queued[0].target, target);
  const resume = () => f.queued[0].onRecovered("ig", f.expired);
  f.state.timelineItems = [{ id: "ig", evidence: { media: [{ videoIdentity: { version:1, recoveryVersion:1, ...updated }, playbackUrl: f.fresh, playbackMode:"inline", kind:"video" }] } }];
  f.ui.buildVideoMedia({ inlinePlaybackUrl: f.fresh, target: { ...updated, assetRef: "A" }, mediaIndex: 1 }, "instagram", f.nativePostUrl, f.entry);
  resume();
  assert.deepEqual(f.assignments, []);
  f.ui.buildVideoMedia({ inlinePlaybackUrl: f.fresh, target: updated, mediaIndex: 0 }, "instagram", f.nativePostUrl, f.entry);
  f.state.bootstrap = { settings: { autoplay: "never" } };
  resume();
  assert.deepEqual(f.assignments, []);
  f.state.bootstrap = {};
  resume();
  assert.deepEqual(f.assignments, [f.fresh]);
});

test("autoplay rejection leaves the video controls available without retrying", async t => {
  const f = playbackFixture(t, true);
  f.play(f.expired);
  f.render();
  f.queued[0].onRecovered("ig", f.expired);
  await Promise.resolve();
  assert.equal(f.current.controls, true);
  assert.equal(f.queued.length, 1);
  assert.match(f.notices.at(-1), /Select Play/);
  assert.equal(instagramPlaybackEvents().at(-1).rejection, "NotAllowedError");
});

test("Play rechecks expiry and chooses a current same-generation sibling variant before recovery", t => {
  const f=playbackFixture(t);
  let now=0x70000000*1000-1;
  t.mock.method(Date,"now",()=>now);
  const url="https://s.cdninstagram.com/clip.mp4?oe=70000000";
  const target={assetRef:"B",generation:1,candidateRef:"first"};
  const make=(playbackUrl,changes)=>({kind:"video",playbackMode:"inline",playbackUrl,
    videoIdentity:{version:1,recoveryVersion:1,strength:"native",role:"primary",...target,...changes}});
  const media=[make(url,{}),make(f.fresh+"&other",{assetRef:"A",candidateRef:"other"}),make(f.fresh,{candidateRef:"later"})];
  f.state.timelineItems=[{id:f.entry.id,evidence:{media}}];
  f.ui.buildVideoMedia({inlinePlaybackUrl:url,target},"instagram",f.nativePostUrl,f.entry);
  assert.deepEqual(f.assignments,[]);
  now++;
  f.current.dispatchEvent(new Event("click"));
  assert.deepEqual(f.assignments,[f.fresh]);
  assert.equal(f.queued.length,0);
});
test("an obsolete card never plays a replaced generation",t=>{
  const f=playbackFixture(t);
  const target={assetRef:"B",generation:1,candidateRef:"old"};
  f.state.timelineItems=[{id:"ig",evidence:{media:[{videoIdentity:{version:1,recoveryVersion:1,...target,generation:2}}]}}];
  f.ui.buildVideoMedia({inlinePlaybackUrl:f.fresh,target},"instagram",f.nativePostUrl,f.entry);
  f.current.dispatchEvent(new Event("click"));
  assert.deepEqual(f.assignments,[]);
  assert.equal(f.queued.length,0);
});

for (const result of ["empty","missing card","expired","unchanged","wrong candidate","wrong generation"]) {
  test("a refreshed job cannot resume a "+result+" result", t=>{
    const f=playbackFixture(t);
    const target={assetRef:"B",generation:1,candidateRef:"old"};
    f.ui.buildVideoMedia({inlinePlaybackUrl:f.expired,stale:true,target,mediaIndex:1},"instagram",f.nativePostUrl,f.entry);
    f.current.dispatchEvent(new Event("click"));
    const updated={...target,generation:2,candidateRef:"new"};
    const videoIdentity={version:1,recoveryVersion:1,...updated};
    if (result==="wrong generation") videoIdentity.generation=3;
    if (result==="wrong candidate") videoIdentity.candidateRef="different";
    const playbackUrl=result==="expired"?f.expired+"&x=2":result==="unchanged"?f.expired:f.fresh;
    const media=result==="empty"?[]:[{kind:"video",playbackMode:"inline",videoIdentity,playbackUrl}];
    f.state.timelineItems=result==="missing card"?[]:[{id:"ig",evidence:{media}}];
    f.ui.buildVideoMedia({inlinePlaybackUrl:f.fresh,target:updated,mediaIndex:0},"instagram",f.nativePostUrl,f.entry);
    f.queued[0].onRecovered("ig",f.expired);
    assert.deepEqual(f.assignments,[]);
    assert.equal(f.queued.length,1);
  });
}
