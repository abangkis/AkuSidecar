export function showMissed(root, decisions, onAction) {
  root.replaceChildren();
  for (const { Item, Reason } of decisions) {
    const row = root.ownerDocument.createElement("section");
    row.textContent = Item + " · " + Reason;
    for (const name of ["Reconsider", "Correct preference", "Dismiss"]) {
      const button = root.ownerDocument.createElement("button");
      button.type = "button";
      button.textContent = name;
      button.onclick = () => onAction(name, Item);
      row.append(button);
    }
    root.append(row);
  }
}
