import test from "node:test";
import assert from "node:assert/strict";
import { createTimelineActions } from "../internal/httpapi/web/timeline-actions.js";
import { createTimelineContent } from "../internal/httpapi/web/timeline-content.js";
import { createInboxUi } from "../internal/httpapi/web/inbox-ui.js";

test("Inbox distinguishes skipped comparisons, local decisions and attempted timeouts", t => {
  const old = globalThis.document;
  t.after(() => { if (old) globalThis.document = old; else delete globalThis.document; });
  globalThis.document = { createElement: () => ({ append(...children) { this.children = children; } }) };
  const ui = createInboxUi({ humanize: value => value });
  const label = (triggerReason, resolverInvoked = false, status = "bypassed") =>
    ui.buildEventResolutionDiagnostic({ status, triggerReason, resolverInvoked, provider: "local-index" }).children[2].textContent;
  assert.match(label("insufficient_resolver_time"), /Resolver skipped.*7 seconds/);
  assert.match(label("batch_ai_deadline", false, "completed"), /Resolver skipped.*deadline reached/);
  assert.match(label("batch_ai_deadline", true, "failed"), /Resolver invoked/);
  assert.match(label("exact_source_replays", false, "completed"), /Local fast path/);
});

test("unresolved overlap shows provenance and keeps manual review", t => {
  const old = globalThis.document;
  t.after(() => { if (old) globalThis.document = old; else delete globalThis.document; });
  globalThis.document = { createElement() { return {
    append(...children) { this.children = children; }, addEventListener() {}
  }; } };
  const actions = createTimelineActions({ humanize: value => value });
  const entry = { source: "linkedin", item: { author: "Reporter" },
    semanticEvent: { relation: "new_event", unresolved: true, confidence: 0 } };
  const [label, button] = actions.buildSemanticCorrectionActions(entry).children;
  assert.match(label.textContent, /Possible overlap.*linkedin.*Reporter/);
  assert.doesNotMatch(label.textContent, /new_event|confidence/);
  assert.equal(button.textContent, "Review event…");
  const content = createTimelineContent({ humanize: v => v, sourceLabel: v => v });
  entry.item.knowledgeDelta = "new_event";
  entry.item.confidence = 1;
  const [badge,,, origin] = content.buildBrief(entry).children;
  assert.equal(badge.textContent, "Possible overlap");
  assert.match(origin.textContent, /linkedin.*Reporter/);
  entry.semanticEvent.corrected = true;
  assert.match(actions.buildSemanticCorrectionActions(entry).children[0].textContent, /corrected by you/);
});
