import test from "node:test";
import assert from "node:assert/strict";
import { ruleSummary, bindReaderRules } from "../internal/httpapi/web/reader-rules.js";
import { feedbackRule, createTimelineFeedbackUI } from "../internal/httpapi/web/timeline-feedback.js";

test("a reason is scoped to one source and expires at exactly seven days", () => {
  const week = 7 * 86400000;
  for (const [reason, direction] of [["known","neutral"],["later","less"],["project","more"],["neutral","neutral"]]) {
    const rule = feedbackRule("linkedin","AI",reason,0);
    assert.equal(rule.source, "linkedin");
    assert.equal(rule.direction, direction);
    assert.equal(rule.familiar, reason === "known");
    assert.equal(rule.locked, true);
    assert.match(ruleSummary(rule, week-1), /^Active/);
    assert.match(ruleSummary(rule, week), /^Expired/);
    assert.match(ruleSummary({...rule, enabled:false},0), /^Paused/);
  }
});

test("optional correction only touches local rules and never silently overwrites a rule", async () => {
  const calls = [];
  let saved = { revision: "", rules: [] };
  function element(tag) {
    return { tag, children: [], append(...items) { this.children.push(...items); },
      addEventListener(key, fn) { this[key] = fn; }, classList: { toggle() {} }, setAttribute() {} };
  }
  const ui = createTimelineFeedbackUI({ document: {createElement:element}, feedbackButton:element,
    api: async (path, options) => {
      assert.equal(path,"/api/recommendation/rules");
      calls.push(options?.method ?? "GET");
      if (options) saved = options.body;
      return saved;
    }, showError:assert.fail });
  const row = ui.build({source:"x", assessment:{topicTags:["a"]}});
  assert.equal(calls.length,0);
  const [, , topic, reason, apply] = row.children[2].children;
  topic.value = "a"; reason.value = "known";
  await apply.click();
  await apply.click();
  assert.deepEqual(calls,["GET","PUT","GET"]);
  assert.equal(saved.rules.length,1);
  assert.equal(saved.rules[0].familiar,true);
});

test("load only on demand and clear private edits when closed", async () => {
  const fields = {layer:{},until:{}};
  const form = {elements:fields, reset(){this.onreset();}};
  const list = { replaceChildren(){} };
  const panel = {querySelector:key=>({"form":form,"[data-rules-list]":list,"[data-rules-status]":{}}[key])};
  let calls=0;
  bindReaderRules({$:()=>panel,api:async()=>{calls++;return {revision:"",rules:[]}},showError:assert.fail});
  assert.equal(calls,0);
  panel.open=true; await panel.ontoggle();
  fields.layer.value="temporary";fields.layer.onchange();
  assert.equal(fields.until.required,true);
  panel.open=false;await panel.ontoggle();
  assert.equal(fields.until.required,false);
  await form.onsubmit({preventDefault(){}});
  assert.equal(calls,1);
});
