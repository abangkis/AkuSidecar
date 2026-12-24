import test from "node:test";
import assert from "node:assert/strict";
import { ruleSummary, rulePreview, bindReaderRules } from "../internal/httpapi/web/reader-rules.js";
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

function correction(initial = []) {
  const calls = [];
  let saved = { revision: "", rules: initial };
  function element(tag) {
    return { tag, children: [], append(...items) { this.children.push(...items); },
      addEventListener(key, fn) { this[key] = fn; }, classList: { toggle() {} }, setAttribute() {} };
  }
  const ui = createTimelineFeedbackUI({ document: {createElement:element}, feedbackButton:element,
    api: async (path, options) => {
      assert.equal(path,"/api/recommendation/rules");
      calls.push(options?.method ?? "GET");
      if (options) {
        assert.equal(options.body.revision, saved.revision);
        saved = { ...options.body, revision: String(calls.length) };
      }
      return saved;
    }, showError:assert.fail });
  const row = ui.build({source:"x", assessment:{topicTags:["a"]}});
  assert.equal(calls.length,0);
  const panel = row.children[2];
  panel.open = true;
  const [, hint, topic, reason, notice, apply, cancel, undo] = panel.children;
  assert.match(hint.textContent, /rates this post/);
  assert.doesNotMatch(JSON.stringify(reason.children), /Just this post/);
  topic.value = "a"; reason.value = "known";
  return { calls, panel, reason, notice, apply, cancel, undo, read: () => saved };
}

test("preview before writing, never silently replace a rule, undo only this correction", async () => {
  const other = feedbackRule("instagram", "A", "project");
  const { calls, apply, notice, undo, read } = correction([other]);
  await apply.click();
  assert.deepEqual(calls, ["GET"]);
  assert.match(notice.textContent, /“a” on X until/);
  assert.match(notice.textContent, /locked rules/);
  assert.match(notice.textContent, /Other tags/);
  const preview = notice.textContent;
  await apply.click();
  assert.ok(preview.includes(new Date(read().rules[1].until).toLocaleString()));
  assert.equal(read().rules[1].familiar,true);
  await apply.click();
  assert.deepEqual(calls,["GET","PUT","GET"]);
  assert.match(notice.textContent, /Active rule/);
  await undo.click();
  assert.deepEqual(read().rules,[other]);
  assert.equal(undo.hidden,true);
});

test("cancel, changed direction and collapsed details discard a preview without writing", async () => {
  const { calls, panel, reason, apply, notice, cancel } = correction();
  await apply.click();
  reason.value = "neutral";
  reason.change();
  await apply.click();
  assert.match(notice.textContent, /Ignore learned preferences/);
  cancel.click();
  assert.equal(panel.open,false);
  assert.equal(notice.textContent,"");
  panel.open = true;
  await apply.click();
  panel.open = false;
  panel.toggle();
  panel.open = true;
  await apply.click();
  assert.deepEqual(calls, ["GET","GET","GET","GET"]);
});

test("undo refuses a newer revision", async () => {
  const { apply, undo, notice, read, calls } = correction();
  await apply.click();
  await apply.click();
  read().revision = "another-edit";
  await undo.click();
  assert.match(notice.textContent,/Rules changed/);
  assert.deepEqual(calls, ["GET","PUT","GET"]);
});

test("preview follows normalized topic, source overrides, paused masks and expiry", () => {
  const local = feedbackRule("x","AI news","later",0);
  const broad = { ...local, source:"all", topic:" ai  NEWS ", layer:"durable", until:null };
  const paused = { ...local, enabled:false };
  const end = Date.parse(local.until);
  assert.match(rulePreview(local,[broad],0).text,/overrides the all-source rule/);
  assert.match(rulePreview(broad,[paused],end-1).text,/even when paused: X/);
  assert.doesNotMatch(rulePreview(broad,[paused],end).text,/overrides/);
  assert.match(rulePreview(local,[],end).error,/future/);
  assert.match(rulePreview({...broad,source:"x"},[local],end).error,/Expired rule/);
  assert.match(rulePreview({...local,until:null},[],0).error,/end date/);
  assert.match(rulePreview(broad,[],0).text,/no expiry/);
});

test("settings keeps the exact expiry on edits and previews changes before submitting", async t => {
  const until = new Date(Date.now() + 86400000);
  until.setSeconds(42, 123);
  const original = { ...feedbackRule("x", "news", "later"), until: until.toISOString() };
  let saved = { revision: "v1", rules: [original] };
  const element = () => ({ children: [], append(...items) { this.children.push(...items); } });
  const previous = globalThis.document;
  globalThis.document = { createElement: element };
  t.after(() => { if (previous) globalThis.document = previous; else delete globalThis.document; });
  const fields = Object.fromEntries(Object.keys(original).map(k => [k, { focus() {} }]));
  const form = { elements: fields, reset() { this.onreset(); } };
  const list = { ...element(), replaceChildren() { this.children = []; } };
  const preview = {};
  const panel = { open: true, querySelector: key => ({
    form, "[data-rules-list]": list, "[data-rules-status]": {}, "[data-rule-preview]": preview
  })[key] };
  const api = async (_, options) => {
    if (options.method) saved = options.body;
    return saved;
  };
  bindReaderRules({ $: () => panel, api, showError: assert.fail });
  await panel.ontoggle();
  list.children[0].children[1].children[0].onclick();
  fields.source.value = "instagram";
  form.oninput();
  assert.match(preview.textContent, /Replaces “news” on X.*Instagram/);
  form.reset();
  assert.equal(preview.textContent, "");
  assert.equal(saved.rules[0].source, "x");
  list.children[0].children[1].children[0].onclick();
  fields.direction.value = "more";
  form.oninput();
  assert.match(preview.textContent, /Raise priority/);
  await form.onsubmit({ preventDefault() {} });
  assert.deepEqual(saved.rules, [{ ...original, direction: "more" }]);
});

test("load only on demand and clear private edits when closed", async () => {
  const fields = {layer:{},until:{}};
  const form = {elements:fields, reset(){this.onreset();}};
  const list = { replaceChildren(){} };
  const panel = {querySelector:key=>({"form":form,"[data-rules-list]":list,"[data-rules-status]":{},"[data-rule-preview]":{}}[key])};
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
