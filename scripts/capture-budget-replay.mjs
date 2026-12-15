// Aggregate historical feasibility only. Never dispatch or export feed content.
import { DatabaseSync } from "node:sqlite";
import { pathToFileURL } from "node:url";
import { adLabel, legacy, receiver } from "./capture-budget-contract.mjs";

const sources = ["instagram", "linkedin", "x"];
const sum = (xs, fn) => xs.reduce((n, x) => n + fn(x), 0);
const tokens = "coalesce(input_tokens,0)+coalesce(output_tokens,0)+coalesce(reasoning_output_tokens,0)";
const time = s => s && Date.parse(s);
const day = 86400000;

function read(db, end) {
  const batches = new Map(), runs = new Map();
  const start = end - 7 * day;
  const rows = sql => db.prepare(sql).iterate(new Date(start).toISOString(), new Date(end).toISOString());
  for (const s of rows(`SELECT s.id,s.created_at a,s.completed_at b FROM sessions s
      JOIN auto_update_batches b ON b.session_id=s.id
      WHERE s.created_at >= ? AND s.completed_at < ? AND s.status IN ('completed','partial','failed')
      AND json_extract(s.coverage_json,'$.trigger')='scheduler'`)) {
    batches.set(s.id, { start: time(s.a), elapsed: time(s.b)-time(s.a), runs: [], shared: 0 });
  }
  for (const r of rows("SELECT id,session_id,source FROM runs WHERE created_at >= ? AND created_at < ?")) {
    const batch = batches.get(r.session_id);
    if (!batch) continue;
    const run = { source: r.source, commands: [], selected: new Set(), tokens: 0, keys: new Map() };
    batch.runs.push(run);
    runs.set(r.id, run);
  }
  for (const i of rows("SELECT run_id,evidence_key FROM candidate_assessments WHERE selected=1 AND created_at >= ? AND created_at < ?"))
    runs.get(i.run_id)?.selected.add(i.evidence_key);
  for (const i of rows("SELECT run_id," + tokens + " cost FROM reasoning_invocations WHERE created_at >= ? AND created_at < ?")) {
    const r = runs.get(i.run_id);
    if (r) r.tokens += i.cost;
  }
  for (const table of ["event_resolution_invocations", "ai_detection_jobs"]) {
    for (const i of rows("SELECT session_id," + tokens + " cost FROM " + table + " WHERE created_at >= ? AND created_at < ?")) {
      const b = batches.get(i.session_id);
      if (b) b.shared += i.cost;
    }
  }
  for (const c of rows(`SELECT c.run_id,c.claimed_at a,c.completed_at b,o.observation_json j
      FROM bridge_commands c LEFT JOIN observations o ON o.command_id=c.id
      WHERE c.type='collect_visible' AND c.created_at >= ? AND c.created_at < ? ORDER BY c.created_at,c.rowid`)) {
    const r = runs.get(c.run_id);
    if (!r || !c.a) continue; // unclaimed requests consume elapsed time only
    const a = time(c.a), b = time(c.b);
    if (!Number.isFinite(b) || b < a) throw Error("invalid claim interval");
    const keys = [];
    const observation = JSON.parse(c.j);
    if (observation) {
      // Contract parity at the normalized capture boundary. This grant mirrors
      // observed costs only. Policy admission is evaluated separately below.
      const g = { grantId: "fixture", source: r.source, browserMs: b-a,
        maxKeys: sum(observation.snapshots, s => s.blocks?.length ?? 0), deadlineMs: b };
      const old = legacy({ ...g, version: 1 }, 1, observation, b-a);
      const v1 = receiver({ ...g, version: 1 })(old, b);
      const accept = receiver({ ...g, version: 2 });
      const v2 = [];
      for (const [i, snap] of observation.snapshots.entries()) {
        const frame = { version: 2, grantId: g.grantId, seq: i+1, browserMs: b-a,
          stop: i+1 === observation.snapshots.length ? "complete" : "progress", cursor: null,
          entries: (snap.blocks ?? []).map(block => ({ key: block.evidenceKey, ad: adLabel(r.source, block) })) };
        v2.push(accept(frame, b));
      }
      if (!v2.length || ["evaluate","ads"].some(k =>
        JSON.stringify(v2.flatMap(x => x[k])) !== JSON.stringify(v1[k])) ||
        v2.at(-1).used.keys !== v1.used.keys) throw Error("frame parity failed");
    }
    for (const snap of observation?.snapshots ?? []) {
      for (const block of snap.blocks ?? []) {
        if (!block.evidenceKey) throw Error("missing normalized key");
        const key = block.evidenceKey, ad = adLabel(r.source, block);
        if (!r.keys.has(key)) keys.push(key);
        r.keys.set(key, ad || r.keys.get(key) === true);
      }
    }
    r.commands.push({ a, b, ms: b-a, keys, verified: !!observation });
  }
  return [...batches.values()].filter(b => b.runs.length === 3 &&
    sources.every(source => b.runs.some(r => r.source === source)));
}

export const policies = [
  { name: "fixed", fixed: true },
  { name: "protected", floorMs: 12000, floorKeys: 2 },
  { name: "return", floorMs: 12000, floorKeys: 2, release: true },
  { name: "return10", floorMs: 10000, floorKeys: 2, release: true },
  { name: "return12ai", floorMs: 12000, floorKeys: 2, release: true, reserve: 25000 },
  { name: "pooled", floorMs: 0, floorKeys: 0 },
  { name: "target", floorMs: 10000, floorKeys: 2, release: true,
    ms: 35000, keys: 8, elapsed: 55000, tokens: 50000 }
];

// Historical cost is known only in hindsight. Reserve it at claim and expose
// protected slack at the last recorded completion, never at dispatch.
export function fit(batch, policy) {
  const { ms = 45000, keys = 12, tokens = 100000, elapsed = 95000,
    floorMs = 0, floorKeys = 0, fixed, release } = policy;
  const accounts = batch.runs.map(r => ({ r, ms: 0, keys: 0, admitted: false, stopped: false,
    until: Math.max(0, ...r.commands.map(c => c.b)) }));
  const events = accounts.flatMap(account => account.r.commands.map(c => ({ account, c })))
    .sort((x,y) => x.c.a - y.c.a);
  let exposed = 0, covered = 0, refused = 0, browserMs = 0, admittedKeys = 0;
  for (const { account: a, c } of events) {
    const need = (field, floor) => sum(accounts, other => {
      if (other === a) return other[field];
      if (release && other.until <= c.a) return other[field];
      return Math.max(floor, other[field]);
    });
    const fits = fixed
      ? (a.ms + c.ms) * accounts.length <= ms && (a.keys + c.keys.length) * accounts.length <= keys
      : need("ms", floorMs) + c.ms <= ms && need("keys", floorKeys) + c.keys.length <= keys;
    if (!fits || a.stopped) {
      a.stopped = true; // later commands may depend on this prefix
      refused++;
      exposed += c.keys.filter(k => a.r.selected.has(k) && !a.r.keys.get(k)).length;
      continue;
    }
    if (!a.admitted) covered++;
    a.admitted = true;
    a.ms += c.ms;
    a.keys += c.keys.length;
    browserMs += c.ms;
    admittedKeys += c.keys.length;
  }
  const sourceTokens = sum(batch.runs, r => r.tokens);
  const ai = sourceTokens + Math.max(batch.shared, policy.reserve ?? 0) <= tokens;
  const timeOK = batch.elapsed <= elapsed;
  const capture = refused === 0;
  return { capture, ai, timeOK, intact: capture && ai && timeOK, exposed, covered, refused,
    browserMs, admittedKeys };
}

function report(batches) {
  const runs = batches.flatMap(b => b.runs);
  if (!runs.length) throw Error("no matching sessions");
  for (const r of runs) for (const key of r.selected)
    if (!r.keys.has(key)) throw Error("selected key has no observed origin");
  const selected = r => [...r.selected].filter(k => !r.keys.get(k)).length;
  const total = b => sum(b.runs, selected);
  const bySource = sources.map(source => {
    const rows = runs.filter(r => r.source === source);
    return { source, selected: sum(rows, selected), keys: sum(rows, r => r.keys.size),
      labeled: sum(rows, r => [...r.keys.values()].filter(Boolean).length),
      tokens: sum(rows, r => r.tokens) };
  });
  const scenarios = policies.map(p => {
    const results = batches.map(b => fit(b, p));
    const col = key => sum(results, r => Number(r[key]));
    return { name: p.name, capture: col("capture"), time: col("timeOK"), ai: col("ai"),
      intact: col("intact"), selectedInIntact: sum(batches.filter((_,i) => results[i].intact), total),
      exposed: col("exposed"), admittedSources: col("covered"), refused: col("refused") };
  });
  const reserve = [0, 20000, 25000, 30000].map(n => {
    const sourceFits = b => sum(b.runs, r => r.tokens) <= 100000 - n;
    return { tokens: n, sourceFits: batches.filter(sourceFits).length,
      sharedWithinReserve: batches.filter(b => b.shared > 0 && b.shared <= n).length,
      bothAfterReturn: batches.filter(b => sourceFits(b) &&
        sum(b.runs, r => r.tokens) + b.shared <= 100000).length };
  });
  return { batches: batches.length, parityChecks: sum(runs,r => r.commands.filter(c => c.verified).length), selected: sum(batches,total), bySource,
    sharedRuns: batches.filter(b => b.shared > 0).length, sharedTokens: sum(batches,b => b.shared),
    scenarios, reserve };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [, , path, stamp] = process.argv;
  const end = Date.parse(stamp);
  if (!path || !Number.isFinite(end) || !stamp.endsWith("Z")) throw Error("Expected database path and UTC cutoff");
  const db = new DatabaseSync(path, { readOnly: true });
  try {
    db.exec("PRAGMA query_only=ON; PRAGMA busy_timeout=500; BEGIN");
    const data = read(db, end);
    db.exec("ROLLBACK");
    for (const days of [7, 2]) {
      const sample = data.filter(b => b.start >= end - days * day);
      console.log(JSON.stringify({ days, ...report(sample) }));
    }
  } finally { db.close(); }
}
