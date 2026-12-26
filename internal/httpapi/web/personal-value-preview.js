const path = "/api/diagnostics/personal-value-preview";
const bindings = new WeakMap();

const statusText = {
  off: "No comparison running. New stays active.",
  waiting: "Waiting for the next normal New evaluation. Refresh after a batch.",
  comparing: "Comparing the same candidates locally.",
  incomplete: "The candidate data could not be paired. No conclusion is available.",
  empty: "No candidates were evaluated for this source.",
  timeout: "The comparison exceeded its time limit. Results were discarded.",
};

function renderReport(root, report) {
  root.replaceChildren();
  const add = (tag, text, parent = root) => {
    const node = root.ownerDocument.createElement(tag);
    node.textContent = text;
    parent.append(node);
    return node;
  };
  if (report.Passive) {
    const s = report.Passive;
    const until = new Date(report.Expires).toLocaleString();
    add("strong", "Passive comparison · " + s.Pairs + " of " + s.Target + " source evaluations");
    add("p", (report.Status === "finished" ? "Collection finished." : "Observing regular New evaluations only.") +
      " Anonymous totals expire " + until + " or on restart. Refresh to check progress.");
    add("p", "New selected " + s.New + " · Personal Value would select " + s.Personal +
      " · " + s.Added + " added · " + s.Removed + " removed");
    const warning = add("p", "Protected missed " + s.LostProtected + " of " + s.Protected +
      " · Urgent missed " + s.LostUrgent + " of " + s.Urgent);
    if (s.LostProtected) warning.className = "value-warning";
    if (!s.Protected) add("p", "No protected selections observed yet.");
    add("p", "Skipped evaluations · Empty " + s.Empty + " · Incomplete " + s.Incomplete +
      " · Timed out " + s.Timeout + " · Busy " + s.Busy);
    return;
  }
  if (report.Status !== "ready") {
    add("p", statusText[report.Status] || "Comparison unavailable.");
    return;
  }
  add("strong", report.Source + " · " + report.Candidates + " candidates · " +
    report.Excluded + " previously delivered");
  add("p", "New selected " + report.New + " · Personal Value would select " + report.Personal +
    " · " + report.Added + " added · " + report.Removed + " removed");
  if (report.LostProtected) {
    add("p", "Review before pilot. Personal Value missed " + report.LostProtected +
      " protected selection(s) from New.").className = "value-warning";
  }
  add("p", "Distinct topic tags · New " + report.NewTopics + " · Personal Value " +
    report.PersonalTopics + ". Actual usefulness and discovery remain unknown.");
  if (report.Examples?.length) {
    const list = add("ol", "");
    for (const pair of report.Examples) {
      const describe = (picked, reason) => (picked ? "selected" : "skipped") +
        " (" + reason.replaceAll("_", " ") + ")";
      add("li", "Candidate " + pair.Position + " · New " + describe(pair.New, pair.BaselineReason) +
        " · Personal Value " + describe(pair.Personal, pair.Reason), list);
    }
  }
  add("p", "One source before Timeline composition. Snapshot " + report.SnapshotUS +
    " µs · total " + report.ElapsedUS + " µs. No cards were changed.");
}

export function bindValuePreview({ $, state, api }) {
  const root = $("#personal-value-preview");
  if (!root?.querySelector) return;
  const previous = bindings.get(root);
  const enabled = state.bootstrap?.deployment?.mode === "development";
  root.hidden = !enabled;
  const epoch = state.bootstrap?.instanceEpoch;
  const version = state.bootstrap?.nextRecommendation;
  if (enabled && previous && previous.epoch === epoch && previous.version === version) return;
  previous?.dispose();
  bindings.delete(root);
  if (!enabled) return;
  const start = root.querySelector("[data-preview-start]");
  const refresh = root.querySelector("[data-preview-refresh]");
  const clear = root.querySelector("[data-preview-clear]");
  const output = root.querySelector("[data-preview-report]");
  const controls = [start, refresh, clear];
  let disposed = false, busy = false, timer;
  function reset() {
    clearTimeout(timer);
    output.replaceChildren();
    start.disabled = true;
  }
  function show(report) {
    reset();
    const isNew = state.bootstrap?.nextRecommendation === "new-repeated-v1";
    start.disabled = report.Status !== "off" || !isNew;
    if (report.Status === "off" && !isNew) {
      output.textContent = "Only New evaluations can be compared. Your current choice is unchanged.";
      return;
    }
    renderReport(output, report);
    if (report.Status !== "off" && report.Expires) {
      timer = setTimeout(() => {
        reset();
        output.textContent = "Preview expired. Refresh to check availability.";
      }, Math.max(0, Math.min(report.Passive ? 86400000 : 900000, Date.parse(report.Expires) - Date.now())));
    }
  }
  async function request(method) {
    if (busy || disposed) return;
    busy = true;
    for (const el of controls) el.disabled = true;
    const options = { method };
    if (method === "POST") options.body = { consent: "compare-one-new-evaluation" };
    try {
      const report = await api(path, options);
      if (!disposed && root.open) show(report);
    } catch {
      if (!disposed) {
        reset();
        output.textContent = "Could not verify the preview. Refresh before trying again.";
      }
    } finally {
      busy = false;
      if (!disposed) refresh.disabled = clear.disabled = false;
    }
  }
  root.ontoggle = () => root.open ? request("GET") : reset();
  start.onclick = () => request("POST");
  refresh.onclick = () => request("GET");
  clear.onclick = () => request("DELETE");
  bindings.set(root, { epoch, version, dispose() {
    disposed = true;
    reset();
    root.ontoggle = start.onclick = refresh.onclick = clear.onclick = null;
  } });
  if (root.open) void request("GET");
}
