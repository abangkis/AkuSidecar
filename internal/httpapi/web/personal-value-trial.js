import { personalFeedback } from "./personal-value-feedback.js";
import { reasons } from "./personal-value-reasons.js";

// Mount only on the separate trial surface. Never fall back to More/Less.
export function trialFeedback({ document, item, topics = [], api, manage, render, uuid }) {
  const endpoint = "/api/diagnostics/personal-value-trial";
  const refine = reasons(document);
  return personalFeedback({
    document, item, manage, uuid,
    async write(event) {
      const results = await api(endpoint, { method: "POST", body: event });
      render(results);
    },
    refine(container, event, submit) {
      refine(container, event, submit);
      if (event.value === "not-useful") return;
      for (const topic of new Set(topics.filter(t => t.trim()))) {
        const button = document.createElement("button");
        button.type = "button";
        button.textContent = "Apply to " + topic + " on this platform";
        button.setAttribute("aria-pressed", String(event.topic === topic));
        button.onclick = () => submit({ ...event, action: "refine", topic });
        container.append(button);
      }
    }
  });
}

// The host supplies one output element per trial card. Refresh scores in place.
export async function mountTrial({ document, api, cards, manage }) {
  const render = rows => {
    const byItem = new Map(rows.map(row => [row.Item, row]));
    for (const { item, output } of cards) {
      const row = byItem.get(item);
      if (!row) {
        output.textContent = "Preview unavailable.";
        continue;
      }
      const factors = (row.Factors || []).map(key =>
        key.startsWith("item:") ? "This post only" : key.replace(":", " · "));
      output.textContent = [
        row.Selected ? "Would select" : "Would skip", row.Reason,
        row.Base.toFixed(3) + " → " + row.Score.toFixed(3), ...factors
      ].join(" · ");
    }
  };
  render(await api("/api/diagnostics/personal-value-trial", { method: "GET" }));
  for (const { container, item, topics } of cards) {
    container.replaceChildren(trialFeedback({ document, api, manage, item, topics, render }));
  }
}
