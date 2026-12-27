import { personalFeedback } from "./personal-value-feedback.js";
import { reasons } from "./personal-value-reasons.js";

// Timeline and Settings share the local Personal Value profile. Never fall back to More/Less.
export function trialFeedback({ document, item, topics = [], api, manage, render, uuid, initial, timelineId }) {
  const endpoint = trialPath(timelineId);
  const refine = reasons(document);
  return personalFeedback({
    document, item, manage, uuid, initial, expanded: !!timelineId,
    async write(event) {
      const results = await api(endpoint, { method: "POST", body: event });
      render(results);
    },
    refine(container, event, submit) {
      const note = refine(container, event, submit);
      if (event.value === "not-useful") return;
      for (const topic of new Set(topics.filter(t => t.trim()))) {
        const button = document.createElement("button");
        button.type = "button";
        button.textContent = "Apply to " + topic + " on this platform";
        button.setAttribute("aria-pressed", String(event.topic === topic));
        button.onclick = () => submit({ ...event, action: "refine", topic, note: note.value.trim() });
        container.append(button);
      }
    }
  });
}

export function trialPath(timelineId) {
  return "/api/diagnostics/personal-value-trial" + (timelineId ? "?timelineId=" + encodeURIComponent(timelineId) : "");
}

// The host supplies one output element per trial card. Refresh scores in place.
export async function mountTrial({ document, api, cards, manage, snapshot, report }) {
  const render = rows => {
    report?.(rows);
    const byItem = new Map(rows.map(row => [row.Item, row]));
    for (const { item, output } of cards) {
      const row = byItem.get(item);
      if (!row) {
        output.textContent = "Preview unavailable.";
        continue;
      }
      const factors = (row.Factors || []).map(key => {
        if (key.startsWith("item:")) return "This post only";
        if (key === "quality:promotional") return "Too promotional";
        return key.replace(":", " · ");
      });
      if (row.DirectFeedback && !factors.includes("This post only")) factors.unshift("Your feedback on this post");
      if (row.RelatedFeedback) factors.push("Feedback from other posts");
      if (row.NoveltyOverridden) factors.unshift("Your feedback removed the novelty boost");
      output.textContent = [
        row.Selected ? "Would select" : "Would skip", row.Reason,
        (row.Before ?? row.Base).toFixed(3) + " → " + row.Score.toFixed(3), ...factors
      ].join(" · ");
    }
  };
  render(snapshot ?? await api("/api/diagnostics/personal-value-trial", { method: "GET" }));
  for (const { container, item, topics, initial } of cards) {
    container.replaceChildren(trialFeedback({ document, api, manage, item, topics, render, initial }));
  }
}

export function bindValueTrial({ $, state, api }) {
  const root = $("#personal-value-trial");
  if (!root?.querySelector) return;
  const document = root.ownerDocument;
  const load = root.querySelector("[data-trial-open]");
  const list = root.querySelector("[data-trial-cards]");
  const status = root.querySelector("[data-trial-status]");
  root.hidden = state.bootstrap?.deployment?.mode !== "development";
  if (root.hidden || load.onclick) return;
  load.onclick = async () => {
    load.disabled = true;
    list.replaceChildren();
    status.textContent = "Loading recent posts…";
    try {
      const snapshot = await api("/api/diagnostics/personal-value-trial", { method: "GET" });
      const cards = snapshot.map(row => {
        const card = document.createElement("article");
        const title = document.createElement("strong");
        title.textContent = row.Source + " · " + row.Title;
        const output = document.createElement("p");
        const container = document.createElement("div");
        card.append(title, output, container);
        list.append(card);
        const initial = row.LastID ? { id: row.LastID, item: row.Item, value: row.Value } : undefined;
        return { container, output, initial, item: row.Item, topics: row.Topics || [] };
      });
      const report = rows => {
        const changed = rows.filter(row => row.Selected !== row.WasSelected).length;
        status.textContent = rows.length
          ? rows.length + " posts · " + rows.filter(row => row.Selected).length +
            " would be selected · " + changed + " selection changes"
          : "No recent posts available.";
      };
      await mountTrial({ document, api, cards, snapshot, report });
    } catch {
      status.textContent = "Could not load the preview. Try again.";
    } finally {
      load.disabled = false;
    }
  };
}
