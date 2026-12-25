// One instance per Timeline document. Keep only IDs, never post text or DOM.
export function createTimelineVisibility({ beforeHide, afterReplace }) {
  const hidden = new Set();

  function retain(ids) {
    for (const id of hidden) if (!ids.has(id)) hidden.delete(id);
  }

  function render(entry, build) {
    const id = entry.id;
    if (!id || id.startsWith("ad:")) return build();
    if (hidden.has(id)) {
      const placeholder = document.createElement("article");
      placeholder.className = "timeline-post-hidden";
      placeholder.dataset.timelineId = id;
      const undo = document.createElement("button");
      undo.type = "button";
      undo.className = "feedback-button";
      undo.textContent = "Undo hide";
      undo.addEventListener("click", () => {
        if (!placeholder.isConnected) return;
        // Rebuild from the current entry, including feedback received while hidden.
        const card = buildVisible();
        hidden.delete(id);
        placeholder.replaceWith(card);
        afterReplace(card, true);
        const target = card.querySelector(".semantic-duplicate-toggle") || card.querySelector(".post-screenshot-menu-button") || card.querySelector(".hide-timeline-post");
        target?.focus({ preventScroll: true });
        target?.scrollIntoView?.({ block: "nearest", behavior: "instant" });
      });
      placeholder.append("Post hidden in this tab until reload.", undo);
      return placeholder;
    }
    return buildVisible();

    function buildVisible() {
      const card = build();
      const controls = card.querySelector?.(".feedback-actions");
      if (!controls) return card;
      const hide = document.createElement("button");
      hide.type = "button";
      hide.className = "feedback-button hide-timeline-post";
      hide.textContent = "Hide post";
      hide.title = "Hide only this card in this tab until reload. Undo here. No change to preferences or Personal Memory.";
      hide.setAttribute("aria-description", hide.title);
      hide.addEventListener("click", () => {
        if (!card.isConnected) return;
        beforeHide(card, id);
        hidden.add(id);
        const placeholder = render(entry, build);
        card.replaceWith(placeholder);
        afterReplace(placeholder, false);
        placeholder.querySelector("button").focus();
      });
      const panel = card.querySelector?.('.reading-post .post-screenshot-menu-list[role="dialog"]');
      (panel ?? controls).append(hide);
      return card;
    }
  }

  return { render, retain, isHidden: id => hidden.has(id) };
}
