// Offline audit. Run with an explicit path to an existing SQLite database.
// Never print evidence, prompts, titles, names, post IDs or profile values.
import { DatabaseSync } from "node:sqlite";
import { pathToFileURL } from "node:url";
import { composeBrief } from "../internal/httpapi/web/brief-patterns.js";
import { evidenceRanges, excerptContexts, partialCapture, words } from "../internal/httpapi/web/brief-evidence.js";

const start = "2026-12-24";
const end = "2026-12-27T13:28:19Z";
const pvStart = "2026-12-27T05:25";
const count = (rows, test) => rows.filter(test).length;
const sum = (rows, field) => rows.reduce((total, row) => total + row[field], 0);
const frequency = values => Object.fromEntries([...new Set(values)].sort().map(v => [v, count(values, x => x === v)]));

export function visibleBriefText(view) {
  return [view.subject, view.title, view.listIntro, view.detail, view.note, ...view.warnings,
    view.relationship !== "Possible overlap" && view.relationship,
    ...(view.facts || []).flat(), ...(view.steps || []), ...(view.change || []).flat(), ...(view.items || []),
    view.more && "More items in Source.",
    view.chart?.metric, view.chart?.sample, ...(view.chart?.bars || []).flatMap(([name,, rate]) => [name, rate + "%"])
  ].filter(Boolean).join(" ");
}

function numericMisses(output, source) {
  // This is a screening rule, not an entailment or factual accuracy score.
  const numbers = text => text.match(/(?:\p{Sc}\s*)?\d+(?:[.,:]\d+)*%?/gu) || [];
  const available = new Set(numbers(source));
  return numbers(output).filter(value => !available.has(value)).length;
}

// A second, stricter screen on the primary card body. Count each displayed
// passage once. Keep labels, disclosure text and missing-field checks out.
export function passageAudit(view, block) {
  const plain = s => s.replace(/\s+/gu, " ").trim();
  const source = plain(block?.text || "");
  const fields = [view.subject, view.title, view.listIntro, view.detail,
    view.note !== "More steps in Source." && view.note,
    ...(view.steps || []), ...(view.items || []),
    ...(view.facts || []).filter(([label])=>label!=="Check").map(([,value])=>value),
    ...(view.change || []).map(([,value])=>value)
  ].filter(Boolean);
  return { passages:fields.length, assembled:fields.filter(value=>!source.includes(plain(value))).length };
}

// Excerpt-only B6 comparison. Use the same corrected text, assessment and
// final event for both variants. Return only counts and flags to the caller.
export function localExcerptAudit(entry, view = composeBrief(entry)) {
  const base = composeBrief(entry, "baseline");
  if (base.mode !== "excerpt") return null;
  const text = entry.evidence.text;
  const body = v => [v.title, v.detail, v.note].filter(Boolean);
  const before = body(base), after = body(view);
  const changed = before.join(" ") !== after.join(" ");
  const spans = evidenceRanges(view, text);
  const counts = lines => lines.join(" ").match(/(?:\p{Sc}\s*)?\d+(?:[.,:]\d+)*(?:%|[x×])?/gu) || [];
  const present = new Set(counts(after));
  return {
    noDigits: !/\d/.test(text), traceable: spans.length > 0, jump: spans.some(s => s.jump),
    changed, withGaps: Boolean(view.gaps), inlineContext: excerptContexts(view, text).some(Boolean),
    paired: Boolean(view.focus),
    differentEmphasis: Boolean(view.focus || view.emphasis),
    unchangedFallback: !view.trace && !changed,
    omittedPassage: before.some(p => !after.includes(p)),
    removedQuantity: counts(before).some(n => !present.has(n)),
    addedOutsideSource: after.some(p => !before.includes(p) && !text.includes(p)),
    addedOverBudget: changed && words(after.join(" ")) > 45
  };
}

function summarizeExcerpts(rows) {
  const excerpts = rows.map(row => row.excerptAudit).filter(Boolean);
  const totals = list => ({n:list.length, ...Object.fromEntries(Object.keys(excerpts[0] || {})
    .filter(k => k !== "noDigits").map(k => [k, count(list, r => r[k])]))});
  return {all:totals(excerpts), withoutDigits:totals(excerpts.filter(r => r.noDigits))};
}

function group(rows) {
  return {
    n: rows.length,
    partial: count(rows, r => r.partial),
    structured: count(rows, r => r.mode === "structured"),
    original: count(rows, r => r.mode === "original"),
    excerpt: count(rows, r => r.mode === "excerpt"),
    archive: count(rows, r => r.mode === "archive"),
    passages: sum(rows, "passages"), assembled: sum(rows, "assembled"),
    oldWithUnmatchedNumbers: count(rows, r => r.oldMiss),
    newWithUnmatchedNumbers: count(rows, r => r.newMiss),
    sourceWords: sum(rows, "sourceWords"),
    oldWords: sum(rows, "oldWords"),
    newWords: sum(rows, "newWords")
  };
}

export function historicalBriefAudit(filename) {
  const db = new DatabaseSync(filename, { readOnly: true });
  try {
    db.exec("PRAGMA query_only=ON; BEGIN");
    const timeline = db.prepare(`SELECT t.run_id,t.source,t.evidence_key,t.item_json,t.assessment_json,
      json_extract(s.coverage_json,'$.recommendationVersion') algo,t.evidence_snapshot_json,v.evidence_json,
      r.event_id, r.relation,r.confidence,r.corrected,r.reason
      FROM timeline_items t JOIN sessions s ON s.id=t.session_id
      LEFT JOIN timeline_evidence_overrides v ON v.timeline_id=t.id
      LEFT JOIN semantic_event_reports r ON r.timeline_id=t.id
      WHERE t.created_at>=? AND t.created_at<? AND t.batch_state='visible'
      ORDER BY t.created_at DESC, t.rank, t.id`).all(start, end);
    const observations = db.prepare("SELECT observation_json FROM observations WHERE run_id=? ORDER BY created_at,rowid");
    const projected = [];
    const rows = timeline.map(row => {
      // Match the original design review's longest block, independent of the
      // current Timeline page and any subsequent changes to retention.
      const blocks = observations.all(row.run_id).flatMap(observation =>
        JSON.parse(observation.observation_json).snapshots.flatMap(snapshot => snapshot.blocks))
        .filter(b => b.evidenceKey === row.evidence_key);
      const block = blocks.toSorted((a, b) => (b.text?.length || 0) - (a.text?.length || 0))[0];
      const item = JSON.parse(row.item_json);
      const assessment = JSON.parse(row.assessment_json);
      const entry = { item, evidence: block, assessment, semanticEvent: row.event_id && {
        eventId: row.event_id, relation: row.relation, confidence: row.confidence, corrected: Boolean(row.corrected),
        unresolved: !row.corrected && !row.confidence && row.reason === "Event overlap could not be verified."
      } };
      const view = composeBrief(entry);
      const text = block?.text || "";
      const brief = visibleBriefText(view);
      // Compare the same rows with Timeline's text priority. This is independent
      // of which rows the current page, grouping or visibility filters select.
      const actual = row.evidence_json ? JSON.parse(row.evidence_json) :
        blocks[0] || (row.evidence_snapshot_json && JSON.parse(row.evidence_snapshot_json));
      const projectedEntry = { ...entry, evidence:actual };
      const projectedView = composeBrief(projectedEntry);
      const rendered = visibleBriefText(projectedView), raw = actual?.text || "";
      projected.push({ mode:projectedView.mode, override:!!row.evidence_json, differentText:text!==raw,
        differentBrief:brief!==rendered, partial:partialCapture(actual), ...passageAudit(projectedView,actual),
        excerptAudit:localExcerptAudit(projectedEntry, projectedView),
        oldMiss:numericMisses(item.whatChanged || "",raw), newMiss:numericMisses(rendered,raw),
        sourceWords:words(raw), oldWords:words(item.whatChanged), newWords:words(rendered) });
      return {
        source: row.source, algo: row.algo, kind: view.kind, mode: view.mode,
        ...passageAudit(view, block),
        sourceWords: words(text), oldWords: words(item.whatChanged), newWords: words(brief),
        partial: partialCapture(block), oldMiss: numericMisses(item.whatChanged || "", text),
        newMiss: numericMisses(brief, text), type: assessment.contentType,
        delta: item.knowledgeDelta, final: row.relation, corrected: row.corrected,
        both: !!(item.whatChanged && item.whyItMatters), chart: !!view.chart,
        hasCapture: !!text, unresolved: view.relationship === "Possible overlap"
      };
    });
    const pv = ` WHERE s.created_at>=? AND s.created_at<? AND json_extract(s.coverage_json,'$.recommendationVersion')='personal-value-v1'`;
    const usage = db.prepare(`SELECT COUNT(*) calls, SUM(input_tokens) input, SUM(output_tokens) output
      FROM reasoning_invocations v JOIN runs r ON r.id=v.run_id JOIN sessions s ON r.session_id=s.id` +
      pv + " AND v.phase='candidate_evaluation' AND v.status='completed'").get(pvStart, end);
    const candidates = db.prepare(`SELECT count(*) assessed,sum(c.selected) selected FROM candidate_assessments c
      JOIN runs r ON r.id=c.run_id JOIN sessions s ON r.session_id=s.id` + pv).get(pvStart, end);
    const short = rows.filter(r => r.sourceWords <= 30);
    const long = rows.filter(r => r.sourceWords >= 150);
    const preliminary = rows.filter(r => r.delta === "material_update");
    return { start, end, sources: frequency(rows.map(r => r.source)), algorithms: frequency(rows.map(r => r.algo)),
      evaluator: frequency(rows.map(r => r.type)), modes: frequency(rows.map(r => r.mode)), totals: group(rows),
      captured: count(rows, r => r.hasCapture), bothSummaryFields: count(rows, r => r.both),
      localPlus: summarizeExcerpts(projected),
      projected: { ...group(projected), overrides:count(projected,r=>r.override),
        differentText:count(projected,r=>r.differentText), differentBrief:count(projected,r=>r.differentBrief) },
      resolved: count(rows, r => r.final), corrected: count(rows, r => r.corrected), uncertain: count(rows, r => r.unresolved),
      charts: count(rows, r => r.chart), initialUpdates: frequency(preliminary.map(r => r.final)),
      oldAtLeastSource: count(rows, r => r.oldWords >= r.sourceWords),
      short: { ...group(short), oldAtLeastSource: count(short, r => r.oldWords >= r.sourceWords) },
      long: { ...group(long), oldAtMostHalf: count(long, r => 2 * r.oldWords <= r.sourceWords),
        newAtMostHalf: count(long, r => 2 * r.newWords <= r.sourceWords) },
      byFormat: Object.fromEntries([...new Set(rows.map(r => r.kind))].sort().map(k => [k, group(rows.filter(r => r.kind === k))])),
      sharedEvaluation: { start: pvStart, ...usage, ...candidates } };
  } finally {
    db.close();
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  if (process.argv.length !== 3) throw Error("Provide the path to the existing read-only replay database.");
  console.log(JSON.stringify(historicalBriefAudit(process.argv[2]), null, 2));
}
