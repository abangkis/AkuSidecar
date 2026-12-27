// Assemble a self-contained reading exercise from the isolated Chrome fixture.
// No database, service URL, tracking, answer upload or credential is needed.
import { readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import assert from "node:assert/strict";

const root = new URL("../test/fixtures/", import.meta.url);
const fixture = name => readFile(new URL(name, root), "utf8");
const median = values => {
  assert.ok(values.every(Number.isFinite));
  return +values.sort((a,b) => a-b)[Math.floor(values.length / 2)].toFixed(1);
};

export async function createReview(directory, matched=false) {
  const data = JSON.parse(await fixture(matched ? "brief-matched.json" : "brief-posts.json"));
  const shots = await Promise.all(data.map(async ({kind, author, question, choices, correct}, i) => {
    assert.match(kind, /^[a-z]+$/);
    const id = matched ? "matched-"+i : kind;
    const images = await Promise.all(["source-"+id, "old-"+id, id+"-1366", id+"-390"].map(async name => {
      const png = await readFile(join(directory, name+".png"));
      assert.equal(png.readUInt32BE(), 0x89504e47);
      return "data:image/png;base64," + png.toString("base64");
    }));
    return { kind, author, question, choices, correct, images };
  }));
  const metrics = [];
  for (const label of ["reference-source", "current-source", "reference-brief", "current-brief"]) {
    const rows = JSON.parse(await readFile(join(directory, label+".json"), "utf8"));
    assert.equal(rows.length, 5, "Full Chrome run required for " + label);
    const group = (key, fields) => Object.fromEntries(fields.map(f => [f, median(rows.map(r => r[key][f]))]));
    metrics.push({
      label,
      initial:group("initial", ["built","firstFrameMs","threadMs","heapKiB","nodes"]),
      first:group("first", ["layoutMs","frameMs"]),
      again:group("again", ["layoutMs","frameMs"]),
      cycle:group("cycle", ["heapKiB","threadMs","nodes"]),
      initialReads:median(rows.map(r=>r.initialReads)),
      historyReads:median(rows.map(r=>r.historyReads))
    });
  }
  const html = (await fixture("brief-review.html")).replace("/* EXERCISE_DATA */", () =>
    JSON.stringify({shots, metrics, matched}).replaceAll("<","\\u003c"));
  return { html, metrics };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  if (process.argv.length !== 4 && !(process.argv.length === 5 && process.argv[4] === "--matched")) {
    throw Error("Provide the fixture directory, a new HTML path and optionally --matched.");
  }
  const { html, metrics } = await createReview(process.argv[2], process.argv[4] === "--matched");
  await writeFile(process.argv[3], html, { flag:"wx" });
  console.log(JSON.stringify(metrics,null,2));
}
