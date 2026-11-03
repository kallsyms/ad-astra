#!/usr/bin/env python3
"""Prepare one disclosed XP-policy fixture from the closed combat031 input.

This changes only an owned offline SQLite backup. It neither grants a real kill
nor claims earned rank; both runtime legs must start from this same backup.
"""

import argparse
from contextlib import closing
import hashlib
import json
from pathlib import Path
import sqlite3


DONOR_SHA = "615389a318d3bf657d80e6441a4f9a717d102a50bfbefb46ff3761fd61a4a633"
CHARACTER = "titan-light8"
CHARACTER_KEY = "200000000ef35ec8"
TOTAL = 345985


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def table_rows(connection):
    result = {}
    tables = connection.execute(
        "SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"
    ).fetchall()
    for (table,) in tables:
        quoted = '"' + table.replace('"', '""') + '"'
        rows = connection.execute("SELECT * FROM " + quoted).fetchall()
        result[table] = sorted(rows, key=repr)
    return result


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--donor", required=True, type=Path)
    parser.add_argument("--output-dir", required=True, type=Path)
    args = parser.parse_args()
    assert args.donor.is_file() and digest(args.donor) == DONOR_SHA
    args.output_dir.mkdir(parents=True, exist_ok=False)
    target = args.output_dir / "below-cap.sqlite"
    with closing(sqlite3.connect(f"file:{args.donor}?mode=ro", uri=True)) as source:
        assert source.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
        assert not source.execute("PRAGMA foreign_key_check").fetchall()
        before = table_rows(source)
        assert source.execute("SELECT count(*) FROM game_instances").fetchone()[0] == 0
        character_columns = [r[1] for r in source.execute("PRAGMA table_info(characters)")]
        assert len(before["characters"]) == 1
        original = dict(zip(character_columns, before["characters"][0]))
        assert (original["id"], original["account_id"], original["runtime_key_hex"],
                original["level"], original["light"], original["power"]) == (
                    CHARACTER, "local-account", CHARACTER_KEY, 20, 1, 1)
        profile = json.loads(original["progression_json"])
        assert len(profile["native_values"]) == 1024 and profile["native_values"][84] == 0
        assert not source.execute(
            "SELECT 1 FROM items WHERE character_id=? AND raw_bap_kind BETWEEN 39104 AND 39108",
            (CHARACTER,),
        ).fetchall()
        assert source.execute(
            "SELECT slot,value0,value1,value2 FROM reward_progressions "
            "WHERE character_id=? ORDER BY slot", (CHARACTER,),
        ).fetchall() == [(3, 148000, 0, 0), (5, 148000, 0, 0)]
        initial = profile["initial_progressions"]
        assert len(initial) == 37 and initial[3] == [0, 0, 0] and initial[5] == [148000, 0, 0]
        for slot in (3, 5):
            initial[slot] = [TOTAL, 0, 0]
        encoded = json.dumps(profile, sort_keys=True, separators=(",", ":"))
        with closing(sqlite3.connect(target)) as destination:
            source.backup(destination)
            with destination:
                assert destination.execute(
                    "UPDATE characters SET level=39,progression_json=? WHERE id=? AND level=20",
                    (encoded, CHARACTER),
                ).rowcount == 1
                assert destination.execute(
                    "UPDATE reward_progressions SET value0=?,value1=0,value2=0 "
                    "WHERE character_id=? AND slot IN (3,5) AND value0=148000 "
                    "AND value1=0 AND value2=0", (TOTAL, CHARACTER),
                ).rowcount == 2
            assert destination.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
            assert not destination.execute("PRAGMA foreign_key_check").fetchall()
            after = table_rows(destination)
            normalized = dict(after)
            adjusted_character = dict(zip(character_columns, after["characters"][0]))
            assert adjusted_character["level"] == 39
            adjusted_profile = json.loads(adjusted_character["progression_json"])
            original_profile = json.loads(original["progression_json"])
            for slot in (3, 5):
                assert adjusted_profile["initial_progressions"][slot] == [TOTAL, 0, 0]
                adjusted_profile["initial_progressions"][slot] = original_profile["initial_progressions"][slot]
            assert adjusted_profile == original_profile
            adjusted_character["level"] = original["level"]
            adjusted_character["progression_json"] = original["progression_json"]
            normalized["characters"] = [tuple(adjusted_character[c] for c in character_columns)]
            assert after["reward_progressions"] == [
                (CHARACTER, 3, TOTAL, 0, 0), (CHARACTER, 5, TOTAL, 0, 0)]
            normalized["reward_progressions"] = before["reward_progressions"]
            assert normalized == before, "unexpected logical DB mutation"
    assert digest(args.donor) == DONOR_SHA
    receipt = {
        "id": "P40-below-cap-fixture1409",
        "disclosure": "Unearned diagnostic initial XP/rank; no earned progression or native kill claim.",
        "donor": {"path": str(args.donor), "sha256": DONOR_SHA},
        "fixture": {"path": str(target), "bytes": target.stat().st_size, "sha256": digest(target)},
        "SQLite_backup_API": True,
        "all_tables_compared": len(before),
        "exact_changes": {
            "characters.level": [20, 39],
            "characters.progression_json.initial_progressions.3": [[0, 0, 0], [TOTAL, 0, 0]],
            "characters.progression_json.initial_progressions.5": [[148000, 0, 0], [TOTAL, 0, 0]],
            "reward_progressions.slots3and5": [[148000, 0, 0], [TOTAL, 0, 0]],
        },
        "all_other_logical_rows_columns_held": True,
        "donor_reread_unchanged": True,
        "rank39_threshold": 326000,
        "rank40_threshold": 346000,
        "one_15XP_kill_target": 346000,
        "original43items_gear_claims_quests_and_identity_held": True,
        "native_source84": 0,
        "ordinary_AgainstTheHive_acquisition_absent_at_baseline": True,
        "leg_clones": "Both A/B use byte-identical copies of this closed fixture; runtime namespaces do not require DB edits.",
    }
    output = args.output_dir / "fixture1409.json"
    output.write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    main()
