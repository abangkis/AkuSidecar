export function reviewSearch(root, preview, decide) {
  const snapshot = Object.freeze({ ...preview });
  const doc = root.ownerDocument;
  root.replaceChildren();
  for (const line of [snapshot.Destination, snapshot.Query, snapshot.Disclosure]) {
    const p = doc.createElement("p");
    p.textContent = line;
    root.append(p);
  }
  let settled = false;
  for (const [label, consent] of [["Cancel", false], ["Allow this search once", true]]) {
    const b = doc.createElement("button");
    b.type = "button";
    b.textContent = label;
    b.onclick = () => {
      if (settled) return;
      settled = true;
      root.replaceChildren();
      decide(snapshot, consent);
    };
    root.append(b);
  }
}
