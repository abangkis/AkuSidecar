import test from "node:test";
import assert from "node:assert/strict";
import { createTopicCriteriaDrafts } from "../internal/httpapi/web/topic-criteria-drafts.js";

test("criteria survive polls, failed saves, and switches, without carrying across topics", () => {
  const nodes = {};
  const $ = selector => nodes[selector] ??= {};
  const drafts = createTopicCriteriaDrafts($);
  const a = { id: "a", name: "Funding" };
  drafts.render(a);
  const form = $("#living-topic-rename-form");
  const fields = ["rename-name", "description", "aliases", "includes", "excludes"]
    .map(field => $("#living-topic-" + field));
  const values = ["Grants", "Check deadlines", "seed, angel", "APAC", "expired"];
  fields.forEach((node, i) => { node.value = values[i]; });
  form.oninput();
  drafts.onSaved(a.id); // failed request, no acknowledgment
  drafts.render({ id: "b", name: "Other" });
  assert.deepEqual(fields.map(node => node.value), ["Other", "", "", "", ""]);
  drafts.render(a);
  assert.deepEqual(fields.map(node => node.value), values);
  const acknowledge = drafts.onSaved(a.id);
  fields[1].value = "Edited during save";
  form.oninput();
  acknowledge();
  drafts.render(a);
  assert.equal(fields[1].value, "Edited during save");
  drafts.onSaved(a.id)();
  drafts.render({ ...a, description: "Saved purpose" });
  assert.equal(fields[1].value, "Saved purpose");
});
