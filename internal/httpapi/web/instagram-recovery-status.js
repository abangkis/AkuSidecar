// Page-local only. Never put signed URLs in attributes or diagnostics.
export const instagramResumeMs = 120_000;

export function createInstagramRecoveryStatus() {
  const records = new Map();
  const views = new WeakMap();

  function clear(key) {
    const record = records.get(key);
    if (!record) return;
    clearTimeout(record.timer);
    records.delete(key);
    redraw(key);
  }

  function render(view) {
    const { key, url, bar, label, retry } = view;
    const record = records.get(key);
    const phase = record?.phase;
    bar.hidden = !record || record.url !== url;
    if (bar.hidden) return;
    bar.dataset.phase = phase;
    retry.hidden = phase !== "failed";
    label.textContent = {
      waiting: "Waiting for collection",
      refreshing: "Refreshing video…",
      ready: "Ready to play",
      failed: "Video refresh failed.",
      limited: record.retrySeconds ? `Refresh limit reached. Retry in ${record.retrySeconds}s.` : "Refresh limit reached. Try again later.",
    }[phase];
    if (record.manual && (phase === "waiting" || phase === "refreshing")) {
      label.textContent = "Refresh still pending. Autoplay timed out. Select Play when ready.";
    }
  }

  function redraw(key) {
    for (const bar of document.querySelectorAll(".instagram-recovery")) {
      const view = views.get(bar);
      if (view?.key === key) render(view);
    }
  }

  function set(key, url, phase, retryAfter, resumeMs = instagramResumeMs) {
    if (!key) return;
    let record = records.get(key);
    if (phase === "waiting" || !record) {
      clear(key);
      if (records.size >= 64) clear(records.keys().next().value);
      record = { url, phase, manual: false };
      records.set(key, record);
      if (phase === "waiting") {
        record.timer = setTimeout(() => {
          record.manual = true;
          redraw(key);
        }, resumeMs);
      }
    }
    if (phase !== "waiting" && phase !== "refreshing") clearTimeout(record.timer);
    if (phase === "limited") {
      record.retrySeconds = Math.ceil(retryAfter / 1000);
      record.timer = setTimeout(() => {
        record.phase = "failed";
        redraw(key);
      }, retryAfter);
    }
    Object.assign(record, { url, phase });
    redraw(key);
  }

  function bind(shell, key, url, onRetry) {
    const bar = document.createElement("div");
    bar.className = "instagram-recovery";
    const label = document.createElement("span");
    label.setAttribute("role", "status");
    label.setAttribute("aria-atomic", "true");
    const retry = document.createElement("button");
    retry.type = "button";
    retry.textContent = "Retry";
    retry.addEventListener("click", () => {
      const current = records.get(key);
      if (current?.phase === "failed" && current.url === url) onRetry();
    });
    bar.append(label, retry);
    const view = { key, url, bar, label, retry };
    views.set(bar, view);
    render(view);
    shell.append(bar);
  }

  function phaseFor(key, url) {
    const record = records.get(key);
    return record?.url === url ? record?.phase : undefined;
  }
  return { bind, phaseFor, set, clear };
}
