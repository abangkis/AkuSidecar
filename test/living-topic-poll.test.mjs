import test from "node:test";
import assert from "node:assert/strict";
import { createLivingTopicsUi } from "../internal/httpapi/web/living-topics-ui.js";

test("routing and understanding share one read without refreshing a busy editor", async t => {
  const timers = [], requests = [];
  const state = { currentView: "topics", livingTopics: { selectedId: "a", detail: {} } };
  const previous = globalThis.window;
  globalThis.window = { setTimeout: fn => timers.push(fn) };
  t.after(() => { if (previous) globalThis.window = previous; else delete globalThis.window; });
  let renders = 0;
  const ui = createLivingTopicsUi({
    state, $: () => { renders++; },
    api: async path => {
      requests.push(path);
      return { topic: { id: "a", routingStatus: "running", understandingStatus: "pending" } };
    },
  });
  ui.scheduleLivingTopicActivationPoll("a");
  ui.scheduleLivingTopicUnderstandingPoll("a");
  assert.equal(timers.length, 1);
  await timers.shift()();
  assert.deepEqual(requests, ["/api/living-topics/a"]);
  assert.equal(renders, 0);
  state.currentView = "timeline";
  await timers.shift()();
  assert.equal(timers.length, 0);
  assert.equal(requests.length, 1);
});
