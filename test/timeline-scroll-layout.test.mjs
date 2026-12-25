import { readFrontendAppSource } from "./fixtures/frontend-source.mjs";
import test from "node:test";
import assert from "node:assert/strict";
import vm from "node:vm";
import { readFileSync } from "node:fs";
import { backToTopHorizontalPosition, createScrollIdleGate } from "../internal/httpapi/web/timeline-scroll-layout.js";

test("back-to-top chooses content gutter, then default, then left without touching layout", () => {
  const options = { anchor: { left: 220, right: 860 }, button: { width: 48, top: 720, bottom: 768 }, viewportWidth: 1200 };
  assert.deepEqual(backToTopHorizontalPosition(options), { left: "890px", right: "auto" });
  const content = { left: 880, right: 960, top: 710, bottom: 780 };
  assert.deepEqual(backToTopHorizontalPosition({ ...options, obstacles: [content] }), { left: "", right: "" });
  const drawer = { left: 1110, right: 1200, top: 710, bottom: 780 };
  assert.deepEqual(backToTopHorizontalPosition({ ...options, obstacles: [content, drawer] }), { left: "142px", right: "auto" });
  assert.deepEqual(backToTopHorizontalPosition({ ...options, anchor: { left: 10, right: 490 }, viewportWidth: 500 }), { left: "", right: "" });
});

test("idle gate coalesces waiters, delays during repeated scrolls, and resumes once", async () => {
  let clock = 0, callback; let delay, schedules = 0, cancels = 0, resumed = 0;
  const gate = createScrollIdleGate({ now: () => clock,
    schedule(fn, ms) { callback = fn; delay = ms; schedules++; return schedules; }, cancel() { cancels++; } });
  await gate.wait();
  gate.noteScroll();
  const a = gate.wait().then(() => resumed++), b = gate.wait().then(() => resumed++);
  clock = 200; gate.noteScroll();
  assert.equal(delay, 350);
  assert.equal(resumed, 0);
  clock = 400; callback();
  assert.equal(delay, 150);
  assert.equal(resumed, 0);
  clock = 550; callback();
  await Promise.all([a, b]);
  assert.equal(resumed, 2);
  assert.ok(cancels >= 2);
});

const app = readFrontendAppSource();
test("scroll shares one geometry snapshot across collision placement and Related Context", () => {
  let reads = 0; let shared;
  const tabs = Array.from({ length: 50 }, (_, id) => ({ dataset: { timelineContentContextId: String(id) },
    closest: selector => selector === ".timeline-content-context-anchor" ? { getBoundingClientRect() { reads++; return { top: id * 500, bottom: id * 500 + 450, right: 800 }; } } : null,
    getBoundingClientRect() { reads++; return { width: 35, height: 75 }; }, classList: { toggle() {} } }));
  const visible = new Set();
  tabs[2].dataset.inlineContext = "true";
  tabs.forEach((tab, i) => {
    tab.classList.toggle = (name, on) => { if (name === "is-visible" && on) visible.add(i); };
  });
  const context = { state: { currentView: "timeline", timelineContentContextDrawerOpen: false },
    document: { scrollingElement: { scrollTop: 800 }, documentElement: { clientWidth: 1200 }, querySelectorAll: () => tabs },
    window: { innerWidth: 1200, innerHeight: 900 }, $: () => ({ classList: { toggle() {} } }),
    BACK_TO_TOP_THRESHOLD_PX: 500, CONTENT_CONTEXT_TAB_DEFAULT_WIDTH: 35,
    selectContentContextViewportID: () => "1", contentContextTabFits: () => true, syncTimelineContentContextTab() {},
    syncBackToTopPosition: (_top, measurements) => { shared = measurements; } };
  vm.createContext(context);
  vm.runInContext(app.slice(app.indexOf("function measureTimelineContentContextTabs()"), app.indexOf("function timelineContentContextFeedbackKey")), context);
  vm.runInContext(app.slice(app.indexOf("function syncBackToTopNow()"), app.indexOf("function timelineContentContextObstacles(")) + "\nsyncBackToTopNow()", context);
  assert.deepEqual([...visible], [1, 2], "inline context stays available alongside the selected rail tab");
  assert.equal(shared.length, 50);
  assert.equal(reads, 100, "one anchor and one tab read per card, with no second measurement pass");
});
test("mobile Settings docks the same Back to top button only while in that view", () => {
  const app = readFrontendAppSource();
  const source = app.slice(app.indexOf("function syncBackToTopNow("), app.indexOf("function timelineContentContextObstacles("));
  const body = { append(button) { button.parentElement = this; } };
  const title = { append: body.append };
  const button = { parentElement: body, classList: { toggle(_, hidden) { button.hidden = hidden; } } };
  const elements = { "#back-to-top": button, "#settings-title": title, "#settings-panel": { classList: { contains: () => false } } };
  let positions = 0;
  const context = { state: { currentView: "settings" }, window: { innerWidth: 390 },
    document: { body, scrollingElement: { scrollTop: 479 } }, $: name => elements[name],
    BACK_TO_TOP_THRESHOLD_PX: 480, measureTimelineContentContextTabs: () => [],
    syncTimelineContentContextTabs() {}, releaseBackToTopBoundary() {}, setInlineStyle() {},
    syncBackToTopPosition() { positions++; } };
  const sync = vm.runInNewContext(source + "\nsyncBackToTopNow", context);
  sync();
  assert.equal(button.hidden, true);
  context.document.scrollingElement.scrollTop = 480;
  context.window.innerWidth = 760;
  sync();
  assert.equal(button.hidden, false);
  assert.equal(button.parentElement, title);
  assert.equal(positions, 0);
  context.window.innerWidth = 761;
  sync();
  assert.equal(button.parentElement, body);
  context.window.innerWidth = 390;
  sync();
  assert.equal(button.parentElement, title);
  context.state.currentView = "timeline";
  sync();
  assert.equal(button.parentElement, body);
  assert.equal(positions, 2);
});

test("actual back-to-top path finishes geometry reads before position writes", () => {
  const operations = [];
  function element(rect) { return { classList: { contains: () => false }, getBoundingClientRect() { operations.push("read"); return rect; } }; }
  const anchor = element({ left: 220, right: 860, top: 700, bottom: 1900, width: 640, height: 1200 });
  const button = element({ left: 1116, right: 1164, top: 720, bottom: 768, width: 48, height: 48 });
  const tab = { ...element({ width: 35, height: 75 }), closest: name => name === ".timeline-content-context-anchor" ? anchor : null };
  const context = { state: { currentView: "timeline" }, window: { innerWidth: 1200, innerHeight: 900 },
    document: { querySelector: () => anchor, querySelectorAll: () => [tab] },
    $: name => name === "#back-to-top" ? button : anchor,
    backToTopHorizontalPosition, setInlineStyle() { operations.push("write"); },
    syncBackToTopBoundaryPosition() { operations.push("write"); return 20; } };
  const obstacleStart = app.indexOf("function timelineContentContextObstacles(");
  const boundaryStart = app.indexOf("function syncBackToTopBoundaryPosition(");
  context.measurements = [{ rect: { right: 860, top: 700, bottom: 1900 }, width: 35, height: 75, eligible: true }];
  vm.runInNewContext(app.slice(obstacleStart, boundaryStart) + "\nsyncBackToTopPosition(800, measurements)", context);
  const firstWrite = operations.indexOf("write");
  assert.ok(firstWrite > 0);
  assert.ok(operations.slice(firstWrite).every(op => op === "write"), "no measurement after a position change");
});

test("side pane scroll position writes only to pane and toggle, never inherited page root", () => {
  const pane = {}, toggle = { getBoundingClientRect: () => ({ height: 72 }) };
  const anchor = { getBoundingClientRect: () => ({ left: 400, top: 80 }) };
  const writes = [];
  const context = { state: { currentView: "timeline" }, window: { innerHeight: 900, getComputedStyle: () => ({ borderTopLeftRadius: "14px" }) },
    document: { documentElement: {}, querySelector: () => anchor },
    $: selector => selector === "#timeline-side-tabs" ? toggle : pane,
    setInlineStyle: (target, name) => writes.push({ target, name }) };
  vm.runInNewContext(app.slice(app.indexOf("function syncTimelineSidePanePosition()"), app.indexOf("function applyTimelineBatchGap")) + "\nsyncTimelineSidePanePosition()", context);
  assert.equal(writes.length, 5);
  assert.ok(writes.every(({ target }) => target === pane || target === toggle));
});

test("background acquisition delegates to the coordinator without waiting for scroll idle or applying cards", async () => {
  let requests = 0;
  const context = {
    refreshCoordinator: { request: async () => { requests++; } },
    getTimelineScrollIdle: () => assert.fail("scroll idle belongs to explicit application"),
    api: () => assert.fail("the coordinator owns background acquisition"),
    renderTimeline: () => assert.fail("background acquisition cannot replace cards"),
  };
  vm.createContext(context);
  const start = app.indexOf("async function refreshTimeline(options");
  vm.runInContext(app.slice(start, app.indexOf("function orderTimelineForRevealedBatch", start)), context);
  await context.refreshTimeline({ background: true });
  assert.equal(requests, 1);
});
