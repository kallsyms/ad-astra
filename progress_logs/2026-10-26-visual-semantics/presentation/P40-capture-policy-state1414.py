#!/usr/bin/env python3
"""Retain a consistent owned pre/post-kill DB snapshot for the XP policy pair.

Full private rows and the SQLite backup stay remote. Printed output contains
only paths, hashes and progression numbers; it never prints profile names.
"""

import argparse
from contextlib import closing
import hashlib
import json
from pathlib import Path
import sqlite3


CHARACTER = "titan-light8"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--db", required=True, type=Path)
    parser.add_argument("--output-dir", required=True, type=Path)
    parser.add_argument("--phase", choices=("before", "after"), required=True)
    parser.add_argument("--policy", choices=("true", "false"), required=True)
    args = parser.parse_args()
    args.output_dir.mkdir(parents=True, exist_ok=False)
    backup = args.output_dir / "snapshot.sqlite"
    with closing(sqlite3.connect(f"file:{args.db}?mode=ro", uri=True)) as source:
        with closing(sqlite3.connect(backup)) as destination:
            source.backup(destination)
    with closing(sqlite3.connect(f"file:{backup}?mode=ro", uri=True)) as db:
        db.row_factory = sqlite3.Row
        assert db.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
        assert not db.execute("PRAGMA foreign_key_check").fetchall()

        def rows(sql, parameters=()):
            return [dict(row) for row in db.execute(sql, parameters)]

        characters = rows("SELECT * FROM characters WHERE id=? AND account_id=?",
                          (CHARACTER, "local-account"))
        assert len(characters) == 1 and characters[0]["runtime_key_hex"] == "200000000ef35ec8"
        counters = rows("SELECT * FROM reward_progressions WHERE character_id=? ORDER BY slot",
                        (CHARACTER,))
        if args.phase == "before":
            assert [row["slot"] for row in counters] == [3, 5]
            assert characters[0]["level"] == 39
            assert all([row["value0"], row["value1"], row["value2"]] == [345985, 0, 0]
                       for row in counters)
        selected = {
            "id": "P40-policy-state1414", "phase": args.phase, "policy": args.policy,
            "character": characters[0], "reward_progressions": counters,
            "instances": rows("SELECT * FROM game_instances ORDER BY id"),
            "events": rows("SELECT * FROM game_events ORDER BY instance_id,revision"),
            "event_receipts": rows("SELECT * FROM game_event_receipts ORDER BY instance_id,event_id"),
            "awards": rows("SELECT * FROM activity_awards WHERE character_id=? ORDER BY instance_id,event_id",
                           (CHARACTER,)),
            "facts": rows("SELECT * FROM quest_fact_receipts WHERE character_id=?", (CHARACTER,)),
            "acquisitions": rows("SELECT * FROM quest_acquisitions WHERE character_id=?", (CHARACTER,)),
            "items": rows("SELECT * FROM items WHERE character_id=? ORDER BY runtime_key_hex", (CHARACTER,)),
            "equipment": rows("SELECT * FROM character_equipment WHERE character_id=? ORDER BY bucket", (CHARACTER,)),
            "claims": rows("SELECT * FROM quest_reward_claims WHERE character_id=? ORDER BY step_hash", (CHARACTER,)),
        }
    private = args.output_dir / "policy-state1414.private.json"
    private.write_text(json.dumps(selected, indent=2) + "\n")
    safe = {
        "id": "P40-policy-state1414-safe", "phase": args.phase, "policy": args.policy,
        "backup": {"path": str(backup), "bytes": backup.stat().st_size,
                   "sha256": hashlib.sha256(backup.read_bytes()).hexdigest()},
        "private_rows": {"path": str(private), "bytes": private.stat().st_size,
                         "sha256": hashlib.sha256(private.read_bytes()).hexdigest()},
        "level": characters[0]["level"],
        "counters": [{"slot": row["slot"], "values": [row["value0"], row["value1"], row["value2"]]}
                     for row in counters],
        "SQLite_backup_API_and_explicit_close": True,
        "limit": "A post snapshot is evidence, not an automatic single-kill or XP-policy verdict.",
    }
    (args.output_dir / "policy-state1414.json").write_text(json.dumps(safe, indent=2) + "\n")
    print(json.dumps(safe, indent=2))


if __name__ == "__main__":
    main()
