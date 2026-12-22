import json
import sqlite3
import unittest
from pathlib import Path

from discovery_audit import attribute, connect, summarize


def observation(ms, *groups):
    return {"coverage": {"adapterFrame": {"browserMs": ms, "stop": "no_gain"}},
            "snapshots": [{"blocks": [{"evidenceKey": k} for k in group]} for group in groups]}


class DiscoveryTest(unittest.TestCase):
    def test_order(self):
        obs = [observation(50, ["a"], ["a", "b"]), observation(90, ["a", "b", "c"])]
        cc = {k: ("fresh", "evaluate") for k in "abc"}
        row = ("x", "completed", {}, None, obs, cc, dict(a=1, b=0, c=1))
        r = summarize([row, row])["x"]
        self.assertEqual((r["unique_organic"], r["organic"]), (3, 6))
        self.assertEqual((r["initial_selected"], r["scroll_selected"], r["continuation_selected"]), (2, 0, 2))
        self.assertEqual(r["additional_browser_ms"], 80)

    def test_missing(self):
        rows = [("instagram", "completed", {}, None, [], {}, {}),
                ("instagram", "failed", {}, "source_readiness_failed", [], {}, {}),
                ("instagram", "completed", {}, None, [observation(None, [])], {}, {})]
        r = summarize(rows)["instagram"]
        self.assertEqual([r[k] for k in ("missing_observation", "readiness_failed",
                                         "missing_timing", "empty_or_missing_continuity")], [1]*4)
        self.assertNotIn("browser_ms", r)

    def test_unmatched_not_inferred_as_ads(self):
        obs = [observation(5, ["private-key", "changed"])]
        cc = {"changed": ("resurfaced_changed", "evaluate")}
        r = attribute(obs, cc, {"other": 1})
        self.assertEqual((r["outside_continuity"], r["evaluation_gap"], r["unattributed_selected"]), (1, 1, 1))
        self.assertNotIn("private-key", json.dumps(r))

    def test_read_only(self):
        from tempfile import TemporaryDirectory
        folder = TemporaryDirectory(dir=Path(__file__).parent)
        self.addCleanup(folder.cleanup)
        path = Path(folder.name) / "fixture.db"
        sqlite3.connect(path).close()
        db = connect(path)
        try:
            self.assertEqual(db.execute("PRAGMA query_only").fetchone()[0], 1)
            with self.assertRaises(sqlite3.DatabaseError):
                db.execute("CREATE TABLE sample (id)")
        finally:
            db.close()


if __name__ == "__main__":
    unittest.main()
