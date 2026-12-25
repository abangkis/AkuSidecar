const stop = new Set("what can i learn about this post and the related posts my which could apply for to are from who how would should where with program programs yang dan apa saya dari untuk mana apakah ini bisa".split(" "));

export function searchTerms(prompt) {
  const terms = Array.from(new Set((prompt.toLowerCase().match(/[\p{L}\p{N}]+/gu) || [])
    .filter(word => word.length > 1 && !stop.has(word))));
  if (terms.some(t => /^(funding|grants?|pendanaan|hibah)$/.test(t))) {
    return ["startup funding", "grant", /hibah|pendanaan/i.test(prompt) ? "pendanaan" : "equity-free"];
  }
  return [...new Set([terms.slice(0, 3).join(" "), ...terms.slice(0, 2)].filter(Boolean)
    .map(q => q.slice(0, 180)))];
}

export function localQuery(prompt, posts, allowed, manual = []) {
  const base = {sources: allowed, seeds: posts.map(post => ({kind:"timeline", id:post.id}))};
  if (manual.length) return {...base, queries: manual};
  if (/\b(?:start-?ups?|founders?|perusahaan rintisan)\b/i.test(prompt) &&
      /\b(?:funding|grants?|pendanaan|hibah)\b/i.test(prompt)) {
    const queries = /\b(?:hibah|pendanaan)\b/i.test(prompt)
      ? ["pendanaan", "hibah", "funding"] : ["funding", "grant", "equity-free"];
    return {...base, queries, startupFunding: true};
  }
  return {...base, queries: searchTerms(prompt)};
}

export function classify(title) {
  if (/\b(roundup|list of|lists? (ten|\d+)|daftar program|kumpulan)\b/i.test(title)) return "Roundup";
  if (/\b(raised|closed (a|its|the)|funding rounds?|secured|meraih pendanaan|telah ditutup|applications closed)\b/i.test(title)) return "Background";
  if (/\b(apply|applications? (are )?open|accepts? applications?|invites? founders|pendaftaran dibuka|mendaftar)\b/i.test(title)) return "Application mentioned";
  if (/\b(grants?|offers? funding|hibah|equity.free)\b/i.test(title)) return "Possible offer";
  return "Other match";
}

const fingerprint = title => title.toLowerCase().replace(/^(rt|repost)\s*(@\w+)?[:\s]+/, "")
  .replace(/[^\p{L}\p{N}]+/gu, " ").trim();

export function groupMatches(hits, query) {
  const groups = new Map();
  hits.forEach((hit, i) => {
    const title = hit.title || "Untitled";
    const id = fingerprint(title) || String(i);
    const terms = query.queries.filter(q => q.split(" ").every(w => title.toLowerCase().includes(w)));
    const seed = hit.ref.kind === "timeline" && query.seeds.some(s => s.id === hit.ref.id);
    const reason = seed ? "Starting post" : terms.join(", ") || "Matched local metadata";
    const row = { ...hit, title, reason, number:i+1, kind:classify(title) };
    if (!groups.has(id)) groups.set(id, []);
    groups.get(id).push(row);
  });
  return [...groups.values()];
}

export function uncertainties(groups) {
  const deadlines = new Set();
  for (const [hit] of groups) {
    for (const match of hit.title.matchAll(/(?:deadline|apply by|tenggat|batas akhir)\s*[:–-]?\s*([\w/-]+(?:\s+[\w/-]+)?)/gi)) {
      deadlines.add(match[1].toLowerCase());
    }
  }
  if (deadlines.size > 1) return "Different deadlines mentioned: " + [...deadlines].join(" · ") + ". Check the original programs and dates.";
  return deadlines.size ? "Reported deadline: " + [...deadlines][0] + ". Verify the year and availability." : "No clear deadline detected. A post date is not an application deadline.";
}

export function priority(text, strict) {
  const words = [];
  if (/indonesia/i.test(text)) words.push("Indonesia");
  if (/equity.free|no equity|without equity|tanpa ekuitas/i.test(text)) words.push("No equity");
  if (/applications? open|masih buka/i.test(text)) words.push("Applications open");
  if (!words.length) words.push(...searchTerms(text).slice(-2));
  return { text:text.trim(), words, strict };
}

function mentions(title, word) {
  if (word === "No equity") return /equity.free|no equity|without equity|tanpa ekuitas/i.test(title);
  if (word === "Applications open") return /applications? (are )?open|pendaftaran dibuka/i.test(title);
  return title.toLowerCase().includes(word.toLowerCase());
}

export function rank(groups, rules) {
  return groups.map(group => {
    const matched = [], missing = [];
    let excluded = false;
    for (const rule of rules) {
      for (const word of rule.words) {
        if (mentions(group[0].title, word)) matched.push(word);
        else {
          missing.push(word);
          if (rule.strict) excluded = true;
        }
      }
    }
    const reason = [matched.length && "Mentions " + matched.join(", "), missing.length && "Check " + missing.join(", ")].filter(Boolean).join(" · ");
    return { group, excluded, reason, score:matched.length };
  }).sort((a,b) => b.score - a.score);
}
