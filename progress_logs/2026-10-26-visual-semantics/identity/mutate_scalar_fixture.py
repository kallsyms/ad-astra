#!/usr/bin/env python3
"""One-field edits for the owned disposable identity display trial only."""
import argparse
import datetime
import hashlib
import json
import sqlite3
from pathlib import Path


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--field", choices=("level", "light", "power", "grimoire_score"), required=True)
    parser.add_argument("--expect", type=int, required=True)
    parser.add_argument("--value", type=int, required=True)
    parser.add_argument("--journal", type=Path, required=True)
    parser.add_argument("--trigger-roster", help="Unique nonce for the separately qualified private full-P3 publisher")
    args = parser.parse_args()
    if args.journal.exists() or args.expect == args.value:
        raise ValueError("Journal must be new and mutation must change a value")
    low, high = (1, 40) if args.field == "level" else ((-1, 5000) if args.field == "grimoire_score" else (0, 400))
    if not low <= args.value <= high:
        raise ValueError("Value exceeds this bounded private fixture's allowed range")
    database = sqlite3.connect("/run/server/server.sqlite")
    database.row_factory = sqlite3.Row
    database.execute("BEGIN IMMEDIATE")
    row = database.execute("SELECT * FROM characters WHERE id='titan-light8'").fetchone()
    account = database.execute("SELECT selected_character_id FROM accounts WHERE id='local-account'").fetchone()
    if (row is None or account is None or account[0] != row["id"] or row["account_id"] != "local-account"
            or row["runtime_key_hex"] != "200000000ef35ec8" or row["class"] != "titan"
            or row["race"] != "exo" or row["gender"] != "masculine"):
        raise ValueError("Owned selected original Exo Titan identity guard failed")
    before = dict(row)
    profile = json.loads(row["progression_json"])
    appearance = json.loads(row["appearance_json"])["schema_8080181a_hex"]
    if appearance != "823c828082882b884587d988587fff7fff7fff7fff7fff8810811c9dc540":
        raise ValueError("Exact restored appearance/helmet prerequisite failed")
    if args.field == "grimoire_score":
        previous = profile.get("grimoire_score", 0)
        if previous != args.expect:
            raise ValueError("Expected stored score guard failed")
        profile["grimoire_score"] = args.value
        value = json.dumps(profile, separators=(",", ":"))
        column = "progression_json"
    else:
        if row[args.field] != args.expect:
            raise ValueError("Expected stored scalar guard failed")
        value, column = args.value, args.field
    equipment = [dict(item) for item in database.execute(
        "SELECT * FROM items WHERE character_id=? ORDER BY id", (row["id"],))]
    database.execute(f"UPDATE characters SET {column}=? WHERE id=? AND {column}=?", (value, row["id"], row[column]))
    after = dict(database.execute("SELECT * FROM characters WHERE id=?", (row["id"],)).fetchone())
    changed = [key for key in before if before[key] != after[key]]
    if changed != [column]:
        raise ValueError("Mutation changes another stored field")
    record = dict(fixture_only=True, earned_progress=False,
                  timestamp_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),
                  field=args.field, expected=args.expect, value=args.value,
                  before=before, after=after, changed_columns=changed,
                  held_item_rows_sha256=hashlib.sha256(json.dumps(equipment, sort_keys=True).encode()).hexdigest(),
                  publication="Private P3 request" if args.trigger_roster else "Ordinary native reload required")
    args.journal.write_text(json.dumps(record, indent=2) + "\n")
    database.commit()
    database.close()
    if args.trigger_roster:
        request = dict(nonce=args.trigger_roster, account_id="local-account",
                       character_key=row["runtime_key_hex"], appearance_hex=appearance)
        destination = Path("/run/experiment/roster-refresh.json")
        temporary = destination.with_suffix(".tmp")
        temporary.write_text(json.dumps(request) + "\n")
        temporary.replace(destination)
    print(json.dumps(dict(field=args.field, before=args.expect, after=args.value,
                          journal=str(args.journal), roster_nonce=args.trigger_roster)))


if __name__ == "__main__":
    main()
