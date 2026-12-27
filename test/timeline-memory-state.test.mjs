import test from "node:test";
import assert from "node:assert/strict";

import {
  buildTimelineReadLaterPath,
  timelineReadLaterConfirmation,
  buildTimelineKeepPath,
  timelineKeepConfirmation,
} from "../internal/httpapi/web/timeline-memory-state.js";

test("Timeline Read later sends only an encoded Timeline id and stays source-dependent when needed", () => {
  assert.equal(buildTimelineReadLaterPath("timeline/one"), "/api/timeline/timeline%2Fone/read-later");
  assert.equal(buildTimelineReadLaterPath(""), "");
  const item = { whatChanged: "A very long summary".repeat(60), whyItMatters: "Private context" };
  assert.equal(timelineReadLaterConfirmation({ item, evidence: { text: "Captured" } }),
    "Saves the text on this device. Library stays unchanged.");
  for (const evidence of [null, {}, { text: "  " }]) {
    assert.equal(timelineReadLaterConfirmation({ item, evidence }),
      "Saves only a source reference. Library stays unchanged.");
  }
});

test("Timeline Keep sends only an encoded Timeline id and explains local retention", () => {
  assert.equal(buildTimelineKeepPath("timeline/one"), "/api/timeline/timeline%2Fone/keep-full-copy");
  assert.equal(buildTimelineKeepPath(""), "");
  const confirmation = timelineKeepConfirmation({ item: { whatChanged: "A bounded update" } });
  assert.match(confirmation, /A bounded update/);
  assert.match(confirmation, /full copy/);
  assert.match(confirmation, /bounded text locally/);
});
