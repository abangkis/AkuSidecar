import test from "node:test";
import assert from "node:assert/strict";
import { createSessionUi } from "../internal/httpapi/web/session-ui.js";
import { createAutoUpdateUi } from "../internal/httpapi/web/auto-update-ui.js";

function fixture() {
  const state = { bootstrap: { autoUpdate: { preparedBatches: [] } } };
  const node = {
    className: "", firstChild: null, setAttribute() {},
    classList: { contains: key => node.className.split(" ").includes(key) },
  };
  const $ = selector => selector === "#provider-notice" ? node : null;
  const clearNotice = () => { node.firstChild = null; };
  const setNoticeText = (notice, text) => { notice.firstChild = { text }; };
  const { showSessionOutcome } = createSessionUi({ $, state, clearNotice, setNoticeText });
  const { renderAutoUpdateStatus } = createAutoUpdateUi({ $, state, clearNotice, renderNativeReaderNotice() {} });
  const result = (itemCount = 0) => showSessionOutcome({ status: "completed", delivery: "prepared", itemCount });
  return { node, state, result, renderAutoUpdateStatus, setNoticeText };
}

test("an empty check cannot displace a waiting batch or another notification", () => {
  const { state, node, result } = fixture();
  state.bootstrap.autoUpdate.preparedBatches = [{ sessionId: "older" }];
  result();
  assert.equal(node.firstChild, null);
  result(2);
  assert.match(node.firstChild.text, /prepared 2 items/);
  const previous = node.firstChild;
  result();
  assert.equal(node.firstChild, previous);
});

test("a subsequent prepared batch retires only the original empty notice", () => {
  for (const replaced of [true, false]) {
    const { node, result, renderAutoUpdateStatus, setNoticeText } = fixture();
    result();
    assert.match(node.firstChild.text, /Update Inbox/);
    renderAutoUpdateStatus({ preparedBatches: [] });
    assert.ok(node.firstChild);
    if (replaced) setNoticeText(node, "Unrelated notice");
    renderAutoUpdateStatus({ preparedBatches: [{ sessionId: "new" }] });
    assert.equal(node.firstChild?.text, replaced ? "Unrelated notice" : undefined);
  }
});

test("empty preparation preserves independent errors even with no buffered batches", () => {
  const { node, result, setNoticeText } = fixture();
  node.className = "notice notice-danger";
  setNoticeText(node, "Backend unavailable");
  result();
  assert.equal(node.firstChild.text, "Backend unavailable");
});
