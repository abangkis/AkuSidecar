import assert from "node:assert/strict";
import test from "node:test";
import { createInstagramRecoveryStatus } from "../internal/httpapi/web/instagram-recovery-status.js";
import { createPlaybackRecoveryQueue } from "../internal/httpapi/web/playback-recovery-queue.js";

function fixture(t) {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const previous = globalThis.document;
  t.after(() => { globalThis.document = previous; });
  const bars = [];
  globalThis.document = {
    querySelectorAll: () => bars,
    createElement: () => Object.assign(new EventTarget(), {
      dataset: {}, setAttribute() {}, append(label, retry) { Object.assign(this, { label, retry }); },
    }),
  };
  const status = createInstagramRecoveryStatus();
  const key = "ig:0", url = "old";
  function bind(k = key, u = url, retry = () => {}) {
    status.bind({ append: bar => bars.push(bar) }, k, u, retry);
    return bars.at(-1);
  }
  const phase = (name, delay) => status.set(key, url, name, delay);
  return { status, key, url, bind, phase };
}

test("the two-minute deadline survives redraw and dispatch without starting a second timer", t => {
  const { bind, phase, status, key } = fixture(t);
  const other = bind("ig:1");
  const card = bind();
  phase("waiting");
  assert.equal(card.label.textContent, "Waiting for collection");
  assert.equal(other.hidden, true);
  assert.equal(bind(key, "different").hidden, true);
  t.mock.timers.tick(119999);
  phase("refreshing");
  const redrawn = bind();
  assert.equal(redrawn.label.textContent, "Refreshing video…");
  t.mock.timers.tick(1);
  assert.match(redrawn.label.textContent, /Autoplay timed out.*Select Play/);
  assert.equal(redrawn.retry.hidden, true);
  const replacement = bind(key, "new");
  status.set(key, "new", "ready");
  assert.equal(redrawn.hidden, true);
  assert.equal(replacement.label.textContent, "Ready to play");
  status.clear(key);
  assert.equal(replacement.hidden, true);
});

test("expiry while waiting persists through dispatch and failure clears the timeout copy", t => {
  const { bind, phase } = fixture(t);
  const card = bind();
  phase("waiting");
  t.mock.timers.tick(120001);
  assert.match(card.label.textContent, /Autoplay timed out/);
  phase("refreshing");
  assert.match(card.label.textContent, /Select Play/);
  phase("failed");
  assert.equal(card.retry.hidden, false);
  assert.equal(card.label.textContent, "Video refresh failed.");
});

test("only explicit Retry repeats a failed URL and both attempts count toward the card limit", async t => {
  const { bind, phase } = fixture(t);
  let jobs = 0, now = 0;
  const queue = createPlaybackRecoveryQueue({ isReady: () => true, resolveEntry: r => r,
    recover: async () => { jobs++; return false; }, now: () => now });
  const request = { id: "ig", source: "instagram", playbackUrl: "old", onPhase: phase };
  const retry = () => queue.enqueue({ ...request, retry: true });
  const card = bind("ig:0", "old", retry);
  assert.equal(queue.enqueue(request), true);
  assert.equal(retry(), false);
  await queue.drain();
  assert.equal(queue.enqueue({ ...request, onPhase: undefined }), false);
  card.retry.dispatchEvent(new Event("click"));
  card.retry.dispatchEvent(new Event("click"));
  await queue.drain();
  assert.equal(jobs, 2);
  assert.equal(retry(), false);
  assert.match(card.label.textContent, /limit/);
  assert.equal(card.retry.hidden, true);
  now = 600000;
  t.mock.timers.tick(now);
  assert.equal(card.retry.hidden, false);
  assert.equal(retry(), true);
});

test("obsolete evidence clears queued state and rejected recoveries signal failure", async () => {
  const phases = [];
  const queue = createPlaybackRecoveryQueue({ isReady: () => true, resolveEntry: r => r.id === "old" ? null : r,
    recover: async () => { throw Error("unavailable"); } });
  for (const id of ["old", "new"]) {
    queue.enqueue({ id, source: "instagram", playbackUrl: "test", onPhase: p => phases.push(p) });
  }
  await assert.rejects(queue.drain(), /unavailable/);
  assert.deepEqual(phases, ["waiting", "waiting", "removed", "refreshing", "failed"]);
});

test("a successful job with stale Timeline data still permits explicit Retry", async () => {
  const queue = createPlaybackRecoveryQueue({ isReady: () => true, resolveEntry: r => r, recover: async () => true });
  const request = { id: "ig", source: "instagram", playbackUrl: "old", onRecovered: () => false };
  queue.enqueue(request);
  await queue.drain();
  assert.equal(queue.enqueue(request), false);
  assert.equal(queue.enqueue({ ...request, retry: true }), true);
});
