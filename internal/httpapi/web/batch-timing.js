// A second animation frame estimates the first paint opportunity after DOM
// replacement. It does not wait for media download or smooth scrolling.
export function startBatchTiming({ api, placement, viewport = window, doc = document }) {
  const now = () => viewport.performance.now();
  const started = now();
  const sample = { placement };
  let phase = "status", since = started, sent = false;
  function mark(next, serverPageMs = 0) {
    // The combined reveal includes the server's page read. Split it out
    // without counting it twice. Transport and decoding stay in revealMs.
    const at = Math.max(since, now() - serverPageMs);
    sample[phase + "Ms"] = Math.round(at - since);
    since = at;
    phase = next;
  }
  function finish(outcome = phase + "_failed") {
    if (sent) return;
    sent = true;
    mark("done");
    const body = { ...sample, totalMs: Math.round(since - started), outcome };
    void api("/api/diagnostics/batch-timing", { method: "POST", body }).catch(() => {});
  }
  function afterRender(hasCard) {
    mark("frame");
    if (doc.hidden) return finish("hidden");
    const timeout = viewport.setTimeout(() => finish(doc.hidden ? "hidden" : "frame_timeout"), 3000);
    viewport.requestAnimationFrame(() => viewport.requestAnimationFrame(() => {
      if (sent) return;
      viewport.clearTimeout(timeout);
      finish(doc.hidden ? "hidden" : hasCard() ? "rendered" : "not_inline");
    }));
  }
  return { mark, finish, afterRender };
}
