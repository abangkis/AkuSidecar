// The presentation consumes a selected post. Never turn an initial delta,
// a match score, or an author's reputation into a fact about another post.
const relationships = new Map([
  ["material_update", "Update to an earlier report"],
  ["contradiction", "Conflicting reports"],
  ["new_consequence", "Reported consequence"],
  ["duplicate_report", "Another report of this event"],
  ["context_only", "Related context"]
]);

export function resolvedRelationship(event) {
  if (!event) return "";
  if (event.corrected) {
    const label = event.relation === "new_event" ? "Separate event" : relationships.get(event.relation);
    return label ? label + " · corrected by you" : "Event corrected by you";
  }
  if (event.unresolved || event.confidence === 0) return "Possible overlap";
  // A new event in the local index does not establish real-world novelty.
  return relationships.get(event.relation) || "";
}

export function needsComparison(entry, kind) {
  const event = entry.semanticEvent;
  if (!event?.eventId || !entry.evidence?.text || !entry.id || entry.id.startsWith("ad:")) return false;
  if (!event.corrected && (event.unresolved || !(event.confidence > 0))) return false;
  if (partialCapture(entry.evidence) || entry.item?.evidenceState === "unverified") return false;
  if (event.relation === "new_event") {
    // Only founder invitations can benefit from the separate-offer check.
    return !event.corrected && kind === "opportunity" && /\bfounders?\b/i.test(entry.evidence.text) &&
      !/\b(?:grants?|hibah)\b/i.test(entry.evidence.text);
  }
  return ["material_update", "contradiction", "new_consequence"].includes(event.relation);
}

export function partialCapture(block) {
  if (!block?.text?.trim()) return true;
  const view = block.presentation || {};
  const quality = block.captureQuality || {};
  const incomplete = value => value && !["expanded", "no_collapse_observed", "complete"].includes(value);
  return Boolean(incomplete(view.textCompleteness) || incomplete(quality.textCompleteness) ||
    /truncated|incomplete|partial|failed/i.test(quality.verdict) ||
    /failed|unavailable|timeout|truncated/i.test(view.contentExpansion) ||
    /(?:…|\.{3})(?:\s*(?:see|show|read) more)?\s*$/i.test(block.text));
}

export const words = text => text?.trim().split(/\s+/u).filter(Boolean).length || 0;

// Preserve sentence boundaries, negations, decimal points and leading qualifiers.
// The final span is discarded if the local processing bound cuts it in two.
export function passages(text) {
  const bounded = text.slice(0, 12000);
  const parts = bounded.split(/\r?\n+/u).flatMap(line => /^\s*(?:\d+[.)]|[-•])\s/.test(line)
    ? [line]
    : line.split(/(?<!\b(?:Dr|Mrs|Mr|Ms|St|Prof|Jl|PT|CV|No|\p{Lu})\.)(?<=[.!?。！？])\s+(?=[\p{Lu}\d"“'])/u));
  if (bounded.length !== text.length) parts.pop();
  return parts.map(part => part.trim()).filter(part => /[^\s\u200b-\u200f\u2060\u2800\ufeff]/u.test(part)).slice(0, 100);
}

export function savedFallback(item) {
  // Historical rows may survive the capture. Do not reconstruct a missing
  // measurement, application deadline or offer from a generated summary.
  const first = passages(item?.whatChanged || "")[0];
  if (!first || /[\p{N}\p{Sc}%]|\b(?:one|two|three|four|five|six|seven|eight|nine|ten|hundred|thousand|million|billion|percent)\b/iu.test(first)) {
    return "Source text unavailable";
  }
  return first;
}

const common = new Set("that this about they with from these been their there what when would after could more have also some which than will while over into other years time every only your says post just first how them very much saya yang dan untuk dari pada dengan ini adalah tidak".split(" "));
const referential = /^(?:that|this|these|those|it|he|she|they|there|so|here|also|his|its|their|her|then|but|and|instead|however|dia|ini|itu)\b/i;
const callToAction = /^(?:like|comment|follow|share|retweet|repost|subscribe|save this|read more|join my|dm me|link in bio|klik|bagikan|https?:|#)/i;
const statusChange = /\b(?:has closed|is closing|will close|shut(?:ting)? down|ceasing operations|has been (?:withdrawn|cancelled|canceled|postponed)|is no longer available|telah ditutup|resmi ditutup|dibatalkan|ditunda)\b/i;
function terms(value) {
  return new Set((value.toLowerCase().match(/[\p{L}\p{N}]{3,}|\d+(?:[.,:]\d+)*(?:%|[x×])?/gu) || [])
    .filter(word => !common.has(word)));
}

// Match the shared summary against verbatim passages, never against a previous
// post. Prefer a direct lead and a second sentence that adds different facts.
export function excerptPair(parts, summary) {
  const hints = terms((summary || "").slice(0, 1200));
  const ranked = [];
  for (const [index, text] of parts.slice(0, 56).entries()) {
    if (text.length < 12 || text.length > 300 || callToAction.test(text) || /^(?:[-•~]|\d+[.)]) /.test(text)) continue;
    const hits = [...terms(text)].filter(word => hints.has(word));
    const dependent = referential.test(text);
    const teaser = /[:?]$/.test(text);
    const priority = index === 0 ? 2.3 : index < 4 ? 1 : 0;
    const decision = index < 5 && statusChange.test(text) && !teaser ? 8 : 0;
    const quantity = hits.some(t => /\d/.test(t)) ? 1.5 : 0;
    const score = (hits.length + priority + decision + quantity - (dependent ? 2 : 0) - (teaser ? 2 : 0)) /
      Math.max(1, Math.sqrt(words(text) / 17));
    ranked.push({ index, text, hits, score });
  }
  const lead = ranked.sort((a,b) => b.score - a.score)[0];
  if (!lead) return { title: parts[0] || "" };
  const earlier = parts[lead.index - 1];
  if (earlier && referential.test(lead.text) && !callToAction.test(earlier) && !referential.test(earlier) &&
      /[\p{L}\p{N}]/u.test(earlier) && words(earlier) <= 21) {
    return { title: earlier, detail: lead.text };
  }
  const candidates = ranked.slice(1).filter(p => p.text !== lead.text && words(p.text) + words(lead.text) <= 47 &&
    !/[:?]$/.test(p.text) && Math.abs(p.index - lead.index) <= 6);
  const other = candidates.find(p => p.hits.filter(term => !lead.hits.includes(term)).length >= 2) ||
    candidates.find(p => Math.abs(p.index - lead.index) === 1 && words(lead.text) < 12);
  if (other && other.index < lead.index) return { title: other.text, detail: lead.text };
  return { title: lead.text, detail: other?.text };
}

export function evidenceRanges(view, text, includeContext = false) {
  if (view.mode !== "excerpt" || (!view.focus && !view.trace) || text.length > 12000) return [];
  const ranges = [];
  let offset = 0;
  for (const [index, value] of [view.title, view.detail, view.note].entries()) {
    if (!value || (!includeContext && view.focus && index !== view.focus.fact && index !== view.focus.limit)) continue;
    const start = text.indexOf(value);
    if (start < offset || start !== text.lastIndexOf(value)) return [];
    ranges.push({ value, start, restriction: index === view.focus?.limit, jump: start - offset > 320 });
    offset = start + value.length;
  }
  return ranges;
}

// The disclosure is optional. Keep the original whitespace between the
// anchors and defer long or ambiguous gaps to the full evidence view.
export function excerptContexts(view, text) {
  if (!view.gaps) return [];
  const ranges = evidenceRanges(view, text, true);
  return ranges.map(({start}, i) => {
    if (!i || !view.gaps[i]) return "";
    const previous = ranges[i - 1];
    const gap = text.slice(previous.start + previous.value.length, start).trim();
    return gap.length <= 600 ? gap : "";
  });
}

export function briefRevision(entry) {
  const b = entry.evidence, item = entry.item, event = entry.semanticEvent;
  const attachment = b?.attachments?.length === 1 && b.attachments[0];
  // A value tuple is held by this card only. No map of archived posts, HTML,
  // private matches or cross-post references survives a Timeline replacement.
  return [entry.id, entry.source, entry.createdAt, entry.evidenceKey,
    b?.text, b?.author, b?.publishedAt, b?.evidenceKey, b?.contentKind,
    b?.presentation?.textCompleteness, b?.captureQuality?.textCompleteness,
    b?.captureQuality?.verdict, b?.presentation?.contentExpansion, Object.keys(b?.quotedPost || {}).length > 0,
    Boolean(b?.media?.length),
    attachment?.kind, attachment?.title, attachment?.subtitle, attachment?.detail,
    item?.author, item?.publishedAt, item?.whatChanged, item?.evidenceState,
    item?.knowledgeDelta,
    entry.assessment?.contentType, event?.eventId, event?.corrected, event?.correctionId,
    event?.relation, event?.confidence, event?.unresolved, globalThis.document?.documentElement?.lang];
}
