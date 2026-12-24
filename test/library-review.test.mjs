import test from "node:test";
import assert from "node:assert/strict";
import { createLibraryUi } from "../internal/httpapi/web/library-ui.js";

test("Spring Cleaning expires missing previews but preserves transient errors and newer selections", async t => {
  globalThis.document = { activeElement: null };
  t.after(() => { delete globalThis.document; });
  const preview = { id: "gone", saved: true, updatedAt: "old" };
  const library = { items: [preview], requestID: 0, detailRequestID: 0,
    filters: {}, storage: { requestID: 0, recommendations: [preview] } };
  const reads = [];
  let status = 404;
  const ui = createLibraryUi({ state: { library }, $: () => null,
    api: async (path, options) => {
      reads.push(options?.method ?? "GET");
      if (path.includes("/items/")) throw Object.assign(new Error(), { status });
      return { items: [] };
    } });
  const settle = () => new Promise(resolve => setImmediate(resolve));
  ui.selectLibraryItem(preview.id, preview);
  library.selectedId = "newer";
  await settle();
  assert.equal(library.selectedId, "newer");
  assert.equal(library.storage.recommendations.length, 1);
  status = 503;
  ui.selectLibraryItem(preview.id, preview);
  await settle();
  assert.equal(library.detailError.status, 503);
  status = 404;
  ui.selectLibraryItem(preview.id, preview);
  await settle();
  assert.match(library.notice, /changed after the preview/);
  assert.equal(library.selectedItem, null);
  assert.equal(library.detailError, null);
  assert.deepEqual(library.storage.recommendations, []);
  assert.deepEqual(library.items, []);
  assert.deepEqual(reads, ["GET", "GET", "GET", "GET"]);
});

test("Skipping a suggestion and cancelling Done do not call the API or change ownership", async (t) => {
  const state = { library: { items: [], mutationLoading: false } };
  const events = [];
  const ui = createLibraryUi({ state, api: () => events.push("write"), $: () => null,
    sourceLabel: () => "X", formatDate: () => "" });
  const entry = { id: "one", saved: true, retentionTier: "full_copy", fullContent: "text" };
  t.after(() => { delete globalThis.window; delete globalThis.document; });
  globalThis.window = { confirm: () => false };
  globalThis.document = { createElement: () => ({
    dataset: {}, children: [], setAttribute() {}, append(...nodes) { this.children.push(...nodes); },
    addEventListener(type, handler) { this[type] = handler; }, remove() { this.removed = true; },
  }) };
  for (const build of [ui.buildLibrarySavedRecommendation, ui.buildLibraryStorageRecommendation]) {
    const card = build(entry);
    const skip = card.children.find(n => n.textContent === "Skip for now");
    skip.click();
    assert.equal(card.removed, true);
  }
  await ui.doneSavedItem(entry);
  await ui.releaseLibraryItem({ ...entry, saved: false, permanentKeep: true });
  assert.equal(entry.saved, true);
  assert.equal(state.library.mutationLoading, false);
  assert.deepEqual(events, []);
});
