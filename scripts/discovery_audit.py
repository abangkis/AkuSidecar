"""Offline discovery audit. Python 3.11+, standard library only."""
import argparse
import json
import sqlite3
from collections import Counter, defaultdict
from datetime import datetime, timezone
from pathlib import Path

SOURCES = ("instagram", "linkedin", "x")
STAGES = ("initial", "scroll", "continuation")


def connect(path):
    db = sqlite3.connect(path.resolve(strict=True).as_uri() + "?mode=ro", uri=True)
    db.execute("PRAGMA query_only=ON")
    db.execute("PRAGMA temp_store=MEMORY")
    db.execute("BEGIN")
    return db


def attribute(observations, continuity, decisions):
    """Give each key credit once, at first sight within this run."""
    first = {}
    counts = Counter()
    for i, obs in enumerate(observations):
        for j, snap in enumerate(obs.get("snapshots") or []):
            stage = STAGES[2 if i else int(j > 0)]
            for block in snap.get("blocks") or []:
                key = block.get("evidenceKey")
                if key:
                    first.setdefault(key, stage)
                else:
                    counts["missing_key"] += 1
    counts["observed"] = len(first)
    counts["outside_continuity"] = len(first.keys() - continuity.keys())
    counts["organic"] = len(continuity)
    for status, action in continuity.values():
        if status in ("fresh", "resurfaced_changed", "resurfaced_after_cooldown"):
            counts[status] += 1
        if action == "fail_fast":
            counts["filtered"] += 1
    counts["evaluated"] = len(decisions)
    counts["selected"] = sum(decisions.values())
    counts["evaluation_gap"] = len({k for k, (_, a) in continuity.items()
                                    if a == "evaluate"} - decisions.keys())
    for key, selected in decisions.items():
        stage = first.get(key, "unattributed")
        counts[stage + "_evaluated"] += 1
        counts[stage + "_selected"] += selected
    return counts


def records(db, start, end, v2):
    query = """SELECT r.session_id,r.id,r.source,r.status,r.coverage_json,
        json_extract(r.error_json,'$.code'),s.created_at
        FROM sessions s JOIN runs r ON r.session_id=s.id
        WHERE julianday(s.created_at)>=julianday(?) AND julianday(s.created_at)<julianday(?)
        AND s.status IN ('completed','partial','failed','cancelled')
        AND json_extract(s.coverage_json,'$.captureTarget') IS NULL
        ORDER BY s.created_at,s.id,r.ordinal"""
    batches = defaultdict(list)
    for sid, rid, src, status, raw, error, ts in db.execute(query, (start, end)):
        if src in SOURCES:
            batches[sid].append((rid, src, status, json.loads(raw or "{}") or {}, error))
    for batch in batches.values():
        if v2 and not any(r[2] == "completed" for r in batch):
            continue
        if v2 and any(r[2] == "completed" and
                      (r[3].get("acquisitionPlanning") or {}).get("mode") != "adapter_v2"
                      for r in batch):
            continue
        for rid, src, status, coverage, error in batch:
            obs = [json.loads(row[0]) for row in db.execute(
                "SELECT observation_json FROM observations WHERE run_id=? ORDER BY captured_at,rowid", (rid,))]
            cc = {k: (s, a) for k, s, a in db.execute(
                "SELECT evidence_key,status,action FROM content_continuity_occurrences WHERE run_id=?", (rid,))}
            decisions = dict(db.execute(
                "SELECT evidence_key,selected FROM candidate_assessments WHERE run_id=?", (rid,)))
            yield src, status, coverage, error, obs, cc, decisions


def summarize(rows):
    totals = defaultdict(Counter)
    seen = defaultdict(set)
    for src, status, coverage, error, obs, cc, decisions in rows:
        result = totals[src]
        result["attempts"] += 1
        if status != "completed":
            result["not_completed"] += 1
            result["readiness_failed"] += int(error == "source_readiness_failed")
            continue
        result["completed"] += 1
        if not obs:
            result["missing_observation"] += 1
            continue
        if not cc and not decisions and not coverage.get("confirmedAdCount"):
            result["empty_or_missing_continuity"] += 1
        seen[src].update(cc)
        result.update(attribute(obs, cc, decisions))
        result["confirmed_ads_reported"] += coverage.get("confirmedAdCount") or 0
        result["no_assessment"] += int(not decisions)
        result["none_selected"] += int(bool(decisions) and not any(decisions.values()))
        result["continued"] += int(len(obs) > 1)
        frames = [(o.get("coverage") or {}).get("adapterFrame") or {} for o in obs]
        stop = frames[-1].get("stop")
        result["stop_" + (stop if stop in ("no_gain", "progress", "complete", "exhausted")
                          else "unknown")] += 1
        times = [f.get("browserMs") for f in frames]
        if all(isinstance(t, int) and t >= 0 for t in times) and sorted(times) == times:
            result["timed_runs"] += 1
            result["browser_ms"] += times[-1]
            result["additional_browser_ms"] += times[-1] - times[0]
        else:
            result["missing_timing"] += 1
    for src in totals:
        totals[src]["unique_organic"] = len(seen[src])
    return totals


def instant(value):
    date = datetime.fromisoformat(value)
    if date.tzinfo is None:
        raise argparse.ArgumentTypeError("Include a timezone offset")
    return date.astimezone(timezone.utc).isoformat()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("database", type=Path)
    parser.add_argument("start", type=instant)
    parser.add_argument("end", type=instant)
    parser.add_argument("--v2", action="store_true", help="Require v2 on every completed source")
    args = parser.parse_args()
    if args.start >= args.end:
        parser.error("Expected a non-empty half-open interval")
    connection = connect(args.database)
    try:
        print(json.dumps(summarize(records(connection, args.start, args.end, args.v2)),
                         sort_keys=True, indent=2))
    finally:
        connection.close()
