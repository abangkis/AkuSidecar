// Render only a fresh, permission-checked projection from the host.
export function showUnderstanding(root, rows, { decision, onAction }) {
  const doc = root.ownerDocument;
  root.replaceChildren();
  function add(parent, tag, text) {
    const el = doc.createElement(tag);
    el.textContent = text;
    parent.append(el);
    return el;
  }
  add(root, "h3", decision ? "Why this?" : "What AkuBrowser understands about you");
  if (decision) add(root, "p", decision.Reason);
  if (!rows.length) add(root, "p", "No personal evidence available.");
  for (const { aspect, finding, needsReview } of rows) {
    const section = add(root, "section", "");
    add(section, "h4", aspect.Dimension + " · " + aspect.Source);
    add(section, "p", finding.State + " · " + (finding.Score > 0 ? "Raises priority" : finding.Score < 0 ? "Lowers priority" : "Neutral"));
    const expires = finding.Expires && !finding.Expires.startsWith("0001-")
      ? "Expires " + finding.Expires : "No expiry";
    add(section, "p", "Updated " + finding.Updated + " · " + expires);
    for (const key of ["Support", "Oppose"]) {
      add(section, "p", key + " · " + (finding[key] || []).join(", "));
    }
    const action = name => {
      const b = add(section, "button", name);
      b.type = "button";
      b.onclick = () => onAction(name, aspect);
    };
    if (needsReview && !decision) {
      add(section, "p", "Does this goal still matter to you?");
      action("Review goal");
      action("Skip");
    }
    if (finding.State === "lock") {
      add(section, "p", "Locked by you. Pausing learning or resetting the profile keeps this instruction.");
      action("Unlock");
    } else {
      for (const name of ["Correct", "Lock", "Pause", "Forget", "Make temporary"]) action(name);
    }
  }
}
