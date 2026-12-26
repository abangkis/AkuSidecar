// Only mount for a pilot card. The adapter must acknowledge a durable write
// before this control shows success. Retry reuses the action identity.
export function personalFeedback({ document, item, write, manage, refine, initial, uuid = () => crypto.randomUUID() }) {
  const make = (tag, text = "") => {
    const el = document.createElement(tag);
    el.textContent = text;
    return el;
  };
  const button = (label, click) => {
    const el = make("button", label);
    el.type = "button";
    el.onclick = click;
    return el;
  };
  const root = make("div");
  root.className = "feedback-actions";
  const panel = make("div"), status = make("span"), details = make("div");
  status.setAttribute("role", "status");
  const toggle = button("Feedback", () => show(panel.hidden));
  const undo = button("Undo", () => submit({ ...current, action: "undo" }));
  const retry = button("Retry", () => submit(failed));
  let busy = false, current = initial, failed;
  undo.hidden = retry.hidden = panel.hidden = true;
  toggle.setAttribute("aria-expanded", "false");
  const labels = { valuable: "Valuable", discovery: "Interesting discovery", "not-useful": "Not useful" };
  if (initial) {
    status.textContent = labels[initial.value] + " recorded.";
    undo.hidden = false;
    toggle.hidden = true;
  }
  function show(open) {
    panel.hidden = !open;
    toggle.setAttribute("aria-expanded", String(open));
    (open ? panel.children[0] : toggle).focus({ preventScroll: true });
  }
  root.onkeydown = e => {
    if (e.key === "Escape" && !panel.hidden) {
      e.preventDefault();
      show(false);
    }
  };
  async function submit(event) {
    if (!event || busy) return;
    busy = true;
    show(false);
    toggle.disabled = undo.disabled = retry.disabled = true;
    try {
      await write(event);
      current = event.action === "undo" ? null : event;
      failed = null;
      retry.hidden = true;
      undo.hidden = !current;
      status.textContent = current ? (manage ? "Feedback" : labels[current.value]) + " recorded." : "Feedback undone.";
      toggle.hidden = !manage && !!current;
    } catch {
      failed = event;
      retry.hidden = false;
      status.textContent = "Could not save feedback.";
    } finally {
      busy = false;
      toggle.disabled = undo.disabled = !!failed;
      retry.disabled = false;
      (failed ? retry : toggle.hidden ? undo : toggle).focus({ preventScroll: true });
    }
    if (!failed) {
      details.replaceChildren();
      if (current && refine) refine(details, current, submit);
    }
  }
  for (const [value, label] of [["valuable","Valuable"], ["discovery","Interesting discovery"], ["not-useful","Not useful"]]) {
    panel.append(button(label, () => submit({ action: "record", id: uuid(), item, value })));
  }
  if (manage) panel.append(button("Manage preferences", () => { show(false); manage(); }));
  root.append(toggle, panel, status, undo, retry, details);
  return root;
}
