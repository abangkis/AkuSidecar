import { excerptPair, partialCapture, passages, resolvedRelationship, savedFallback, words } from "./brief-evidence.js";
import { refineExcerpt } from "./brief-excerpt.js";

// Presentation labels are deliberately narrower than the evaluator taxonomy.
// A model category alone is not evidence for an offer, result or instruction.
export const formats = new Map([
  ["opportunity", "Opportunity"], ["news", "News"], ["release", "Product release"],
  ["research", "Research"], ["tutorial", "Tutorial"], ["opinion", "Opinion"],
  ["story", "Personal story"], ["question", "Question"], ["basic", "In brief"]
]);

const invitation = /\b(?:we['’]re hiring|i['’]m hiring|hiring(?=:)|we['’]re looking to (?:meet|hire)|we(?: are)? (?:invite|hiring)|applications (?:are )?(?:open|now open)|apply (?:for|to|now|here)|come (?:and )?work with (?:me|us)|open call for|membuka lowongan|kami mencari|pendaftaran dibuka)\b/i;
const closed = /\b(?:not (?:hiring|accepting|open)|no longer (?:open|accepting|hiring|available)|applications (?:have |are )?closed|(?:position|role) (?:is |has been )?filled|expired|sudah ditutup|lowongan ditutup)\b/i;
const funding = /\b(?:founders?|pre[- ]?seed|seed[- ]stage|grants?|pendanaan|hibah)\b/i;
const offerTitle = /\b(?:equity[- ]free (?:funding|grants?)|non[- ]dilutive grants?|grant program|beasiswa|hibah)\b/i;
const caution = /\b(?:except|exclude[ds]?|haven[’']t|not (?:yet|tested|available|measured)|in testing|limited to|subject to|belum|kecuali)\b/i;
const measured = /\d+[%×]|\b\d[\d,.]* (?:people|models|samples|users|questions|participants|queries|companies|developers|respondents|cases|tests|hours|minutes|days|years|tasks|requests|results|images|jobs|runs|datasets)\b/i;

function classify(text, type) {
  if (words(text) <= 35 && /[?？]["”']?$/.test(text) && !invitation.test(text)) return "question";
  if ((invitation.test(text) || offerTitle.test(text) && /\b(?:deadline|apply by|batas waktu)\b/i.test(text)) && !closed.test(text)) return "opportunity";
  if (["benchmark", "research"].includes(type) || /\b(?:hit rates?|study of \d+|our benchmark|our test set)\b/i.test(text)) return "research";
  if (type === "tutorial" || /(?:^|\n)1[.)] (?:Open|Click|Choose|Tap|Start|Set|Select|Pilih|Buka) .+\n2[.)] /iu.test(text)) return "tutorial";
  if (type === "release" || /\b(?:release notes|v?\d+\.\d+(?:\.\d+)? (?:for [\w -]+ )?is here|we (?:just )?(?:shipped|released))\b/i.test(text)) return "release";
  if (/\b(?:it took me|my experience|i (?:used to|started|learned|spent)|our (?:tiny )?team used to|pengalaman saya|saya pernah)\b/i.test(text)) return "story";
  if (type === "opinion" || /\b(?:i (?:think|believe)|my take|menurut saya)\b/i.test(text)) return "opinion";
  if (type === "news" || /\b(?:update on the|breaking news|now .*instead of)\b/i.test(text)) return "news";
  return "basic";
}

function opportunity(parts, text) {
  const action = parts.find(part => invitation.test(part) || offerTitle.test(part));
  const title = /^apply (?:now|here)\b/i.test(action) ? parts[0] : action;
  if (!title) return;
  const facts = [];
  const opening = parts.find(p => p !== title && p.length < 140 && /\b(?:openings? in|roles? in|looking for a|hiring a|position in)\b/i.test(p));
  if (opening) facts.push(["Role", opening]);
  const focus = parts.findIndex(line => /(?:interested in|focus|looking for|seeking|sectors):$/i.test(line));
  const list = [];
  if (focus >= 0) {
    for (const line of parts.slice(focus + 1)) {
      if (!/^[-•] .+/.test(line)) break;
      list.push(line.slice(2));
    }
  }
  if (list.length >= 2 && list.length <= 7 && list.join(", ").length <= 140) facts.push(["Focus", list.join(", ")]);
  for (const [label, pattern] of [
    ["Stage", /^(?:pre[- ]?seed|seed|series [a-e]|idea[- ]stage)\b/i],
    ["Location", /^(?:location|workplace|based in|remote|lokasi)\b/i],
    ["Terms", /(?:\b(?:salary|compensation|stipend|gaji)\b|\bgrant\b.{0,30}[\p{Sc}\d]|[\p{Sc}]\d[^.]{0,55}\bgrant\b)/iu],
    ["Eligibility", /\b(?:founders? welcome|applicants must|must (?:live|reside|have|be)|visa sponsorship|syarat utama)\b/i],
    ["Timing", /^(?:application )?(?:deadline|apply by|applications close|batas waktu)\b/i]
  ]) {
    const value = parts.find(p => p !== title && p.length < 150 && pattern.test(p));
    if (value && facts.length < 3 && !facts.some(([,fact]) => fact === value)) facts.push([label, value]);
  }
  const missing = [];
  if (funding.test(text) && !/[\p{Sc}]|\b(?:usd|amount|million|billion|funding terms|investment size|equity|terms|nominal)\b/iu.test(text)) missing.push("amount");
  if (!/\b(?:deadline|apply by|until|closing|close[sd]?|before|ends?|batas waktu|hingga)\b|\d{1,2}[-/]\d|\b(?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)\w* \d/i.test(text)) missing.push("deadline");
  if (funding.test(title) && missing.length && facts.length < 3) {
    facts.push(["Check", missing.join(" and ").replace(/^./, c => c.toUpperCase()) + " not identified in the captured text."]);
  }
  if (!facts.length) return;
  return { title, facts, note: parts.find(p => p !== title && /subject to|provisional|proposed schedule/i.test(p) && !facts.some(([, v]) => v === p)) };
}

function news(parts, text, excerpt) {
  const clock = "(?:[01]\\d|2[0-3]):[0-5]\\d";
  const time = new RegExp("\\b(" + clock + ") instead of (" + clock + ")(?= today[.!]?$|[.!]?$)", "i");
  for (const title of parts) {
    const match = time.exec(title);
    if (!match || !/\bnow\b/i.test(title) || /\b(?:no|not|may|might|could|if|rumou?r|would|cancelled)\b/i.test(title)) continue;
    const service = /^Update on (?:the )?(.+?)\.$/i.exec(parts[0])?.[1];
    const departure = /^(?:The )?(.{1,60}) will now (?:leave|depart) (.{1,48}) at /i.exec(title);
    const detail = parts.find(p => /unchanged|on schedule|unaffected/i.test(p));
    const lead = service && departure
      ? service + " · " + departure[1] + " from " + departure[2]
      : title;
    return { title: lead, change: [["Earlier time",match[2]], ["Updated time",match[1]]], detail };
  }
  const { title } = excerpt();
  if (title.length > 200 || !parts.slice(0, 4).includes(title) || title.endsWith("?")) return;
  const context = parts.slice(0, 8).find(p => p !== title && p.length >= 26 && p.length < 145 &&
    /^(?:according to |as of |effective |starting |from |under |during |the (?:change|decision|move|update|company|new|announcement|deal) |sebelumnya|menurut |mulai |kebijakan |berdasarkan )/i.test(p));
  if (context) return { title, detail: context };
}

function release(parts) {
  const title = parts.find(p => /\b(?:released|shipped|launch(?:ed|ing)?|is here|introducing|meet|is now part of|v\d+\.\d+)\b/i.test(p));
  const capability = parts.find(p => p !== title && /\b(?:can now|now supports?|adds?|lets you|new feature|kini bisa|ships in|(?:it|the \w+) (?:handles|monitors|watches|lets|includes|supports))\b/i.test(p));
  if (!title || !capability) return;
  const requirement = parts.find(p => p !== title && p !== capability && /^(?:update |to enable|requires?|install |only available|you need)/i.test(p));
  const product = /^(.{1,72}) is here[.!]?$/i.exec(title)?.[1];
  const facts = product ? [] : [["Feature", capability]];
  const limits = [];
  for (const part of parts) {
    if ([title, capability, requirement].includes(part) || !/\b(?:excluded|in testing|not (?:yet )?(?:available|supported)|limited to|planned)\b/i.test(part)) continue;
    // Keep conditional, disputed or negated statements intact. A standalone
    // exclusion should be as easy to find as the feature itself.
    const status = /^([\p{L}\d -]{1,66}) (?:is|are) (?:still )?(excluded|in testing)[.!]?$/iu.exec(part);
    if (status && !/\b(?:not|no|if|except|unless|only|whether)\b/i.test(part) && facts.length < 3) {
      facts.push([/^excluded$/i.test(status[2]) ? "Excluded" : "In testing", status[1]]);
    } else limits.push(part);
  }
  if (requirement) facts.push(["Setup", requirement]);
  return { subject: product, title: product ? capability : title, facts, note: limits.join(" ") };
}

// One bounded grammar for a shared retrieval experiment. A pair of percentages
// in prose is insufficient. Recompute both rounded rates from the same base.
export function retrievalChart(text) {
  const comparison = /\bon (?:our |the )?(?:same |internal )?set of ([1-9]\d{0,6}) ([\p{L} -]{0,44}questions), the correct article appeared in the first (\d{1,2}|five|ten) results for (\d{1,7}) questions with ([\p{L} -]{1,32}) and (\d{1,7}) with ([\p{L} -]{1,32})\. Rounded hit rates were (\d{1,3})% and (\d{1,3})%\./iu;
  const match = comparison.exec(text);
  if (!match || (match.index && !/(?:[.!?]\s+|\n\s*)$/.test(text.slice(0,match.index))) ||
      /\b(?:different (?:sets?|samples?|populations?|cut-?offs?)|not comparable|different denominators?|incorrect|retracted|withdrawn|hypothetical|fictional)\b/i.test(text)) return;
  const [, base, population, top, hitsA, a, hitsB, b, valueA, valueB] = match;
  if ((!Number(top) && !/^(five|ten)$/i.test(top)) || a.trim().toLowerCase() === b.trim().toLowerCase()) return;
  const bars = [[a, hitsA, valueA], [b, hitsB, valueB]];
  if (!bars.every(([, hits, rate]) => +hits <= +base && Math.round(+hits * 100 / +base) === +rate)) return;
  return { top, metric: "Top-" + top + " hit rate", sample: base + " " + population, bars };
}

function research(parts, text) {
  const chart = retrievalChart(text);
  const limit = parts.find(p => /\b(?:haven[’']t|limitation|not measured|not tested|no public|not evaluated)\b/i.test(p));
  if (!chart) {
    const title = parts[0];
    const scope = parts.slice(1, 9).find(p => p.length < 215 && measured.test(p) &&
      /\b(?:research|test|tested|survey|questions|participants|respondents|models|cases|trials|study|benchmark|sample|researchers|results)\b/i.test(p));
    if (scope && title && title !== limit && !title.endsWith("?")) {
      return { title, facts: [["Reported", scope]], note: limit === scope ? "" : limit };
    }
    return;
  }
  const [left, right] = chart.bars;
  const winner = Number(left[1]) > Number(right[1]) ? left[0] : right[0];
  const title = Number(left[1]) === Number(right[1]) ? "Both methods had the same number of hits" :
    winner.replace(/^./, c => c.toUpperCase()) + " had more hits in the first " + chart.top + " results";
  return { title, chart, note: limit };
}

function tutorial(parts) {
  const steps = [];
  const numbered = parts.some(p => /^1[.)] /.test(p));
  if (numbered && parts.filter(p => /^\d+[.)] /.test(p)).some((p,i) => parseInt(p,10)!==i+1)) return;
  for (const part of parts) {
    const match = /^(\d+)[.)] (.+)/.exec(part);
    if (numbered && match && +match[1] === steps.length + 1) steps.push(match[2]);
    else if (!numbered && /^(?:then )?(?:open|choose|select|click|save|set|tap|press|buka|pilih|klik|simpan) /i.test(part)) steps.push(part);
    else if (steps.length) break;
  }
  if (steps.length < 2 || steps.slice(0, 3).some(p => p.length > 160)) return;
  const app = / in ([\p{L}\d -]{2,48}), try a saved view /u.exec(parts[0])?.[1];
  const label = /save view and name it [“"]([^”"]{1,48})[”"]/i.exec(steps.at(-1))?.[1];
  const title = app && label ? "Save the “" + label + "” view in " + app
    : steps.includes(parts[0]) || /^1[.)] /.test(parts[0]) ? "Steps from the post" : parts[0];
  return { title, steps: steps.slice(0, 3), note: steps.length > 3 ? "More steps in Source." :
    parts.find(p => p !== title && !steps.includes(p) && /\b(?:video|recording|requires|prerequisite|desktop only)\b/i.test(p)) };
}

function opinion(parts, text, excerpt) {
  const title = parts.find(p => /\b(?:i (?:think|believe|prefer|recommend|would)|my (?:take|view|first test)|should|menurut saya)\b/i.test(p) &&
    !/^(?:i (?:think|believe) (?:it|that|this|they)\b|i would (?:wait|be|have)\b)/i.test(p))
    || excerpt().title;
  if (!title) return;
  const detail = parts.find(p => p !== title && p.length < 200 && /\b(?:because|the reason|concern|i[’']d rather|about whether|for instance|for example|karena|misalnya)\b/i.test(p));
  if (detail) return { title, detail };
}

function observedDurations(before, after) {
  // Preserve the unit, approximation, activity and named time window.
  // No speedup, team-wide effect or causal conclusion follows from this pair.
  const duration = "((?:(?:about|around|nearly|over|under|roughly) )?(?:\\d+(?:\\.\\d+)?|one|two|three|four|five|six|seven|eight|nine|ten) (?:minutes?|hours?|days?))";
  const previous = new RegExp("^It took me " + duration + " (to [a-z]+) (every [a-z]+)[.!]?$", "i").exec(before);
  const latest = new RegExp("^(Last [a-z]+|Today|Yesterday|This [a-z]+) it took " + duration + "[.!]?$", "i").exec(after);
  if (previous && latest) return [[previous[3],previous[1]+" "+previous[2]], [latest[1],latest[2]]];
}

function story(parts) {
  const detail = parts.find(p => /\b(?:i (?:started|began|tried|changed|switched)|we (?:started|switched)|saya mulai)\b/i.test(p));
  const title = parts.find(p => p !== detail && /\b(?:last .{1,20} it took|now (?:it takes|i |we )|since then|this time|sekarang)\b/i.test(p));
  if (title && detail) {
    const before = parts.find(p => p !== title && p !== detail && /it took me|previously|before that/i.test(p));
    const note = parts.find(p => p !== title && p !== detail && caution.test(p));
    if (before && parts[0] !== before && parts[0] !== detail && parts[0] !== title) {
      const change = observedDurations(before, title);
      if (change) return { title: parts[0], change, detail, note };
      return { title: parts[0], facts: [["Before", before], ["Later", title]], detail, note };
    }
    return { title, detail, note };
  }
  const result = parts.slice(1, 12).find(p => p !== detail && p.length < 185 &&
    /\b(?:i (?:realise|realized|landed|learned|found|ended up)|surprised me|the result|what changed|akhirnya|ternyata)\b/i.test(p));
  if (result) return { title: parts[0], detail: result };
}

const composers = { opportunity, news, research, tutorial, release, story, opinion };

function capturedList(parts, kind) {
  // A numbered list can describe entities. Keep its
  // introductory line and the beginning of the list in the original order.
  const marker = /^(?:[-•~]|\(?\d+[.)])\s+(.+)/;
  const first = parts.findIndex((p,i) => i>0 && marker.test(p) && /[:：]$/.test(parts[i-1]));
  if (first < 1 || first > 4 || (kind === "tutorial" && /^\(?\d/.test(parts[first]))) return;
  const items = [];
  for (const part of parts.slice(first, first+4)) {
    const value = marker.exec(part)?.[1];
    if (!value) break;
    items.push(value);
  }
  if (items.length < 2 || words(items.slice(0,2).join(" ")) > 42) return;
  let title = parts[first-1];
  let listIntro;
  if (first > 1 && (words(title) <= 5 || /^(?:each of|these |berikut |what |here['’]s )/i.test(title))) {
    const anchor = parts[0];
    // Preserve the scope of a short introduction, without joining unrelated
    // sentences into a new quotation.
    if (words(anchor) + words(title) > 32) return;
    listIntro = title;
    title = anchor;
  }
  const limit = words(items.slice(0,3).join(" ")) <= 36 ? 3 : 2;
  return { title, listIntro, items: items.slice(0,limit), more: items.length > limit };
}

export function composeBrief(entry, variant = "local") {
  const block = entry.evidence, item = entry.item || {};
  const text = block?.text?.trim() || "";
  const relationship = resolvedRelationship(entry.semanticEvent);
  const warnings = [];
  if (item.evidenceState === "unverified") warnings.push("Unverified evidence.");
  if (relationship === "Possible overlap") warnings.push("Possible overlap. The event link is unresolved.");
  if (!text) return { kind: "basic", mode: "archive", title: savedFallback(item), relationship,
    warnings: [...warnings, "Captured text unavailable. The saved summary cannot be checked here."] };
  const partial = partialCapture(block);
  if (partial) warnings.push("Partial capture. Some context may be missing.");
  if (block.quotedPost && Object.keys(block.quotedPost).length) warnings.push("See Source for the quoted post.");
  const parts = passages(text);
  const kind = classify(text.slice(0, 12000), entry.assessment?.contentType);
  const base = { kind, relationship, warnings };
  const job = block.attachments?.length === 1 && block.attachments[0];
  if (!partial && kind === "opportunity" && job?.kind === "job" && job.title?.trim() &&
      !closed.test([job.title, job.subtitle, job.detail].join(" ")) && words(text) <= 30) {
    const facts = [["Job card", job.title]];
    if (job.subtitle) facts.push(["Listing", job.subtitle]);
    if (job.detail) facts.push(["Details", job.detail]);
    return { ...base, mode:"structured", title:text, facts, job:true };
  }
  if (text.length <= 260 && words(text) <= 30 || kind === "question") {
    return { ...base, mode: "original", title: text };
  }
  let pair;
  const excerpt = () => pair ??= excerptPair(parts, item.whatChanged);
  const pattern = !partial && text.length <= 12000 &&
    (composers[kind]?.(parts, text, excerpt) || capturedList(parts, kind));
  if (pattern && pattern.title.length < 280) return { ...base, ...pattern, mode: "structured" };
  const title = excerpt().title;
  if (!title || title.length > 480) return { ...base, mode: "excerpt", title: "Read the full passage in Source" };
  const detail = excerpt().detail || parts.find(p => p !== title && p.length <= 180 && caution.test(p));
  const view = { ...base, mode: "excerpt", title, detail };
  if (variant === "baseline") return view;
  return refineExcerpt(view, entry, parts, text);
}
