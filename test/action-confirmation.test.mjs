import test from "node:test";
import assert from "node:assert/strict";
import { readdir, readFile } from "node:fs/promises";
import { createAutoUpdateUi } from "../internal/httpapi/web/auto-update-ui.js";

test("web actions avoid browser dialogs and keep Settings unload protection", async () => {
  const web = new URL("../internal/httpapi/web/", import.meta.url);
  for (const file of await readdir(web)) {
    if (!file.endsWith(".js")) continue;
    const source = await readFile(new URL(file, web), "utf8");
    assert.doesNotMatch(source, /\b(?:window|globalThis)\.(?:alert|confirm|prompt)\s*\(/, file);
    if (file === "app.js") assert.match(source, /beforeunload[\s\S]*settingsDirty\.isDirty\(\)/);
  }
});

test("a confirmation cannot authorize a replacement pause, a new budget or an active session", async () => {
  const status = { state: "usage_limit_paused", usageLimitPausedAt: "first", sourceCapturePause: { id: "p1" } };
  const state = { bootstrap: { autoUpdate: status } };
  const button = { closest: () => button };
  const calls = [];
  const ui = createAutoUpdateUi({ state, $: () => button, confirmAction: async () => true,
    api: path => calls.push(path), showError: assert.fail });
  const pause = ui.confirmXCaptureRecovery();
  status.sourceCapturePause = { id: "p2" };
  await pause;
  const restore = ui.handleAutoUpdateTimelineAction();
  status.usageLimitPausedAt = "second";
  await restore;
  const reset = ui.resetAutoUpdateBudget();
  status.lastManualBudgetResetAt = "now";
  await reset;
  const next = ui.resetAutoUpdateBudget();
  state.session = {};
  await next;
  assert.deepEqual(calls, []);
});

test("a failed quota reset unlocks the control and retries only after another confirmation", async () => {
  let decisions = 0;
  let calls = 0;
  const failures = [];
  const button = { closest: () => button };
  const ui = createAutoUpdateUi({ state: {}, $: () => button,
    confirmAction: async () => ++decisions !== 2,
    api: async () => { calls++; throw Error("offline"); },
    showError: error => failures.push(error.message) });
  await Promise.all([ui.resetAutoUpdateBudget(), ui.resetAutoUpdateBudget()]);
  assert.equal(button.disabled, false);
  assert.equal(calls, 1);
  await ui.resetAutoUpdateBudget();
  assert.equal(calls, 2);
  assert.deepEqual(failures, ["offline", "offline"]);
});
