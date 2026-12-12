import test from "node:test";
import assert from "node:assert/strict";
import { createAppLifecycle } from "../internal/httpapi/web/app-lifecycle.js";

test("deployment labels omit retired distribution and feed checks remain independent", async () => {
  const calls = [], pills = [];
  const state = { bootstrap: {} };
  const lifecycle = createAppLifecycle({
    state,
    $: () => ({ classList: { toggle() {} } }),
    setPill: (selector, label) => pills.push([selector, label]),
    api: async path => {
      calls.push(path);
      return path === "/api/auto-update/status" ? { autoUpdate: { enabled: true } } : { session: null };
    },
    renderAutoUpdateStatus() {},
    refreshLivingTopicNotificationProjection() {},
  });
  for (const [mode, expected] of [["development", "Development"], ["production-installed-app", "Production · Installed app"], ["production-store", "Mode invalid"]]) {
    lifecycle.renderDeployment({ mode });
    assert.deepEqual(pills.at(-1), ["#deployment-status", expected]);
  }
  await lifecycle.pollAutoUpdate();
  assert.deepEqual(calls, ["/api/auto-update/status", "/api/sessions/active"]);
  assert.deepEqual(state.bootstrap.autoUpdate, { enabled: true });
});
