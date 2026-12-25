import { fundingDetails } from "./discovery-funding.js";

const isLead = hit => ["Application mentioned","Possible offer"].includes(hit.kind);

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
    if (isLead(rows[0])) card.append(element("small", fundingDetails(rows[0].title)));
    if (rows[0].priority) card.append(element("small", rows[0].priority));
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

function citation(number) {
  const button = element("button", "[" + number + "]");
  button.type = "button";
  button.title = "Show evidence " + number;
  button.onclick = () => document.getElementById("discover-ref-" + number)?.scrollIntoView({ block:"center" });
  return button;
}

export function renderBrief(results, groups) {
  const leads = groups.map(rows => rows[0]).filter(isLead);
  const brief = element("article");
  brief.append(element("h3", "Local findings"));
  if (!groups.length) brief.append(element("p", "No local matches. Try other terms or allow another source."));
  else if (leads.length) {
    brief.append(element("p", leads.length + " possible leads to check. Eligibility and current availability are unverified."));
    for (const hit of leads.slice(0, 4)) {
      const p = element("p", hit.title + " ");
      p.append(citation(hit.number));
      brief.append(p, element("small", fundingDetails(hit.title)));
    }
  } else {
    brief.append(element("p", "No clear application invitation detected. Review the source wording."));
    for (const [hit] of groups.slice(0, 3)) brief.append(citation(hit.number));
  }
  results.append(brief);
}

export function offerAnalysis(results, provider, api, query, hits, question, signal) {
  if (!provider || !hits.length) return;
  const box = element("article"), button = element("button","Analyze once");
  const output = element("div");
  const reviewed = hits.slice(0,12);
  box.append(element("p","Optional AI · " + provider), element("p",
    "Send this question and the first " + reviewed.length + " post titles and platforms to the configured provider. This may use an external service."),button,output);
  button.onclick = async () => {
    button.disabled = true;
    output.textContent = "Checking reviewed evidence…";
    try {
      const body = { query, reviewed, question, provider, allowAnalysis:true };
      const {findings} = await api("/api/living-topics/discover/analysis",{method:"POST",body,signal});
      if (signal.aborted) return;
      output.textContent = findings.length ? "AI interpretation · verify against posts" : "Insufficient evidence for a supported answer.";
      for (const finding of findings) {
        const line = element("p",finding.assessment + " · " + finding.text + " ");
        for (const n of finding.references) line.append(citation(n));
        output.append(line);
      }
    } catch {
      if (!signal.aborted) {
        output.textContent = "Analysis unavailable. Refresh local evidence or retry.";
        button.disabled = false;
      }
    }
  };
  results.append(box);
}
