import test from "node:test";
import assert from "node:assert/strict";
import { startQuestion } from "../internal/httpapi/web/discovery.js";
test("a question, one post and multiple posts need no topic", () => {
  const post = { item: { whatChanged: "Startup funding" } };
  assert.equal(startQuestion("  Where? ", []), "Where?");
  assert.equal(startQuestion(" ", []), "");
  assert.match(startQuestion("", [post]), /Startup funding/);
  assert.match(startQuestion("", [post, post]), /related posts/);
  assert.equal(startQuestion("My edit", [post]), "My edit");
});
