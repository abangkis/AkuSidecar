import test from "node:test";
import assert from "node:assert/strict";
import { recommendationExplanation as explain } from "../internal/httpapi/web/timeline-content.js";

test("selection receipts stay independent of personal context and current settings", () => {
  assert.equal(explain({selectionReason:"discovery"}).hint, "Exploration");
  assert.equal(explain({selectionReason:"preference_promotion"}).hint, "Local preferences");
  assert.match(explain({selectionReason:"baseline"}).message, /standard/);
  assert.match(explain({selectionReason:"protected"}).message, /reserved/);
  assert.match(explain({selectedByReader:true, selectionReason:"baseline"}).message, /Inbox/);
  assert.deepEqual(explain({selectionReason:"private", assessment:{rationale:"secret"}}), explain({}));
  assert.match(explain({}).message, /unavailable/);
});

test("evidence warnings take precedence over discovery", () => {
  assert.equal(explain({selectionReason:"discovery", semanticEvent:{unresolved:true}}).hint, "Possible overlap");
  assert.equal(explain({item:{knowledgeDelta:"contradiction"}}).hint, "Conflicting reports");
  assert.equal(explain({item:{evidenceState:"unverified"}}).hint, "Unverified evidence");
});
