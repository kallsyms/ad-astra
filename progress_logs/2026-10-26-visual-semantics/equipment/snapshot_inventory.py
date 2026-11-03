#!/usr/bin/env python3
"""Read an owned disposable trial's investment state without credentials."""

import argparse
import datetime
import hashlib
import json
import sqlite3
from pathlib import Path


TABLES = [
    "items",
    "item_talent_state",
    "item_visual_state",
    "item_plugs",
    "selected_item_references",
    "character_inventory_state",
    "character_equipment",
    "reward_progressions",
    "account_currencies",
    "api_item_state",
    "item_talent_upgrades",
]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--db", type=Path, default=Path("/run/server/server.sqlite"))
    parser.add_argument("--label", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    output = args.output.resolve()
    if not output.is_relative_to(Path("/run/evidence").resolve()):
        raise SystemExit("output must be inside the owned trial evidence directory")
    connection = sqlite3.connect(f"file:{args.db}?mode=ro", uri=True)
    connection.row_factory = sqlite3.Row
    connection.execute("PRAGMA query_only=ON")
    connection.execute("BEGIN")
    available = {row[0] for row in connection.execute("SELECT name FROM sqlite_master WHERE type='table'")}
    state = {
        "accounts": [dict(row) for row in connection.execute(
            "SELECT id,display_name,parent_key_hex,selected_character_id FROM accounts ORDER BY id"
        )],
        "characters": [dict(row) for row in connection.execute(
            "SELECT id,account_id,runtime_key_hex,class,race,gender,level,light,power FROM characters ORDER BY id"
        )],
    }
    for table in TABLES:
        if table in available:
            state[table] = [dict(row) for row in connection.execute(f"SELECT * FROM {table}")]
        else:
            state[table] = {"table_absent": True}
    connection.rollback()
    connection.close()
    encoded = json.dumps(state, sort_keys=True, separators=(",", ":")).encode()
    record = {
        "label": args.label,
        "observed_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
        "method": "read-only consistent SQLite snapshot; no account token/key fields",
        "state_sha256": hashlib.sha256(encoded).hexdigest(),
        "state": state,
    }
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"label": args.label, "output": str(output), "state_sha256": record["state_sha256"]}))


if __name__ == "__main__":
    main()
