import { readFrontendAppSource } from "./fixtures/frontend-source.mjs";
import test from "node:test";
import assert from "node:assert/strict";
import vm from "node:vm";
import { readFileSync } from "node:fs";
import { createNativePostRouter } from "../internal/httpapi/web/native-post-routing.js";

test("native post routes by live owner including temporary Browser under headless preference", async () => {
  let runtime = { requested: "browser", effective: "headless", state: "ready" };
  const calls = [];
  const route = createNativePostRouter({ readRuntime: async () => runtime,
    openHeadless: (request) => calls.push(["headless", request]),
    openForeground: (request) => calls.push(["foreground", request]) });
  const request = { source: "x", url: "https://x.com/a/status/1" };
  await route(request);
  runtime = { requested: "headless", effective: "browser", state: "ready", pending: true };
  await route(request);
  runtime = { requested: "headless", effective: "browser", state: "ready", pending: true, nativeReaderOnly: true };
  await route(request);
  assert.deepEqual(calls, [["headless", request], ["foreground", request], ["headless", request]]);
});

test("unknown or starting owners and failed status reads never open a reader", async () => {
  for (const runtime of [null, { effective: "unavailable" }, { effective: "headless", state: "starting" }]) {
    const route = createNativePostRouter({ readRuntime: async () => runtime,
      openHeadless: () => assert.fail("opened"), openForeground: () => assert.fail("opened") });
    await assert.rejects(route({}));
  }
  const route = createNativePostRouter({ readRuntime: async () => { throw new Error("offline"); },
    openHeadless: () => assert.fail("opened"), openForeground: () => assert.fail("opened") });
  await assert.rejects(route({}), /offline/);
});

const app = readFrontendAppSource();
test("live collection lease race does not dispatch a native action", async () => {
  for (const runtime of [{ requested: "headless", effective: "headless", activeLeases: 1 },
    { requested: "headless", effective: "browser", collectionBorrowSource: "facebook" }]) {
    const route = createNativePostRouter({ readRuntime: async () => runtime,
      openHeadless: () => assert.fail("opened"), openForeground: () => assert.fail("opened") });
    await assert.rejects(route({}), /Menunggu koleksi selesai/);
  }
});
function fixture(runtime, delayed = false) {
  const handlers = new Map(), messages = [], calls = [], traces = [], notices = [];
  let releaseRuntime;
  const status = delayed ? new Promise((resolve) => { releaseRuntime = resolve; }) : Promise.resolve({ collectionRuntime: runtime });
  const window = { setTimeout, clearTimeout,
    addEventListener: (name, fn) => handlers.set(name, fn),
    removeEventListener: (name) => handlers.delete(name),
    postMessage: (message) => messages.push(message) };
  const context = { createNativePostRouter, state: { bootstrap: { bridge: { compatible: false } } },
    api: (path) => { calls.push(path); return status; }, window,
    endpoint: "http://127.0.0.1:11122", performance, AbortController,
    NATIVE_POST_OPEN_TIMEOUT_MS: 35000, logNativePostTrace: (_, phase, data) => traces.push({phase, ...data}), showNotice: text => notices.push(text) };
  vm.createContext(context);
  vm.runInContext(app.slice(app.indexOf("const routeNativePost ="), app.indexOf("function setSourceSessionStatus")), context);
  return { context, calls, messages, releaseRuntime, traces, notices,
    open: () => context.openNativePostInReaderWindow("https://x.com/a/status/1", "x", "broker_" + "a".repeat(32)),
    reply: (type, readerContent) => handlers.get("message")({ source: window, origin: context.endpoint,
      data: { type, readerContent, requestId: "broker_" + "a".repeat(32), message: "broker rejected" } }) };
}

test("reader timing distinguishes verified content from foreground alone and an exhausted retry", async () => {
  for (const state of ["ready", "blank", undefined]) {
    const f = fixture({ effective: "browser", state: "ready", available: true, activeLeases: 1 });
    const opened = f.open();
    await new Promise(setImmediate);
    f.reply("AKU_BROWSER_NATIVE_POST_OPENED", state && { state, readerMode: "window", attempted: true, waitMs: 4200 });
    await opened;
    const terminal = f.traces.at(-1);
    assert.equal(f.traces.find(t => t.phase === "runtime_checked").collection, "active");
    assert.equal(terminal.phase, "terminal");
    assert.equal(terminal.content, state ?? "unobserved");
    assert.equal(terminal.outcome, state === "ready" ? "ready" : "opened");
    assert.equal(terminal.collection, "active");
    assert.equal(terminal.source, "x");
    assert.equal(terminal.waitMs, state ? 4200 : undefined);
    assert.equal(f.notices.length, state === "blank" ? 1 : 0);
  }
});

for (const effective of ["headless", "browser"]) {
  test(`${effective}: one click dispatches the URL and completes without preparation-only click`, async () => {
    const f = fixture({ effective, state: "ready", available: true });
    const opened = f.open();
    await new Promise(setImmediate);
    assert.deepEqual(f.calls, ["/api/collection/runtime"]);
    assert.equal(f.messages.length, 1);
    assert.equal(f.messages[0].url, "https://x.com/a/status/1");
    assert.equal(f.messages[0].requestId, "broker_" + "a".repeat(32));
    f.reply("AKU_BROWSER_NATIVE_POST_OPENED");
    await opened;
    assert.equal(f.traces.at(-1).collection, "idle");
  });
}

test("unverified reader evidence is still opened and does not claim a reload", async () => {
  for (const [reason, notice] of [["card_only", /text or media/], ["unmatched_text", /requested post/]]) {
    const f = fixture({ effective: "browser", state: "ready", available: true });
    const opened = f.open();
    await new Promise(setImmediate);
    f.reply("AKU_BROWSER_NATIVE_POST_OPENED", { state: "unverified", reason, retry: "skipped", attempted: false });
    await opened;
    const last = f.traces.at(-1);
    assert.equal(last.outcome, "opened");
    assert.equal(last.contentReason, reason);
    assert.equal(last.retry, "skipped");
    assert.match(f.notices[0], notice);
  }
});

test("hidden reader gets one precise notice, recovered and switched tabs stay quiet", async () => {
  for (const [state, reason, notice] of [["hidden", "minimized", /minimized.*taskbar/],
    ["hidden", "hidden", /tab is hidden/], ["ready", "ready", null], ["left", "left", null]]) {
    const f = fixture({ effective: "browser", state: "ready", available: true });
    const opened = f.open();
    await new Promise(setImmediate);
    f.reply("AKU_BROWSER_NATIVE_POST_OPENED", { state, reason, retry: "none" });
    await opened;
    assert.equal(f.notices.length, notice ? 1 : 0);
    if (notice) assert.match(f.notices[0], notice);
    assert.equal(f.traces.at(-1).outcome, state === "ready" ? "ready" : "opened");
    assert.equal(f.messages.length, 1);
  }
});

test("an early trusted broker failure cancels routing before status arrives", async () => {
  const f = fixture(null, true);
  const opened = f.open();
  f.reply("AKU_BROWSER_NATIVE_POST_OPEN_FAILED");
  await assert.rejects(opened, /broker rejected/);
  f.releaseRuntime({ collectionRuntime: { effective: "headless", state: "ready" } });
  await new Promise(setImmediate);
  assert.equal(f.messages.filter(message => message.type === "AKU_BROWSER_OPEN_NATIVE_POST").length, 0,
    "late status must not replay the failed click");
  assert.equal(f.messages.filter(message => message.type === "AKU_BROWSER_CANCEL_NATIVE_POST_BROKER").length, 1,
    "the failed helper gets exact cleanup without redispatching the native action");
  assert.equal(f.messages[0].requestId, "broker_" + "a".repeat(32));
});

test("a helper failure after API dispatch cancels only its exact broker request", async () => {
  const f = fixture({ effective: "headless", state: "ready" });
  const opened = f.open();
  await new Promise(setImmediate);
  assert.equal(f.messages[0].type, "AKU_BROWSER_OPEN_NATIVE_POST");
  assert.equal(f.messages[0].requestId, "broker_" + "a".repeat(32));
  f.reply("AKU_BROWSER_NATIVE_POST_OPEN_FAILED");
  await assert.rejects(opened, /broker rejected/);
  assert.deepEqual(f.messages.map(message => message.type), [
    "AKU_BROWSER_OPEN_NATIVE_POST", "AKU_BROWSER_CANCEL_NATIVE_POST_BROKER",
  ]);
  assert.deepEqual({ ...f.messages[1] }, {
    type: "AKU_BROWSER_CANCEL_NATIVE_POST_BROKER",
    requestId: "broker_" + "a".repeat(32),
    source: "x",
    url: "https://x.com/a/status/1",
  });
});
