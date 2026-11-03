#!/usr/bin/env python3
"""Bounded private DB fixture for one equipped Scoutmail dye override.

This never publishes by itself. A separate existing typed EquipItem request
must successfully publish current inventory before any native effect is claimed.
"""

import argparse
import copy
import datetime
import hashlib
import json
import re
import sqlite3
import subprocess
import sys
from pathlib import Path


ROOT = Path("/run")
CHARACTER = "titan-light8"
KEY = "60000019d457a789"
CASE = "eq-item-dye-001"
CATALOG_HASHES = {
    "api_items.json": "01cf37bec3ae4acaa00e46b8488668eb8604bcd003aefa31b719ba27f1cadd96",
    "customization.json": "4d7acad8520e70363f230db7854b0779c4fd1966cee3e123d08d7d59d810bb32",
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def inspect(session, case_id, suffix):
    command = [sys.executable, "/run/submit_item_request.py", "--case-id", case_id + suffix,
               "--evidence-case", CASE, "--session-id", session, "--character-id", CHARACTER,
               "--runtime-key", KEY, "--domain", "equipment_operation", "--action", "inspect"]
    result = json.loads(subprocess.check_output(command, text=True))
    if result["status"] != "observed" or result.get("error"):
        raise SystemExit("exact current native session inspection rejected")
    return result


def context(connection):
    character = dict(connection.execute(
        "SELECT id,account_id,runtime_key_hex,class,race,gender,level,light,power FROM characters WHERE id=?",
        (CHARACTER,),
    ).fetchone())
    selected = connection.execute("SELECT selected_character_id FROM accounts WHERE id=?", (character["account_id"],)).fetchone()[0]
    item = dict(connection.execute("SELECT * FROM items WHERE runtime_key_hex=?", (KEY,)).fetchone())
    equipment = [dict(row) for row in connection.execute(
        "SELECT bucket,item_id FROM character_equipment WHERE character_id=? ORDER BY bucket", (CHARACTER,)
    )]
    talents = [dict(row) for row in connection.execute("SELECT item_id,state_json FROM item_talent_state ORDER BY item_id")]
    if selected != CHARACTER or character["account_id"] != "local-account" or character["class"] != "titan":
        raise SystemExit("wrong selected owner/class")
    if (item["id"], item["owner_account_id"], item["character_id"], item["public_hash"], item["raw_bap_kind"],
        item["bucket"], item["container"], item["stack_count"], item["locked"]) != (
            KEY, "local-account", CHARACTER, 248874959, 32979, "chest", "equipped", 1, 0):
        raise SystemExit("exact equipped Scoutmail identity required")
    equipped = {row["bucket"]: row["item_id"] for row in equipment}
    if equipped.get("chest") != KEY or equipped.get("shader") != "60000019d42416ae":
        raise SystemExit("same chest and Default Shader required")
    return {"character": character, "item": item, "equipment": equipment, "talents": talents}


def stable_context(value):
    value = copy.deepcopy(value)
    value["item"].pop("updated_at")  # Ordinary same-item EquipItem updates this timestamp.
    return value


def main():
    global CASE
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "color", "channel", "restore"))
    parser.add_argument("--session-id", required=True)
    parser.add_argument("--case-id", required=True)
    parser.add_argument("--value", type=int)
    parser.add_argument("--evidence-case", default=CASE)
    parser.add_argument("--palette-channel", type=int, choices=(0, 1, 2), default=0)
    args = parser.parse_args()
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,90}", args.case_id):
        parser.error("bounded safe case ID required")
    if (args.action in ("color", "channel")) != (args.value is not None):
        parser.error("only color/channel require a value")
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,90}", args.evidence_case):
        parser.error("bounded safe evidence case required")
    CASE = args.evidence_case
    evidence = ROOT / "evidence/cases" / CASE
    evidence.mkdir(parents=True, exist_ok=True)
    journal = evidence / "dye-db-journal.jsonl"
    journal_path = evidence / (args.case_id + "-db-receipt.json")
    if journal_path.exists():
        raise SystemExit("refusing to reuse a committed case ID")
    baseline_path = evidence / "dye-baseline.json"
    if (args.action == "prepare") == baseline_path.exists():
        raise SystemExit("prepare must create a fresh baseline; other actions require it")
    catalog_root = ROOT / "lock-source/v2/internal/investment"
    catalogs = {}
    for name, expected in CATALOG_HASHES.items():
        data = (catalog_root / name).read_bytes()
        if sha(data) != expected:
            raise SystemExit("exact catalog hash mismatch")
        catalogs[name] = json.loads(data)
    definition = next(r for r in catalogs["api_items.json"]["items"] if r["rawBAPKind"] == 32979)
    if definition["itemHash"] != 248874959 or definition["visualDefinition"]["lockedDyes"]:
        raise SystemExit("unlocked Scoutmail definition required")
    customization = catalogs["customization.json"]
    if customization["channels"][0] != 662199250 or customization["channels"][1] != 1367384683:
        raise SystemExit("exact channel selectors changed")
    if customization["colors"][567] != 2549587629 or customization["colors"][3805] != 4233363990:
        raise SystemExit("exact palette selectors changed")
    shader = next(r for r in catalogs["api_items.json"]["items"] if r["rawBAPKind"] == 34586)
    channel_hash = customization["channels"][args.palette_channel]
    default_dye = next(d for d in definition["visualDefinition"]["defaultDyes"] if d["channelHash"] == channel_hash)
    shader_dye = next(d for d in shader["visualDefinition"]["customDyes"] if d["channelHash"] == channel_hash)
    control_colors = [customization["colors"].index(d["dyeHash"]) for d in (default_dye, shader_dye)]
    native_before = inspect(args.session_id, args.case_id, "-inspect-before")
    connection = sqlite3.connect(ROOT / "server/server.sqlite", isolation_level=None)
    connection.row_factory = sqlite3.Row
    connection.execute("PRAGMA foreign_keys=ON")
    connection.execute("BEGIN IMMEDIATE")
    try:
        current_context = context(connection)
        row = connection.execute("SELECT state_json FROM item_visual_state WHERE item_id=?", (KEY,)).fetchone()
        previous = row[0] if row else None
        if args.action == "prepare":
            if previous is not None:
                raise SystemExit("fixture requires an absent original instance override")
            baseline = {"session_id": args.session_id, "original_json": previous,
                        "context": current_context, "catalog_hashes": CATALOG_HASHES,
                        "palette_channel": args.palette_channel, "control_colors": control_colors}
            next_json = json.dumps([{"channel": args.palette_channel, "color": control_colors[0]}], separators=(",", ":"))
        else:
            baseline = json.loads(baseline_path.read_text())
            if baseline["session_id"] != args.session_id or stable_context(current_context) != stable_context(baseline["context"]):
                raise SystemExit("owner/equipment/talents changed since prepared baseline")
            if previous != baseline["current_json"]:
                raise SystemExit("visual JSON differs from exact captured current state")
            if previous is None:
                raise SystemExit("fixture has already been restored")
            entries = json.loads(previous)
            if len(entries) != 1 or set(entries[0]) != {"channel", "color"}:
                raise SystemExit("exact one-entry fixture shape required")
            if args.action == "restore":
                next_json = baseline["original_json"]
            else:
                member = args.action
                legal = baseline.get("control_colors", (567, 3805)) if member == "color" else (0, 1)
                if args.value not in legal:
                    raise SystemExit("selector outside the two exact catalog controls")
                entries[0][member] = args.value
                next_json = json.dumps(entries, separators=(",", ":"))
        planned = {"case_id": args.case_id, "status": "planned", "before_json": previous,
                   "after_json": next_json, "expected_session_id": args.session_id,
                   "fixture_source_sha256": sha(Path(__file__).read_bytes()),
                   "db_committed": False, "whole_inventory_write_completed": False}
        with journal.open("a") as stream:
            stream.write(json.dumps(planned) + "\n")
        if previous is None:
            connection.execute("INSERT INTO item_visual_state(item_id,state_json) VALUES(?,?)", (KEY, next_json))
        elif next_json is None:
            changed = connection.execute("DELETE FROM item_visual_state WHERE item_id=? AND state_json=?", (KEY, previous)).rowcount
            if changed != 1:
                raise SystemExit("exact restoration compare-and-set failed")
        else:
            changed = connection.execute("UPDATE item_visual_state SET state_json=? WHERE item_id=? AND state_json=?", (next_json, KEY, previous)).rowcount
            if changed != 1:
                raise SystemExit("exact override compare-and-set failed")
        connection.commit()
    except BaseException:
        connection.rollback()
        raise
    finally:
        connection.close()
    baseline["current_json"] = next_json
    baseline_path.write_text(json.dumps(baseline, indent=2) + "\n")
    receipt = {"case_id": args.case_id, "action": args.action, "requested_value": args.value,
               "observed_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
               "db_committed": True, "whole_inventory_write_completed": False,
               "fixture_source_sha256": sha(Path(__file__).read_bytes()),
               "before_json": previous, "after_json": next_json,
               "native_before_inspection": native_before,
               "item_timestamp_policy": "Only the ordinary subsequent EquipItem publication may update UpdatedAt; SQL changes only this exact visual-state row.",
               "assistance": "Private diagnostic fixture, not an earned or imported dye change. Prepared override equals the existing definition default."}
    journal_path.write_text(json.dumps(receipt, indent=2) + "\n")
    with journal.open("a") as stream:
        stream.write(json.dumps(dict(receipt, status="db_committed_not_yet_published")) + "\n")
    after = inspect(args.session_id, args.case_id, "-inspect-after")
    print(json.dumps({"receipt": str(journal_path), "db_committed": True,
                      "whole_inventory_write_completed": False,
                      "after_item_sha256": after["before_item_sha256"],
                      "before_json": previous, "after_json": next_json}))


if __name__ == "__main__":
    main()
