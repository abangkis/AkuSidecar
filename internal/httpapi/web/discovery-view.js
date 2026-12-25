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
  button.onclick = () => showEvidence(number);
  return button;
}

function localSource(post) {
  const line = element("p");
  const published = new Date(post.publishedAt).toISOString().slice(0,10);
  line.append(citation(post.number), element("small"," " + published + " UTC · " + post.source + " "));
  line.append(document.createTextNode(post.title));
  return line;
}

function comparison(hit, related, conflict) {
  const box = element("details");
  box.open = true;
  box.append(element("summary",conflict ? "Different deadline clues · kept separate" :
    "Possible repeat · " + (hit.author || "same account")));
  box.append(element("small",conflict ?
    "Similar posts mention different dates. Check the original terms before comparing programs." :
    "Same account and amount, with compatible deadline clues. Confirm the program and exact cutoff."));
  for (const post of [hit,...related]) box.append(localSource(post));
  return box;
}

export function renderBrief(results, groups, query, entries = opportunities(groups, query)) {
  const leads = entries.map(e => e.hit).filter(isLead);
  const brief = element("article");
  brief.append(element("h3", "Local findings"));
  if (!groups.length) brief.append(element("p", "No local matches. Try other terms or allow another source."));
  else if (leads.length) {
    brief.append(element("p", leads.length + " possible " + (leads.length===1 ? "lead" : "leads") + " to check. Eligibility and current availability are unverified."));
    for (const {hit} of entries.filter(e=>isLead(e.hit) && !e.related.length && !e.conflicts.length).slice(0,4)) {
      const p = element("p", hit.title + " ");
      p.append(citation(hit.number));
      brief.append(p, element("small", fundingDetails(hit.title)));
    }
  } else {
    brief.append(element("p", query.startupFunding ? "No clear application invitation detected. Review the source wording." : "Review these local sources for context."));
    for (const [hit] of groups.slice(0, 3)) brief.append(citation(hit.number));
  }
  for (const {hit,related,conflicts} of entries) {
    if (related.length) brief.append(comparison(hit,related,false));
    const others = conflicts.filter(other=>other.number>hit.number);
    if (others.length) brief.append(comparison(hit,others,true));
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

export function offerAnalysis(results, provider, api, query, groups, question, signal, entries = opportunities(groups,query)) {
  if (!provider || !groups.length) return;
  const box = element("article"), button = element("button","Analyze once");
  const output = element("div");
  const companions = new Map(entries.filter(e=>e.related.length).map(e=>[e.hit.number,e.related]));
  const selected = selectEvidence(groups,query,entries);
  const reviewed = selected.map(({ref,title,source})=>({ref,title,source}));
  const preview = element("details");
  preview.append(element("summary","Review question and " + selected.length + (selected.length===1 ? " post" : " posts")),element("p",question));
  for (const hit of selected) {
    const line = element("p");
    line.append(citation(hit.number), document.createTextNode(" " + hit.source + " · " + hit.ref.kind + " · " + hit.title));
    const related = companions.get(hit.number);
    if (related) line.append(element("small"," · Local only, excluded from AI: " + related.map(p=>"["+p.number+"]").join(", ")));
    preview.append(line);
  }
  box.append(element("p","Optional AI · " + provider), element("p",
    "Send this question with the selected titles and platforms to the configured provider. This may use an external service."),preview,button,output);
  button.onclick = async () => {
    if (button.disabled || signal.aborted) return;
    button.disabled = true;
    output.textContent = "Checking reviewed evidence…";
    try {
      const body = { query, reviewed, positions:selected.map(h=>h.number), question, provider, allowAnalysis:true };
      const {findings, evaluated, otherOpportunities = []} = await api("/api/living-topics/discover/analysis",{method:"POST",body,signal});
      if (signal.aborted) return;
      output.textContent = findings.length ? "Tentative leads · verify each interpretation against the quoted post" :
        query.startupFunding ? "No citable lead. Look for a program announcement with eligibility, application details and a dated deadline." :
        "No citable lead. Add a post with a named source, a specific claim and a date, or broaden the filters.";
      const hasMore = query.startupFunding && otherOpportunities.length > 0;
      if (evaluated === reviewed.length) {
        output.prepend(element("p", evaluated + " evaluated · " + findings.length + (hasMore ? " main findings" : " shown")));
      }
      appendFindings(output, findings, companions);
      if (hasMore) {
        const more = element("details");
        more.append(element("summary", "Other opportunities worth investigating (" + otherOpportunities.length + ")"));
        appendFindings(more, otherOpportunities, companions);
        output.append(more);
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

function appendFindings(target, findings, companions) {
  for (const finding of findings) {
    const line = element("p",finding.text + " ");
    for (const n of finding.references) line.append(citation(n));
    target.append(line);
    if (finding.quote) target.append(element("blockquote",finding.quote));
    if (finding.check) target.append(element("small","Still to check · " + finding.check));
    for (const n of finding.references) {
      const related = companions.get(n);
      if (!related) continue;
      const note = element("aside");
      note.append(element("strong","Local context · not reviewed by AI"),
        element("small"," Possibly the same offer as [" + n + "]. Verify before combining terms."));
      for (const post of related) note.append(localSource(post));
      target.append(note);
    }
  }
}


// The reader preview is independent of the provider's evidence selection.
export function previewHits(entries, query) {
  const rank = hit => {
    if (query.startupFunding && isLead(hit)) return 3;
    if (query.startupFunding && hit.kind === "Roundup") return 2;
    return hit.reason === "Starting post" ? 0 : 1;
  };
  return entries.map(({hit}) => hit).sort((a,b) =>
    (b.score || 0) - (a.score || 0) || rank(b) - rank(a) || a.number - b.number
  ).slice(0,3);
}

export function renderPreview(parent, entries, query) {
  parent.replaceChildren();
  const hits = previewHits(entries, query);
  if (!hits.length) return;
  parent.className = "discovery-preview";
  parent.append(element("h3", "Local results · " + hits.length + " of " + entries.length + " groups"));
  for (const hit of hits) {
    const row = element("button");
    row.type = "button";
    row.className = "discovery-hit";
    const source = hit.source?.toLowerCase();
    const platform = element("span", ({linkedin:"in", instagram:"IG", x:"X"})[source] || hit.source || "Local");
    platform.dataset.platform = source || "local";
    platform.setAttribute("aria-label",hit.source || "Local");
    const title = element("strong", hit.title);
    const date = hit.publishedAt ? new Date(hit.publishedAt) : null;
    const time = date && Number.isFinite(date.valueOf()) ? date.toLocaleDateString(undefined, {month:"short",day:"numeric",year:"numeric"}) : "Date unknown";
    const reason = hit.priority || (query.startupFunding && isLead(hit) ? hit.kind : hit.reason);
    row.append(platform, title, element("small", [hit.author, time, reason].filter(Boolean).join(" · ")));
    row.onclick = () => showEvidence(hit.number);
    parent.append(row);
  }
}

function showEvidence(number) {
  const target = document.getElementById("discover-ref-" + number);
  if (!target) return;
  const disclosure = target.closest("details");
  if (disclosure) disclosure.open = true;
  target.tabIndex = -1;
  target.focus({preventScroll:true});
  target.scrollIntoView({block:"center"});
}
