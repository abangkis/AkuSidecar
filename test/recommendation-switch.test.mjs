import test from "node:test";
import assert from "node:assert/strict";
import { renderRecommendationSwitch } from "../internal/httpapi/web/recommendation-switch.js";

test("switch affects only next ranking and rejects a second click while saving", async () => {
  const button = { dataset: {} }, label = {};
  const state = { bootstrap: { nextRecommendation: "new-repeated-v1", personalValueAvailable: true, deployment: { mode: "development" } } };
  const calls = [];
  const api = async (path, options) => {
    assert.equal(path, "/api/recommendation/next");
    assert.equal(options.method, "PUT");
    calls.push(options.body);
    return options.body;
  };
  renderRecommendationSwitch({ $: id => id === "#switch-recommendation" ? button : id === "#recommendation-status" ? label : null, state, api, showError: assert.fail });
  assert.match(label.textContent, /New \(default\)/);
  await Promise.all([button.onclick(), button.onclick()]);
  assert.match(label.textContent, /Personal Value/);
  assert.match(button.textContent, /Use New/);
  await button.onclick();
  assert.deepEqual(calls, [{ version: "personal-value-v1" }, { version: "new-repeated-v1" }]);
  assert.match(label.textContent, /New/);
});

test("uncertain save offers explicit recovery without automatic retry", async () => {
  const button = { dataset: {} }, label = {};
  const state = { bootstrap: { nextRecommendation: "current-v1" } };
  let errors = 0;
  renderRecommendationSwitch({ $: id => id === "#switch-recommendation" ? button : id === "#recommendation-status" ? label : null, state,
    api: async () => { throw new Error("disconnected"); }, showError: () => errors++ });
  await button.onclick();
  assert.equal(errors, 1);
  assert.match(button.textContent, /Use New/);
  assert.equal(button.disabled, false);
});

test("no pilot by default, no fallback to Current and no switch outside dev", async () => {
  for (const [mode, enabled] of [["development", false], ["production", true]]) {
    const button = { dataset: {} }, label = {};
    const state = { bootstrap: { deployment: { mode }, nextRecommendation: "new-repeated-v1", personalValueAvailable: enabled } };
    const render = () => renderRecommendationSwitch({ $: id => id === "#switch-recommendation" ? button : id === "#recommendation-status" ? label : null, state, api: assert.fail, showError: assert.fail });
    render();
    assert.ok(button.hidden && button.disabled);
    await button.onclick();
    state.bootstrap.nextRecommendation = "future-v1";
    render();
    assert.equal(button.hidden, false);
    assert.match(button.textContent, /Use New/);
  }
});

test("prepared labels distinguish historical and unknown versions", async () => {
  const { preparedRecommendationLabel } = await import("../internal/httpapi/web/auto-update-ui.js");
  assert.deepEqual(["new-repeated-v1", "personal-value-v1", "current-v1", "other"].map(preparedRecommendationLabel),
    ["New", "Personal Value", "Current", "Unknown"]);
});
