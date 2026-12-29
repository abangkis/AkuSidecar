import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { briefRevision, evidenceRanges, excerptContexts, passages, words } from "../internal/httpapi/web/brief-evidence.js";
import { composeBrief } from "../internal/httpapi/web/brief-patterns.js";
import { schedule, screen, studyEntry, studyRows, variants } from "../scripts/brief-b6.mjs";
import { compareBatches } from "../scripts/brief-b6-batches.mjs";
import { localExcerptAudit } from "../scripts/brief-replay.mjs";

const rows = await studyRows();
const target = rows.find(r => r.author === "Stone Maps");
const body = v => [v.title, v.detail, v.note].filter(Boolean);

test("batch accounting compares all candidates, cache and reasoning without double counting", () => {
  const source = { corpus:"same", assessed:7, selected:["a","b"], events:["new_event","context_only"],
    providerCalls:2, batchMs:86000, remainingMs:4000,
    evaluations:[{phase:"candidate_evaluation", status:"completed", durationMs:900, queueWaitMs:25,
      inputTokens:9000, cachedInputTokens:4500, outputTokens:1000, reasoningOutputTokens:160}] };
  const brief = structuredClone(source);
  brief.evaluations[0].outputTokens += 80;
  brief.remainingMs -= 200;
  brief.selected.reverse();
  brief.events[1] = "contradiction";
  const compare = () => compareBatches([{source,brief}]);
  const r = compare();
  assert.equal(r.combinedPercent,0.8);
  assert.equal(r.outputPercent,8);
  assert.equal(r.costTargetMet,true);
  assert.equal(r.changedSelectionOrOrder,1);
  assert.equal(r.changedEvents,1);
  assert.equal(r.brief.assessed,7);
  assert.equal(r.brief.minimumRemainingMs,3800);
  assert.ok(!JSON.stringify(r).includes("contradiction"));
  brief.providerCalls++;
  assert.equal(compare().costTargetMet,false);
  brief.providerCalls--;
  brief.evaluations[0].outputTokens += 20;
  assert.equal(compare().costTargetMet,false);
  brief.evaluations[0].inputTokens = null;
  assert.equal(compare().costTargetMet,null);
  brief.corpus = "different";
  assert.throws(compare,/matched/);
  brief.corpus = source.corpus;
  brief.evaluations[0].phase = "acquisition_planning";
  assert.throws(compare,/matched/);
});


test("the same captured text powers both layouts, with no hints or answer keys in the reader", () => {
  for (const row of rows) {
    const [base, local] = row.views;
    const entry = studyEntry(row);
    const before = structuredClone(entry);
    assert.deepEqual(composeBrief(entry), local);
    assert.deepEqual(composeBrief(entry, "baseline"), base);
    assert.deepEqual(entry, before);
    assert.equal(entry.item.briefHint, undefined);
    assert.deepEqual(entry, studyEntry({...row, fact: "unrelated words", condition:"invented condition"}));
    assert.deepEqual(base.warnings, local.warnings);
    if (row.group === "control") {
      assert.deepEqual(local, base);
      continue;
    }
    const parts = body(local);
    assert.ok(parts.length <= 3 && words(parts.join(" ")) <= 45);
    assert.ok(parts.includes(base.title));
    assert.ok(parts.every(p => passages(row.text).includes(p)));
    assert.deepEqual(parts, passages(row.text).filter(p=>parts.includes(p)));
    assert.ok(local.focus, row.author);
    assert.ok(parts[local.focus.fact].includes(row.fact), row.author);
    assert.ok(parts[local.focus.limit].includes(row.condition), row.author);
  }
  const report = screen(rows);
  assert.equal(report.pairedCases, 16);
  assert.equal(report.syntheticPosts, 20);
  assert.deepEqual(report.variants.map(v => v.both), [0, 16]);
  assert.equal(report.modelCalls, 0);
});

test("a single-card Brief and a saved Brief show the same local evidence, even on historical rows", () => {
  const entry = studyEntry(target);
  const view = composeBrief(entry);
  assert.equal(view.detail,"The watch can store six regions.");
  assert.equal(view.note,"Downloads require a phone on Wi-Fi.");
  assert.deepEqual(view.focus,{fact:1,limit:2,label:"Requirement"});
  const revision = briefRevision(entry);
  entry.item.briefHint = {fact:[0,10],condition:[11,20],textHash:"stale"};
  assert.deepEqual(briefRevision(entry), revision);
  assert.deepEqual(composeBrief(entry),view);
  entry.item.knowledgeDelta = "contradiction";
  assert.notDeepEqual(briefRevision(entry),revision);
  assert.equal(composeBrief(entry).focus,undefined);
  entry.semanticEvent = {relation:"new_event", confidence:0.98};
  assert.deepEqual(composeBrief(entry),view);
});

test("corrections, missing evidence and final event relationships take priority", () => {
  for (const alter of [
    e => e.semanticEvent = {relation:"new_event", confidence:1, corrected:true},
    e => e.semanticEvent = {relation:"material_update", confidence:1},
    e => e.semanticEvent = {relation:"contradiction", confidence:1},
    e => e.semanticEvent = {relation:"new_event", unresolved:true, confidence:1},
    e => e.semanticEvent = {relation:"new_event", confidence:0},
    e => e.item.evidenceState = "unverified",
    e => delete e.item.evidenceState,
    e => e.item.knowledgeDelta = "contradiction",
    e => e.evidence.presentation = {textCompleteness:"truncated"},
    e => e.evidence.captureQuality = {verdict:"partial"},
    e => e.evidence.quotedPost = {text:"Another author's claim."},
    e => e.evidence.text += " Correction: The report was withdrawn.",
    e => e.evidence.text += " Koreksi dari tim kami.",
    e => e.evidence.text += " …",
    e => e.evidence.text += "a".repeat(12001),
    e => delete e.evidence
  ]) {
    for(const row of [target, rows.find(r=>r.author==="Ayu")]) {
      const entry = studyEntry(row);
      alter(entry);
      assert.deepEqual(composeBrief(entry),composeBrief(entry,"baseline"),String(alter));
    }
  }
});

function synthetic(fact, condition, {intro="Our winter residency is welcoming applications from independent writers around the country this year.",
  summary=intro, suffix="The full program will be discussed during the first week of the new season.", reverse=false}={}) {
  const parts = reverse ? [intro, condition, fact, suffix] : [intro, fact, condition, suffix];
  return studyEntry({text:parts.join(" "),summary,author:"Fictional workshop"});
}

test("a benefit and its limitation can be recovered without a number or a matching summary", () => {
  for (const [fact,condition] of [
    ["We prepay fares.", "Travel support is available only for fellows arriving by train."],
    ["We waive tuition fees.", "Fee support is limited to returning students."],
    ["Panitia menanggung ongkos perjalanan.", "Bantuan hanya berlaku bagi peserta luar daerah."],
    ["Bedeng tinggi unggul.", "Selisih hasil panen hanya terlihat di lahan dengan tanah liat."],
    ["We reimburse registration costs.", "Reimbursement requires payment receipts from the venue."]
  ]) {
    const v=composeBrief(synthetic(fact,condition));
    assert.equal(body(v)[v.focus?.fact],fact);
    assert.equal(body(v)[v.focus?.limit],condition);
  }
});

test("a backward reference stays beside its antecedent, including passive benefits", () => {
  for (const [claim, scope] of [
    ["Ongkos sewa alat akan diganti.", "Penggantian hanya berlaku untuk anggota aktif."],
    ["I noticed a change in my posture.", "That only happened when I used the tall desk."],
    ["Kami melihat perbedaan yang mencolok.", "Hal itu hanya terjadi saat kami bertugas bersama."]
  ]) {
    const view = composeBrief(synthetic(claim,scope));
    assert.equal(body(view)[view.focus?.fact],claim);
    assert.equal(body(view)[view.focus?.limit],scope);
  }
  const introduction = "Versi terbaru aplikasi peta tersedia untuk pelanggan yang bekerja di lapangan sepanjang hari.";
  const claim = "Tidak perlu menyalakan komputer untuk membuka arsip.";
  const scope = "Syaratnya, pengguna harus mengunduh arsip terlebih dahulu.";
  const view = composeBrief(synthetic(claim,scope,{intro:introduction,summary:introduction+" "+claim}));
  assert.equal(body(view)[view.focus?.limit],scope);
  const switched = composeBrief(synthetic("The workshop pays tuition fees.",
    "That only happened when I worked at night.",{reverse:true}));
  assert.equal(switched.focus, undefined);
});

test("a short neighboring sentence, a promotion or an unrelated perk is insufficient", () => {
  for(const sentence of ["Coffee is free.", "Our office moved.", "The cafe includes three pastries.", "Click here for details.",
    "The meeting starts at noon.", "It pays for travel.", "The bookshop opens early.", "We also provide lunch.",
    "We sell postcards.", "Contact the team.", "Wi-Fi is available.", "Subscribe for discounts.", "Kopi tersedia gratis."]) {
    const entry=synthetic(sentence,"Travel support is available only to fellows arriving by train.");
    const view=composeBrief(entry);
    assert.ok(!body(view).includes(sentence),sentence);
    assert.equal(view.focus,undefined,sentence);
  }
});

test("a restriction before the evidence keeps its order and its exact scope", () => {
  const entry=synthetic("Cycling accounted for 23% of trips.","The survey excludes night shifts.",{reverse:true});
  const view=composeBrief(entry);
  assert.deepEqual(view.focus,{limit:1,fact:2,label:"Exclusion"});
  assert.equal(view.detail,"The survey excludes night shifts.");
  assert.equal(view.note,"Cycling accounted for 23% of trips.");
});

test("a stronger pair can replace incidental detail, never a deadline, quantity or second condition", () => {
  for (const detail of ["The activity log shows deletion dates for every project.","Applications close before the winter deadline.",
    "The package includes 12 additional files.","Desktop access requires a separate paid account with verified billing details."]) {
    const intro="The new desktop recovery window for deleted recordings is available in our editing software.";
    const entry=synthetic(detail,"Deleted clips remain recoverable for 14 days.",{intro,summary:intro+" "+detail+" Retention is 14 days.",suffix:"Recovery works only with local projects."});
    const base=composeBrief(entry,"baseline"), v=composeBrief(entry);
    assert.equal(base.detail, detail);
    if(detail.includes("activity log")){
      assert.ok(v.focus);
      assert.ok(v.detail.includes("14 days"));
      assert.ok(v.note.includes("only with local"));
    } else assert.ok(body(v).includes(detail));
  }
});

test("long, repeated or split passages cannot create an artificial fact and scope", () => {
  const fact="We reimburse travel expenses.";
  const scope="Payment requires original receipts.";
  for (const e of [
    synthetic(fact,scope,{suffix:fact}),
    synthetic(fact,scope,{suffix:scope}),
    synthetic(fact,"Our team is available in person.",{suffix:scope}),
    synthetic(fact,scope,{intro:"Here is the full description of our residency for applicants from across the country who have worked for a long time in a field related to the theme of the project and are interested in moving here for the winter."}),
    synthetic(fact,"Payment does not require original receipts.",{suffix:"Payment requires an invitation."})
  ]) assert.equal(composeBrief(e).focus,undefined);
});

test("short originals and structured views retain the B1–B5 rendering", () => {
  for (const file of ["brief-posts", "brief-matched"]) {
    const cases = JSON.parse(readFileSync(new URL("./fixtures/" + file + ".json", import.meta.url)));
    for (const row of cases) {
      const entry = studyEntry(row);
      const base = composeBrief(entry,"baseline");
      if (base.mode !== "excerpt") assert.deepEqual(composeBrief(entry),base);
    }
  }
});

test("a plain excerpt keeps visible gaps and only restores a supported connecting sentence", () => {
  const title = "The community library tested a new system for volunteers shelving donated books.";
  const detail = "The collection has a permanent home in the north wing.";
  const make = middle => studyEntry({ text: [title, middle, detail,
    "The library is next to the town square and a cafe."].join("\r\n"), summary: title + " " + detail });
  const gap = make("The schedule was printed on recycled paper.");
  const excerpt = composeBrief(gap);
  assert.deepEqual(body(excerpt), [title, detail]);
  assert.deepEqual(excerpt.gaps, [false, true]);
  assert.deepEqual(evidenceRanges(excerpt, gap.evidence.text).map(r => r.value), [title, detail]);
  assert.deepEqual(excerptContexts(excerpt, gap.evidence.text), ["", "The schedule was printed on recycled paper."]);
  assert.deepEqual(excerptContexts(excerpt, gap.evidence.text + detail), []);
  assert.deepEqual(excerptContexts(excerpt, gap.evidence.text.replace(title, "Another post.")), []);
  assert.deepEqual(excerptContexts(excerpt, title + " " + "a".repeat(601) + " " + detail), ["",""]);
  const quote = "A <literal> & phrase.\r\nB is another line.";
  assert.deepEqual(excerptContexts(excerpt, title + "\r\n" + quote + " " + detail), ["", quote]);
  assert.equal(excerpt.emphasis, 0);
  const outcome = "Volunteers learned to locate returned books.";
  const continuous = composeBrief(make(outcome));
  assert.deepEqual(body(continuous), [title, outcome, detail]);
  assert.equal(continuous.gaps, undefined);
  assert.equal(continuous.emphasis, 1);
});

test("explicit outcomes in both languages remain whole without a matching summary", () => {
  for (const outcome of ["The result was a quieter reading room.", "Hasilnya, ruang baca menjadi lebih tenang."]) {
    const entry = synthetic(outcome, "Several observers were at the event.");
    const v = composeBrief(entry);
    assert.equal(body(v)[v.emphasis], outcome);
    assert.equal(v.focus, undefined);
    assert.ok(v.trace);
  }
});

test("negated requirements, unrelated conditions and uncertain reports do not get a fact and condition label", () => {
  for (const [fact, scope] of [
    ["We reimburse travel expenses.", "No original receipt is required."],
    ["Panitia mengganti biaya transportasi.", "Pembayaran tidak memerlukan bukti pembelian."],
    ["We saved 30 minutes each morning.", "Coffee is only available on Fridays."],
    ["Kami menanggung biaya pendaftaran.", "Toko hanya buka sampai sore."],
    ["Our campsite provides firewood.", "The award is restricted to residents."],
    ["Refunds cover fares.", "Payment is not only for students."],
    ["Pengeluaran bulanan turun.", "Selisih hanya terlihat saat musim hujan, tetapi belum terverifikasi."]
  ]) assert.equal(composeBrief(synthetic(fact, scope)).focus, undefined, scope);
});

test("source navigation accepts only unique, exact and ordered captured passages", () => {
  const text = "  Context.\r\nA <literal> & detail.\nThe condition.  ";
  const plain = {mode:"excerpt", title:"Context.", detail:"A <literal> & detail.", note:"The condition.", trace:true};
  const ranges = evidenceRanges(plain, text);
  assert.equal(ranges.length, 3);
  for (const {value,start} of ranges) assert.equal(text.slice(start, start + value.length), value);
  const enhanced = {...plain, focus:{fact:1, limit:2, label:"Scope"}};
  assert.deepEqual(evidenceRanges(enhanced, text).map(r => [r.value, r.restriction]),
    [[plain.detail, false], [plain.note, true]]);
  for (const invalid of [text + plain.note, text.replace("<literal>", "literal"),
    [plain.title, plain.note, plain.detail].join(" "), text + "x".repeat(12000)]) {
    assert.deepEqual(evidenceRanges(plain, invalid), []);
  }
  assert.deepEqual(evidenceRanges({...plain, trace:false}, text), []);
  assert.deepEqual(evidenceRanges({...plain, mode:"original"}, text), []);
  assert.deepEqual(evidenceRanges({...plain, mode:"archive"}, text), []);
});

test("the extraction rules cannot change classification or request additional context", () => {
  for (const row of rows) {
    const [base, local] = row.views;
    assert.equal(local.kind, base.kind);
    assert.equal(local.relationship, base.relationship);
    assert.equal(local.mode, base.mode);
    const detected = evidenceRanges(local, row.text);
    if (local.focus) assert.equal(detected.length, 2, row.author);
    if (row.group === "control") assert.equal(detected.length, 0);
  }
});

test("the local replay emits flags without retaining the post or the author", () => {
  const entry = studyEntry(target);
  const audit = localExcerptAudit(entry);
  assert.ok(Object.values(audit).every(v => typeof v === "boolean"));
  assert.ok(audit.changed && audit.paired && audit.traceable);
  assert.ok(!audit.jump && !audit.removedQuantity && !audit.addedOutsideSource);
  entry.item.evidenceState = "unverified";
  assert.ok(localExcerptAudit(entry).unchangedFallback);
  assert.equal(localExcerptAudit(studyEntry(rows.find(r => r.group === "control"))), null);
  const plain = {mode:"excerpt", title:"A standalone line.", trace:true};
  for (const gap of [320,321]) assert.equal(evidenceRanges(plain,"x".repeat(gap) + plain.title)[0].jump, gap>320);
});

test("bilingual nonnumeric examples distinguish a supported condition from an unrelated sentence", () => {
  const cases = JSON.parse(readFileSync(new URL("./fixtures/brief-nonnumeric.json", import.meta.url)));
  let linked = 0, guards = 0, swaps = 0;
  for (const row of cases) {
    const entry = studyEntry(row);
    assert.doesNotMatch(entry.evidence.text, /\d/);
    const before = composeBrief(entry, "baseline");
    const view = composeBrief(entry);
    assert.equal(view.kind, before.kind);
    if (!row.linked) {
      guards++;
      assert.equal(view.focus, undefined);
      continue;
    }
    linked++;
    assert.ok(view.focus, row.fact);
    assert.equal(body(view)[view.focus.fact], row.fact);
    assert.equal(body(view)[view.focus.limit], row.condition);
    assert.ok(words(body(view).join(" ")) <= 45);
    for (const other of cases.filter(c => c.linked && c.lang === row.lang && c !== row)) {
      const mixed = studyEntry({...row, text:row.text.replace(row.condition, other.condition)});
      assert.equal(composeBrief(mixed).focus, undefined, row.fact + " " + other.condition);
      swaps++;
    }
  }
  assert.deepEqual({linked,guards,swaps}, {linked:8,guards:4,swaps:24});
});

test("the two reader groups rotate content, treatment and answer positions", () => {
  const decks = [0,1].map(i => schedule(rows, i));
  assert.equal(new Set(decks.map(deck => deck[0].variant)).size,2);
  for (const deck of decks) {
    assert.equal(new Set(deck.map(t => t.text)).size, rows.length);
    for (const [i] of variants.entries()) {
      const group = deck.filter(t => t.variant === i);
      assert.equal(group.length, 10);
      assert.equal(new Set(group.map(t => t.group)).size,5);
      for(const category of new Set(group.map(t=>t.group))) assert.equal(group.filter(t=>t.group===category).length,2);
      for (const answer of [0,1,2]) assert.ok([3,4].includes(group.filter(t => t.correct === answer).length));
    }
  }
  for (const row of rows) {
    const samples = decks.map(deck => deck.find(t => t.text === row.text));
    assert.equal(new Set(samples.map(t => t.variant)).size,2);
    assert.equal(new Set(samples.map(t => t.correct)).size,2);
    assert.ok(samples.every(t => t.choices[t.correct] === row.choices[row.correct]));
  }
});
