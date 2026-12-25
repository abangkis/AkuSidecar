export function element(tag, text) {
  const node = document.createElement(tag);
  if (text) node.textContent = text;
  return node;
}

export function renderMatches(results, groups) {
  const sources = { timeline:"Timeline", candidate:"Unselected candidate", memory:"Memory" };
  for (const rows of groups) {
    const card = element("article");
    card.append(element("strong", rows[0].kind), element("p", rows[0].title));
    if (rows.length > 1) card.append(element("small", "Repeated wording · counted once"));
    for (const hit of rows) {
      const source = element("p");
      source.id = "discover-ref-" + hit.number;
      source.append(element("small", [
        "[" + hit.number + "]", sources[hit.ref.kind], hit.library && "Library",
        hit.source, hit.author, hit.publishedAt || "Date unknown", hit.reason,
      ].filter(Boolean).join(" · ")));
      if (hit.url?.startsWith("https://")) {
        const link = element("a", "View post ↗");
        link.href = hit.url;
        link.target = "_blank";
        link.rel = "noopener noreferrer";
        source.append(" ", link);
      }
      card.append(source);
    }
    results.append(card);
  }
}
