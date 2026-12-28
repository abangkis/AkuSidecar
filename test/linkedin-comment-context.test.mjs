import test from "node:test";
import assert from "node:assert/strict";
import { commentMode, createCommentLookup } from "../internal/httpapi/web/linkedin-comment-context.js";
import { renderTimelineDirectContext } from "../internal/httpapi/web/timeline-content-context-ui.js";

const actorUrl = "https://www.linkedin.com/in/alice";
const label = { kind: "feed_comment", actorUrl, actor: "Alice", observedText: "Alice commented",
  provenance: "observed_dom", target: { kind: "comment", availability: "reference_only" } };
const current = { source: "linkedin", directContext: [label] };
const row = { ...label, observedText: "", matchBasis: "actor_profile",
  target: { kind: "comment", availability: "captured", text: "First comment" } };
const found = { ok: true, result: { status: "found", directContext: [row, { ...row, target: { ...row.target, text: "Second comment" } }] } };

function fixture(mode) {
  const settings = { activeSources: ["linkedin"], linkedInCommentMode: mode };
  const source = { source: "linkedin", ready: true, permissionGranted: true, scriptRegistered: true };
  const state = { timelineContentContextDrawerOpen: true, timelineContentContextActiveID: "post",
    bootstrap: { settings, instanceEpoch: "epoch", bridge: { compatible: true, actual: {
      sourceAccess: { grantedSources: ["linkedin"], sources: [source] },
    } } } };
  const calls = [], changes = [];
  const lookup = createCommentLookup({
    state, bridgeApi: (path, init) => new Promise(resolve => calls.push({ path, init, resolve })),
    onChange: () => changes.push(state.timelineContentContextActiveID),
  });
  return { lookup, calls, state, source, settings, changes };
}

test("local evidence, another platform, missing profile and permissions cannot trigger lookup", () => {
  const { state, lookup, calls, source } = fixture("on_open");
  for (const context of [
    { ...current, source: "x" },
    { ...current, directContext: [row, label] },
    { ...current, directContext: [{ ...label, actorUrl: "" }] },
    { ...current, directContext: [{ ...row, target: { ...row.target, availability: "partial" } }] },
  ]) lookup.open("post", context);
  state.sourceSessionReadiness = { linkedin: { state: "challenge_required" } };
  assert.equal(commentMode(state, current), "verification");
  lookup.open("post", current);
  source.permissionGranted = false;
  lookup.open("post", current);
  assert.equal(calls.length, 0);
  const local = fixture("local");
  local.lookup.open("post", current);
  assert.equal(local.calls.length, 0);
});

test("refreshing local sources never dispatches an automatic LinkedIn request", () => {
  const { lookup, calls } = fixture("on_open");
  lookup.open("post", current, { localRefresh: true });
  assert.equal(calls.length, 0);
  lookup.close();
});

test("on-open sends only an item ID, coalesces clicks, aborts on switch and drops late results", async () => {
  const { lookup, state, calls, changes } = fixture("on_open");
  lookup.open("post", current);
  await lookup.start();
  assert.equal(calls.length, 1);
  assert.equal(calls[0].path, "/api/split-capture/actions");
  assert.deepEqual(calls[0].init.body, { type: "linkedin_comment", source: "linkedin", timelineId: "post", lookupIntent: "on_open" });
  state.timelineContentContextActiveID = "another";
  lookup.open("another", current);
  assert.equal(calls[0].init.signal.aborted, true);
  calls[0].resolve(found);
  lookup.close();
  assert.equal(calls[1].init.signal.aborted, true);
  calls[1].resolve(found);
  await Promise.resolve();
  assert.deepEqual(changes, ["post", "another"]);
});

class Element {
  constructor(tag) { this.tag = tag; this.children = []; this.classList = { add() {} }; }
  append(...items) { this.children.push(...items); }
  replaceChildren(...items) { this.children = items; }
  addEventListener(type, fn) { this[type] = fn; }
  setAttribute() {}
  get text() { return [this.textContent, ...this.children.map(v => v.text)].join(" "); }
}

test("manual lookup renders both matches, with cancellation and local-only fallback if access changes", async t => {
  const original = globalThis.document;
  globalThis.document = { createElement: tag => new Element(tag) };
  t.after(() => { if (original) globalThis.document = original; else delete globalThis.document; });
  const { lookup, calls, source } = fixture();
  const render = () => {
    const list = new Element("div");
    lookup.render(list, current, (r, s, lookup) => renderTimelineDirectContext(r, s, { lookup }));
    return list;
  };
  lookup.open("post", current);
  assert.equal(calls.length, 0);
  const initial = render();
  assert.match(initial.text, /Find comment on LinkedIn/);
  initial.children[0].children[1].click();
  assert.match(render().text, /Cancel/);
  lookup.cancel();
  assert.equal(calls[0].init.signal.aborted, true);
  const promise = lookup.start();
  calls[1].resolve(found);
  await promise;
  assert.match(render().text, /2 profile matches.*First comment.*LinkedIn lookup.*Second comment/);
  source.ready = false;
  assert.doesNotMatch(render().text, /First comment/);
});

test("lookup offers cause-specific recovery, retains local rows and warns on uncertain cleanup", async t => {
  const original = globalThis.document;
  globalThis.document = { createElement: tag => new Element(tag) };
  t.after(() => { if (original) globalThis.document = original; else delete globalThis.document; });
  for (const [reason, cleanup, expected] of [
    ["host_changed", "closed", /AkuBridge connection/],
    ["tab_moved", "preserved", /left open/],
    ["window_focused", "preserved", /came into view/],
    ["reader_left", "closed", /previous request ended/],
    ["unknown secret", "pending", /may still be open/],
    ["matched", "failed", /may still be open/],
  ]) {
    const { lookup, calls } = fixture();
    lookup.open("post", current);
    const promise = lookup.start();
    calls[0].resolve({ ok: true, result: { ...(reason === "matched" ? found.result : { status: "cancelled" }),
      diagnostics: { reason, cleanup } } });
    await promise;
    const list = new Element("div");
    list.append({ text: "Local label" });
    lookup.render(list, current, () => new Element("article"));
    assert.match(list.text, expected);
    assert.doesNotMatch(list.text, /secret/);
    if (reason !== "matched") assert.match(list.text, /Local label.*Retry on LinkedIn/);
    else assert.match(list.text, /2 profile matches/);
  }
});
