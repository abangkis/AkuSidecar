import test from "node:test";
import assert from "node:assert/strict";
import { contextGroups, contextPath, contextSources, contextSection, conversationRows } from "../internal/httpapi/web/context-sections.js";

test("a conversation omits inline quotes and displays a shared parent only once", () => {
  const parent = { kind: "comment", id: "42" };
  const target = { kind: "comment", id: "51", permalink: "https://example.test/comment/51" };
  const first = { kind: "feed_reply", target, parent };
  const second = { ...first, target: { kind: "comment", id: "61" } };
  const missing = { kind: "feed_comment", target: { kind: "comment", availability: "reference_only" } };
  const rows = conversationRows([{ kind: "quotes", target }, first, second, first,
    { kind: "feed_comment", target: { permalink: target.permalink } },
    { kind: "feed_comment", target: parent }, missing]);
  assert.deepEqual(rows, [first, { ...second, parentAlreadyShown: true }, missing]);
  assert.ok(!second.parentAlreadyShown);
  assert.equal(contextSection("Follow-up", []), null);
});

test("independent Saved and Library claims are displayed together only on the owning result", () => {
  const history = { item: { id: "1" } };
  const both = { item: { id: "2", saved: true, permanentKeep: true } };
  const groups = contextGroups({ matches: [history, both] });
  assert.deepEqual(groups.history, [{ match: history, label: "" }]);
  assert.deepEqual(groups.knowledge, [{ match: both, label: "Saved · Library" }]);
});

test("scope is stable on local reads and relationship feedback, including opt-out of every source", () => {
  const all = new Set(contextSources.map(([key]) => key));
  assert.equal(contextPath("/x?limit=3", all), "/x?limit=3");
  assert.equal(contextPath("/x?limit=3", new Set()), "/x?limit=3&include=");
  assert.equal(contextPath("/x", new Set(["topics", "history"])), "/x?include=history%2Ctopics");
});
