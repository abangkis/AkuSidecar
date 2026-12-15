// Offline protocol model. No permission to issue browser or provider work.
import { isDeepStrictEqual } from "node:util";

const uint = n => Number.isSafeInteger(n) && n >= 0;
const id = s => typeof s === "string" && s.trim().length > 0;
function check(ok, message) {
  if (!ok) throw new Error(message);
}

export function adLabel(source, block) {
  const ad = block.presentation?.adEvidence;
  return ad?.source === source && ad.kind === "platform_ad_label" &&
    (source === "x" || source === "linkedin") && id(ad.label);
}

// A legacy Observation is already normalized by Sidecar. Only the legacy
// coordinator knows whether an observation is terminal or a follow-up exists.
export function legacy(grant, seq, observation, browserMs, stop = "complete", cursor = null) {
  check(observation.source === grant.source, "source mismatch");
  const blocks = observation.snapshots.flatMap(snapshot => snapshot.blocks ?? []);
  return {
    version: 1, grantId: grant.grantId, seq, browserMs, stop, cursor,
    entries: blocks.map(b => ({ key: b.evidenceKey, ad: adLabel(grant.source, b) }))
  };
}

// Use one evaluation set per source run across all continuation grants.
// Sidecar owns provider usage and the clock. Neither can be set by the adapter.
export function receiver(request, accepted = new Map()) {
  const g = structuredClone(request);
  check([1, 2].includes(g.version) && id(g.grantId) && id(g.source) &&
    uint(g.browserMs) && uint(g.maxKeys) && uint(g.deadlineMs), "invalid grant");
  const receipts = new Map();
  const seen = new Map();
  let spent = 0, closed = false;
  return (frame, nowMs, allowed = true) => {
    check(frame.version === g.version && frame.grantId === g.grantId, "wrong grant");
    if (receipts.has(frame.seq)) {
      check(isDeepStrictEqual(frame, receipts.get(frame.seq)), "conflicting retry");
      return { replay: true, evaluate: [], ads: [] };
    }
    check(!closed && frame.seq === receipts.size + 1, "closed or out of order");
    check(allowed && uint(nowMs) && nowMs <= g.deadlineMs, "admission expired");
    check(uint(frame.browserMs) && frame.browserMs >= spent &&
      frame.browserMs <= g.browserMs, "invalid cumulative usage");
    check(["progress", "complete", "exhausted", "no_gain", "blocked", "failed"].includes(frame.stop),
      "invalid stop");
    check(frame.cursor === null || (frame.stop === "exhausted" && id(frame.cursor)), "invalid cursor");
    check(Array.isArray(frame.entries), "invalid entries");
    const next = new Map(seen);
    const evaluate = [], ads = [];
    for (const { key, ad } of frame.entries) {
      check(id(key) && typeof ad === "boolean", "invalid candidate");
      if (next.has(key) || accepted.has(key)) {
        check((next.get(key) ?? accepted.get(key)) === ad, "classification changed");
        continue;
      }
      next.set(key, ad);
      if (ad) ads.push(key);
      else evaluate.push(key);
    }
    check(next.size <= g.maxKeys, "key quota");
    receipts.set(frame.seq, structuredClone(frame));
    for (const [key, ad] of next) {
      seen.set(key, ad);
      accepted.set(key, ad);
    }
    spent = frame.browserMs;
    closed = frame.stop !== "progress";
    return { evaluate, ads, closed, stop: frame.stop, cursor: frame.cursor,
      partial: closed && frame.stop !== "complete" && seen.size > 0,
      used: { browserMs: spent, keys: seen.size },
      release: closed ? { browserMs: g.browserMs - spent, keys: g.maxKeys - seen.size } : null };
  };
}
