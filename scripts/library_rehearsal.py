"""Rehearse reversible visibility partitions on a private, in-memory snapshot only."""
import argparse
import json
import sqlite3
from contextlib import closing
from library_preview import CLASSIFY, connect_readonly, preview

TABLES = (
    "memory_items", "memory_retention_claims", "memory_provenance",
    "memory_identity_aliases", "memory_tombstone_aliases", "memory_actions",
    "memory_content_versions", "living_topic_memberships", "living_topic_feedback_events",
    "living_topic_membership_moves", "living_topic_snapshots", "feedback_events",
    "preference_learning_ledger", "memory_search_fts",
)
VIEWS = ("ownership_v1", "collection_v1", "internal_v1", "collection_search_v1")


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def copy_snapshot(source, db):
    # Copy data only. Do not import executable schema, triggers or configuration.
    for name in TABLES:
        cursor = source.execute("SELECT * FROM " + name)
        columns = ['"' + c[0].replace('"', '""') + '"' for c in cursor.description]
        if name == "memory_search_fts":
            db.execute("CREATE VIRTUAL TABLE memory_search_fts USING fts5("
                       "memory_item_id UNINDEXED,title,summary,author,tags,facets,full_content)")
        else:
            db.execute("CREATE TABLE " + name + "(" + ",".join(columns) + ")")
        db.executemany("INSERT INTO " + name + " VALUES(" + ",".join("?" for _ in columns) + ")", cursor)
    db.commit()


def baseline(db):
    return {name: list(map(tuple, db.execute("SELECT * FROM " + name + " ORDER BY rowid")))
            for name in TABLES}


def partition(db, *, undo=False, interrupt=False):
    # All durable state stays in the original tables. Views follow later claim
    # changes and Forget without keeping a second stale copy of the content.
    require(db.execute("PRAGMA database_list").fetchone()[2] == "", "Memory only")
    with db:
        db.execute("BEGIN IMMEDIATE")
        for name in reversed(VIEWS):
            db.execute("DROP VIEW IF EXISTS " + name)
        if undo:
            return
        db.execute("CREATE VIEW ownership_v1 AS " + CLASSIFY)
        db.execute("""CREATE VIEW collection_v1 AS SELECT id,saved,kept
                      FROM ownership_v1 WHERE bucket IN ('saved','keep','both')""")
        if interrupt:
            raise InterruptedError
        db.execute("""CREATE VIEW internal_v1 AS SELECT id,bucket FROM ownership_v1
                      WHERE lifecycle_state='active' AND NOT (saved OR kept)""")
        db.execute("""CREATE VIEW collection_search_v1 AS
            SELECT f.rowid AS search_row,c.* FROM memory_search_fts f
            JOIN collection_v1 c ON c.id=f.memory_item_id""")


def verify(db, original):
    require(original == baseline(db), "Original evidence changed")
    expected = list(map(tuple, db.execute("""SELECT i.id,max(c.claim_kind='saved'),max(c.claim_kind='keep')
        FROM memory_items i JOIN memory_retention_claims c ON c.memory_item_id=i.id
        WHERE i.lifecycle_state='active' AND c.resolved_at IS NULL AND c.claim_kind IN ('saved','keep')
        GROUP BY i.id ORDER BY i.id""")))
    for name in ("collection_v1", "collection_search_v1"):
        actual = list(map(tuple, db.execute("SELECT id,saved,kept FROM " + name + " ORDER BY id")))
        require(actual == expected, "Membership/index mismatch")
    internal = {r[0] for r in db.execute("SELECT id FROM internal_v1")}
    explicit = {r[0] for r in expected}
    active = {r[0] for r in db.execute("SELECT id FROM memory_items WHERE lifecycle_state='active'")}
    require(not internal & explicit and internal | explicit == active, "Partition mismatch")
    return dict(explicit=len(explicit), internal=len(internal))


def rehearse(source):
    with closing(sqlite3.connect(":memory:")) as db:
        db.row_factory = sqlite3.Row
        db.execute("PRAGMA temp_store=MEMORY")
        copy_snapshot(source, db)
        require(preview(source) == preview(db), "Snapshot mismatch")
        original = baseline(db)
        for _ in range(2):
            try:
                partition(db, interrupt=True)
            except InterruptedError:
                pass
            else:
                raise RuntimeError("Interruption did not fire")
            require(not db.execute("SELECT 1 FROM sqlite_master WHERE type='view'").fetchone(),
                    "Partially applied partition")
            partition(db)
            counts = verify(db, original)
            partition(db)
            verify(db, original)
            partition(db, undo=True)
            require(original == baseline(db), "Rollback modified source rows")
        # Simulate a later Forget with synthetic rows. Neither rollback nor
        # reapplication may restore the deleted search row or either claim.
        key = "fixture-forget-after-partition"
        db.execute("INSERT INTO memory_items(id,lifecycle_state,reason,retention_tier) "
                   "VALUES(?,'active','fixture','full_copy')", (key,))
        db.executemany("INSERT INTO memory_retention_claims(memory_item_id,claim_kind) VALUES(?,?)",
                       [(key,"saved"), (key,"keep")])
        db.execute("INSERT INTO memory_search_fts(memory_item_id,title) VALUES(?,'uniqueprobe')", (key,))
        db.commit()
        partition(db)
        verify(db, baseline(db))
        require(db.execute("SELECT count(*) FROM collection_search_v1 WHERE id=? AND saved AND kept",
                           (key,)).fetchone()[0] == 1, "Dual claim missing")
        db.execute("DELETE FROM memory_retention_claims WHERE memory_item_id=?", (key,))
        db.execute("DELETE FROM memory_search_fts WHERE memory_item_id=?", (key,))
        db.execute("UPDATE memory_items SET lifecycle_state='tombstone' WHERE id=?", (key,))
        db.commit()
        forgotten = baseline(db)
        verify(db, forgotten)
        partition(db, undo=True)
        partition(db)
        verify(db, forgotten)
        require(not db.execute("SELECT 1 FROM collection_search_v1 WHERE id=?", (key,)).fetchone(),
                "Forgotten item resurfaced")
        return dict(counts, compared_tables=len(TABLES), cycles=2, interruption="pass",
                    rollback="pass", dual_claim="pass", forget_after_rollback="pass")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("database")
    with closing(connect_readonly(parser.parse_args().database)) as conn:
        print(json.dumps(rehearse(conn), sort_keys=True))
