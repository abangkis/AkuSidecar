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
    add(section, "p", "Updated " + finding.Updated + " · Expires " + finding.Expires);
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
    for (const name of ["Correct", "Lock", "Pause", "Forget", "Make temporary"]) action(name);
  }
}
