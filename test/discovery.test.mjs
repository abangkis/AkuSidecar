import test from "node:test";
import assert from "node:assert/strict";
import { sessionGuard, startQuestion } from "../internal/httpapi/web/discovery.js";
test("closing and changing scope invalidate all previous work", async () => {
  const guard = sessionGuard();
  const first = guard.begin();
  const second = guard.begin();
  assert.ok(first.aborted);
  assert.ok(!second.aborted);
  const late = Promise.resolve().then(() => second.aborted ? "discard" : "render");
  guard.cancel();
  assert.equal(await late, "discard");
});
test("a question, one post and multiple posts need no topic", () => {
  const post = { item: { whatChanged: "Startup funding" } };
  assert.equal(startQuestion("  Where? ", []), "Where?");
  assert.equal(startQuestion(" ", []), "");
  assert.match(startQuestion("", [post]), /Startup funding/);
  assert.match(startQuestion("", [post, post]), /related posts/);
  assert.equal(startQuestion("My edit", [post]), "My edit");
});

import { classify, groupMatches, localQuery } from "../internal/httpapi/web/discovery-model.js";
test("only automatic startup funding searches request contextual results", () => {
  const prompt = "Startup Funding Opportunities";
  const auto = localQuery(prompt, [{id:"seed"}], ["timeline"]);
  assert.equal(auto.startupFunding, true);
  assert.deepEqual(auto.queries, ["funding", "grant", "equity-free"]);
  assert.deepEqual(auto.seeds, [{kind:"timeline",id:"seed"}]);
  assert.deepEqual(auto.sources, ["timeline"]);
  assert.deepEqual(localQuery("Hibah untuk startup", [], []).queries, ["pendanaan","hibah","funding"]);
  assert.equal(localQuery("Research grants", [], []).startupFunding, undefined);
  assert.deepEqual(localQuery(prompt, [], ["candidate"], ["grant"]), {
    queries:["grant"], sources:["candidate"], seeds:[]
  });
});
test("offers, roundups and funding news retain reasons, reposts and different deadlines", () => {
  assert.equal(classify("A startup raised $3M"), "Background");
  assert.equal(classify("Applications closed"), "Background");
  assert.equal(classify("A list of grants"), "Roundup");
  assert.equal(classify("Apply for a grant"), "Application mentioned");
  const q = localQuery("startup funding", [{id:"0"}], ["candidate"]);
  const groups = groupMatches(["Grant by May 1","RT: Grant by May 1","Grant by May 5"].map((title,i) =>
    ({title,ref:{kind:"timeline",id:String(i)}})),q);
  assert.deepEqual(groups.map(g=>g.length), [2,1]);
  assert.equal(groups[0][0].reason,"Starting post");
  assert.equal(groups[1][0].reason,"grant");
});

import { uncertainties } from "../internal/httpapi/web/discovery-model.js";
test("publication dates never imply deadlines and conflicts stay visible", () => {
  assert.match(uncertainties([[{title:"Grant",publishedAt:"today"}]]),/No clear/);
  assert.match(uncertainties([[{title:"Apply by May 1"}],[{title:"Deadline: May 5"}]]),/may 1.*may 5/);
});

import { priority, rank } from "../internal/httpapi/web/discovery-model.js";
test("funding priorities retain unknowns and only explicit strict rules filter", () => {
  const groups = ["Deadline unclear", "Equity-free grant in Indonesia"].map(title => [{title}]);
  const soft = priority("Prioritize equity-free programs for Indonesian founders. Keep unclear deadlines visible.",false);
  const rows = rank(groups,[soft]);
  assert.deepEqual(rows.map(r=>r.excluded),[false,false]);
  assert.equal(rows[0].score,2);
  assert.match(rows[1].reason,/Check Indonesia/);
  assert.equal(rank(groups,[{...soft,strict:true}])[1].excluded,true);
});

import { refinePanel } from "../internal/httpapi/web/discovery-refine.js";

test("refinement and Undo compare against the last visible ranking and restore the scroll anchor", t => {
  const nodes = [];
  const dialog = { scrollTop: 100 };
  const previous = globalThis.document;
  t.after(() => {
    if (previous === undefined) delete globalThis.document;
    else globalThis.document = previous;
  });
  let top = 100;
  globalThis.document = {
    createElement(tag) {
      const node = {
        tag, append() {}, prepend() {}, replaceChildren() {}, setCustomValidity() {}, setAttribute() {},
        getBoundingClientRect: () => ({ top }),
      };
      nodes.push(node);
      return node;
    },
  };
  const groups = ["Grant", "Grant in Indonesia"].map((title, i) => [{ title, number: i + 1 }]);
  const results = { append() {}, closest: () => dialog };
  let rendered;
  refinePanel(results, groups, rows => { rendered = rows.flat(); top += 20; });
  const input = nodes.find(n => n.tag === "textarea");
  const apply = nodes.find(n => n.textContent === "Update findings");
  const undo = nodes.find(n => n.textContent === "Undo refinement");
  input.value = "Indonesia";
  apply.onclick();
  assert.deepEqual(rendered.map(hit => hit.number), [2, 1]);
  assert.match(rendered[0].priority, /Moved from 2 to 1/);
  assert.equal(dialog.scrollTop, 120);
  undo.onclick();
  assert.deepEqual(rendered.map(hit => hit.number), [1, 2]);
  assert.match(rendered[0].priority, /Moved from 2 to 1/);
  assert.equal(dialog.scrollTop, 140);
  assert.equal(undo.disabled, true);
});
