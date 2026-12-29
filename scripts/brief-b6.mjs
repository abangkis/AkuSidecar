// Build an entirely synthetic, self-contained study. No live profile or provider.
// Run node scripts/brief-b6.mjs [new-file.html] from the project root.
// The CLI reports passage coverage, never reader performance. Alternate A/B
// across readers. Do not repeat a deck for the same person. Inspect accuracy
// before correct-answer time, effort and use of the full captured text.
//
// Local+ runs only in the organic Brief composer, for either saved default.
// Both layouts retain B1–B5 candidate evaluation and event handling. The
// retired candidate-hint experiment remains in 5c6a5dfb. Its historical
// batch comparator is independent of this exercise and the product runtime.
import { readFile, writeFile } from "node:fs/promises";
import { pathToFileURL } from "node:url";
import assert from "node:assert/strict";
import { composeBrief, formats } from "../internal/httpapi/web/brief-patterns.js";
import { evidenceRanges } from "../internal/httpapi/web/brief-evidence.js";

export const variants = ["baseline", "local"];

export function studyEntry(row) {
  const { text, author, summary, contentType } = row;
  return { evidence: { text, author }, item: { whatChanged: summary, evidenceState: "primary" },
    assessment: { contentType } };
}

export async function studyRows() {
  const rows = [];
  for (const name of ["brief-b6", "brief-local"]) {
    rows.push(...JSON.parse(await readFile(new URL("../test/fixtures/" + name + ".json", import.meta.url), "utf8")));
  }
  return rows.map(row => {
    const entry = studyEntry(row);
    const views = variants.map(v => composeBrief(entry, v));
    for (const view of views) {
      // The study template supports only these two renderings.
      assert.ok(["original", "excerpt"].includes(view.mode));
    }
    const ranges = views.map(v => evidenceRanges(v, row.text));
    return { ...row, views, ranges, label: formats.get(views[0].kind) };
  });
}

export function screen(rows) {
  const complex = rows.filter(row => row.fact);
  return {
    syntheticPosts: rows.length, pairedCases: complex.length, readers: 0, modelCalls: 0,
    variants: variants.map((variant, i) => {
      const has = (row, phrase) => {
        const {title, detail, note} = row.views[i];
        return [title, detail, note].some(p => p?.includes(phrase));
      };
      return { variant, fact: complex.filter(r => has(r, r.fact)).length,
        condition: complex.filter(r => has(r, r.condition)).length,
        both: complex.filter(r => has(r, r.fact) && has(r, r.condition)).length,
        paired: complex.filter(r => r.views[i].focus).length };
    })
  };
}

// Each reader sees each post once, two of each treatment per category.
// The other reader gets the same post with the opposite layout.
export function schedule(rows, rotation) {
  const groups = Object.values(Object.groupBy(rows, row => row.group));
  const trials = [];
  for (let round = 0; round < 4; round++) {
    for (let i = 0; i < groups.length; i++) {
      const group = (i + rotation * 2 + round * 2) % groups.length;
      const row = groups[group][(round + 2 * rotation) % 4];
      const variant = (round + group + rotation) % 2;
      // Rotate answer positions independently of the reading treatment.
      const correct = (rows.indexOf(row) + rotation) % 3;
      const choices = row.choices.map((_, j) => row.choices[(j + row.correct - correct + 3) % 3]);
      trials.push({ ...row, post: rows.indexOf(row), choices, correct, view: row.views[variant], variant });
    }
  }
  return trials;
}

export async function createStudy(rows) {
  const template = await readFile(new URL("brief-b6-study.html", import.meta.url), "utf8");
  const trials = rows.map(({group, author, text, label, views, ranges, question, choices, correct}) =>
    ({group, author, text, label, views, ranges, question, choices, correct}));
  return template.replace("/* study schedule */", () => schedule.toString())
    .replace("/* synthetic data */", () => JSON.stringify(trials).replaceAll("<", "\\u003c"));
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const rows = await studyRows();
  console.log(JSON.stringify(screen(rows), null, 2));
  if (process.argv[2]) await writeFile(process.argv[2], await createStudy(rows), { flag: "wx" });
}
