import test from "node:test";
import assert from "node:assert/strict";
import { bindSettingsSections, sectionFields } from "../internal/httpapi/web/settings-sections.js";
import { createProviderSetupUi } from "../internal/httpapi/web/provider-setup-ui.js";

test("only entering AI starts a Settings provider check", t => {
  const previous = globalThis.document;
  t.after(() => { if (previous === undefined) delete globalThis.document; else globalThis.document = previous; });
  const node = { addEventListener() {}, scrollIntoView() {}, setAttribute() {}, getAttribute() { return ""; }, classList: { toggle() {} } };
  const buttons = Object.keys(sectionFields).map(settingsNav => ({ ...node, dataset: { settingsNav } }));
  globalThis.document = { querySelectorAll: () => buttons };
  const tracker = { getBaselineKey: () => "{}", getCurrentKey: () => "{}" };
  let checks = 0;
  const sections = bindSettingsSections({ $: () => node, tracker, loadStorage() {}, checkProviders() { checks++; } });
  for (const key of Object.keys(sectionFields)) if (key !== "ai") sections.select(key);
  assert.equal(checks, 0);
  sections.sync(true);
  sections.select("ai");
  assert.equal(checks, 0);
  sections.sync(false);
  sections.select("ai");
  sections.select("ai");
  assert.equal(checks, 1);
  sections.select("updates");
  sections.select("ai");
  assert.equal(checks, 2);
});

test("late readiness failures respect the active category and onboarding dialog", async () => {
  const state = { bootstrap: {}, currentView: "settings", settingsSections: { active: "ai" } };
  const status = { textContent: "Saved" }, dialog = { open: false }, error = {};
  const nodes = { "#runtime-settings-status": status, "#onboarding-provider-dialog": dialog, "#onboarding-provider-error": error };
  let reject, calls = 0;
  const ui = createProviderSetupUi({ state, $: key => nodes[key], api: () => {
    calls++;
    return new Promise((_, fail) => { reject = fail; });
  } });
  const check = ui.refreshReasoningProviderReadiness();
  assert.equal(await ui.refreshReasoningProviderReadiness(), false);
  assert.equal(calls, 1);
  state.settingsSections.active = "updates";
  reject(Error("offline"));
  await check;
  assert.equal(status.textContent, "Saved");
  dialog.open = true;
  const next = ui.refreshReasoningProviderReadiness();
  reject(Error("check failed"));
  await next;
  assert.equal(error.textContent, "check failed");
  assert.equal(status.textContent, "Saved");
  assert.equal(calls, 2);
});
