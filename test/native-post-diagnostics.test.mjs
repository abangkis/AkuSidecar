import { readFrontendAppSource } from "./fixtures/frontend-source.mjs";
import test from "node:test";
import assert from "node:assert/strict";
import { webDiagnosticsScripts as script } from "./fixtures/web-diagnostics.mjs";
import vm from "node:vm";

const app = readFrontendAppSource();

function load(storage, messages = []) {
  const window = { dispatchEvent() {} };
  vm.runInNewContext(script, {
    window,
    CustomEvent: class { constructor(type) { this.type = type; } },
    sessionStorage: storage,
    console: { info: (label, detail) => messages.push({ label, detail }) },
  });
  return window.akuNativePostDiagnostics;
}

test("reuse diagnostics keep zero timestamps and reject malformed visibility evidence", () => {
  const values = new Map();
  const storage = { getItem: key => values.get(key), setItem: (key, value) => values.set(key, value) };
  const trace = load(storage);
  const id = "broker_" + "b".repeat(32);
  const base = { readerMode: "reuse", waitMs: 3200, content: "ready", firstVisibleMs: 0, firstReadyMs: 3100, observationStop: "ready" };
  trace.record(id, "terminal", base);
  trace.record(id, "terminal", { ...base, firstVisibleMs: 3200, observationStop: "private" });
  const [first, second] = load(storage).read();
  assert.equal(first.firstVisibleMs, 0);
  assert.equal(first.firstReadyMs, 3100);
  assert.equal(first.observationStop, "ready");
  assert.equal(second.firstReadyMs, undefined);
  assert.equal(second.observationStop, undefined);
});

test("native post trace survives a reload and stores only allowlisted fields", () => {
  const values = new Map();
  const storage = {
    getItem: (key) => values.get(key) ?? null,
    setItem: (key, value) => values.set(key, value),
  };
  const requestId = "broker_" + "a".repeat(32);
  load(storage).record(requestId, "relay_error", {
    errorKind: "epoch_mismatch", status: 409, elapsedMs: 12,
    url: "https://www.linkedin.com/posts/private", bridgeToken: "secret-token",
    message: "private error text",
  });
  const messages = [];
  const recovered = load(storage, messages).read();
  assert.equal(recovered.length, 1);
  assert.equal(recovered[0].trace, requestId);
  assert.equal(recovered[0].errorKind, "epoch_mismatch");
  assert.equal(recovered[0].status, 409);
  assert.equal(messages[0].label, "native_post_trace_recovered");
  assert.equal(messages[0].detail.operation, "native_post");
  assert.equal(messages[0].detail.phase, "recovered");
  assert.equal(messages[0].detail.sequence, 1);
  assert.equal(JSON.stringify([...values.values()]).includes("linkedin.com"), false);
  assert.equal(JSON.stringify([...values.values()]).includes("secret-token"), false);
  assert.equal(JSON.stringify([...values.values()]).includes("private error text"), false);
});

test("reload expires old entries and preserves pre-migration records with a failing console", () => {
  const trace = "broker_" + "b".repeat(32);
  const stored = [
    { trace, phase: "click", at: new Date(Date.now() - 86_500_000).toISOString() },
    { trace, phase: "terminal", outcome: "opened", at: new Date().toISOString(), privateText: "discard" },
  ];
  const diagnostics = load({ getItem: () => JSON.stringify(stored) }, { push() { throw Error("sink failed"); } });
  const [entry] = diagnostics.read();
  assert.equal(diagnostics.read().length, 1);
  assert.equal(entry.outcome, "opened");
  assert.equal(entry.trace, trace);
  assert.equal(Object.hasOwn(entry, "privateText"), false);
  assert.doesNotThrow(() => diagnostics.record(trace, "click"));
});

test("reader content metrics retain only bounded, allowlisted observations", () => {
  const values = new Map();
  const diagnostics = load({ getItem: key => values.get(key), setItem: (key, value) => values.set(key, value) });
  const trace = "broker_" + "a".repeat(32);
  const metrics = { source: "linkedin", collection: "idle", readerMode: "window",
    content: "ready", outcome: "ready", waitMs: 4600, elapsedMs: 4800, retryAttempted: true,
    retry: "issued", contentReason: "ready" };
  diagnostics.record(trace, "terminal", { ...metrics, url: "private", text: "discard" });
  diagnostics.record(trace, "terminal", { source: "private", content: "discard", waitMs: -1, collection: "?", readerMode: "?", retry: "private", contentReason: "private" });
  const [good, bad] = diagnostics.read();
  assert.deepEqual({ ...good }, { at: good.at, trace, phase: "terminal", ...metrics });
  assert.deepEqual({ ...bad }, { at: bad.at, trace, phase: "terminal" });
});

test("a pressed native-post link remains traceable if no click follows", () => {
  const values = new Map();
  const storage = {
    getItem: (key) => values.get(key) ?? null,
    setItem: (key, value) => values.set(key, value),
  };
  const diagnostics = load(storage);
  let pointerdown;
  const handler = app.slice(app.indexOf("const nativePointerTraces = new WeakMap();"), app.indexOf("function configureNativePostLink"));
  vm.runInNewContext(handler, {
    state: {}, nativePostWaitReason: () => "", syncNativePostAvailability() {},
    document: { addEventListener: (_name, callback) => { pointerdown = callback; } },
    crypto: { randomUUID: () => "11111111-2222-4333-8444-555555555555" },
    logNativePostTrace: diagnostics.record,
  });
  const link = { dataset: {} };
  pointerdown({ isTrusted: true, button: 0, target: { closest: () => link } });
  assert.equal(load(storage).read().at(-1).trace, "pointer_11111111222243338444555555555555");
  assert.equal(load(storage).read().at(-1).phase, "pointerdown");
});

test("native post trace remains bounded and does not block clicks when storage is denied", () => {
  const values = new Map();
  const storage = {
    getItem: (key) => values.get(key) ?? null,
    setItem: (key, value) => values.set(key, value),
  };
  const diagnostics = load(storage);
  for (let i = 0; i < 70; i++) diagnostics.record(`native_post_${i}_a`, "click");
  assert.equal(load(storage).read().length, 64);
  const denied = {
    getItem: () => { throw new Error("Storage denied"); },
    setItem: () => { throw new Error("Storage denied"); },
  };
  assert.doesNotThrow(() => load(denied).record("broker_" + "b".repeat(32), "click"));
});

test("native post error classification never retains raw error text", () => {
  const diagnostics = load({ getItem: () => null, setItem: () => {} });
  assert.equal(diagnostics.errorKind("AkuBrowser UI must be active."), "ui_not_foreground");
  assert.equal(diagnostics.errorKind("Reader intent expired or UI foreground changed"), "ui_not_foreground");
  assert.equal(diagnostics.errorKind("AkuBrowser restarted; refresh the page."), "epoch_mismatch");
  assert.equal(diagnostics.errorKind("Extension context invalidated."), "extension_unavailable");
  assert.equal(diagnostics.errorKind("https://www.linkedin.com/posts/private"), "other");
});
