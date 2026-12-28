// A decision belongs to the live control that requested it, never to a
// replacement row after a refresh. Only destructive actions take modal focus.
let dismissCurrent;

export function askAction({ trigger, anchor = trigger, title, detail, label, danger = false, warning = false }) {
  if (!trigger?.isConnected || trigger.disabled || !anchor?.isConnected) return Promise.resolve(false);
  dismissCurrent?.();
  const panel = document.createElement(danger ? "dialog" : "section");
  panel.className = "action-confirmation";
  if (!danger) panel.setAttribute("role", "group");
  if (warning) panel.classList.add("is-warning");
  const heading = document.createElement("strong");
  heading.id = "action-confirmation-title";
  heading.textContent = title;
  const message = document.createElement("p");
  message.id = "action-confirmation-detail";
  message.textContent = detail;
  panel.setAttribute("aria-labelledby", heading.id);
  panel.setAttribute("aria-describedby", message.id);
  const buttons = document.createElement("div");
  const cancel = document.createElement("button");
  const accept = document.createElement("button");
  cancel.type = accept.type = "button";
  cancel.className = "text-button";
  cancel.textContent = "Cancel";
  accept.className = danger ? "danger-button" : "primary-button";
  accept.textContent = label;
  buttons.append(cancel, accept);
  panel.append(heading, message, buttons);

  return new Promise(resolve => {
    const listeners = new AbortController();
    const { signal } = listeners;
    const current = () => panel.isConnected && anchor.isConnected && trigger.isConnected && !trigger.disabled &&
      !trigger.closest(".hidden, [hidden], [inert], details:not([open])");
    const observer = new MutationObserver(() => {
      if (!current()) finish(false, false);
    });
    function finish(accepted, restore = true) {
      if (signal.aborted) return;
      const valid = current();
      listeners.abort();
      observer.disconnect();
      dismissCurrent = null;
      if (danger && panel.open) panel.close();
      panel.remove();
      if (restore && valid) trigger.focus({ preventScroll: true });
      resolve(accepted && valid);
    }
    dismissCurrent = () => finish(false, false);
    cancel.addEventListener("click", () => finish(false), { signal });
    accept.addEventListener("click", () => finish(true), { signal });
    if (danger) {
      panel.addEventListener("cancel", event => {
        event.preventDefault();
        finish(false);
      }, { signal });
      panel.addEventListener("close", () => finish(false), { signal });
      document.body.append(panel);
      panel.showModal();
    } else {
      anchor.after(panel);
      document.addEventListener("keydown", event => {
        if (event.key !== "Escape" || document.querySelector("dialog:modal")) return;
        event.preventDefault();
        finish(false);
      }, { capture: true, signal });
      document.addEventListener("click", event => {
        if (!panel.contains(event.target) && !trigger.contains(event.target)) finish(false, false);
      }, { capture: true, signal });
    }
    if (!current()) return finish(false, false);
    // Observe just this branch. Polling can hide an ancestor or replace a row.
    for (let node = trigger; node; node = node.parentElement) {
      observer.observe(node, { childList: true, attributeFilter: ["class", "hidden", "inert", "disabled", "open"] });
    }
    cancel.focus({ preventScroll: true });
    panel.scrollIntoView({ block: "nearest", behavior: "instant" });
  });
}
