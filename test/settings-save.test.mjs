import test from "node:test";
import assert from "node:assert/strict";
import { createSettingsFeature, settingsRefreshPlan } from "../internal/httpapi/web/settings-feature.js";
import { createDirtyStateTracker } from "../internal/httpapi/web/settings-dirty-state.js";

test("reading preferences do not rebuild posts or reload the scheduler", () => {
  const before = { streamWidth: "compact", activeSources: ["x"], singleImageFit: "cover" };
  const next = { ...before, activeSources: ["x"], streamWidth: "social", singleImageFit: "contain" };
  assert.deepEqual(settingsRefreshPlan(before, next), { readingOnly: true, timeline: false, schedule: false });
  for (const key of ["defaultPresentation", "timelineCapacity", "aiDetectionEnabled", "aiDetectionPresentation",
    "semanticEventMode", "knowledgeRetentionDays", "knowledgeStorageLimitMb", "activeSources"]) {
    assert.equal(settingsRefreshPlan(before, { ...next, [key]: 1 }).timeline, true, key);
  }
  for (const key of ["autoUpdateEnabled", "preparedBatchLimit", "nextBatchBehavior"]) {
    assert.deepEqual(settingsRefreshPlan(before, { ...next, [key]: 1 }),
      { readingOnly: false, timeline: false, schedule: true });
  }
});

test("saving the width preserves edits made while the request is pending", async t => {
  const old = globalThis.document;
  t.after(() => { if (old === undefined) delete globalThis.document; else globalThis.document = old; });
  globalThis.document = { querySelector: () => null, querySelectorAll: () => [] };
  const elements = new Map();
  function $(key) {
    if (!elements.has(key)) elements.set(key, { value: "", dataset: {}, classList: { toggle() {} }, setAttribute() {} });
    return elements.get(key);
  }
  const state = { bootstrap: { settings: { streamWidth: "compact" } } };
  const calls = [];
  let resolve;
  const feature = createSettingsFeature({
    $, state, LOAD_PROFILE_PRESETS: {}, RELEASE_REASONING_DEFAULTS: {},
    getSettingsDirty: () => dirty,
    api: path => { calls.push(path); return new Promise(done => { resolve = done; }); },
    showError: error => { throw error; },
  });
  const dirty = createDirtyStateTracker({ readSnapshot: () => feature.readSettingsDraft(), onChange: feature.renderSettingsDirtyState });
  $("#stream-width").value = "compact";
  dirty.setBaseline();
  $("#stream-width").value = "social";
  dirty.refresh();
  const pending = feature.persistSettings({ streamWidth: "social" });
  $("#stream-width").value = "wide";
  dirty.refresh();
  assert.equal($("#save-runtime-settings").disabled, true);
  resolve({ settings: { streamWidth: "social" } });
  await pending;
  assert.equal(state.bootstrap.settings.streamWidth, "social");
  assert.equal($("#stream-width").value, "wide");
  assert.ok(dirty.isDirty());
  assert.equal($("#save-runtime-settings").disabled, false);
  assert.deepEqual(calls, ["/api/settings"]);
});
