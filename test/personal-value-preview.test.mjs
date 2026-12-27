import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { renderRecommendationSwitch } from "../internal/httpapi/web/recommendation-switch.js";

test("G3 offers rollback without starting or polling the old shadow", async () => {
  const html = readFileSync(new URL("../internal/httpapi/web/index.html", import.meta.url), "utf8");
  assert.doesNotMatch(html, /personal-value-preview|data-preview-start|Compare next evaluation/);
  assert.match(html, /id="personal-value-trial"/);
  const button = { dataset: {} }, label = {}, detail = {};
  const elements = { "#switch-recommendation": button, "#recommendation-status": label, "#recommendation-detail": detail };
  const state = { bootstrap: { deployment: {mode:"development"}, personalValueAvailable:true, nextRecommendation:"personal-value-v1" } };
  const calls = [];
  renderRecommendationSwitch({
    $: key => { assert.notEqual(key, "#personal-value-preview"); return elements[key]; }, state,
    api: async (path, options) => { calls.push([path,options.method,options.body.version]); return options.body; },
    showError: assert.fail
  });
  assert.deepEqual(calls, []);
  assert.match(label.textContent, /Personal Value/);
  assert.match(button.textContent, /Use New/);
  await button.onclick();
  assert.deepEqual(calls, [["/api/recommendation/next","PUT","new-repeated-v1"]]);
  assert.match(label.textContent, /New/);
});
