#!/usr/bin/env python3
"""Read the owned trial DB/trace and retain only the selected pickup witnesses."""
import argparse
import base64
import json
from pathlib import Path
import sqlite3
import sys
import time


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--db", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_bap7b_capture import parse_bap7b_payload
    from analyze_story_sensors import frames
    from verify_guardian_weapon import evidence

    grant = evidence(args.trace, args.db)
    assert grant["grant_verified"], grant.get("error")
    key = grant["weapon_key"]
    with sqlite3.connect(args.db.resolve().as_uri() + "?mode=ro", uri=True) as db:
        item = db.execute("SELECT i.raw_bap_kind,i.public_hash,i.container,i.bucket,i.power_level,t.state_json,c.progression_json "
                          "FROM items i JOIN item_talent_state t ON t.item_id=i.id "
                          "JOIN characters c ON c.id=i.character_id WHERE i.runtime_key_hex=?", (key,)).fetchone()
    assert item is not None
    history = json.loads(item[6])["native_history"]
    if isinstance(history, str):
        history = base64.b64decode(history)
    stored = {"time": time.time(), "key": key, "raw_kind": item[0], "public_hash": item[1],
              "container": item[2], "bucket": item[3], "power_level": item[4],
              "talents": json.loads(item[5]), "native_history": {str(slot): history[slot] for slot in (609, 615)}}
    pickup_time = min(entry["time"] for entry in grant["pickup_incidents"])
    publication_time = min(entry["time"] for entry in grant["weapon_publications"])
    initial = selected = None
    for connection, row in frames(args.trace):
        if row["id"] != 0x7b:
            continue
        row = dict(row, conn_index=connection)
        for parent in parse_bap7b_payload(row, bytes.fromhex(row["payload_hex"])):
            if parent.parent_type != 4:
                continue
            if initial is None and row["frame_ts"] < pickup_time and any(
                    child.token == 0xeb4b8439 and child.key == int(grant["character_key"], 16)
                    for child in parent.children):
                initial = row
            if row["frame_ts"] == publication_time and any(
                    child.token == 0x0eb6ac38 and child.key == int(key, 16) for child in parent.children):
                assert selected is None or selected == row
                selected = row
    assert initial is not None and selected is not None
    args.output.mkdir(parents=True, exist_ok=True)
    for name, value in [("db-state010.json", stored), ("grant-evidence010.json", grant),
                        ("initial-native010.jsonl", initial), ("selected-native010.jsonl", selected)]:
        path = args.output / name
        assert not path.exists(), f"refusing to replace {path}"
        path.write_text(json.dumps(value, indent=None if name.endswith("jsonl") else 2) + "\n")
    print(json.dumps({"key": key, "pickup_frame": grant["pickup_incidents"][0]["frame"],
                      "publication_frame": selected["frame_order"], "history": stored["native_history"]}))


if __name__ == "__main__":
    main()
