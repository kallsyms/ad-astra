#!/usr/bin/env python3
"""Private exact-item Roll0 fixture; ordinary native reselection publishes it."""

import argparse
import hashlib
import json
import re
import sqlite3
import subprocess
import sys
from pathlib import Path


ITEM = "60000019d457b339"
CHARACTER = "titan-light8"
EVIDENCE = Path("/run/evidence/cases/eq-talent-rolls-001")


def sha(value):
    return hashlib.sha256(value.encode()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("capture", "set", "restore"))
    parser.add_argument("--value", type=int, choices=(0, 1))
    parser.add_argument("--session-id", required=True)
    parser.add_argument("--case-id", required=True)
    args = parser.parse_args()
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,90}", args.case_id):
        parser.error("bounded case ID required")
    if (args.action == "set") != (args.value is not None):
        parser.error("only set requires a value")
    EVIDENCE.mkdir(parents=True, exist_ok=True)
    baseline_path = EVIDENCE / "roll-baseline.json"
    receipt_path = EVIDENCE / (args.case_id + "-db-receipt.json")
    if receipt_path.exists() or (args.action == "capture") == baseline_path.exists():
        raise SystemExit("fresh case ID and correct baseline lifecycle required")

    contract = json.loads(Path("/run/talent-rolls-source-contract.json").read_text())
    source = Path("/run/lock-source/v2/internal/investment")
    for name, expected in (("api_items.json", contract["installed_source"]["api_items_sha256"]),
                           ("talent_grids.json", contract["installed_source"]["talent_grids_sha256"])):
        if hashlib.sha256((source / name).read_bytes()).hexdigest() != expected:
            raise SystemExit("pinned item/grid source changed")
    grid = next(g for g in json.loads((source / "talent_grids.json").read_text())["grids"]
                if g["hash"] == 267493576)
    node = grid["nodes"][6]
    if grid["index"] != 338 or grid["progression"] != 232 or grid["limits"][0] != 4 or node != contract["installed_source"]["node"]:
        raise SystemExit("exact installed acquired sight mapping required")
    if [i for i, n in enumerate(grid["nodes"]) if n["variable"] == 0] != [6]:
        raise SystemExit("Roll0 must affect only the qualified sight node")
    inspection = json.loads(subprocess.check_output([
        sys.executable, "/run/submit_item_request.py", "--case-id", args.case_id + "-inspect",
        "--evidence-case", EVIDENCE.name, "--session-id", args.session_id,
        "--character-id", CHARACTER, "--runtime-key", ITEM,
        "--domain", "equipment_item", "--action", "inspect"], text=True))
    if inspection["status"] != "observed" or inspection.get("error"):
        raise SystemExit("current owned session/item inspection failed")

    connection = sqlite3.connect("/run/server/server.sqlite", isolation_level=None)
    connection.row_factory = sqlite3.Row
    connection.execute("BEGIN IMMEDIATE")
    try:
        item = dict(connection.execute("SELECT * FROM items WHERE id=?", (ITEM,)).fetchone())
        expected_identity = {"owner_account_id": "local-account", "character_id": CHARACTER,
                             "runtime_key_hex": ITEM, "public_hash": 1265320643,
                             "raw_bap_kind": 34861, "container": "backpack", "stack_count": 1}
        if any(item.get(k) != v for k, v in expected_identity.items()):
            raise SystemExit("exact carried Unwilling Soul identity required")
        character = connection.execute("SELECT account_id,runtime_key_hex,class,race,gender,level,light,power,appearance_json,progression_json FROM characters WHERE id=?", (CHARACTER,)).fetchone()
        selected = connection.execute("SELECT selected_character_id FROM accounts WHERE id=?", ("local-account",)).fetchone()[0]
        if selected != CHARACTER or character["account_id"] != "local-account" or character["runtime_key_hex"] != "200000000ef35ec8" or character["level"] != 20 or character["class"] != "titan":
            raise SystemExit("exact selected level20 owned Titan required")
        raw = connection.execute("SELECT state_json FROM item_talent_state WHERE item_id=?", (ITEM,)).fetchone()[0]
        state = json.loads(raw)
        held = dict(state)
        held["rolls"] = list(state["rolls"])
        held["rolls"][0] = 0
        if held != contract["baseline_talents"] or state["rolls"][0] not in (0, 1):
            raise SystemExit("base/quality/required/XP/nodes/abilities/other rolls changed")
        if args.action == "capture":
            if state["rolls"][0] != 0:
                raise SystemExit("baseline Roll0 must be zero")
            baseline = {"session_id": args.session_id, "item": item, "original_json": raw,
                        "current_json": raw, "character": dict(character),
                        "profile_sha256": sha(character["progression_json"]),
                        "contract_sha256": hashlib.sha256(Path("/run/talent-rolls-source-contract.json").read_bytes()).hexdigest()}
            baseline_path.open("x").write(json.dumps(baseline, indent=2) + "\n")
            connection.rollback()
            print(json.dumps({"status": "captured", "db_committed": False, "talents_sha256": sha(raw)}))
            return
        baseline = json.loads(baseline_path.read_text())
        if (baseline["session_id"] != args.session_id or baseline["item"] != item or
                baseline["current_json"] != raw or baseline["character"] != dict(character) or
                baseline["profile_sha256"] != sha(character["progression_json"]) or
                baseline["contract_sha256"] != hashlib.sha256(Path("/run/talent-rolls-source-contract.json").read_bytes()).hexdigest()):
            raise SystemExit("session, exact item/profile or talent compare-and-set baseline changed")
        if args.action == "restore":
            next_raw = baseline["original_json"]
        else:
            state["rolls"][0] = args.value
            next_raw = json.dumps(state, separators=(",", ":"))
        receipt = {"case_id": args.case_id, "session_id": args.session_id, "item_key": ITEM,
                   "field": "TalentState.Rolls[0]", "before": json.loads(raw)["rolls"][0],
                   "after": json.loads(next_raw)["rolls"][0], "before_json_sha256": sha(raw),
                   "after_json_sha256": sha(next_raw), "db_committed": False,
                   "native_publication_completed": False, "native_inspection": inspection,
                   "fixture_sha256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest()}
        with (EVIDENCE / "roll-db-journal.jsonl").open("a") as stream:
            stream.write(json.dumps(dict(receipt, status="planned")) + "\n")
        changed = connection.execute("UPDATE item_talent_state SET state_json=? WHERE item_id=? AND state_json=?", (next_raw, ITEM, raw)).rowcount
        if changed != 1:
            raise SystemExit("exact existing talent row compare-and-set failed")
        connection.commit()
    except BaseException:
        connection.rollback()
        raise
    finally:
        connection.close()
    baseline["current_json"] = next_raw
    baseline_path.write_text(json.dumps(baseline, indent=2) + "\n")
    receipt["db_committed"] = True
    receipt_path.open("x").write(json.dumps(receipt, indent=2) + "\n")
    with (EVIDENCE / "roll-db-journal.jsonl").open("a") as stream:
        stream.write(json.dumps(dict(receipt, status="committed_not_yet_published")) + "\n")
    print(json.dumps({"receipt": str(receipt_path), "db_committed": True,
                      "native_publication_completed": False, "roll": receipt["after"]}))


if __name__ == "__main__":
    main()
