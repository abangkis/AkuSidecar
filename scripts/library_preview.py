"""Read-only aggregate preview of explicit ownership. Never outputs content or IDs."""
import argparse
import collections
import json
from pathlib import Path
import sqlite3

CLASSIFY = """
WITH claims AS (
 SELECT memory_item_id, max(claim_kind='saved') saved, max(claim_kind='keep') kept
 FROM memory_retention_claims WHERE resolved_at IS NULL GROUP BY memory_item_id
), provenance AS (
 SELECT memory_item_id, max(reason='routine_more') rated,
 max(reason='living_topic_automatic') routed, count(distinct reason) origins
 FROM memory_provenance GROUP BY memory_item_id
), items AS (
 SELECT i.id, i.reason, i.lifecycle_state, i.retention_tier,
 coalesce(c.saved,0) saved, coalesce(c.kept,0) kept,
 coalesce(p.rated,0) rated, coalesce(p.routed,0) routed, coalesce(p.origins,0) origins,
 EXISTS(SELECT 1 FROM living_topic_memberships m WHERE m.memory_item_id=i.id) member
 FROM memory_items i LEFT JOIN claims c ON c.memory_item_id=i.id
 LEFT JOIN provenance p ON p.memory_item_id=i.id
)
SELECT *, CASE
 WHEN lifecycle_state='tombstone' THEN 'forgotten'
 WHEN lifecycle_state!='active' THEN 'review'
 WHEN saved AND kept THEN 'both'
 WHEN saved THEN 'saved'
 WHEN kept THEN 'keep'
 WHEN retention_tier!='recall' THEN 'review'
 WHEN member THEN 'topic_evidence'
 WHEN routed THEN 'unlinked_topic_review'
 WHEN rated AND origins=1 THEN 'legacy_preference'
 ELSE 'review' END bucket
FROM items ORDER BY id
"""


def connect_readonly(path):
    db = sqlite3.connect(Path(path).resolve(strict=True).as_uri() + "?mode=ro", uri=True)
    db.row_factory = sqlite3.Row
    db.execute("PRAGMA query_only=ON")
    db.execute("BEGIN")
    return db


def preview(db):
    rows = list(db.execute(CLASSIFY))
    counts = collections.Counter(row["bucket"] for row in rows)
    total = db.execute("SELECT count(*) FROM memory_items").fetchone()[0]
    if len(rows) != total or len({r["id"] for r in rows}) != total:
        raise ValueError("Identity counts do not reconcile")
    return dict(total=total, buckets={name: counts[name] for name in (
        "saved", "keep", "both", "topic_evidence", "legacy_preference",
        "unlinked_topic_review", "review", "forgotten")},
        active=sum(r["lifecycle_state"] == "active" for r in rows),
        topic_members=sum(r["member"] for r in rows),
        mixed_origins=sum(r["origins"] > 1 for r in rows),
        saved_after_more=sum(r["saved"] and r["reason"] == "routine_more" for r in rows),
        automatic_without_membership=sum(r["reason"] == "living_topic_automatic" and not r["member"] for r in rows),
        initial_reasons=dict(collections.Counter(r["reason"] if r["reason"] in
            ("routine_more", "timeline_read_later", "living_topic_automatic") else "other" for r in rows)))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("database")
    source = connect_readonly(parser.parse_args().database)
    try:
        print(json.dumps(preview(source), sort_keys=True, indent=2))
    finally:
        source.close()
