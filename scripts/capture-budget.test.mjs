import test from "node:test";
import assert from "node:assert/strict";
import { receiver, legacy } from "./capture-budget-contract.mjs";
import { fit, policies } from "./capture-budget-replay.mjs";

const grant = { version: 2, grantId: "g", source: "x", browserMs: 10, maxKeys: 2, deadlineMs: 50 };
const post = { key: "p", ad: false }, ad = { key: "a", ad: true };
const first = { version: 2, grantId: "g", seq: 1, browserMs: 3, entries: [post, post],
  stop: "progress", cursor: null };
const last = { ...first, seq: 2, browserMs: 8, entries: [post, ad], stop: "exhausted", cursor: "local" };

test("cumulative receipts deduplicate retries, evaluation and returns", () => {
  const accept = receiver(grant);
  assert.deepEqual(accept(first, 12).evaluate, ["p"]);
  assert.equal(accept(first, 13).replay, true);
  assert.throws(() => accept({ ...first, entries: [] }, 13), /conflicting/);
  const done = accept(last, 20);
  assert.deepEqual(done.ads, ["a"]);
  assert.deepEqual(done.evaluate, []);
  assert.deepEqual(done.release, { browserMs: 2, keys: 0 });
  assert.equal(done.partial, true);
  assert.equal(accept(last, 51).release, undefined);
  assert.throws(() => accept({ ...last, seq: 3 }, 25), /closed/);
});

for (const version of [1, 2]) {
  test("v" + version + " can stop early and resume with a fresh grant", () => {
    const keys = new Map();
    const g = { ...grant, version };
    const observation = { source: "x", snapshots: [{ blocks: [
      { evidenceKey: "p", presentation: { promoted: true } },
      { evidenceKey: "a", presentation: { adEvidence: { kind: "platform_ad_label", source: "x", label: "Ad" } } }
    ] }] };
    const f = version === 1 ? legacy(g, 1, observation, 8, "exhausted", "local") :
      { ...last, seq: 1 };
    const done = receiver(g, keys)(f, 10);
    assert.deepEqual(done.evaluate, ["p"]);
    assert.deepEqual(done.ads, ["a"]);
    assert.equal(done.cursor, "local");
    const next = receiver({ ...g, grantId: "next" }, keys);
    const end = next({ ...f, grantId: "next", stop: "complete", cursor: null }, 22);
    assert.deepEqual(end.evaluate, []);
    assert.deepEqual(end.ads, []);
    assert.equal(end.used.keys, 0);
    assert.equal(end.used.browserMs, 8);
  });
  test("v" + version + " keeps accepted partial data on failure", () => {
    const accept = receiver({ ...grant, version });
    accept({ ...first, version }, 8);
    const done = accept({ ...last, version, stop: "failed", cursor: null, entries: [] }, 10);
    assert.equal(done.partial, true);
    assert.deepEqual(done.release, { browserMs: 2, keys: 1 });
  });
}

test("bad frames and expired admission cannot consume quota", () => {
  const accept = receiver(grant);
  for (const patch of [{ version: 3 }, { seq: 2 }, { grantId: "old" }, { browserMs: -1 },
    { browserMs: 11 }, { cursor: "x" }, { entries: [post, ad, { key: "z", ad: false }] }])
    assert.throws(() => accept({ ...first, ...patch }, 10));
  assert.throws(() => accept(first, 51));
  assert.throws(() => accept(first, 50, false));
  assert.deepEqual(accept(first, 45).evaluate, ["p"]);
  assert.throws(() => accept({ ...last, browserMs: 2 }, 49));
  assert.throws(() => accept({ ...last, entries: [{ ...post, ad: true }] }, 49));
  assert.equal(accept(last, 50).used.keys, 2);
});

const run = (a, ms, tokens = 0) => ({ tokens, selected: new Set(["p"]), keys: new Map([["p",false]]),
  commands: [{ a, b: a + ms, ms, keys: ["p"] }] });
const policy = name => policies.find(p => p.name === name);
test("slack can only return after completion, with no extra total allowance", () => {
  const b = { elapsed: 45000, shared: 0, runs: [run(1, 4000), run(5000, 22000), run(28000, 18000)] };
  assert.equal(fit(b, policy("fixed")).capture, false);
  assert.equal(fit(b, policy("protected")).capture, false);
  assert.equal(fit(b, policy("return")).browserMs, 44000);
  b.runs[1] = run(3000, 22000);
  assert.equal(fit(b, policy("return")).exposed, 1);
  b.runs[1] = run(5000, 24000);
  assert.equal(fit(b, policy("return")).capture, false);
});

test("wall time, browser usage and shared tokens have separate limits", () => {
  const b = { elapsed: 95000, shared: 25000, runs: [run(1, 15000, 75000), run(2, 15000), run(3, 15000)] };
  const p = policy("return12ai");
  assert.equal(fit(b, p).intact, true);
  b.elapsed++;
  assert.equal(fit(b, p).timeOK, false);
  b.shared--;
  b.runs[0].tokens++;
  assert.equal(fit(b, p).ai, false);
  assert.equal(fit(b, policy("return")).ai, true);
  b.runs[0].tokens = 70000;
  b.shared = 30000;
  assert.equal(fit(b, p).ai, true);
});

test("rejected prefix blocks continuations and ad labels do not count as organic", () => {
  const r = run(1, 100);
  r.commands[0].keys = ["a","b","c","d","e"];
  r.keys.set("a", true);
  r.selected.add("a");
  r.commands.push({ a: 500, b: 510, ms: 10, keys: ["p"] });
  const result = fit({ elapsed: 900, shared: 0, runs: [r, run(2,10), run(3,10)] }, policy("fixed"));
  assert.equal(result.refused, 2);
  assert.equal(result.exposed, 1);
});
