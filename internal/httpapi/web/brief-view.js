import { formats } from "./brief-patterns.js";
import { evidenceRanges, excerptContexts } from "./brief-evidence.js";

const glyphs = {
  opportunity: "M3 7h18v13H3z M8 7V4h8v3 M3 11l9 3 9-3 M12 13v3",
  news: "M3 4h15v16H5a2 2 0 0 1-2-2z M18 8h3v10a2 2 0 0 1-2 2H6 M6 8h4v4H6z M13 8h2 M13 12h2 M6 16h9",
  release: "M12 2l9 5v10l-9 5-9-5V7z M3 7l9 5 9-5 M12 12v10 M8 5l8 5",
  research: "M8 3h8 M10 3v6L3 19q-1 2 2 2h14q3 0 2-2L14 9V3 M7 14h10",
  tutorial: "M2 4h6q4 0 4 3 0-3 4-3h6v14h-6q-4 0-4 3 0-3-4-3H2z M12 7v13",
  opinion: "M3 4h18v13H9l-6 4z M7 9h10 M7 13h6",
  story: "M16 7a4 4 0 1 1-8 0 4 4 0 1 1 8 0 M4 21v-2q0-5 8-5t8 5v2",
  question: "M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0 M9 9a3 3 0 1 1 4 3q-1 .4-1 2 M12 17h.01",
  basic: "M5 4h14v16H5z M8 8h8 M8 12h8 M8 16h5"
};

export function node(tag, text, className) {
  const el = document.createElement(tag);
  if (className) el.className = className;
  if (text) el.textContent = text;
  return el;
}

function icon(kind) {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("aria-hidden", "true");
  const path = document.createElementNS(svg.namespaceURI, "path");
  path.setAttribute("d", glyphs[kind]);
  svg.append(path);
  return svg;
}

function basis(view, block) {
  if (view.mode === "archive") return "Saved AI summary";
  if (view.mode === "original") return "Original wording";
  if (view.mode === "excerpt") return view.gaps ? "Source excerpts" : "Source excerpt";
  if (view.items) return view.more ? "List excerpt" : "From the post";
  if (view.chart) return "Local comparison of reported counts";
  if (view.kind === "research") return "Reported test";
  if (view.kind === "opinion") return "Personal viewpoint";
  if (view.kind === "story") return "Personal account";
  if (block?.contentKind === "video") return "Caption only";
  return "From the post";
}

function chart(data) {
  const figure = node("figure", "", "brief-chart");
  figure.append(node("figcaption", data.metric + " · " + data.sample));
  for (const [name, hits, rate] of data.bars) {
    const row = node("div");
    const meter = node("meter");
    meter.min = 0;
    meter.max = 100;
    meter.value = Number(rate);
    meter.setAttribute("aria-label", name);
    meter.setAttribute("aria-valuetext", rate + "%");
    meter.title = hits + " hits";
    row.append(node("span", name), meter, node("strong", rate + "%"));
    figure.append(row);
  }
  return figure;
}

export function provenance(block, { formatDate, sourceLabel }) {
  const date = block.publishedAt || block.createdAt;
  return [sourceLabel(block.source), block.author, date && (block.publishedAt ? "" : "Captured ") + formatDate(date)]
    .filter(Boolean).join(" · ");
}

function contextDisclosure(text) {
  const container = node("div", "", "brief-omission");
  const trigger = node("button", "Show skipped text");
  trigger.type = "button";
  trigger.setAttribute("aria-expanded", "false");
  const passage = node("p", text);
  passage.hidden = true;
  trigger.addEventListener("click", () => {
    passage.hidden = !passage.hidden;
    trigger.textContent = passage.hidden ? "Show skipped text" : "Hide skipped text";
    trigger.setAttribute("aria-expanded", String(!passage.hidden));
  });
  container.append(trigger, passage);
  return container;
}

function excerptPassages(body, view, text) {
  body.classList.add("brief-paired");
  const { fact, limit, label } = view.focus || { fact: view.emphasis };
  const contexts = excerptContexts(view, text);
  [view.title, view.detail, view.note].forEach((passage, index) => {
    if (!passage) return;
    if (contexts[index]) body.append(contextDisclosure(contexts[index]));
    if (index === limit) {
      const line = node("p", "", "brief-limit");
      line.append(node("strong", label), node("span", passage));
      body.append(line);
    } else {
      body.append(index === fact ? node("h3", passage, "brief-lead") : node("p", passage, "brief-context"));
    }
    if (view.gaps?.[index] && !contexts[index]) {
      const line = body.lastElementChild;
      line.classList.add("brief-gap");
      line.setAttribute("aria-description", "A passage was omitted. Open View evidence for the full context.");
    }
  });
}

// Preserve the complete source, whitespace and attribution. Never guess which
// occurrence to highlight when the same wording occurs more than once.
function appendEvidence(section, text, view) {
  const quote = node("blockquote");
  const ranges = evidenceRanges(view, text);
  if (!ranges.length) {
    quote.textContent = text;
  } else {
    let offset = 0;
    for (const [index, { value, start, restriction, jump: needsJump }] of ranges.entries()) {
      const highlight = node("mark", value, restriction ? "brief-restriction" : "brief-origin");
      quote.append(document.createTextNode(text.slice(offset, start)), highlight);
      if (needsJump) {
        const jump = node("button", offset ? "Jump to passage " + (index + 1) : "Jump to excerpt", "brief-jump");
        jump.type = "button";
        highlight.tabIndex = -1;
        jump.addEventListener("click", () => {
          highlight.focus({ preventScroll: true });
          highlight.scrollIntoView({ block: "center", behavior: "instant" });
        });
        section.append(jump);
      }
      offset = start + value.length;
    }
    quote.append(document.createTextNode(text.slice(offset)));
  }
  section.append(quote);
}

export function drawBrief(host, entry, view, helpers) {
  const block = entry.evidence, item = entry.item;
  const meta = node("div", "", "brief-meta");
  meta.append(icon(view.kind), node("strong", formats.get(view.kind)), node("span", view.subject || basis(view, block)));
  const body = node("div", "", "brief-body");
  const separated = view.focus || view.emphasis || view.gaps;
  if (separated) excerptPassages(body, view, block.text);
  else body.append(node(view.kind === "question" ? "blockquote" : "h3", view.title, "brief-lead"));
  if (view.facts?.length) {
    const list = node("dl", "", "brief-facts");
    for (const [key, value] of view.facts) {
      const tone = key === "Excluded" ? "brief-exclusion" : "";
      list.append(node("dt", key, tone), node("dd", value, tone));
    }
    body.append(list);
  }
  if (view.change) {
    const box = node("div", "", "brief-change");
    view.change.forEach(([label, value], i) => {
      const side = node("div");
      side.append(node("small", label), node(i ? "strong" : view.kind === "news" ? "s" : "b", value));
      if (i) box.append(node("span", "→"));
      box.append(side);
    });
    body.append(box);
  }
  if (view.steps) {
    const steps = node("ol", "", "brief-steps");
    view.steps.forEach((value, index) => {
      const step = node("li");
      const number = node("span", String(index + 1), "brief-step-number");
      number.setAttribute("aria-hidden", "true");
      step.append(number, node("span", value));
      steps.append(step);
    });
    body.append(steps);
  }
  if (view.items) {
    if (view.listIntro) body.append(node("p", view.listIntro, "brief-detail"));
    const list = node("ul", "", "brief-points");
    for (const value of view.items) list.append(node("li", value));
    body.append(list);
    if (view.more) body.append(node("small", "More items in Source.", "brief-relationship"));
  }
  if (view.chart) body.append(chart(view.chart));
  if (!separated && view.detail) body.append(node("p", view.detail, "brief-detail"));
  if (!separated && view.note) body.append(node("p", view.note, "brief-note"));
  if (view.relationship && view.relationship !== "Possible overlap") {
    body.append(node("p", view.relationship, "brief-relationship"));
  }
  if (view.warnings.length) body.append(node("p", view.warnings.join(" "), "brief-warning"));

  const comparison = node("div", "", "brief-comparison");
  const evidence = node("details", "", "brief-evidence");
  evidence.append(node("summary", view.mode === "original" || !block?.text ? "Capture details" : "View evidence"));
  const current = node("section");
  current.append(node("strong", provenance({
    source: entry.source, author: block?.author || item?.author, publishedAt: block?.publishedAt || item?.publishedAt,
    createdAt: entry.createdAt
  }, helpers)));
  if (view.mode !== "original" && block?.text) {
    appendEvidence(current, block.text, view);
  }
  if (view.job) {
    const [job] = block.attachments;
    current.append(node("small", "Attached job card"), node("blockquote", [job.title, job.subtitle, job.detail].filter(Boolean).join("\n")));
  }
  if (view.chart) current.append(node("small", "The displayed percentages agree with the rounded counts in this post."));
  if (block?.contentKind === "video" || block?.media?.length) current.append(node("small", "Text only. Media was not analyzed for this Brief."));
  const previous = node("section", "", "brief-previous");
  const personal = node("div", "", "brief-personal");
  evidence.append(current, previous, personal);
  host.dataset.kind = view.kind;
  host.dataset.mode = view.mode;
  host.replaceChildren(meta, body, comparison, evidence);
  return { comparison, previous, evidence, personal };
}
