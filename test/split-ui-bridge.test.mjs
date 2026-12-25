import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import vm from "node:vm";
import { webDiagnosticsScripts as diagnosticsScript } from "./fixtures/web-diagnostics.mjs";

const script = fs.readFileSync(new URL("../internal/httpapi/split_ui_bridge.js", import.meta.url), "utf8");
const origin = "http://127.0.0.1:11122";

test("relay distinguishes blocked probes from rejected reload requests", async () => {
  const probe = fixture({ ok: false, error: "reload_fenced", message: "wait" });
  await probe.send({ type: "AKU_BROWSER_PROBE_SOURCE_SESSIONS" });
  assert.equal(probe.messages.at(-1).type, "AKU_BROWSER_PASSIVE_PROBE_SKIPPED");
  for (const [type, operation] of [["AKU_BROWSER_BRIDGE_PING", "ping"], ["AKU_BROWSER_BRIDGE_RELOAD_SELF", "reload_self"]]) {
    const f = fixture({ ok: false, error: "reload_fenced", message: "wait" });
    await f.send({ type });
    assert.equal(f.messages.at(-1).operation, operation);
    assert.equal(f.messages.at(-1).code, "reload_fenced");
  }
});

test("capture journal confirmation sends the exact preview to the authenticated capture owner", async () => {
  const journal = { outcome: "archived", capacityBlocked: false, archivedRecords: 120 };
  const f = fixture({ ok: true, result: { journal } });
  const previewToken = "a".repeat(64);
  const message = { type: "AKU_BROWSER_CAPTURE_JOURNAL", requestId: "request", journalOperation: "archive", previewToken };
  await f.send(message, "https://foreign.example");
  assert.equal(f.calls.length, 0);
  await f.send(message);
  const action = f.calls.find(call => call.url === "/api/split-capture/actions");
  assert.deepEqual(JSON.parse(action.options.body), { type: "capture_journal", journalOperation: "archive", previewToken });
  assert.equal(action.options.headers["X-Aku-Split-Epoch"], "current-epoch");
  assert.equal(f.messages.at(-1).type, "AKU_BROWSER_CAPTURE_JOURNAL_RESULT");
  assert.equal(f.messages.at(-1).requestId, message.requestId);
  assert.deepEqual(f.messages.at(-1).journal, journal);
});

test("a passive Browser probe arriving after headless return is skipped, while real actions still fail", async () => {
  for (const type of ["AKU_BROWSER_BRIDGE_PING", "AKU_BROWSER_PROBE_SOURCE_SESSIONS", "AKU_BROWSER_BRIDGE_RELOAD_SELF", "AKU_BROWSER_OPEN_NATIVE_POST"]) {
    const f = fixture({ ok: false, error: "browser_handoff_required", message: "requires browser mode" });
    await f.send({ type: "AKU_BROWSER_READER_BROKER_READY" });
    await f.send({ type, requestId: "broker_" + "a".repeat(32), source: "x", url: "https://x.com/a/status/1" });
    assert.equal(f.messages.at(-1).type,
      type === "AKU_BROWSER_OPEN_NATIVE_POST" ? "AKU_BROWSER_NATIVE_POST_OPEN_FAILED" :
      type === "AKU_BROWSER_BRIDGE_RELOAD_SELF" ? "AKU_BROWSER_BRIDGE_ERROR" : "AKU_BROWSER_PASSIVE_PROBE_SKIPPED");
  }
  const f = fixture({ ok: false, error: "capture_instance_mismatch", message: "wrong owner" });
  await f.send({ type: "AKU_BROWSER_BRIDGE_PING" });
  assert.equal(f.messages.at(-1).type, "AKU_BROWSER_BRIDGE_ERROR", "other failures must remain visible");
});

test("early broker initialization diagnostics survive late diagnostics loading without authority", async () => {
  const f = fixture(undefined, true);
  await f.send({ type: "AKU_BROWSER_READER_BROKER_DIAGNOSTIC", phase: "broker_startup_error", brokerRevision: "listener-first-v1", url: "private-url" });
  f.loadDiagnostics();
  assert.equal(f.read().at(-1).phase, "broker_startup_error");
  assert.equal(f.read().at(-1).brokerRevision, "listener-first-v1");
  assert.equal(f.window.akuReaderBrokerStatus, "pending");
  assert.equal(f.calls.filter(call => call.url === "/api/split-capture/actions").length, 0);
  assert.doesNotMatch(JSON.stringify(f.read()), /private-url/);
  const count = f.read().length;
  await f.send({ type: "AKU_BROWSER_READER_BROKER_DIAGNOSTIC", phase: "broker_startup_error", brokerRevision: "listener-first-v1" }, "https://foreign.example");
  assert.equal(f.read().length, count);
});

test("retired passive probes are quiet, but user actions and unrelated failures stay visible", async () => {
  for (const status of [200, 409]) {
    for (const type of ["AKU_BROWSER_BRIDGE_PING", "AKU_BROWSER_PROBE_SOURCE_SESSIONS", "AKU_BROWSER_BRIDGE_RELOAD_SELF"]) {
      const f = fixture({ ok: false, error: "browser_handoff_required", message: "retired" }, false, { responseStatus: status });
      await f.send({ type });
      assert.equal(f.messages.at(-1).type, type === "AKU_BROWSER_BRIDGE_RELOAD_SELF" ? "AKU_BROWSER_BRIDGE_ERROR" : "AKU_BROWSER_PASSIVE_PROBE_SKIPPED");
    }
  }
});
function fixture(reply = { ok: true, result: {} }, lateDiagnostics = false, options = {}) {
  const calls = [], messages = [], timers = [], traces = [];
  const stored = options.stored ?? new Map();
  const reloads = [];
  const listeners = new Map();
  let now = Date.now();
  const window = { dispatchEvent(event) { listeners.get(event.type)?.(event); }, addEventListener: (event, fn) => { listeners.set(event, fn); }, postMessage: (v, target) => messages.push({ ...v, target }) };
  const context = { Date: class extends Date { static now() { return now; } }, CustomEvent: class { constructor(type, options = {}) { this.type = type; this.detail = options.detail; } }, window, sessionStorage: { getItem: (key) => { if (options.storageDenied) throw new Error("denied"); return stored.get(key) ?? null; }, setItem: (key, value) => stored.set(key, value) }, location: { origin, hash: options.startup ? "#aku-startup=" + "b".repeat(64) : "", href: origin + "/#aku-startup=" + "b".repeat(64), reload: () => { if (options.navigationDenied) throw new Error("denied"); reloads.push(context.location.href); } }, history: { state: null, replaceState: (_state, _title, url) => { if (options.historyDenied) throw new Error("denied"); context.location.href = url; } }, performance: { now: () => Date.now() }, console: { info: (label, detail) => traces.push({ label, detail }) }, setTimeout: (fn) => timers.push(fn), clearTimeout: () => {}, AbortController, fetch: async (url, requestOptions) => {
    calls.push({ url, options: requestOptions });
    const isBootstrap = url === "/api/bootstrap";
    const isCancel = url === "/api/split-capture/reader-broker/cancel";
    return { ok: isBootstrap || isCancel || (options.responseStatus ? options.responseStatus === 200 : reply.ok !== false), status: isBootstrap || isCancel ? 200 : options.responseStatus ?? (reply.ok === false ? 409 : 200), json: async () => isBootstrap
      ? { bridgeToken: "trusted-token", bridgeContractVersion: "aku-browser.bridge.v2", instanceEpoch: "current-epoch" }
      : isCancel ? { cancelled: true } : reply, headers: options.headers };
  } };
  if (!lateDiagnostics) vm.runInNewContext(diagnosticsScript, context);
  vm.runInNewContext(script, context);
  assert.equal(messages.shift().type, "AKU_BROWSER_READER_BROKER_PROBE");
  // Model the independent startup watchdog stripping the launch fragment.
  context.location.href = origin + "/";
  context.location.hash = "";
  return { stored, reloads, loadDiagnostics: () => vm.runInNewContext(diagnosticsScript, context), calls, messages, timers, traces, window, advance: (ms) => { now += ms; }, read: () => window.akuNativePostDiagnostics.read(), send: (data, eventOrigin = origin) => listeners.get("message")({ source: window, origin: eventOrigin, data }) };
}

test("verified response headers release only the correlated native click before content", async () => {
  let complete;
  const body = new Promise(resolve => { complete = resolve; });
  const f = fixture(body, false, { headers: { get: key => key === "X-Aku-Reader-Progress" ? "foreground" : null } });
  const requestId = "broker_" + "b".repeat(32);
  await f.send({ type: "AKU_BROWSER_READER_BROKER_READY" });
  const pending = f.send({ type: "AKU_BROWSER_OPEN_NATIVE_POST", requestId, source: "x", url: "https://x.com/a/status/1" });
  await new Promise(setImmediate);
  assert.equal(f.calls.at(-1).options.headers["X-Aku-Reader-Progress"], "foreground");
  assert.equal(f.messages.at(-1).type, "AKU_BROWSER_NATIVE_POST_FOREGROUND");
  assert.equal(f.messages.at(-1).requestId, requestId);
  complete({ ok: true, result: { readerContent: { state: "ready" } } });
  await pending;
  assert.equal(f.messages.at(-1).type, "AKU_BROWSER_NATIVE_POST_OPENED");
  assert.equal(f.messages.at(-1).readerContent.state, "ready");
});

test("native post fails visibly without broker readiness or trusted-click correlation", async () => {
  const f = fixture();
  const action = { type: "AKU_BROWSER_OPEN_NATIVE_POST", requestId: "broker_" + "a".repeat(32), source: "x", url: "https://x.com/a/status/1" };
  await f.send(action);
  assert.equal(f.calls.filter(call => call.url === "/api/split-capture/reader-broker/cancel").length, 1,
    "an early relay rejection retires the exact helper conversation");
  assert.equal(f.messages.at(-1).type, "AKU_BROWSER_NATIVE_POST_OPEN_FAILED");
  assert.match(f.messages.at(-1).message, /UI reader broker is not ready/);
  await f.send({ type: "AKU_BROWSER_READER_BROKER_READY" }, "https://foreign.example");
  await f.send(action);
  assert.equal(f.calls.filter(call => call.url === "/api/split-capture/actions").length, 0);
  await f.send({ type: "AKU_BROWSER_READER_BROKER_READY" });
  await f.send({ ...action, requestId: "native_post_programmatic" });
  assert.equal(f.calls.filter(call => call.url === "/api/split-capture/actions").length, 0);
  await f.send(action);
  const actionCall=f.calls.find(call=>call.url==="/api/split-capture/actions");
  assert.ok(actionCall);
  assert.equal(JSON.parse(actionCall.options.body).requestId, action.requestId);
  const nativeTraces = f.traces.filter((entry) => entry.label === "native_post_trace");
  assert.deepEqual(nativeTraces.slice(-4).map((entry) => entry.detail.phase), ["relay_received", "relay_bootstrap_done", "relay_request_start", "relay_request_end"]);
  assert.ok(nativeTraces.every((entry) => entry.detail.trace === action.requestId || entry.detail.trace === "invalid"));
  assert.ok(nativeTraces.every((entry) => !Object.hasOwn(entry.detail, "url")));
  assert.equal(f.read().at(-1).phase, "relay_request_end");
  assert.equal(f.calls.filter(call => call.url === "/api/split-capture/reader-broker/cancel").length, 2,
    "invalid helper correlation does not cancel another request");
  const count = f.messages.length;
  f.timers[0]();
  assert.equal(f.messages.length, count, "readiness ends polling");
});

test("native relay preserves bounded reader content observations", async () => {
  const readerContent = { state: "ready", readerMode: "window", attempted: true, waitMs: 4500 };
  const f = fixture({ ok: true, result: { readerContent } });
  await f.send({ type: "AKU_BROWSER_READER_BROKER_READY" });
  await f.send({ type: "AKU_BROWSER_OPEN_NATIVE_POST", requestId: "broker_" + "d".repeat(32),
    source: "x", url: "https://x.com/a/status/1" });
  assert.deepEqual(f.messages.at(-1).readerContent, readerContent);
});

test("direct native reader manual foreground result reaches the page", async () => {
  const message = "The post opened in your Native Reader tab. Switch to that window manually.";
  const requestId = "broker_" + "d".repeat(32);
  const f = fixture({ ok: true, result: {
    source: "x", state: "native_post_opened", url: "https://x.com/a/status/1",
    foreground: "manual_required", message,
  } });
  await f.send({ type: "AKU_BROWSER_READER_BROKER_READY" });
  await f.send({ type: "AKU_BROWSER_OPEN_NATIVE_POST", requestId, source: "x", url: "https://x.com/a/status/1" });
  const result = f.messages.at(-1);
  assert.equal(result.type, "AKU_BROWSER_NATIVE_POST_OPENED");
  assert.equal(result.requestId, requestId);
  assert.equal(result.foreground, "manual_required");
  assert.equal(result.message, message);
});

test("native relay keeps an early rejection category after the request fails", async () => {
  const f = fixture();
  const action = { type: "AKU_BROWSER_OPEN_NATIVE_POST", requestId: "broker_" + "c".repeat(32), source: "linkedin", url: "https://www.linkedin.com/posts/private" };
  await f.send(action);
  assert.equal(f.read().at(-1).phase, "relay_error");
  assert.equal(f.read().at(-1).errorKind, "broker_not_ready");
  assert.equal(JSON.stringify(f.read()).includes("linkedin.com"), false);
});

test("relay cleanup after API dispatch failure uses the exact authenticated click tuple", async () => {
  const f=fixture({ok:false,message:"pipe became busy"},false,{responseStatus:409});
  const requestId="broker_"+"e".repeat(32);
  await f.send({type:"AKU_BROWSER_READER_BROKER_READY"});
  await f.send({type:"AKU_BROWSER_OPEN_NATIVE_POST",requestId,source:"x",url:"https://x.com/a/status/9"});
  const action=f.calls.find(call=>call.url==="/api/split-capture/actions");
  const cancel=f.calls.find(call=>call.url==="/api/split-capture/reader-broker/cancel");
  assert.ok(action,"API action was dispatched before its failure");
  assert.ok(cancel,"dispatch failure retires an unattached helper");
  assert.deepEqual(JSON.parse(cancel.options.body),{requestId,source:"x",url:"https://x.com/a/status/9"});
  assert.equal(cancel.options.headers["X-Aku-Bridge-Token"],"trusted-token");
  assert.equal(cancel.options.headers["X-Aku-Split-Epoch"],"current-epoch");
  assert.equal(f.read().some(entry=>entry.phase==="relay_cancel"&&entry.outcome==="cancelled"),true);
});

test("missing browser broker keeps the page fallback trace without authorizing a native action", async () => {
  const f = fixture();
  const requestId = "native_post_123_a1";
  await f.send({ type: "AKU_BROWSER_READER_BROKER_READY" });
  await f.send({ type: "AKU_BROWSER_OPEN_NATIVE_POST", requestId, source: "linkedin", url: "https://www.linkedin.com/posts/private" });
  assert.equal(f.calls.length, 0);
  assert.equal(f.read().at(-1).trace, requestId);
  assert.equal(f.read().at(-1).errorKind, "broker_click_missing");
});

test("split UI keeps request correlation and sends only typed actions using current bootstrap authority", async () => {
  const f = fixture({ ok: true, result: { source: "x", state: "permission_required", url: "chrome-extension://capture/source-permission.html" } });
  await f.send({ type: "AKU_BROWSER_OPEN_SOURCE", source: "x", requestId: "request-1", token: "untrusted", endpoint: "https://evil.example", script: "bad" });
  assert.equal(f.calls[1].url, "/api/split-capture/actions");
  assert.deepEqual(JSON.parse(f.calls[1].options.body), { type: "open_source", source: "x" });
  assert.equal(f.calls[1].options.headers["X-Aku-Bridge-Token"], "trusted-token");
  assert.equal(f.calls[1].options.headers["X-Aku-Split-Epoch"], "current-epoch");
  assert.equal(f.messages[0].type, "AKU_BROWSER_SOURCE_PERMISSION_REQUIRED");
  assert.equal(f.messages[0].requestId, "request-1");
});

test("split UI rejects foreign messages and unsupported operations without transport", async () => {
  const f = fixture();
  await f.send({ type: "AKU_BROWSER_DISPATCH", runId: "x" }, "https://foreign.example");
  await f.send({ type: "eval", script: "bad" });
  assert.equal(f.calls.length, 0);
});

test("split UI reports explicit correlated release failure", async () => {
  const f = fixture({ ok: false, message: "Capture unavailable" });
  await f.send({ type: "AKU_BROWSER_RELEASE_CAPTURE_SURFACE", leaseId: "lease-1", source: "x" });
  assert.equal(f.messages[0].type, "AKU_BROWSER_CAPTURE_SURFACE_RELEASE_FAILED");
  assert.equal(f.messages[0].leaseId, "lease-1");
  assert.equal(f.messages[0].message, "Capture unavailable");
});


test("broker handshake deadline exposes recovery and late readiness restores availability", async () => {
  const f = fixture();
  assert.equal(f.window.akuReaderBrokerStatus, "pending");
  f.advance(5001);
  f.timers.shift()();
  assert.equal(f.window.akuReaderBrokerStatus, "unavailable");
  assert.equal(f.read().at(-1).phase, "broker_unavailable");
  assert.equal(f.timers.length, 0);
  await f.send({ type: "AKU_BROWSER_READER_BROKER_READY" });
  assert.equal(f.window.akuReaderBrokerStatus, "ready");
  assert.equal(f.read().at(-1).phase, "broker_ready");
  assert.equal(f.calls.length, 0, "availability never authorizes a native action");
});


test("missing startup broker reloads once across documents without replaying native actions", async () => {
  const first = fixture(undefined, false, { startup: true });
  first.advance(5001); first.timers.shift()();
  assert.equal(first.reloads.length, 1);
  assert.equal(first.calls.length, 0);
  assert.equal(first.read().at(-1).phase, "broker_reload_attempt");
  assert.ok(first.reloads[0].endsWith("#aku-startup=" + "b".repeat(64)));
  assert.doesNotMatch(JSON.stringify([...first.stored.values()]), /aku-startup|bbbbbbbb/);
  const second = fixture(undefined, false, { startup: true, stored: first.stored });
  second.advance(5001); second.timers.shift()();
  assert.equal(second.reloads.length, 0);
  assert.equal(second.window.akuReaderBrokerStatus, "unavailable");
  await second.send({ type: "AKU_BROWSER_READER_BROKER_READY" });
  assert.equal(second.window.akuReaderBrokerStatus, "ready");
  assert.equal(second.calls.length, 0);
});

test("startup recovery preserves edits, tolerates denied storage, and ignores ordinary page loads", async () => {
  for (const options of [{ startup: false }, { startup: true, storageDenied: true }, { startup: true, edited: true }, { startup: true, ready: true }]) {
    const f = fixture(undefined, false, options);
    if (options.edited) f.window.dispatchEvent({ type: "input" });
    if (options.ready) await f.send({ type: "AKU_BROWSER_READER_BROKER_READY" });
    f.advance(5001); f.timers.shift()();
    assert.equal(f.reloads.length, 0);
    assert.equal(f.calls.length, 0);
    assert.equal(f.window.akuReaderBrokerStatus, options.ready ? "ready" : "unavailable");
  }
});

test("failed startup navigation keeps manual recovery and the consumed retry marker", () => {
  const f = fixture(undefined, false, { startup: true, navigationDenied: true });
  f.advance(5001); f.timers.shift()();
  assert.equal(f.read().at(-1).phase, "broker_reload_failed");
  assert.equal(f.window.akuReaderBrokerStatus, "unavailable");
  assert.equal(f.stored.get("akuReaderBrokerStartupReload.v1"), "attempted");
});

test("failed fragment restoration does not navigate or permit another retry", () => {
  const f = fixture(undefined, false, { startup: true, historyDenied: true });
  f.advance(5001); f.timers.shift()();
  assert.equal(f.reloads.length, 0);
  assert.equal(f.read().at(-1).phase, "broker_reload_failed");
  assert.equal(f.stored.get("akuReaderBrokerStartupReload.v1"), "attempted");
});
