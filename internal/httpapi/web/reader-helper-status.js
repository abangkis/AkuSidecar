// One tab-local observation. The extension owns request order and publishes only
// the latest click; a completed older request cannot replace a newer one.
(() => {
  const key = "akuReaderHelperStatus.v1";
  const outcomes = {
    broker_dispatch: ["pending", "transport_error", "result_unknown"],
    broker_admission: ["rejected"],
    helper_start: ["pending", "result_unknown"],
    helper_result: ["accepted", "rejected", "transport_error"],
  };
  function project(value) {
    if (typeof value?.requestId !== "string" || !/^broker_[a-f0-9]{32}$/.test(value.requestId)
        || typeof value.phase !== "string" || !Object.hasOwn(outcomes, value.phase) || !outcomes[value.phase].includes(value.outcome)) return null;
    return { requestId: value.requestId, phase: value.phase, outcome: value.outcome };
  }

  function render(row) {
    document.getElementById("reader-helper-id").textContent = row.requestId;
    document.getElementById("reader-helper-phase").textContent = row.phase;
    document.getElementById("reader-helper-outcome").textContent = row.outcome;
    document.getElementById("reader-helper-empty").hidden = true;
    document.getElementById("reader-helper-fields").hidden = false;
  }

  try {
    const saved = project(JSON.parse(sessionStorage.getItem(key)));
    if (saved) {
      // A reloaded document can no longer observe the previous document's reply.
      if (saved.outcome === "pending") saved.outcome = "result_unknown";
      render(saved);
    }
  } catch { /* Storage is optional. Live events still render. */ }

  window.addEventListener("message", (event) => {
    if (event.source !== window || event.origin !== location.origin || event.data?.type !== "AKU_BROWSER_READER_HELPER_STATUS") return;
    const row = project(event.data);
    if (!row) return;
    render(row);
    try { sessionStorage.setItem(key, JSON.stringify(row)); } catch { /* Keep the live result visible. */ }
  });
  window.postMessage({ type: "AKU_BROWSER_GET_READER_HELPER_STATUS" }, location.origin);
})();
