import { trialFeedback, trialPath } from "./personal-value-trial.js";

// Resolve the response on demand. No per-card requests during Timeline render.
export function timelineValueButton({ document, api, timelineId, manage, pilot = false }) {
  function make(tag, text, className) {
    const el = document.createElement(tag);
    if (text) el.textContent = text;
    if (className) el.className = className;
    if (tag === "button") el.type = "button";
    return el;
  }
  const trigger = make("button", "Feedback", "feedback-button timeline-value-button");
  trigger.setAttribute("aria-haspopup", "dialog");
  trigger.onclick = () => {
    const dialog = make("dialog", "", "timeline-value-dialog");
    dialog.setAttribute("aria-label", "Personal Value feedback");
    const header = make("header");
    const done = make("button", "Done", "secondary-button");
    done.onclick = () => dialog.close();
    header.append(make("strong", "Was this post useful?"), done);
    const body = make("div");
    const help = make("p", pilot
      ? "When selected, Personal Value uses your local feedback for upcoming recommendations. More / Less only affects New."
      : "Your feedback stays in the local Personal Value preview. To change what New recommends, use More / Less in post options.");
    dialog.append(header, help, body);
    if (manage) {
      const settings = make("button", "Manage preferences", "value-manage");
      settings.onclick = () => dialog.close("settings");
      dialog.append(settings);
    }
    dialog.onclose = () => {
      dialog.remove();
      if (dialog.returnValue === "settings") manage();
      else trigger.focus({ preventScroll: true });
    };
    function reflect(row) {
      trigger.classList.toggle("selected", !!row.LastID);
      trigger.title = row.LastID ? "Review or undo your Personal Value feedback" : pilot ? "Personal Value feedback" : "Personal Value preview";
      trigger.setAttribute("aria-label", row.LastID ? "Feedback · Review or undo" : "Feedback");
    }
    async function load() {
      const loading = make("p", "Checking feedback…");
      loading.setAttribute("role", "status");
      body.replaceChildren(loading);
      let row;
      try {
        row = await api(trialPath(timelineId), { method: "GET" });
        if (!row?.Item) throw new Error("Missing feedback target");
      } catch {
        if (!dialog.open) return;
        const retry = make("button", "Try again", "secondary-button");
        retry.onclick = load;
        loading.textContent = "Could not load feedback for this post.";
        body.append(retry);
        return;
      }
      if (!dialog.open) return;
      reflect(row);
      const controls = trialFeedback({
        document, api, timelineId, item: row.Item, topics: row.Topics || [],
        initial: row.LastID ? { id: row.LastID, item: row.Item, value: row.Value } : undefined,
        render(result) {
          reflect(result);
          // Never leave stale Undo controls from a previous Settings preview.
          const trial = document.querySelector("#personal-value-trial");
          trial?.querySelector("[data-trial-cards]")?.replaceChildren();
          const status = trial?.querySelector("[data-trial-status]");
          if (status) status.textContent = "Feedback changed. Preview recent posts to refresh.";
        },
      });
      body.replaceChildren(controls);
      if (document.activeElement === done || document.activeElement === dialog) {
        controls.querySelector(row.LastID ? ":scope > button:not([hidden])" : ".value-choices button")?.focus({ preventScroll: true });
      }
    }
    document.body.append(dialog);
    dialog.showModal();
    load();
  };
  return trigger;
}
