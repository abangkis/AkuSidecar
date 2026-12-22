import test from "node:test";
import assert from "node:assert/strict";
import { renderRecommendationSwitch } from "../internal/httpapi/web/recommendation-switch.js";

test("switch affects only next ranking and rejects a second click while saving", async () => {
  const button = { dataset: {} }, label = {};
  const state = { bootstrap: { nextRecommendation: "current-v1" } };
  const calls = [];
  const api = async (path, options) => {
    assert.equal(path, "/api/recommendation/next");
    assert.equal(options.method, "PUT");
    calls.push(options.body);
    return options.body;
  };
  renderRecommendationSwitch({ $: id => id === "#switch-recommendation" ? button : label, state, api, showError: assert.fail });
  assert.match(label.textContent, /Current \(deprecated\)/);
  await Promise.all([button.onclick(), button.onclick()]);
  assert.match(label.textContent, /New \(default\)/);
  assert.match(button.textContent, /Roll back to Current/);
  await button.onclick();
  assert.deepEqual(calls, [{ version: "new-repeated-v1" }, { version: "current-v1" }]);
  assert.match(label.textContent, /Current/);
});

test("uncertain save offers explicit recovery without automatic retry", async () => {
  const button = { dataset: {} }, label = {};
  const state = { bootstrap: { nextRecommendation: "current-v1" } };
  let errors = 0;
  renderRecommendationSwitch({ $: id => id === "#switch-recommendation" ? button : label, state,
    api: async () => { throw new Error("disconnected"); }, showError: () => errors++ });
  await button.onclick();
  assert.equal(errors, 1);
  assert.match(button.textContent, /Current/);
  assert.equal(button.disabled, false);
});
