#!/usr/bin/env python3
"""Temporary, unearned level-20 prerequisite for this owned shader trial."""

import argparse
import hashlib
import json
import sqlite3
from pathlib import Path

from shader_history_fixture import inspect


EVIDENCE = Path("/run/evidence/cases/eq-shader-level20-prerequisite-001")
CHARACTER = "titan-light8"


def gear(connection):
    return {
        "items": [dict(r) for r in connection.execute(
            "SELECT id,owner_account_id,character_id,runtime_key_hex,public_hash,raw_bap_kind,bucket,container,power_level,stack_count,locked FROM items ORDER BY id")],
        "equipment": [dict(r) for r in connection.execute(
            "SELECT character_id,bucket,item_id FROM character_equipment ORDER BY character_id,bucket")],
        "talents": [dict(r) for r in connection.execute("SELECT * FROM item_talent_state ORDER BY item_id")],
        "visuals": [dict(r) for r in connection.execute("SELECT * FROM item_visual_state ORDER BY item_id")],
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "restore"))
    parser.add_argument("--session-id", required=True)
    args = parser.parse_args()
    EVIDENCE.mkdir(parents=True, exist_ok=True)
    baseline_path = EVIDENCE / "baseline.json"
    receipt_path = EVIDENCE / (args.action + "-receipt.json")
    if receipt_path.exists() or (args.action == "prepare") == baseline_path.exists():
        raise SystemExit("fresh prerequisite lifecycle required")
    source = Path("/run/lock-source/v2/internal/investment/import_progressions.json")
    source_hash = hashlib.sha256(source.read_bytes()).hexdigest()
    if source_hash != "abb365264d23c26e7b3fd854233d5d1f64d8fa1bfeac45b36300d7e36911e6c8":
        raise SystemExit("exact character progression catalog changed")
    definition = next(r for r in json.loads(source.read_text())["progressions"] if r["hash"] == 1716568313)
    threshold = sum(definition["steps"][:20])
    if definition["slot"] != 5 or definition["runtime"] != 117 or definition["repeat"] or threshold != 148000:
        raise SystemExit("source-qualified level20 threshold changed")
    native_inspection = inspect(args.session_id, "eq-level20-001-" + args.action)
    connection = sqlite3.connect("/run/server/server.sqlite", isolation_level=None)
    connection.row_factory = sqlite3.Row
    connection.execute("BEGIN IMMEDIATE")
    try:
        row = dict(connection.execute(
            "SELECT id,account_id,runtime_key_hex,class,level,light,power,progression_json FROM characters WHERE id=?", (CHARACTER,)
        ).fetchone())
        if (row["account_id"], row["runtime_key_hex"], row["class"], row["light"], row["power"]) != (
                "local-account", "200000000ef35ec8", "titan", 1, 1):
            raise SystemExit("exact unchanged owned Titan/light/power required")
        if connection.execute("SELECT COUNT(*) FROM reward_progressions WHERE character_id=? AND slot=5", (CHARACTER,)).fetchone()[0]:
            raise SystemExit("this narrow recipe requires absent overriding live progression slot5")
        current_gear = gear(connection)
        profile = json.loads(row["progression_json"])
        if args.action == "prepare":
            if row["level"] != 2 or profile["initial_progressions"][5] != [3210, 0, 0] or current_gear["visuals"]:
                raise SystemExit("restored low-level baseline and absent dye overrides required")
            baseline = {"session_id": args.session_id, "character": row, "gear": current_gear,
                        "source_catalog_sha256": source_hash, "threshold": threshold}
            baseline_path.write_text(json.dumps(baseline, indent=2) + "\n")
            profile["initial_progressions"][5][0] = threshold
            target_level = 20
            target_json = json.dumps(profile, separators=(",", ":"))
        else:
            baseline = json.loads(baseline_path.read_text())
            if baseline["session_id"] != args.session_id or row["level"] != 20 or row["progression_json"] != baseline["prepared_json"]:
                raise SystemExit("temporary level/profile changed since exact preparation")
            if current_gear != baseline["gear"]:
                raise SystemExit("restore original shader/equipment/talents/visuals before restoring level")
            target_level = baseline["character"]["level"]
            target_json = baseline["character"]["progression_json"]
        receipt = {"action": args.action, "expected_session_id": args.session_id,
                   "db_committed": False, "native_history_or_level_publication_completed": False,
                   "before_level": row["level"], "after_level": target_level,
                   "before_json_sha256": hashlib.sha256(row["progression_json"].encode()).hexdigest(),
                   "after_json_sha256": hashlib.sha256(target_json.encode()).hexdigest(),
                   "native_inspection": native_inspection, "source_catalog_sha256": source_hash,
                   "fixture_source_sha256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
                   "assistance": "Unearned level/character XP prerequisite only; no gear creation level, Attack, Light, Power or earned history grant"}
        with (EVIDENCE / "journal.jsonl").open("a") as stream:
            stream.write(json.dumps(dict(receipt, status="planned")) + "\n")
        changed = connection.execute(
            "UPDATE characters SET level=?,progression_json=? WHERE id=? AND level=? AND progression_json=?",
            (target_level, target_json, CHARACTER, row["level"], row["progression_json"]),
        ).rowcount
        if changed != 1:
            raise SystemExit("exact level/profile compare-and-set failed")
        connection.commit()
    except BaseException:
        connection.rollback()
        raise
    finally:
        connection.close()
    if args.action == "prepare":
        baseline["prepared_json"] = target_json
        baseline_path.write_text(json.dumps(baseline, indent=2) + "\n")
    receipt["db_committed"] = True
    receipt_path.write_text(json.dumps(receipt, indent=2) + "\n")
    with (EVIDENCE / "journal.jsonl").open("a") as stream:
        stream.write(json.dumps(dict(receipt, status="db_committed_not_yet_published")) + "\n")
    print(json.dumps({"receipt": str(receipt_path), "level": target_level, "db_committed": True,
                      "native_history_or_level_publication_completed": False}))


if __name__ == "__main__":
    main()
