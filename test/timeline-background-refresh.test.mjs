import test from "node:test";
import { createTimelineContent } from "../internal/httpapi/web/timeline-content.js";
import assert from "node:assert/strict";
import { createTimelineBackgroundRefresh } from "../internal/httpapi/web/timeline-background-refresh.js";
import { createTimelineRendering } from "../internal/httpapi/web/timeline-rendering.js";

const copy = value => structuredClone(value);
const settle = async () => { for (let index = 0; index < 20; index++) await Promise.resolve(); };

function fixture() {
  return {
    items: [{ id: "post-1", sessionId: "batch-1", source: "x", item: { whatChanged: "Original report" },
      evidence: { text: "Original text", media: [] },
      aiDetection: { pendingDeep: true, pendingMedia: false, badgeLabel: "AI signal · Checking" } }],
    latestCheck: { sessionId: "batch-1", addedItems: 1, completedAt: "2026-11-14T08:00:00Z" },
    timelineBatches: [{ sessionId: "batch-1", itemCount: 1 }],
    autoUpdate: { preparedBatches: [], dailyTokensUsed: 10 },
  };
}

function harness(t, initial = fixture(), loadAds, batchApi) {
  const globals = { document: globalThis.document, window: globalThis.window, clearTimeout: globalThis.clearTimeout };
  t.after(() => Object.assign(globalThis, globals));
  class Element {
    constructor() {
      this.children = []; this.dataset = {}; this.classes = new Set();
      this.classList = { add: name => this.classes.add(name), remove: name => this.classes.delete(name),
        contains: name => this.classes.has(name), toggle: (name, enabled) => enabled ? this.classes.add(name) : this.classes.delete(name) };
    }
    append(...children) { this.children.push(...children); }
    replaceChildren(...children) { this.children = children; }
    setAttribute(key, value) { this[key] = value; }
    addEventListener(name, fn) { this[name] = fn; }
    focus() { globalThis.document.activeElement = this; }
    querySelector() { return null; }
    querySelectorAll() { return []; }
    closest() { return null; }
    contains() { return false; }
  }
  const nodes = new Map();
  const $ = selector => {
    if (!nodes.has(selector)) nodes.set(selector, new Element());
    return nodes.get(selector);
  };
  $("#timeline-side-pane").classList.add("hidden");
  globalThis.document = { activeElement: null, createElement: () => new Element(), querySelector: () => null };
  const timers = new Map(); let timerID = 0;
  const counts = { fetches: 0, renders: 0, builds: 0, cleanups: 0, restores: 0, status: 0, enrichment: 0 };
  const viewport = { scrollY: 900, setTimeout(fn, delay) { const id = ++timerID; timers.set(id, { fn, delay }); return id; },
    scrollTo({ top }) { this.scrollY = top; counts.restores++; } };
  globalThis.window = viewport;
  globalThis.clearTimeout = id => timers.delete(id);
  const state = {
    bootstrap: { settings: { timelineCapacity: 12, aiDetectionEnabled: true, aiDetectionPresentation: "drawer" },
      latestCheck: initial.latestCheck, autoUpdate: initial.autoUpdate, onboarding: { status: "completed" } },
    currentView: "timeline", timelineItems: [], timelineBatches: [],
    passiveMediaEvidenceAttempts: new Map(), expandedTimelineText: new Set(), expandedAIDetails: new Set(),
    expandedAIFeedbackOptions: new Set(), timelineContentContext: new Map(), seenTimelineItems: new Set(),
    backgroundTimelineRefreshPending: false, backgroundTimelineRefreshInFlight: false,
  };
  let response = copy(initial), failBuild = false, fetchError = null;
  const errors = [], noop = () => {};
  const ui = createTimelineRendering({
    loadAds,
    $, state, AI_DEEP_POLL_INTERVAL_MS: 5000,
    syncRunButtons: noop, showNotice: () => counts.notices = (counts.notices || 0) + 1,
    api: batchApi || (async () => { counts.fetches++; if (fetchError) throw fetchError; return copy(response); }),
    buildTimelineItem: entry => { counts.builds++; if (failBuild) throw Error("Fixture render failed"); const node = new Element(); node.entry = entry; return node; },
    closeTimelineContentContextDrawer: noop, formatDate: String,
    renderAutoUpdateStatus: () => counts.status++, schedulePassiveMediaEnrichment: () => counts.enrichment++,
    getScrollPerformanceTrace: () => ({ measure(_name, work) { counts.renders++; return work(); } }),
    getScrollUIFrames: () => ({ schedule: noop }), showError: error => errors.push(error),
    stopObservingInlineVideoVisibilityWithin: () => counts.cleanups++,
    syncTimelineContentContextTabs: noop, scheduleTimelineContentContextPosition: noop,
    getTimelineScrollIdle: () => ({ wait: async () => {} }),
  });
  return {
    $, ui, state, counts, timers, errors, viewport,
    cards: () => $("#result-items").children.filter(node => node.dataset.timelineId),
    respond: value => { response = copy(value); }, failBuild: value => { failBuild = value; },
    failFetch: value => { fetchError = value ? Error("Fixture fetch failed") : null; },
    async poll() {
      const timer = [...timers].find(([, value]) => value.delay === 5000);
      assert.ok(timer, "pending detection must retain a scheduled poll");
      timers.delete(timer[0]); timer[1].fn(); await settle();
    },
  };
}

test("checkpoint ignores object property order, preserves array order, and does not retain mutable payloads", () => {
  const gate = createTimelineBackgroundRefresh();
  const input = { items: [{ id: "one", text: "first" }, { id: "two" }], latestCheck: null };
  const checkpoint = gate.capture(input); assert.equal(gate.isUnchanged(checkpoint), false);
  gate.commit(checkpoint);
  assert.equal(gate.isUnchanged(gate.capture({ latestCheck: null, items: [{ text: "first", id: "one" }, { id: "two" }] })), true);
  input.items[0].text = "changed in place";
  assert.equal(gate.isUnchanged(gate.capture(input)), false);
  input.items[0].text = "first";
  input.items.reverse(); assert.equal(gate.isUnchanged(gate.capture(input)), false);
});

test("identical background responses keep cards, cleanup, and scroll restoration untouched", async t => {
  const h = harness(t); await h.ui.refreshTimeline();
  const card = h.cards()[0], renderedEntry = h.state.timelineItems[0];
  await h.ui.refreshTimeline({ background: true }); await h.ui.refreshTimeline({ background: true });
  assert.equal(h.counts.fetches, 3); assert.equal(h.counts.renders, 1);
  assert.equal(h.counts.cleanups, 1); assert.equal(h.counts.restores, 0);
  assert.equal(h.cards()[0], card); assert.equal(h.state.timelineItems[0], renderedEntry);
  assert.equal(h.counts.status, 3); assert.equal(h.counts.enrichment, 3);
  assert.equal(h.timers.size, 1);
});

test("unchanged pending responses keep polling until fresh detection arrives and then stop", async t => {
  const h = harness(t); await h.ui.refreshTimeline(); const card = h.cards()[0];
  await h.poll(); await h.poll();
  assert.equal(h.counts.renders, 1); assert.equal(h.cards()[0], card);
  const next = fixture(); next.items[0].aiDetection = { pendingDeep: false, pendingMedia: false, badgeLabel: "AI signal · Assessed", detail: "New detection result" };
  h.respond(next); await h.poll();
  assert.equal(h.counts.renders, 1, "fresh detection is staged without interrupting reading");
  assert.equal(h.cards()[0], card);
  assert.equal(h.timers.size, 0);
  assert.equal(await h.ui.applyBackgroundTimelineRefresh(), true);
  assert.equal(h.counts.renders, 2); assert.notEqual(h.cards()[0], card);
  assert.equal(h.cards()[0].entry.aiDetection.detail, "New detection result");
  assert.equal(h.timers.size, 0);
  await h.ui.refreshTimeline({ background: true }); assert.equal(h.counts.renders, 2);
});

test("pending media polling remains alive even without pending text detection", async t => {
  const data = fixture(); data.items[0].aiDetection.pendingDeep = false; data.items[0].aiDetection.pendingMedia = true;
  const h = harness(t, data); await h.ui.refreshTimeline(); await h.poll(); await h.poll();
  assert.equal(h.counts.renders, 1); assert.equal(h.timers.size, 1);
});

test("a new detection result can route a card into the signals drawer", async t => {
  const h = harness(t); await h.ui.refreshTimeline();
  const next = fixture(); next.items[0].aiDetection = { pendingDeep: false, routeToSignals: true, badgeLabel: "AI signal · Strong" };
  h.respond(next); await h.poll();
  assert.equal(h.cards().length, 1);
  await h.ui.applyBackgroundTimelineRefresh();
  assert.equal(h.cards().length, 0); assert.equal(h.state.sidePaneItems[0].id, "post-1");
  assert.equal(h.timers.size, 0);
});

test("effective routing changes are not suppressed when response payloads remain equal", async t => {
  const data = fixture(); data.items[0].aiDetection.routeToSignals = true;
  const h = harness(t, data); await h.ui.refreshTimeline(); assert.equal(h.cards().length, 0);
  h.state.seenTimelineItems.add("post-1"); await h.ui.refreshTimeline({ background: true });
  assert.equal(h.counts.renders, 1);
  await h.ui.applyBackgroundTimelineRefresh();
  assert.equal(h.counts.renders, 2); assert.equal(h.cards().length, 1);
});

test("status-only telemetry updates without rebuilding cards", async t => {
  const h = harness(t); await h.ui.refreshTimeline(); const next = fixture(); next.autoUpdate.dailyTokensUsed = 999;
  h.respond(next); await h.ui.refreshTimeline({ background: true });
  assert.equal(h.state.bootstrap.autoUpdate.dailyTokensUsed, 999);
  assert.equal(h.counts.status, 2); assert.equal(h.counts.renders, 1); assert.equal(h.timers.size, 1);
});

test("evidence, check metadata, batches, settings, and prepared count changes remain visible", async t => {
  const h = harness(t); await h.ui.refreshTimeline(); const next = fixture();
  next.items[0].evidence.media.push({ kind: "image", url: "https://example.org/new.jpg" });
  h.respond(next); await h.ui.refreshTimeline({ background: true }); await h.ui.applyBackgroundTimelineRefresh(); assert.equal(h.counts.renders, 2);
  next.latestCheck.addedItems = 2; h.respond(next); await h.ui.refreshTimeline({ background: true }); await h.ui.applyBackgroundTimelineRefresh(); assert.equal(h.counts.renders, 3);
  next.timelineBatches[0].itemCount = 2; h.respond(next); await h.ui.refreshTimeline({ background: true }); await h.ui.applyBackgroundTimelineRefresh(); assert.equal(h.counts.renders, 4);
  h.state.bootstrap.settings.defaultPresentation = "brief";
  await h.ui.refreshTimeline({ background: true }); await h.ui.applyBackgroundTimelineRefresh(); assert.equal(h.counts.renders, 5);
  next.autoUpdate.preparedBatches = [{ sessionId: "next" }]; h.respond(next);
  await h.ui.refreshTimeline({ background: true }); await h.ui.applyBackgroundTimelineRefresh(); assert.equal(h.counts.renders, 6);
});

test("foreground refresh still forces a render for identical data", async t => {
  const h = harness(t); await h.ui.refreshTimeline(); await h.ui.refreshTimeline();
  assert.equal(h.counts.renders, 2);
  await h.ui.refreshTimeline({ background: true }); assert.equal(h.counts.renders, 2);
});

test("failed rendering never commits a checkpoint for content that was not displayed", async t => {
  const h = harness(t); h.failBuild(true); await h.ui.refreshTimeline();
  assert.equal(h.errors.length, 1); h.failBuild(false);
  await h.ui.refreshTimeline({ background: true });
  await h.ui.applyBackgroundTimelineRefresh();
  assert.equal(h.counts.renders, 2); assert.equal(h.cards().length, 1);
});

test("a partial failed render invalidates the old checkpoint before the old response returns", async t => {
  const h = harness(t); await h.ui.refreshTimeline();
  const changed = fixture(); changed.items[0].item.whatChanged = "Changed report";
  h.respond(changed); h.failBuild(true); await h.ui.refreshTimeline({ background: true });
  assert.equal(await h.ui.applyBackgroundTimelineRefresh(), false);
  assert.equal(h.errors.length, 1); assert.equal(h.cards().length, 0);
  h.respond(fixture()); h.failBuild(false); await h.ui.refreshTimeline({ background: true });
  assert.equal(await h.ui.applyBackgroundTimelineRefresh(), true);
  assert.equal(h.counts.renders, 3); assert.equal(h.cards().length, 1);
  assert.equal(h.cards()[0].entry.item.whatChanged, "Original report");
});

test("a completed detection response cancels an outstanding poll timer", async t => {
  const h = harness(t); await h.ui.refreshTimeline(); assert.equal(h.timers.size, 1);
  const next = fixture(); next.items[0].aiDetection.pendingDeep = false;
  h.respond(next); await h.ui.refreshTimeline({ background: true });
  assert.equal(h.timers.size, 0);
});

test("failed foreground acquisition resumes pending detection without reviving an obsolete stage", async t => {
  const h = harness(t); await h.ui.refreshTimeline(); const card = h.cards()[0];
  const next = fixture(); next.items[0].aiDetection.detail = "Obsolete staged result";
  h.respond(next); await h.ui.refreshTimeline({ background: true });
  h.failFetch(true); await h.ui.refreshTimeline();
  assert.equal(h.errors.length, 1); assert.equal(h.cards()[0], card);
  assert.equal(h.timers.size, 1); assert.equal(await h.ui.applyBackgroundTimelineRefresh(), false);
  h.failFetch(false); h.respond(fixture()); await h.poll();
  assert.equal(h.counts.renders, 1); assert.equal(h.timers.size, 1);
});

test("Ads history replaces one batch at a time and resets on new capture without touching organic items", async t => {
  const batch = fixture();
  batch.items = [];
  batch.latestCheck = null;
  const make = id => ({ ...linkedInAd("ad:" + id), evidenceKey: id });
  let latest = { batchId: "empty", ads: [], hasOlder: true };
  const h = harness(t, batch, async before => {
    if (before === "empty") return { batchId: "prev", ads: [make("prev")], hasOlder: true };
    if (before === "prev") return { batchId: "older", ads: [make("older")], hasOlder: false };
    return latest;
  });
  await h.ui.refreshTimeline();
  await settle();
  assert.equal(h.ui.timelineSidePaneAvailable("ads"), true);
  h.ui.openTimelineSidePane("ads");
  await settle();
  const update = h.$("#ads-update");
  const keys = () => h.state.timelineAds.map(ad => ad.evidenceKey);
  assert.deepEqual(keys(), []);
  assert.equal(update.classList.contains("hidden"), false);
  await update.onclick();
  assert.deepEqual(keys(), ["prev"]);
  await update.onclick();
  assert.deepEqual(keys(), ["older"]);
  assert.equal(update.classList.contains("hidden"), true);
  h.$("#ads-latest").onclick();
  assert.deepEqual(keys(), []);
  await update.onclick();
  latest = { batchId: "fresh", ads: [make("fresh")], hasOlder: true };
  await h.ui.refreshCapturedAds();
  assert.deepEqual(keys(), ["fresh"]);
  latest = { batchId: "next", ads: [], hasOlder: true };
  await h.ui.refreshCapturedAds();
  assert.deepEqual(keys(), []);
  assert.equal(h.counts.fetches, 1);
  assert.equal(h.counts.renders, 1);
});

test("Captured ads remain available without a Timeline check and refresh independently", async t => {
  const empty = { ...fixture(), items: [], latestCheck: null, timelineBatches: [] };
  const ad = { ...linkedInAd("ad:run:key"), evidenceKey: "key" };
  let ads = [ad, ad, { ...xAd("ad:run:x", "Iklan"), evidenceKey: "x" }];
  const h = harness(t, empty, async () => ({ ads }));
  await h.ui.refreshTimeline();
  await settle();
  assert.equal(h.ui.timelineSidePaneAvailable("ads"), true);
  assert.equal(h.ui.timelineSidePaneAvailable("signals"), false);
  assert.equal(h.$("#timeline-ads-count").textContent, "2");
  h.ui.openTimelineSidePane("ads");
  assert.deepEqual(h.$("#timeline-side-pane-items").children.map(c => c.entry.id), ["ad:run:key", "ad:run:x"]);
  ads = [];
  await h.ui.refreshCapturedAds();
  assert.equal(h.$("#timeline-ads-count").textContent, "0");
  assert.equal(h.ui.timelineSidePaneAvailable("ads"), false);
  assert.equal(h.counts.renders, 1);
});

test("Historical Timeline and captured ads share a single card per source key", async t => {
  const ad = { ...linkedInAd("old"), evidenceKey: "key" };
  const batch = fixture();
  batch.items.push(ad);
  const h = harness(t, batch, async () => ({ ads: [{ ...ad, id: "ad:new:key" }] }));
  await h.ui.refreshTimeline();
  await settle();
  assert.deepEqual(h.state.timelineAds.map(v => v.id), ["old"]);
  assert.equal(h.cards().length, 1);
});

test("Retained ads arrive independently of the organic page and win over a recaptured copy", async t => {
  const legacy = { ...linkedInAd("old"), evidenceKey: "key" };
  const captured = { ...legacy, id: "ad:new:key" };
  const h = harness(t, fixture(), async () => ({ retainedAds: [legacy], ads: [captured] }));
  await h.ui.refreshTimeline();
  await settle();
  h.ui.openTimelineSidePane("ads");
  assert.deepEqual(h.$("#timeline-side-pane-items").children.map(c => c.entry.id), ["old"]);
  assert.deepEqual(h.state.timelineItems.map(item => item.id), ["post-1"]);
});

test("An Ads card evaluates only on request and reuses the brief while open", async t => {
  harness(t);
  const calls = [];
  const content = createTimelineContent({
    state: { expandedTimelineText: new Set() },
    api: async (...args) => { calls.push(args); return { item: { whatChanged: "Brief" } }; },
    buildMedia: () => null, buildSourceIcon: () => document.createElement("span"),
    sourceDescriptor: () => ({}), sourceIdentity: name => ({ displayName: name }),
    safeMediaUrl: () => "", safeSourceUrl: () => "", humanize: String,
    initials: () => "AW", sourceLabel: String, formatDate: String, mediaRecaptureReasonForEntry: () => "",
    SOURCE_TEXT_COLLAPSE_CHARACTERS: 500, SOURCE_TEXT_COLLAPSE_LINES: 5,
  });
  const ad = linkedInAd("ad:run:key");
  ad.evidence.author = "AML Watcher";
  ad.evidence.text = "Canada FATF evaluation";
  const card = content.buildTimelineItem(ad);
  assert.equal(calls.length, 0);
  const button = card.children[0].children.at(-1);
  await button.click();
  assert.deepEqual(calls, [["/api/ads/evaluate", { method: "POST", body: { id: ad.id } }]]);
  assert.equal(card.children.at(-1).hidden, false);
  await button.click();
  await button.click();
  assert.equal(calls.length, 1);
});

function linkedInAd(id) {
  return { id, sessionId: "batch-1", source: "linkedin",
    evidence: { presentation: { adEvidence: { kind: "platform_ad_label", source: "linkedin", label: "Promoted" } } } };
}

test("Legacy LinkedIn company disclosures move to Ads on read without rewriting evidence", async t => {
  const presentation = {
    attributionText: "Promoted", headline: "70,371 followers", promoted: false,
    timestampAvailability: "unavailable", timestampSource: "unavailable", permalinkSource: "embed_urn",
  };
  const evidence = {
    author: "AML Watcher", text: "The payment moves fast. Can your controls move faster?",
    permalink: "https://www.linkedin.com/feed/update/urn:li:share:7519392001784639489/",
    contentKind: "post", relationshipType: "original", presentation,
  };
  const legacy = { ...linkedInAd("legacy"), evidence };
  const controls = [
    { ...legacy, source: "x" },
    ...[{ text: "Promoted" }, { text: "I was promoted yesterday" }, { publishedAt: "2026-12-17" },
      { relationshipType: "repost" }, { quotedPost: {} }, { permalink: "" }]
      .map(fields => ({ ...legacy, evidence: { ...evidence, ...fields } })),
    ...[{ attributionText: "Partnership with LinkedIn" }, { headline: "" }, { timestampText: "2h" },
      { socialContext: "Someone likes this" }, { promoted: true }, { adLabelVersion: 2 },
      { adEvidence: { kind: "platform_ad_label", source: "x", label: "Ad" } }]
      .map(fields => ({ ...legacy, evidence: { ...evidence, presentation: { ...presentation, ...fields } } })),
  ].map((entry, index) => ({ ...entry, id: String(index) }));
  const batch = fixture();
  batch.items = [controls[0], legacy, ...controls.slice(1)];
  const original = structuredClone(batch.items);
  const h = harness(t, batch);
  await h.ui.refreshTimeline();
  h.ui.openTimelineSidePane("ads");
  assert.deepEqual(h.$("#timeline-side-pane-items").children.map(node => node.entry.id), ["legacy"]);
  assert.deepEqual(h.ui.routeAIDetectedItems(batch.items).inline, controls);
  assert.deepEqual(batch.items, original);
});

test("LinkedIn Ads partition a selected batch even without AI and preserve organic order", async t => {
  const batch = fixture();
  batch.items = Array.from({ length: 24 }, (_, i) => i % 4 === 0 ? linkedInAd(String(i))
    : { ...linkedInAd(String(i)), evidence: { text: "Promoted", presentation: { promoted: true } } });
  const h = harness(t, batch);
  Object.assign(h.state.bootstrap.settings, { aiDetectionEnabled: false, timelineCapacity: 24 });
  await h.ui.refreshTimeline();
  assert.deepEqual(h.cards().map(node => node.entry.id), batch.items.filter((_, i) => i % 4).map(item => item.id));
  assert.equal(h.$("#timeline-ads-count").textContent, "6");
  assert.equal(h.$("#timeline-side-pane-toggle").classList.contains("hidden"), true);
  assert.equal(h.$("#timeline-ads-toggle").classList.contains("hidden"), false);
  h.ui.openTimelineSidePane("ads");
  assert.deepEqual(h.$("#timeline-side-pane-items").children.map(node => node.entry.id), ["0","4","8","12","16","20"]);
  h.ui.closeTimelineSidePane();
  assert.equal(h.$("#timeline-side-pane").classList.contains("hidden"), true);
  assert.equal(document.activeElement, h.$("#timeline-ads-toggle"));
});

test("Ads retain AI badges and pending detection without duplicating cards across panes", async t => {
  const batch = fixture();
  const aiDetection = { routeToSignals: true, hideEligible: true, pendingDeep: true, badgeLabel: "AI signal" };
  batch.items = [{ ...linkedInAd("ad"), aiDetection }, { ...batch.items[0], aiDetection: { routeToSignals: true } }];
  const h = harness(t, batch);
  await h.ui.refreshTimeline();
  assert.equal(h.cards().length, 0);
  assert.equal(h.state.sidePanePending, true);
  h.ui.openTimelineSidePane("ads");
  const cards = () => h.$("#timeline-side-pane-items").children;
  assert.equal(cards().length, 1);
  assert.equal(cards()[0].entry.aiDetection.badgeLabel, "AI signal");
  h.ui.closeTimelineSidePane();
  h.ui.openTimelineSidePane();
  assert.deepEqual(cards().map(node => node.entry.id), ["post-1"]);
  h.state.bootstrap.settings.aiDetectionPresentation = "hide";
  h.ui.renderTimeline(batch.items, batch.latestCheck);
  assert.equal(h.$("#timeline-side-pane").classList.contains("hidden"), true);
  h.ui.openTimelineSidePane("ads");
  assert.deepEqual(cards().map(node => node.entry.id), ["ad"]);
  h.ui.renderTimeline(batch.items.slice(1), batch.latestCheck);
  assert.equal(h.$("#timeline-ads-count").textContent, "0");
  assert.match(cards()[0].textContent, /No ads in this batch/);
});

function xAd(id, label) {
  return { id, sessionId: "batch-1", source: "x",
    evidence: { presentation: { adEvidence: { kind: "platform_ad_label", source: "x", label } } } };
}

test("X disclosures and media footer ads share one ordered Ads pane with LinkedIn", async t => {
  const batch = fixture();
  const organic = { ...batch.items[0], aiDetection: null, evidence: { text: "Ad from example.org", presentation: { promoted: true } } };
  const aiDetection = { routeToSignals: true, hideEligible: true, pendingMedia: true, badgeLabel: "AI signal" };
  batch.items = [{ ...xAd("header", "Iklan"), aiDetection }, organic, linkedInAd("linkedin"), xAd("footer", "Ad from example.org")];
  const h = harness(t, batch);
  h.state.seenTimelineItems.add("header");
  await h.ui.refreshTimeline();
  h.ui.openTimelineSidePane("ads");
  const cards = () => h.$("#timeline-side-pane-items").children.map(node => node.entry);
  for (const mode of ["drawer", "hide", "off"]) {
    Object.assign(h.state.bootstrap.settings, { aiDetectionEnabled: mode !== "off", aiDetectionPresentation: mode });
    h.ui.renderTimeline(batch.items, batch.latestCheck);
    assert.deepEqual(h.cards().map(node => node.entry.id), [organic.id]);
    assert.equal(h.$("#timeline-ads-count").textContent, "3");
    assert.deepEqual(cards().map(entry => entry.id), ["header", "linkedin", "footer"]);
    assert.equal(cards()[0].aiDetection.badgeLabel, "AI signal");
    assert.equal(h.state.sidePaneItems.length, 0);
    assert.equal(h.state.sidePanePending, mode !== "off");
  }
  h.ui.renderTimeline([organic, xAd("new", "Ad")], batch.latestCheck);
  assert.equal(h.$("#timeline-ads-count").textContent, "1");
  assert.deepEqual(cards().map(entry => entry.id), ["new"]);
});

test("Unsupported sources and incomplete or mismatched ad evidence keep their normal routing", t => {
  const h = harness(t);
  const items = Array.from({ length: 5 }, (_, i) => linkedInAd(String(i)));
  items[0].source = items[0].evidence.presentation.adEvidence.source = "instagram";
  items[1].source = "x";
  items[2].evidence.presentation.adEvidence.source = "x";
  items[3].evidence.presentation.adEvidence.kind = "unknown";
  items[4] = xAd("4", " ");
  items.push(xAd("missing", undefined));
  assert.deepEqual(h.ui.routeAIDetectedItems(items).inline, items);
});

test("batch loading reports phase timings after a frame without post identifiers", async t => {
  const data = fixture();
  const times = [], frames = [], requests = [];
  let clock = 0;
  const h = harness(t, data, undefined, async (path, options) => {
    requests.push(path);
    if (path.endsWith("/status")) { clock += 30; return {autoUpdate:{preparedBatches:[{sessionId:"batch-1"}]}}; }
    if (path.endsWith("/reveal")) { clock += 20; return {batch:{itemCount:1}}; }
    if (path.startsWith("/api/timeline?")) { clock += 70; return data; }
    times.push(options.body);
  });
  h.state.bootstrap.deployment = {mode:"development"};
  h.viewport.performance = {now:()=>clock};
  h.viewport.requestAnimationFrame = fn=>frames.push(fn);
  h.viewport.clearTimeout = id=>h.timers.delete(id);
  assert.equal(await h.ui.revealPreparedBatch("continue"), true);
  assert.equal(requests.length, 3);
  h.cards()[0].getClientRects = () => [1];
  frames.shift()();
  assert.equal(times.length, 0);
  clock += 32;
  frames.shift()();
  assert.deepEqual(times, [{placement:"append",statusMs:30,revealMs:20,timelineMs:70,renderMs:0,frameMs:32,totalMs:152,outcome:"rendered"}]);
  assert.equal(h.viewport.scrollY,900);
});

test("a committed reveal with a failed refresh never announces success or starts another batch",async t=>{
  const samples=[];
  const h=harness(t,fixture(),undefined,async(path,opts)=>{
    if(path.endsWith("/status")) return {autoUpdate:{preparedBatches:[{sessionId:"batch-1"}]}};
    if(path.endsWith("/reveal")) return {batch:{itemCount:1}};
    if(path.startsWith("/api/timeline?")) throw Error("read failed");
    samples.push(opts.body);
  });
  h.state.bootstrap.deployment={mode:"development"};
  h.viewport.performance=performance;
  assert.equal(await h.ui.revealPreparedBatch("latest"),true);
  assert.equal(h.counts.notices,undefined);
  assert.equal(h.errors.length,1);
  assert.equal(samples[0].outcome,"timeline_failed");
  assert.equal(h.state.revealingPreparedBatch,false);
});

test("Load next batch prepends the new card, leaves previous items and records one sample", async t=>{
  const data = fixture(), samples = [], frames = [];
  const old = {...data.items[0], id:"old", sessionId:"old-batch"};
  data.items.unshift(old);
  let clock = 0;
  data.autoUpdate.preparedBatches = [{sessionId:"batch-1"}];
  const h = harness(t,data,undefined,async(path,options)=>{
    if (path.endsWith("/reveal")) {
      assert.equal(options.body.presentation,"prepend");
      clock += 120;
      return {batch:{itemCount:1},page:{...data,preparedBatches:[]},timelineMs:80};
    }
    samples.push(options.body);
  });
  h.state.bootstrap.deployment={mode:"development"};
  h.state.timelineItems=[old];
  h.viewport.performance={now:()=>clock};
  h.viewport.requestAnimationFrame=fn=>frames.push(fn);
  h.viewport.clearTimeout=id=>h.timers.delete(id);
  const previous=globalThis.requestAnimationFrame;
  t.after(()=>{globalThis.requestAnimationFrame=previous;});
  globalThis.requestAnimationFrame=h.viewport.requestAnimationFrame;
  h.viewport.matchMedia=()=>({matches:true});
  let scrollBehavior;
  h.$("#timeline-heading").scrollIntoView=options=>{ scrollBehavior=options.behavior; };
  assert.equal(await h.ui.revealPreparedBatch("latest"),true);
  assert.deepEqual(h.cards().map(x=>x.dataset.timelineId),["post-1","old"]);
  h.cards()[0].getClientRects=()=>[1];
  while(frames.length) frames.shift()();
  assert.equal(scrollBehavior,"instant");
  assert.equal(h.counts.notices,1);
  assert.deepEqual(samples.map(x=>[x.statusMs,x.revealMs,x.timelineMs,x.totalMs]), [[0,40,80,120]]);
  assert.deepEqual(samples.map(x=>[x.outcome,x.placement]),[["rendered","prepend"]]);
});

test("a double click consumes just the cached batch and merges the returned queue", async t => {
  const data = fixture(), requests = [];
  const old = {...data.items[0], id:"old", sessionId:"old-batch"};
  data.items.push(old);
  data.autoUpdate = { preparedBatches:[{sessionId:"batch-1",itemCount:1}], preparedBatchLimit:3, dailyTokensUsed:123 };
  const h = harness(t, data, undefined, async (path, options) => {
    requests.push([path, options.body]);
    return {batch:{itemCount:1}, page:{...data,preparedBatches:[{sessionId:"batch-2",itemCount:2}]}, timelineMs:80};
  });
  h.state.timelineItems = [old];
  await Promise.all([h.ui.handleFinishLineAction(), h.ui.handleFinishLineAction()]);
  assert.deepEqual(requests, [["/api/auto-update/batches/batch-1/reveal",{presentation:"append",timelineCapacity:12}]]);
  assert.deepEqual(h.cards().map(x=>x.dataset.timelineId),["old","post-1"]);
  assert.equal(h.viewport.scrollY,900);
  assert.deepEqual(h.state.bootstrap.autoUpdate, {preparedBatches:[{sessionId:"batch-2",itemCount:2}],
    preparedBatchLimit:3,availablePreparedSlots:2,adaptiveReadyItems:2,dailyTokensUsed:123});
  assert.deepEqual(h.errors, []);
});

test("an expired cached batch refreshes the page without revealing the next batch", async t => {
  const data = fixture(), requests = [];
  data.autoUpdate.preparedBatches = [{sessionId:"expired"}];
  const h = harness(t, data, undefined, async path => {
    requests.push(path);
    if (path.endsWith("/reveal")) throw Error("expired");
    return {...data, preparedBatches:[{sessionId:"next",itemCount:1}]};
  });
  await h.ui.handleFinishLineAction();
  assert.deepEqual(requests, ["/api/auto-update/batches/expired/reveal","/api/timeline?limit=12&offset=0&scope=page"]);
  assert.equal(h.state.bootstrap.autoUpdate.preparedBatches[0].sessionId,"next");
  assert.equal(h.errors.length,1);
});

test("a committed reveal with no page retries only the read and clears the queue", async t => {
  const data = fixture(), requests = [];
  data.autoUpdate.preparedBatches = [{sessionId:"batch-1"}];
  const h = harness(t, data, undefined, async path => {
    requests.push(path);
    if (path.endsWith("/reveal")) return {batch:{itemCount:1}, refreshRequired:true};
    return {...data, preparedBatches:[]};
  });
  await h.ui.handleFinishLineAction();
  assert.deepEqual(requests, ["/api/auto-update/batches/batch-1/reveal","/api/timeline?limit=13&offset=0&scope=page"]);
  assert.deepEqual(h.state.bootstrap.autoUpdate.preparedBatches, []);
  assert.deepEqual(h.cards().map(x=>x.dataset.timelineId),["post-1"]);
  assert.deepEqual(h.errors, []);
});

test("queue changes update both actions and the finish count without replacing cards", t => {
  const data = fixture(), h = harness(t, data);
  h.ui.renderTimelineNow(data.items, data.latestCheck, data.timelineBatches);
  const card = h.cards()[0];
  for (const n of [1, 0, 2]) {
    h.state.bootstrap.autoUpdate.preparedBatches = Array(n).fill({sessionId:"ready"});
    h.ui.renderTimelineActions();
    assert.equal(h.$("#timeline-prepared-button").classList.contains("hidden"), !n);
    assert.equal(h.$("#finish-stats").textContent.includes("ready"), !!n);
    assert.equal(h.$("#done-button").textContent.includes("Continue below"), !!n);
    assert.equal(h.cards()[0], card);
    assert.equal(h.$("#timeline-runner-button").classList.contains("primary-button"), !n);
  }
  h.ui.renderTimelineNow([], null, []);
  assert.ok(h.$("#finish-line").classList.contains("hidden"));
});
