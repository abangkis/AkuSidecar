import { askAction } from "./action-confirmation.js";
const endpoint = "/api/recommendation/rules";

const topicKey = value => value.trim().replace(/\s+/gu, " ").toLowerCase();
const sourceName = { x: "X", linkedin: "LinkedIn", instagram: "Instagram", all: "all supported sources" };
const expired = (rule, now) => rule.until && Date.parse(rule.until) <= now;
function localMinute(value) {
  const end = new Date(value);
  return new Date(+end - end.getTimezoneOffset() * 60000).toISOString().slice(0, 16);
}

// Mirror ReaderRules.ForRanking. Even a paused override masks an all-source rule.
export function rulePreview(rule, others, now = Date.now()) {
  const topic = topicKey(rule.topic);
  if (!topic) return { error: "Choose a topic tag." };
  const matches = others.filter(r => topicKey(r.topic) === topic);
  const same = matches.find(r => r.source === rule.source);
  const scope = "“" + rule.topic + "” on " + sourceName[rule.source];
  if (same) {
    const state = expired(same, now) ? "Expired" : same.enabled ? "Active" : "Paused";
    return { error: state + " rule for " + scope + ". Edit or forget it in Settings → Recommendations → Interests and prior knowledge." };
  }
  if (!rule.until && rule.layer !== "durable") return { error: "Choose an end date and time." };
  if (rule.until && !(Date.parse(rule.until) > now)) return { error: "Choose a future end date and time." };
  const rank = { more: "Raise priority", less: "Lower priority", neutral: rule.locked ? "Ignore learned preferences" : "No direction change" };
  const parts = [rule.enabled ? rank[rule.direction] : "Paused", "for " + scope,
    rule.until ? "until " + new Date(rule.until).toLocaleString() + " (local)." : "with no expiry."];
  if (rule.enabled && rule.familiar) parts.push("Lower priority for familiar posts with little new information.");
  if (rule.enabled && rule.locked) parts.push("On matching posts, locked rules take priority over unlocked rules. Multiple locked tags are averaged.");
  const overrides = matches.filter(r => !expired(r, now));
  if (rule.source === "all" && overrides.length) {
    parts.push("Source overrides take priority while unexpired, even when paused: " +
      overrides.map(r => sourceName[r.source]).join(", ") + ".");
  } else if (overrides.some(r => r.source === "all")) {
    parts.push("This overrides the all-source rule here, even when paused. Removing it or letting it expire restores any active all-source rule.");
  }
  parts.push("Other tags keep their rules. Existing More/Less feedback stays unchanged.");
  return { text: parts.join(" ") };
}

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
  const preview = panel.querySelector("[data-rule-preview]");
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
    if (rule.until) fields.until.value = localMinute(rule.until);
    fields.topic.focus();
    review();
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
      controls.append(action("Edit", () => edit(index)), " ", action("Forget", async event => {
        const original = snapshot;
        const approved = await askAction({
          trigger: event.currentTarget, anchor: row, title: "Forget this rule?",
          detail: "Original More and Less feedback will remain.", label: "Forget rule", warning: true,
        });
        if (approved && !busy && panel.open && snapshot === original && snapshot.rules[index] === rule) {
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
  form.onreset = () => {
    editing = -1;
    fields.until.required = false;
    preview.textContent = "";
  };
  function review() {
    if (busy || !snapshot) return;
    const original = snapshot.rules[editing];
    const end = fields.until.value;
    const rule = {
      topic: fields.topic.value.trim(), source: fields.source.value, layer: fields.layer.value,
      direction: fields.direction.value, enabled: fields.enabled.checked, locked: fields.locked.checked,
      familiar: fields.familiar.checked, until: end ? new Date(end).toISOString() : null,
    };
    // datetime-local shows minutes. Keep the original instant on unrelated edits.
    if (original?.until && end === localMinute(original.until)) {
      rule.until = original.until;
    }
    const result = rulePreview(rule, snapshot.rules.filter((_, i) => i !== editing));
    const moved = original && (topicKey(original.topic) !== topicKey(rule.topic) || original.source !== rule.source);
    preview.textContent = result.error || (moved ? "Replaces “" + original.topic + "” on " + sourceName[original.source] + ". " : "") + result.text;
    return result.error ? null : rule;
  }
  form.oninput = review;
  form.onsubmit = event => {
    event.preventDefault();
    const rule = review();
    if (!rule) return;
    const rules = snapshot.rules.slice();
    rules[editing < 0 ? rules.length : editing] = rule;
    return sync(rules);
  };
}
