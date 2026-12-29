// Aggregate matched offline measurements. No provider, raw text or live database.
// Historical experiment at 5c6a5dfb. Current Brief adds no evaluation tokens.
// Both sides of each pair must describe the same input corpus and use
// opaque selected IDs in display order. Include all candidate evaluations,
// including unselected candidates. Account for event work separately.
// One pair per batch. Count provider chunks explicitly, not from run counts.
import { readFile } from "node:fs/promises";
import { pathToFileURL } from "node:url";

function check(ok) {
  if (!ok) throw Error("Expected matched B6 batches with counts, timing and candidate evaluation telemetry.");
}

function summarize(batches) {
  const calls = batches.flatMap(b => b.evaluations);
  const total = (rows, key) => {
    if (rows.some(r => r[key] == null)) return null;
    check(rows.every(r => Number.isSafeInteger(r[key]) && r[key] >= 0));
    return rows.reduce((n, r) => n + r[key], 0);
  };
  const input = total(calls, "inputTokens"), output = total(calls, "outputTokens");
  return {
    assessed: total(batches, "assessed"), providerCalls: total(batches, "providerCalls"),
    failed: calls.filter(r => r.status !== "completed").length,
    input, cachedInput: total(calls, "cachedInputTokens"), output,
    reasoningOutput: total(calls, "reasoningOutputTokens"),
    combined: input == null || output == null ? null : input + output,
    evaluationMs: total(calls, "durationMs"), queueMs: total(calls, "queueWaitMs"),
    batchMs: total(batches, "batchMs"),
    minimumRemainingMs: batches.every(b => Number.isSafeInteger(b.remainingMs))
      ? Math.min(...batches.map(b => b.remainingMs)) : null
  };
}

export function compareBatches(pairs) {
  check(Array.isArray(pairs) && pairs.length > 0);
  for (const { source, brief } of pairs) {
    check(source && brief && typeof source.corpus === "string" && source.corpus && source.corpus === brief.corpus &&
      source.assessed === brief.assessed && source.assessed > 0);
    for (const b of [source, brief]) {
      check(Array.isArray(b.evaluations) && b.evaluations.length > 0 &&
        (b.providerCalls == null || b.providerCalls >= b.evaluations.length) &&
        b.evaluations.every(t => t.phase === "candidate_evaluation" && t.status) &&
        Array.isArray(b.selected) && b.selected.length <= b.assessed && Array.isArray(b.events));
    }
  }
  const source = summarize(pairs.map(p => p.source));
  const brief = summarize(pairs.map(p => p.brief));
  const delta = key => source[key] > 0 && brief[key] != null ? (brief[key] - source[key]) * 100 / source[key] : null;
  const changed = key => pairs.filter(p => JSON.stringify(p.source[key]) !== JSON.stringify(p.brief[key])).length;
  const extraCalls = pairs.some(p => p.brief.providerCalls > p.source.providerCalls);
  const combinedPercent = delta("combined");
  return { batches: pairs.length, source, brief, combinedPercent, outputPercent: delta("output"),
    changedSelectionOrOrder: changed("selected"), changedEvents: changed("events"),
    costTargetMet: source.failed || brief.failed || combinedPercent == null ||
      source.providerCalls == null || brief.providerCalls == null ? null : !extraCalls && combinedPercent < 1 };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const pairs = JSON.parse(await readFile(process.argv[2], "utf8"));
  console.log(JSON.stringify(compareBatches(pairs), null, 2));
}
