const endpoint = "/api/recommendation/rules";

export function ruleSummary(rule, now = Date.now()) {
  const end = rule.until && new Date(rule.until);
  const status = end && end.getTime() <= now ? "Expired" : rule.enabled ? "Active" : "Paused";
  const rank = { more: "higher priority", less: "lower priority", neutral: "neutral" }[rule.direction];
  return [status, rule.topic, rule.source, rule.layer, rank, rule.familiar && "familiar",
    rule.locked && "locked", end && "until " + end.toLocaleString()].filter(Boolean).join(" · ");
}

export function bindReaderRules({ $, api, showError }) {
  const panel = $("#reader-rules");
  if (!panel?.querySelector || panel.ontoggle) return;
  const form = panel.querySelector("form");
  const list = panel.querySelector("[data-rules-list]");
  const status = panel.querySelector("[data-rules-status]");
  const fields = form.elements;
  let snapshot, editing = -1, busy = false;
  function clear() {
    form.reset();
    fields.until.required = false;
    editing = -1;
  }
  function edit(index) {
    clear();
    editing = index;
    const rule = snapshot.rules[index];
    for (const key of ["topic", "source", "direction", "layer"]) fields[key].value = rule[key];
    for (const key of ["locked", "familiar", "enabled"]) fields[key].checked = rule[key];
    fields.until.required = rule.layer !== "durable";
    if (rule.until) {
      const end = new Date(rule.until);
      fields.until.value = new Date(+end - end.getTimezoneOffset() * 60000).toISOString().slice(0, 16);
    }
    fields.topic.focus();
  }
  function action(label, onclick) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "secondary-button";
    button.textContent = label;
    button.onclick = onclick;
    return button;
  }
  function render() {
    list.replaceChildren();
    snapshot.rules.forEach((rule, index) => {
      const row = document.createElement("div");
      row.className = "settings-row";
      const title = document.createElement("span");
      title.textContent = ruleSummary(rule);
      const controls = document.createElement("div");
      controls.append(action("Edit", () => edit(index)), " ", action("Forget", () => {
        if (window.confirm("Forget this local rule? Original More and Less feedback will remain.")) {
          return sync(snapshot.rules.filter((_, i) => i !== index));
        }
      }));
      row.append(title, controls);
      list.append(row);
    });
  }
  async function sync(rules) {
    if (busy) return;
    busy = true;
    form.inert = list.inert = true;
    status.textContent = rules ? "Saving…" : "Loading…";
    try {
      snapshot = await api(endpoint, rules ? { method: "PUT", body: { revision: snapshot.revision, rules } } : {});
      clear();
      render();
      status.textContent = rules ? "Saved locally." : snapshot.rules.length ? "" : "No rules yet.";
    } catch (error) {
      snapshot = null;
      list.replaceChildren();
      status.textContent = "Close and reopen to load the latest rules.";
      showError(error);
    } finally {
      busy = false;
      form.inert = list.inert = !snapshot;
      if (!panel.open) discard();
    }
  }
  function discard() {
    snapshot = null;
    form.inert = true;
    status.textContent = "";
    list.replaceChildren();
    clear();
  }
  panel.ontoggle = () => {
    if (panel.open) return sync();
    if (!busy) discard();
  };
  fields.layer.onchange = () => { fields.until.required = fields.layer.value !== "durable"; };
  form.onreset = () => { editing = -1; fields.until.required = false; };
  form.onsubmit = event => {
    event.preventDefault();
    if (busy || !snapshot) return;
    const rules = snapshot.rules.slice();
    rules[editing < 0 ? rules.length : editing] = {
      topic: fields.topic.value.trim(), source: fields.source.value, layer: fields.layer.value,
      direction: fields.direction.value, enabled: fields.enabled.checked, locked: fields.locked.checked,
      familiar: fields.familiar.checked, until: fields.until.value ? new Date(fields.until.value).toISOString() : null,
    };
    return sync(rules);
  };
}
