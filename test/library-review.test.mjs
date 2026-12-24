import test from "node:test";
import assert from "node:assert/strict";
import { createLibraryUi } from "../internal/httpapi/web/library-ui.js";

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
