import test from "node:test";
import assert from "node:assert/strict";
import { createSettingsFeature } from "../internal/httpapi/web/settings-feature.js";
import { sectionFields, mergeSection, sectionChanged } from "../internal/httpapi/web/settings-sections.js";
import { createDirtyStateTracker } from "../internal/httpapi/web/settings-dirty-state.js";

function draftFixture(t) {
  const old = globalThis.document;
  t.after(() => { if (old === undefined) delete globalThis.document; else globalThis.document = old; });
  globalThis.document = { querySelector: () => null, querySelectorAll: () => [] };
  const elements = new Map();
  function $(id) {
    if (!elements.has(id)) elements.set(id, { value: "", dataset: {} });
    return elements.get(id);
  }
  return createSettingsFeature({ $, state: {}, LOAD_PROFILE_PRESETS: {}, RELEASE_REASONING_DEFAULTS: {} }).readSettingsDraft({});
}

test("each editable runtime field belongs to exactly one section", t => {
  const draft = draftFixture(t);
  assert.deepEqual(Object.values(sectionFields).flat().sort(), Object.keys(draft).sort());
});

test("a category save keeps every other persisted preference, including unknown keys", () => {
  for (const [section, keys] of Object.entries(sectionFields)) {
    const saved = { untouched: true }, draft = {};
    for (const key of Object.values(sectionFields).flat()) {
      saved[key] = "original";
      draft[key] = "edited";
    }
    const next = mergeSection(saved, draft, section);
    for (const key of Object.keys(saved)) assert.equal(next[key], keys.includes(key) ? "edited" : saved[key]);
    assert.equal(sectionChanged(next, draft, section), false);
    assert.equal(sectionChanged(saved, draft, section), true);
  }
});

test("discard or acknowledge affects one draft without clearing unload protection for others", () => {
  const saved = { streamWidth: "social", activeSources: ["x"], knowledgeRetentionDays: 30 };
  let draft = { ...saved };
  const tracker = createDirtyStateTracker({ readSnapshot: () => draft });
  tracker.setBaseline();
  draft = { ...draft, streamWidth: "wide", activeSources: [], knowledgeRetentionDays: 60 };
  const afterSave = mergeSection(saved, draft, "reading");
  tracker.setBaseline(afterSave);
  assert.equal(tracker.refresh(), true);
  assert.deepEqual(afterSave.activeSources, ["x"]);
  draft = mergeSection(draft, afterSave, "sources");
  assert.equal(tracker.refresh(), true);
  assert.equal(draft.knowledgeRetentionDays, 60);
  assert.equal(draft.streamWidth, "wide");
  draft = mergeSection(draft, afterSave, "data");
  assert.equal(tracker.refresh(), false);
});
