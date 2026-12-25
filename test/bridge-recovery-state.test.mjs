import { bridgeNotice, renderBridgeNotice } from "../internal/httpapi/web/bridge-recovery-state.js";
import { readFrontendAppSource } from "./fixtures/frontend-source.mjs";
import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import vm from "node:vm";
import { bridgeRecoveryState, bridgeReloadVerified, bridgeCaptureBusy, bridgeHeartbeatLabel } from "../internal/httpapi/web/bridge-recovery-state.js";

const identity = { runtimeRevision: "source-adapters-v116", buildId: "aku-bridge-0.9.2-source-adapters-v116", focusPolicyRevision: "quiet-containment-only-v2", captureSurfacePolicy: { schema: "aku.surface-policy.v1", fingerprint: "a".repeat(64) } };
const healthy = () => ({ state: "ready", compatible: true, expected: { ...identity }, actual: { ...identity, extensionVersion: "0.9.2" } });
const drifted = () => ({ ...healthy(), state: "degraded", actual: { ...identity, runtimeRevision: "source-adapters-v108", buildId: "aku-bridge-0.9.2-source-adapters-v108" } });
const source = readFrontendAppSource();
const render = source.slice(source.indexOf("function renderBridge("), source.indexOf("function configureBackgroundBridge("));
const reload = source.slice(source.indexOf("async function reloadIncompatibleBridge("), source.indexOf("async function refreshReasoningProviderReadiness("));

function fixture(health = healthy(), action = {}) {
  const elements = new Map();
  const element = (id) => {
    if (!elements.has(id)) {
      const classes = new Set();
      elements.set(id, { textContent: "", title: "", classList: { toggle: (key, value) => value ? classes.add(key) : classes.delete(key), remove: (key) => classes.delete(key), contains: (key) => classes.has(key) } });
    }
    return elements.get(id);
  };
  const requests = [];
  const uiTimers = [];
  const state = { bootstrap: { deployment: { mode: "development" }, settings: { activeSources: ["x"] } } };
  const context = { state, bridgeRecoveryState, bridgeReloadVerified, bridgeCaptureBusy, bridgeHeartbeatLabel, renderBridgeNotice, $: element,
    bridgeSourceReadiness: () => [{ source: "x", ready: true }],
    setPill: (id, text, tone) => { element(id).textContent = text; element(id).tone = tone; },
    configureBackgroundBridge() {}, renderBrowserConnection() {}, syncRunButtons() {}, renderSourceSettingsValues() {}, updateOnboardingSummary() {}, schedulePassiveMediaEnrichment() {},
    bridgeApi: async (url, options) => { requests.push({ url, options }); return { action: options ? { id: "test-action" } : action }; },
    api: async () => ({ bridge: health }), setTimeout: (callback) => callback(),
    window: { setTimeout(callback) { uiTimers.push(callback); } }, Date, Math, Error,
  };
  vm.createContext(context);
  vm.runInContext(render + reload, context);
  return { context, state, requests, element, flushUI: () => uiTimers.splice(0).forEach((callback) => callback()), render: (bridge) => context.renderBridge(bridge), reload: () => context.reloadIncompatibleBridge() };
}

test("compatible degraded identity drift is visible with contextual development reload", () => {
  const app = fixture(); app.render(drifted());
  assert.equal(app.element("#bridge-reload").classList.contains("hidden"), false);
  assert.match(app.element("#bridge-status").textContent, /revision mismatch.*v108.*v116/);
  assert.equal(app.element("#bridge-status").tone, "warning");
  assert.match(app.element("#bridge-status").title, /Loaded build:.*v108; expected build:.*v116/);
  assert.equal(app.requests.length, 0, "Rendering must never reload automatically");
});

test("focus mismatch permits recovery, exact parity hides it, missing identity stays unknown", () => {
  const app = fixture();
  app.render({ ...healthy(), state: "incompatible", compatible: false, reasons: ["bridge focus policy revision mismatch"], actual: { ...identity, focusPolicyRevision: "old" } });
  assert.equal(app.element("#bridge-reload").classList.contains("hidden"), false);
  app.render(healthy());
  assert.equal(app.element("#bridge-reload").classList.contains("hidden"), true);
  assert.match(app.element("#bridge-status").textContent, /ready/);
  app.render({ ...healthy(), actual: null });
  assert.equal(app.element("#bridge-reload").classList.contains("hidden"), true);
  assert.match(app.element("#bridge-status").textContent, /identity unverified/);
  assert.equal(bridgeRecoveryState(drifted(), false).showReload, false);
});

const completed = () => ({ status: "completed", heartbeatObservedAt: "2026-09-20T00:00:00Z", expectedBuildId: identity.buildId, observedBuildId: identity.buildId, expectedSurfacePolicy: identity.captureSurfacePolicy.fingerprint, observedSurfacePolicy: identity.captureSurfacePolicy.fingerprint });

test("same build with missing or stale imported policy exposes reload and cannot claim success", () => {
  for (const policy of [undefined, { ...identity.captureSurfacePolicy, fingerprint: "b".repeat(64) }]) {
    const health = { ...healthy(), actual: { ...identity, captureSurfacePolicy: policy }, compatible: false, state: "incompatible" };
    const app = fixture();
    app.render(health);
    assert.equal(app.element("#bridge-reload").classList.contains("hidden"), false);
    assert.match(app.element("#bridge-status").textContent, /capture policy mismatch/);
    assert.equal(bridgeReloadVerified(health, completed()), false);
  }
  assert.equal(bridgeReloadVerified(healthy(), { ...completed(), observedSurfacePolicy: "b".repeat(64) }), false);
});
test("only a newer fresh matching heartbeat resolves a fenced startup notice", () => {
  const app = fixture();
  const first = healthy();
  first.actual.receivedAt = "2026-12-25T01:00:00Z";
  first.connection = { phase: "fresh" };
  app.element("#sidecar-status").textContent = "AkuSidecar offline";
  app.element("#provider-notice").textContent = "Other failure";
  app.state.bridgeNotice = bridgeNotice({ operation: "ping", code: "reload_fenced" }, first);
  app.render(first);
  const next = structuredClone(first);
  next.actual.receivedAt = "2026-12-25T01:00:01Z";
  app.render({ ...next, connection: { phase: "stale" } });
  app.render({ ...next, compatible: false });
  app.render({ ...next, actual: { ...next.actual, buildId: "wrong" } });
  assert.ok(app.state.bridgeNotice);
  app.context.renderBridge(next, true);
  assert.equal(app.state.bridgeNotice, null);
  assert.equal(app.element("#bridge-notice").classList.contains("hidden"), true);
  assert.equal(app.element("#sidecar-status").textContent, "AkuSidecar offline");
  assert.equal(app.element("#provider-notice").textContent, "Other failure");
});

test("failed reload stays distinct from healthy connection until a verified retry", async () => {
  const app = fixture(healthy(), completed());
  assert.equal(bridgeNotice({ operation: "ping", message: "other failure" }), null);
  app.state.bridgeNotice = bridgeNotice({ operation: "reload_self", message: "cleanup pending" });
  app.render({ ...healthy(), connection: { phase: "fresh" } });
  assert.match(app.element("#bridge-notice-text").textContent, /cleanup pending.*healthy/);
  await app.reload();
  assert.equal(app.state.bridgeNotice, null);
});

test("passive status clears a failure only after a newer verified API reload with fresh matching health", () => {
  const app = fixture();
  const notice = bridgeNotice({ operation: "reload_self", message: "blocked" });
  app.state.bridgeNotice = notice;
  const date = delta => new Date(notice.shownAt + delta).toISOString();
  const next = healthy();
  next.connection = { phase: "fresh" };
  next.actual.receivedAt = date(2000);
  for (const receipt of [undefined, "invalid", date(-1), date(0), date(3000)]) {
    app.context.renderBridge({ ...next, lastVerifiedReloadRequestAt: receipt }, true);
    assert.equal(app.state.bridgeNotice, notice);
  }
  next.lastVerifiedReloadRequestAt = date(1000);
  for (const change of [{ compatible: false }, { connection: { phase: "stale" } }, { actual: { ...next.actual, buildId: "old" } }]) {
    app.context.renderBridge({ ...next, ...change }, true);
    assert.equal(app.state.bridgeNotice, notice);
  }
  app.context.renderBridge(next, true);
  assert.equal(app.state.bridgeNotice, null);
  assert.equal(app.element("#bridge-notice").classList.contains("hidden"), true);
  assert.equal(app.requests.length, 0);
});

test("reload succeeds only after expected heartbeat and exact compatible identity readback", async () => {
  const app = fixture(healthy(), completed()); app.render(drifted()); await app.reload();
  assert.equal(app.element("#bridge-reload").textContent, "AkuBridge reloaded");
  assert.equal(app.element("#bridge-reload").classList.contains("hidden"), true);
  assert.equal(app.requests.filter((request) => request.options?.method === "POST").length, 1);
});

test("failed heartbeat or parity readback keeps recovery visible", async () => {
  for (const [health, action] of [[drifted(), completed()], [healthy(), { ...completed(), heartbeatObservedAt: null }], [healthy(), { status: "failed", message: "heartbeat timed out" }]]) {
    const app = fixture(health, action); app.render(drifted()); await app.reload();
    assert.equal(app.element("#bridge-reload").textContent, "Reload failed");
    assert.equal(app.element("#bridge-reload").classList.contains("hidden"), false);
    assert.match(app.element("#bridge-reload").title, /heartbeat|expected compatible/);
  }
});

test("active claimed capture blocks reload without blocking recovery of queued work", async () => {
  const app = fixture(); app.state.session = { runs: [{ status: "waiting_for_bridge", bridgeCommandStatus: "claimed" }] };
  app.render(drifted()); await app.reload();
  assert.equal(app.element("#bridge-reload").disabled, true);
  assert.equal(app.requests.length, 0);
  assert.match(app.element("#bridge-reload").title, /active capture/);
  app.state.session.runs[0].bridgeCommandStatus = "queued";
  app.flushUI();
  app.render(drifted());
  assert.equal(app.element("#bridge-reload").disabled, false);
});
