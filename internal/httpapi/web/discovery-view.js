import { fundingDetails } from "./discovery-funding.js";
import { opportunities } from "./discovery-opportunities.js";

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

export function renderBrief(results, groups, query) {
  const entries = opportunities(groups, query);
  const leads = entries.map(e => e.hit).filter(isLead);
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
  for (const {hit,related,conflicts} of entries) {
    if (related.length) {
      const note = element("p","Possibly the same opportunity · same account, amount and compatible deadline clues. Confirm the program. ");
      for (const post of [hit,...related]) note.append(citation(post.number));
      brief.append(note);
    }
    for (const other of conflicts.filter(other=>other.number>hit.number)) {
      const warning = element("p","Similar offers with different deadline clues · kept separate. ");
      warning.append(citation(hit.number),citation(other.number));
      brief.append(warning);
    }
  }
  results.append(brief);
}

// Keep one representative per visible group. Balance sources within equal
// relevance tiers, preserving the original reference numbers for citations.
export function selectEvidence(groups, query, entries = opportunities(groups, query)) {
  const pool = entries.map(({hit}) => ({
    hit, seed:hit.ref.kind === "timeline" && query.seeds.some(s=>s.id===hit.ref.id),
    relevance:query.startupFunding ? (isLead(hit) ? 2 : hit.kind === "Roundup" ? 1 : 0) : 0,
  }));
  const selected = [], counts = new Map();
  const count = key => counts.get(key) || 0;
  while (pool.length && selected.length < 12) {
    pool.sort((a,b) => Number(b.seed)-Number(a.seed) ||
      (b.hit.score || 0)-(a.hit.score || 0) || b.relevance-a.relevance ||
      count(a.hit.ref.kind)-count(b.hit.ref.kind) || count(a.hit.source)-count(b.hit.source) ||
      a.hit.number-b.hit.number);
    const {hit} = pool.shift();
    selected.push(hit);
    for (const key of [hit.ref.kind, hit.source]) counts.set(key,count(key)+1);
  }
  return selected;
}

export function offerAnalysis(results, provider, api, query, groups, question, signal) {
  if (!provider || !groups.length) return;
  const box = element("article"), button = element("button","Analyze once");
  const output = element("div");
  const entries = opportunities(groups,query);
  const selected = selectEvidence(groups,query,entries);
  const reviewed = selected.map(({ref,title,source})=>({ref,title,source}));
  const preview = element("details");
  preview.append(element("summary","Review question and " + selected.length + " posts"),element("p",question));
  for (const hit of selected) {
    const line = element("p");
    line.append(citation(hit.number), document.createTextNode(" " + hit.source + " · " + hit.ref.kind + " · " + hit.title));
    preview.append(line);
  }
  box.append(element("p","Optional AI · " + provider), element("p",
    "Send this question and " + reviewed.length + " selected post titles and platforms to the configured provider. This may use an external service."),preview,button,output);
  button.onclick = async () => {
    if (button.disabled || signal.aborted) return;
    button.disabled = true;
    output.textContent = "Checking reviewed evidence…";
    try {
      const body = { query, reviewed, positions:selected.map(h=>h.number), question, provider, allowAnalysis:true };
      const {findings} = await api("/api/living-topics/discover/analysis",{method:"POST",body,signal});
      if (signal.aborted) return;
      output.textContent = findings.length ? "Tentative leads · verify each interpretation against the quoted post" :
        query.startupFunding ? "No citable lead. Look for a program announcement with eligibility, application details and a dated deadline." :
        "No citable lead. Add a post with a named source, a specific claim and a date, or broaden the filters.";
      for (const finding of findings) {
        const line = element("p",finding.text + " ");
        for (const n of finding.references) line.append(citation(n));
        output.append(line);
        if (finding.quote) output.append(element("blockquote",finding.quote));
        if (finding.check) output.append(element("small","Still to check · " + finding.check));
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
