import assert from "node:assert/strict";
import test from "node:test";
import { setImmediate as settle } from "node:timers/promises";
import { createCaptureUi } from "../internal/httpapi/web/capture-ui.js";

test("the capture badge follows passive health reads and discards late observations", async (t) => {
  const expected = {
    buildId: "build", runtimeRevision: "revision", focusPolicyRevision: "policy",
    captureSurfacePolicy: { schema: "aku.surface-policy.v1", fingerprint: "a".repeat(64) },
  };
  const actual = { ...expected, extensionVersion: "1", receivedAt: "2026-12-03T10:00:00Z" };
  const state = { bootstrap: { collectionRuntime: { effective: "browser" }, settings: { activeSources: ["x"] } } };
  const badge = {};
  const reload = { classList: { toggle() {} } };
  const noop = () => {};
  const messages = [];
  const originalWindow = globalThis.window;
  globalThis.window = { postMessage: (message) => messages.push(message.type) };
  t.after(() => { if (originalWindow === undefined) delete globalThis.window; else globalThis.window = originalWindow; });
  let read;
  const ui = createCaptureUi({
    state, $: (id) => ({ "#bridge-status": badge, "#bridge-reload": reload })[id],
    setPill: (_, label, tone) => Object.assign(badge, { label, tone }),
    api: (path) => { assert.equal(path, "/api/bridge/health"); return read(); },
    bridgeSourceReadiness: () => [{ source: "x", ready: true }], refreshCaptureJournal: noop,
    syncRunButtons: noop, renderSourceSettingsValues: noop, updateOnboardingSummary: noop,
  });
  const sample = (phase, ageMs) => ({
    expected, actual, compatible: true, state: phase === "stale" ? "reconnecting" : "ready",
    connection: { phase, ageMs },
  });
  async function observe(bridge) {
    read = async () => ({ bridge });
    ui.pingBridge();
    await settle();
  }
  await observe({ connection: { phase: "waiting_for_heartbeat" } });
  assert.match(badge.label, /Waiting for first heartbeat/);
  await observe({ connection: { phase: "bootstrap_accepted" } });
  assert.match(badge.label, /Bootstrap accepted/);
  await observe(sample("fresh", 120000));
  assert.match(badge.label, /ready · Heartbeat · 2m 0s ago/);
  assert.equal(badge.tone, "ok");
  await observe(sample("stale", 121000));
  assert.match(badge.label, /reconnecting · Heartbeat overdue · 2m 1s ago/);
  assert.equal(badge.tone, "warning");
  read = async () => { throw Error("offline"); };
  ui.pingBridge();
  await settle();
  assert.match(badge.label, /Health check unavailable/);
  assert.match(badge.title, /10:00:00Z/);
  await observe({ ...sample("stale", 123000), state: "incompatible", compatible: false, reasons: ["protocol mismatch"] });
  assert.match(badge.label, /incompatible · protocol mismatch · Heartbeat overdue/);
  assert.equal(badge.tone, "danger");
  let complete;
  read = () => new Promise((resolve) => { complete = resolve; });
  ui.pingBridge();
  ui.renderBridge(sample("fresh", 0), true);
  complete({ bridge: sample("stale", 125000) });
  await settle();
  assert.match(badge.label, /ready · Heartbeat · 0s ago/);
  assert.ok(messages.every((type) => type === "AKU_BROWSER_BRIDGE_PING"));
});
