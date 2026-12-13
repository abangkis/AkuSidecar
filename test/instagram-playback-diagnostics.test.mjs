import test from "node:test";
import assert from "node:assert/strict";
import { observeInstagramPlayback, instagramPlaybackEvents } from "../internal/httpapi/web/instagram-playback-diagnostics.js";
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
