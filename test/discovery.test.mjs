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
