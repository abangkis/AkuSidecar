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
