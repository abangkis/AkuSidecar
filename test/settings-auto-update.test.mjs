import test from "node:test";
import assert from "node:assert/strict";
import { createSettingsFeature } from "../internal/httpapi/web/settings-feature.js";
import { createAppLifecycle } from "../internal/httpapi/web/app-lifecycle.js";
import { schedulerSnapshot } from "../internal/httpapi/web/auto-update-refresh.js";

function fixture(t) {
  const old = globalThis.document;
  t.after(() => { if (old === undefined) delete globalThis.document; else globalThis.document = old; });
  globalThis.document = { querySelector: () => null, querySelectorAll: () => [] };
  const elements = new Map();
  function $(key) {
    if (!elements.has(key)) elements.set(key, { value: "", dataset: {} });
    return elements.get(key);
  }
  const requests = [], issues = [];
  const state = {
    bootstrap: { settings: { preparedBatchMaxAgeHours: 24 }, autoUpdate: { enabled: true } },
    settingsSections: { active: "updates", acknowledge() {}, sync(busy) { state.busy = busy; } },
  };
  const deps = {
    $, state, LOAD_PROFILE_PRESETS: {}, RELEASE_REASONING_DEFAULTS: {},
    getSettingsDirty: () => ({ isDirty: () => false }),
    syncAutoUpdateModeSettings() {}, renderAutoUpdateStatus() {}, refreshLivingTopicNotificationProjection() {},
    showError: error => issues.push(error),
    api(path, options) {
      if (path === "/api/settings") return Promise.resolve({ settings: options.body.settings });
      if (path === "/api/sessions/active") return Promise.resolve({ session: null });
      assert.equal(path, "/api/auto-update/status");
      return new Promise((resolve, reject) => requests.push({ resolve, reject }));
    },
  };
  const feature = createSettingsFeature(deps);
  return { state, requests, issues, $, poll: createAppLifecycle(deps).pollAutoUpdate,
    save: hours => feature.persistSettings({ preparedBatchMaxAgeHours: hours }) };
}

test("Save releases navigation while telemetry is pending and polling shares the read", async t => {
  const { save, state, requests, poll, $ } = fixture(t);
  await save(48);
  assert.equal(state.busy, false);
  assert.equal($("#runtime-settings-status").textContent, "Saved");
  assert.equal(state.bootstrap.settings.preparedBatchMaxAgeHours, 48);
  const pending = poll();
  assert.equal(requests.length, 1);
  requests[0].resolve({ autoUpdate: { enabled: false } });
  await pending;
  assert.equal(state.bootstrap.autoUpdate.enabled, false);
});

test("a late poll or earlier Save cannot replace a newer scheduler snapshot", async t => {
  const { save, state, requests, poll } = fixture(t);
  const activityCurrent = schedulerSnapshot(state);
  const first = poll();
  await save(48);
  await save(72);
  const last = poll();
  assert.equal(requests.length, 3);
  requests[2].resolve({ autoUpdate: { version: 3 } });
  await last;
  requests[1].resolve({ autoUpdate: { version: 2 } });
  requests[0].resolve({ autoUpdate: { version: 1 } });
  await first;
  assert.equal(activityCurrent(), false);
  assert.equal(state.bootstrap.autoUpdate.version, 3);
});

test("failed telemetry leaves Saved intact and a later poll recovers", async t => {
  const { save, state, requests, poll, $, issues } = fixture(t);
  await save(48);
  const pending = poll();
  requests[0].reject(Error("offline"));
  await pending;
  assert.equal($("#runtime-settings-status").textContent, "Saved");
  assert.equal(state.bootstrap.autoUpdate.enabled, true);
  assert.deepEqual(issues, []);
  const retry = poll();
  requests[1].resolve({ autoUpdate: { enabled: false } });
  await retry;
  assert.equal(state.bootstrap.autoUpdate.enabled, false);
});

test("a batch update during telemetry refresh keeps its queue", async t => {
  const { save, state, requests, poll } = fixture(t);
  await save(48);
  const pending = poll();
  state.bootstrap.autoUpdate = { preparedBatches: [] };
  requests[0].resolve({ autoUpdate: { preparedBatches: [{ sessionId: "old" }] } });
  await pending;
  assert.deepEqual(state.bootstrap.autoUpdate.preparedBatches, []);
});
