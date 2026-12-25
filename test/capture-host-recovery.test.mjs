import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import vm from "node:vm";

const script = readFileSync(new URL("../internal/httpapi/capture_host_recovery.js", import.meta.url), "utf8");
const host = "http://localhost:11122/split-capture-host#" + "a".repeat(64);
function fixture({ url = host, outcome = "reload_granted", beforeReply, embedded = false } = {}) {
  const events = new Map(), status = { dataset: {}, textContent: "" };
  let check, reloads = 0, requests = 0;
  const location = new URL(url);
  location.reload = () => reloads++;
  const window = { addEventListener: (event, fn) => events.set(event, fn) };
  window.top = embedded ? {} : window;
  vm.runInNewContext(script, {
    window, location, document: { getElementById: () => status }, AbortController, AbortSignal,
    setTimeout(fn, ms) { assert.equal(ms, 2000); check = fn; return 1; },
    clearTimeout() {},
    async fetch(path, options) {
      requests++;
      assert.equal(path, "/api/bridge/split-capture/host-recovery");
      assert.equal(options.headers["X-Aku-Capture-Instance"], "a".repeat(64));
      beforeReply?.({ events, status, location });
      return { ok: outcome !== "rejected", json: async () => ({ outcome }) };
    },
  });
  events.get("load")?.();
  return { check, events, status, counts: () => [requests, reloads] };
}

test("only a loaded capture host without its script requests one self-reload", async () => {
  const first = fixture();
  await first.check();
  assert.deepEqual(first.counts(), [1, 1]);
  const recovered = fixture();
  recovered.status.dataset.akuScriptStarted = "1";
  await recovered.check();
  assert.deepEqual(recovered.counts(), [0, 0]);
  const terminal = fixture({ outcome: "reload_budget_spent" });
  await terminal.check();
  assert.match(terminal.status.textContent, /recovery attempt/);
  assert.deepEqual(terminal.counts(), [1, 0]);
});

test("worker delay and an abandoned document cannot spend the recovery budget", async () => {
  const waiting = fixture();
  waiting.status.dataset.akuScriptStarted = "1";
  waiting.status.dataset.akuConnectResults = "send_failed";
  await waiting.check();
  assert.deepEqual(waiting.counts(), [0, 0]);
  const abandoned = fixture();
  abandoned.events.get("pagehide")();
  await abandoned.check();
  assert.deepEqual(abandoned.counts(), [0, 0]);
});

test("source tabs, child frames and hosts without a generation key are untouched", () => {
  for (const options of [{ url: "https://www.linkedin.com/feed/" }, { url: host.split("#")[0] }, { embedded: true }]) {
    const f = fixture(options);
    assert.equal(f.check, undefined);
    assert.deepEqual(f.counts(), [0, 0]);
  }
});

test("an abandoned host, a late script marker or a rejected request cannot reload", async () => {
  for (const beforeReply of [f => f.events.get("pagehide")(), f => { f.status.dataset.akuScriptStarted = "1"; },
    f => { f.location.hash = "changed"; }]) {
    const f = fixture({ beforeReply });
    await f.check();
    assert.deepEqual(f.counts(), [1, 0]);
  }
  for (const outcome of ["bootstrap_observed", "rejected", "unknown"]) {
    const f = fixture({ outcome });
    await f.check();
    assert.deepEqual(f.counts(), [1, 0]);
  }
});
