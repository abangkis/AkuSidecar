import { words } from "./brief-evidence.js";

// Select whole passages from the same captured post. The saved summary may
// guide selection but is never a source for display text, units or conditions.
const excludes = /\b(?:exclud(?:e[ds]?|ing)|except|does not (?:include|cover)|not included|tidak termasuk|tidak mencakup|kecuali|di luar cakupan)\b/i;
const requires = /\b(?:requir(?:e[ds]?|ing)|must|need to|wajib|harus|memerlukan|mensyaratkan|dibutuhkan)\b/i;
const restricts = /\b(?:only|unless|without|limited to|cannot|never|not available|no access|until|if|pending|subject to|restricted to|provided that|applies to|hanya|tanpa|tidak berlaku|belum|terbatas|hingga|sampai|jika|asalkan|khusus|berlaku bagi)\b/i;
const disputed = /\b(?:correction|corrected|retract(?:ed|ion)|withdrawn|incorrect|disputed|false|rumou?r|uncertain|unconfirmed|superseded|koreksi|diralat|ralat|dibantah|dicabut|keliru|belum pasti|belum dikonfirmasi|belum terverifikasi)\b/i;
const dangling = /^(?:[-•#~]|\d+[.)]\s|https?:|like\b|follow\b|subscribe\b|click\b|this\b|these\b|those\b|they\b|he\b|she\b|it\b|instead\b|however\b|but\b|ini\b|itu\b|namun\b|tapi\b)/i;
const explicitCondition = /^(?:syaratnya|ketentuannya|dengan catatan|the (?:only )?(?:condition|prerequisite) is|on condition that)\b/i;
const refersBack = /^(?:(?:that|this|it) (?:is |was )?only|(?:ini|itu|hal (?:ini|itu)) hanya)\b/i;
const quantities = text => text.match(/(?:\p{Sc}\s*)?\d+(?:[.,:]\d+)*(?:%|[x×])?/gu) || [];

function limitLabel(text) {
  if (/\b(?:not only|bukan hanya|tidak hanya|not require[ds]?|never require[ds]?|no\b.{1,50}\brequired|tidak (?:wajib|perlu|memerlukan|harus|dibutuhkan|disyaratkan))\b/i.test(text)) return;
  if (excludes.test(text)) return "Exclusion";
  if (/\b(?:must not|dilarang|tidak boleh)\b/i.test(text)) return "Restriction";
  if (requires.test(text) || explicitCondition.test(text)) return "Requirement";
  if (/\b(?:qualify|eligible|eligibility|only for (?:members|students|residents|applicants)|hanya (?:berlaku |tersedia )?bagi|hanya untuk (?:peserta|anggota))\b/i.test(text)) return "Eligibility";
  if (/\b(?:only (?:when|if|until)|hanya [^.!?]{0,30}\b(?:ketika|saat|jika))\b/i.test(text)) return "Condition";
  if (restricts.test(text) ||
      /\b(?:disappears?|disappeared|vanish(?:es|ed)?|ends?|ended|stops?|stopped)\s+(?:when|after|once)\b|\b(?:hilang|berhenti|berakhir) (?:saat|ketika|setelah)\b/i.test(text)) return "Scope";
}

function usable(text, linked = false) {
  return text && text.length <= 240 && words(text) >= 3 && (linked || !dangling.test(text)) &&
    /[.!。！]["”']?$/u.test(text) && !text.endsWith("...") && !/https?:\/\/|@\w+/.test(text);
}

// Adjacency alone can pair an unrelated perk with a restriction. Look for
// a concrete action or result and support in the neighboring text or in
// the stored summary. A summary in another language may have no word overlap.
const general = /^(?:about|after|also|available|before|dari|dengan|from|have|into|kami|only|saya|that|their|there|these|this|untuk|with|yang|your|will|lebih|dalam|para|pada|telah|post|hanya|bagi|free|every|tahun|team|bisa|dapat|when|time|than|where|which|people|help)$/i;
const benefit = /\b(?:prepays?|prepaid|reimburs\w*|refund\w*|waiv\w*|covers?|provides?|pays?|sponsors?|funds?|membiayai|menanggung|mengganti|menyediakan|mendapat(?:kan)?|ditanggung|dibayar(?:kan)?|dibiayai|diganti(?:kan)?|dibebaskan|disubsidi)\b/i;
const change = /\b(?:improv\w*|increas\w*|decreas\w*|declin\w*|reduc\w*|outperform\w*|sav(?:e[sd]?|ing)|fell|grew|rose|won|stopped|no longer|faster|slower|better|worse|easier|harder|unggul|lebih (?:cepat|baik|hemat|murah|rendah|tinggi|mudah|sulit|lama|sering)|menurun|meningkat|berkurang|bertambah|menghemat|turun|naik|membaik|menang)\b/i;
const capability = /\b(?:can|lets?|supports?|enables?|allows?|store[sd]?|stays?|remains?|runs?|keeps?|retains?|saves?|blocks?|works?|includes?|tersedia|dapat|bisa|tetap|mendukung|menyimpan|tersimpan|disimpan|berjalan|mengizinkan|memungkinkan)\b/i;
const ancillary = /\b(?:read more|follow us|help (?:page|center)|documentation|brochure|photo gallery|learn more|further reading|catatan harian|brosur|halaman bantuan|baca juga|selengkapnya|dokumentasi)\b/i;
const measurement = /(?:\d[%×]|\p{Sc}\s*\d|\b(?:\d[\d.,]*|two|three|four|five|six|seven|eight|nine|ten|dua|tiga|empat|lima|enam|tujuh|delapan|sembilan|sepuluh)\s+[\p{L}]{2,})/iu;
const amountVerb = /\b(?:lasted|earned|accounted|gets?|holds?|pays?|covered|retains?|used|includes?|saved|received|paid|receives?|menghemat|menerima|memperoleh|membayar)\b/i;
const measuredUnit = /\d[%×]|\p{Sc}\s*\d|\b(?:hours?|minutes?|weeks?|months?|years?|days?|seconds?|messages?|files?|pages?|users?|euros?|pounds?|dollars?|detik|menit|jam|hari|minggu|bulan|tahun|pesan|berkas|halaman|rupiah)\b/iu;
const protectedDetail = /\b(?:apply|deadline|closes?|closing|expires?|registration|opening|contact|price|costs?|terms|eligibility|not|never|no|except|before|after|until|starts?|opens?|syarat|daftar|pendaftaran|batas|hubungi|mulai|tutup|berakhir|harga|biaya|tidak|jangan|sebelum|setelah)\b/i;
const concrete = /\b(?:released?|shipped|launch(?:ed|es)?|announced|introduced|adds?|built|developed|published|designed|created|decided|realized|learned|found|discovered|showed|reported|because|mengumumkan|merilis|meluncurkan|menambahkan|menerbitkan|membuat|menemukan|memutuskan|menunjukkan|berhasil|ternyata|karena)\b/i;
const separateThought = /\b(?:separately|unrelated|another topic|in other news|on a different note|on a side note|meanwhile|selain itu|sementara itu|topik lain|di sisi lain)\b/i;
const explicitResult = /^(?:the (?:result|takeaway|outcome|decision)|in short|as a result|we (?:found|chose|decided)|i (?:decided|learned)|hasilnya|intinya|kesimpulannya|dampaknya|pelajarannya|kami (?:menemukan|memilih|memutuskan)|saya (?:memilih|belajar|memutuskan))\b/i;
const costContext = /\b(?:travel|fares?|transport|tuition|fees?|expenses?|scholarship|payments?|funding|grants?|tickets?|costs?|subsid(?:y|ies)|allowances?|reimbursements?|refunds?|bantuan|biaya|beasiswa|ongkos|tiket|perjalanan|transportasi|dana|penggantian|subsidi|tunjangan)\b/i;
const resultContext = /\b(?:effects?|results?|benefits?|impacts?|study|trial|survey|differences?|observations?|changes?|savings?|estimates?|gains?|samples?|measured|measurements?|counted|logged|hasil|efek|dampak|manfaat|penghematan|selisih|perbedaan|temuan|sampel|perubahan|penelitian|percobaan|catatan|survei|pengamatan)\b/i;
const personal = /\b(?:i|me|my|mine|saya|aku)\b/i;
const collective = /\b(?:we|our|us|kami|kita)\b/i;

function terms(text) {
  const tokens = text.toLowerCase().match(/[\p{L}]{4,}/gu) || [];
  return new Set(tokens.filter(t => !general.test(t)).map(t => t.length > 4 ? t.replace(/(?<![siu])s$/, "") : t));
}

function supports(fact, limit, keys, context, known, cited, follows) {
  const scope = terms(limit);
  // Sharing an auxiliary or action verb alone does not link two subjects.
  const shared = [...keys].some(k => scope.has(k) && !capability.test(k) && !change.test(k) && !benefit.test(k));
  const citedScope = [...scope].filter(k => known.has(k)).length >= 2;
  const related = shared || citedScope || [...scope].some(k => context.has(k));
  if (change.test(fact) && resultContext.test(limit)) {
    // A generic reference to an effect is weak if the point of view
    // shifts between a personal claim and a finding about other people.
    if (personal.test(fact) && !personal.test(limit) && !collective.test(limit)) return shared || citedScope;
    if (personal.test(limit) && !personal.test(fact) && !collective.test(fact)) return shared || citedScope;
    return true;
  }
  if (benefit.test(fact) && costContext.test(fact) && costContext.test(limit)) return true;
  if (measurement.test(fact) && (measuredUnit.test(fact) || [...keys].some(k => context.has(k))) &&
      (amountVerb.test(fact) || capability.test(fact) || change.test(fact) || quantities(fact).length)) {
    return related || resultContext.test(limit) || costContext.test(limit) ||
      /\b(?:qualify|eligib\w*|offer|access|downloads?|paid|subscribers?|members?|akses|anggota|unduhan|peserta)\b/i.test(limit);
  }
  return (shared || cited && citedScope && !follows) && (benefit.test(fact) || change.test(fact) || capability.test(fact));
}

function include(view, parts, additions) {
  const keep = new Set([view.title, view.detail, ...additions].filter(Boolean));
  if ([...keep].some(p => !parts.includes(p) || parts.indexOf(p) !== parts.lastIndexOf(p))) return;
  const selected = parts.filter(p => keep.has(p));
  if (selected.length > 3 || words(selected.join(" ")) > 45 ||
      parts.indexOf(selected.at(-1)) - parts.indexOf(selected[0]) > 6) return;
  const [title, detail, note] = selected;
  return { ...view, title, detail, note };
}

function paired(view, parts, summary) {
  const lead = parts.indexOf(view.title);
  const context = terms(view.title);
  const known = terms(summary);
  const amounts = new Set(quantities(summary));
  const options = [];
  for (let i = Math.max(0, lead - 1); i < Math.min(parts.length, lead + 7); i++) {
    const limit = parts[i], label = limitLabel(limit);
    const dependent = refersBack.test(limit) || explicitCondition.test(limit);
    if (!label || !usable(limit, dependent)) continue;
    for (const j of [i - 1, i + 1]) {
      if (dependent && j > i) continue;
      const fact = parts[j];
      if (!usable(fact) || ancillary.test(fact) || separateThought.test(fact) ||
          separateThought.test(limit) || limitLabel(fact) || j < lead && i !== lead) continue;
      const alreadyShown = fact === view.title || fact === view.detail;
      const count = quantities(fact);
      const keys = terms(fact);
      const cited = [...keys].filter(k => known.has(k)).length >= 2;
      // When the limit itself opens the excerpt, it cannot independently
      // corroborate a neighboring fact.
      const sameSpeaker = (personal.test(fact) && personal.test(limit)) ||
        (collective.test(fact) && collective.test(limit));
      const direct = (explicitCondition.test(limit) && (alreadyShown || cited)) ||
        (refersBack.test(limit) && (sameSpeaker || alreadyShown && isResult(fact)));
      if (!direct && !supports(fact, limit, keys, i === lead ? new Set() : context, known, cited, j > i)) continue;
      const citedNumber = count.some(n => amounts.has(n));
      // Never introduce one side of a claim with two neighboring limits.
      const other = parts[2 * j - i];
      if (other && limitLabel(other) && other !== view.title && other !== view.detail) continue;
      let next = include(view, parts, [fact, limit]);
      // An incidental second passage can crowd out both a quantity and its
      // condition. Only make room for a well-supported pair. The full post
      // remains available, including the displaced passage.
      const detail = view.detail;
      if (!next && detail && !alreadyShown && view.title !== limit && detail !== limit &&
          (citedNumber || measurement.test(fact) && cited) &&
          !limitLabel(detail) && !protectedDetail.test(detail) && !measurement.test(detail) &&
          !quantities(detail).length && usable(detail)) {
        next = include({ ...view, detail: undefined }, parts, [fact, limit]);
      }
      if (!next) continue;
      const shown = [next.title, next.detail, next.note];
      next.focus = { fact: shown.indexOf(fact), limit: shown.indexOf(limit), label };
      const score = Number(citedNumber) * 4 + Number(alreadyShown) * 2 + Number(cited);
      options.push({ next, score });
    }
  }
  options.sort((a,b) => b.score - a.score);
  if (options.length > 1 && options[0].score === options[1].score) return;
  return options[0]?.next;
}

function addMissingContext(view, parts, summary) {
  const missing = new Set(quantities(summary));
  for (const n of quantities([view.title, view.detail].join(" "))) missing.delete(n);
  const lead = parts.indexOf(view.title);
  const candidates = parts.slice(lead + 1, lead + 7).filter(p => p !== view.detail && usable(p) &&
    !ancillary.test(p) && !separateThought.test(p) && !refersBack.test(p) && !explicitCondition.test(p));
  const quantity = candidates.find(p => quantities(p).some(n => missing.has(n)));
  if (quantity) {
    const i = parts.indexOf(quantity);
    const limits = [parts[i - 1], parts[i + 1]].filter(p => p && limitLabel(p));
    if (!limits.length) return include(view, parts, [quantity]);
    return;
  }
  if (limitLabel(view.title) || view.detail && limitLabel(view.detail)) return;
  const known = terms(summary);
  const shown = terms([view.title, view.detail].join(" "));
  const limits = candidates.filter(p => limitLabel(p) && [...terms(p)].some(k => shown.has(k)) &&
    [...terms(p)].some(k => known.has(k) && !shown.has(k)));
  if (limits.length === 1) return include(view, parts, limits);

  // Reconnect two excerpts when the single omitted sentence explains
  // the transition. Never fill a gap with an unrelated announcement.
  if (view.detail && parts.indexOf(view.detail) === lead + 2) {
    const middle = parts[lead + 1];
    if (candidates.includes(middle) && !quantities(middle).length &&
        [...terms(middle)].some(k => shown.has(k) || known.has(k)) &&
        (limitLabel(middle) || isResult(middle))) return include(view, parts, [middle]);
  }

  // A short result buried behind an introductory sentence can carry more
  // information than the lead. Require independent support for new terms.
  const hasResult = [view.title, view.detail].some(t => t && isResult(t));
  const context = parts[lead - 1];
  if (usable(context) && !ancillary.test(context) && !separateThought.test(context)) candidates.push(context);
  const results = candidates.filter(p => {
    const index = parts.indexOf(p);
    if (index > lead + 3 || quantities(p).length || limitLabel(p)) return false;
    if ([parts[index - 1], parts[index + 1]].some(q => q && limitLabel(q))) return false;
    if (!hasResult && explicitResult.test(p) && index === lead + 1) return true;
    const hits = [...terms(p)].filter(k => known.has(k) && !shown.has(k)).length;
    const adjacent = Math.abs(lead - index) === 1 || view.detail && Math.abs(parts.indexOf(view.detail) - index) === 1;
    return hits >= 3 || hits >= 2 && (adjacent || !hasResult && isResult(p));
  });
  if (results.length === 1) return include(view, parts, results);
}

function isResult(p) {
  return (explicitResult.test(p) || concrete.test(p) || change.test(p) || capability.test(p) || benefit.test(p)) &&
    !ancillary.test(p) && !separateThought.test(p) && usable(p);
}

function emphasis(view, summary) {
  if (limitLabel(view.title) || isResult(view.title)) return 0;
  const known = terms(summary), lead = terms(view.title);
  const matches = p => [...terms(p)].filter(k => known.has(k)).length;
  for (const [i, p] of [view.detail, view.note].entries()) {
    if (!usable(p) || limitLabel(p) || ancillary.test(p) || separateThought.test(p)) continue;
    if (isResult(p)) return i + 1;
    // A concrete second line can carry the subject of the post even when
    // there is no number, action verb or explicit takeaway.
    if (matches(p) > matches(view.title) && [...terms(p)].filter(k => known.has(k) && !lead.has(k)).length >= 3) return i + 1;
  }
  return 0;
}

export function refineExcerpt(view, entry, parts, text) {
  const { item, semanticEvent: event } = entry;
  if (view.warnings.length || text.length > 12000 || !parts.includes(view.title) ||
      !["primary", "secondary"].includes(item?.evidenceState) || disputed.test(text)) return view;
  if (event ? event.corrected || event.unresolved || event.relation !== "new_event" || !(event.confidence > 0)
            : item.knowledgeDelta === "contradiction") return view;
  for (const p of [view.title, view.detail]) {
    if (p && parts.indexOf(p) !== parts.lastIndexOf(p)) return view;
  }
  const summary = (item.whatChanged || "").slice(0, 1200);
  const pair = paired(view, parts, summary);
  const local = pair || addMissingContext(view, parts, summary) || view;
  const lines = [local.title, local.detail, local.note].filter(Boolean);
  const indices = lines.map(p => parts.indexOf(p));
  if (indices.some((n, i) => n < 0 || i && n <= indices[i - 1])) return view;
  const gaps = indices.map((n, i) => i > 0 && n > indices[i - 1] + 1);
  const result = { ...local, trace: true };
  if (gaps.some(Boolean)) result.gaps = gaps;
  if (!pair) result.emphasis = local.title !== view.title ? lines.indexOf(view.title) : emphasis(local, summary);
  return result;
}
