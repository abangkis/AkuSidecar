// Use explicit links or existing event decisions, never lexical similarity,
// to describe developments. The checkboxes only narrow this panel's reads.
export const contextSources = [
  ["history", "Timeline history"], ["saved", "Saved"], ["library", "Library"], ["topics", "Living Topics"],
];

export function contextPath(path, sources) {
  const keys = contextSources.map(([key]) => key).filter(key => sources.has(key));
  return keys.length === contextSources.length ? path : path + (path.includes("?") ? "&" : "?") + "include=" + encodeURIComponent(keys.join(","));
}

export function conversationRows(rows = []) {
  const seen = new Set();
  const keys = item => [item?.id && item.kind + ":" + item.id, item?.permalink].filter(Boolean);
  const shown = item => keys(item).some(key => seen.has(key));
  const mark = item => keys(item).forEach(key => seen.add(key));
  const result = [];
  for (const row of rows) {
    if (!row?.target || row.kind === "quotes") continue;
    if (shown(row.target)) continue;
    const sharedParent = shown(row.parent);
    mark(row.parent);
    mark(row.target);
    result.push(sharedParent ? { ...row, parentAlreadyShown: true } : row);
  }
  return result;
}

const relations = {
  reply: "Direct reply to this post",
  quote: "Quotes this post",
  new_event: "Earlier report of the same event",
  material_update: "Update to the same event",
  new_consequence: "Reported outcome of the same event",
  contradiction: "Conflicting account of the same event",
};

export function contextGroups(current) {
  const history = [], knowledge = [];
  for (const match of current.matches || []) {
    const labels = [];
    if (match.item?.saved) labels.push("Saved");
    if (match.item?.permanentKeep) labels.push("Library");
    (labels.length ? knowledge : history).push({ match, label: labels.join(" · ") });
  }
  return { history, knowledge };
}

export function contextSection(title, nodes) {
  if (!nodes.length) return null;
  const section = document.createElement("section");
  section.className = "context-section";
  const heading = document.createElement("h3");
  heading.textContent = title;
  section.append(heading, ...nodes);
  return section;
}

export function contextCitation(row, { formatDate, sourceLabel, safeSourceUrl, configureNativePostLink }) {
  const article = document.createElement("article");
  article.className = "timeline-content-context-match context-citation";
  const meta = document.createElement("small");
  meta.textContent = [sourceLabel(row.source), row.author,
    (row.published ? "" : "Seen ") + formatDate(row.at)].filter(Boolean).join(" · ");
  const reason = document.createElement("strong");
  reason.textContent = relations[row.relation] || "Related report";
  const text = document.createElement("p");
  text.textContent = row.text;
  article.append(reason, meta);
  if (row.text.length > 300) {
    const details = document.createElement("details");
    const summary = document.createElement("summary");
    summary.textContent = row.text.slice(0, 165).trimEnd() + "… Read more";
    details.append(summary, text);
    article.append(details);
  } else article.append(text);
  const url = row.url && safeSourceUrl(row.url, row.source);
  if (url) {
    const link = document.createElement("a");
    link.textContent = "Open source";
    link.href = url;
    configureNativePostLink(link, url, row.source);
    article.append(link);
  }
  return article;
}
