#!/usr/bin/env python3
"""Guarded one-leaf DB fixture edits for this disposable identity trial only.

This does not publish native resources or provide a gameplay acceptance result.
Use ordinary native input or the separately qualified private P3 probe for
publication and preserve the resulting original packets.
"""

import argparse
import datetime
import hashlib
import json
import sqlite3
from pathlib import Path


FIELDS = {
    "Face": (0, 16, 32768),
    "HairIndex": (16, 8, 128),
    "FeatureIndex": (24, 8, 128),
    "DecalIndex": (32, 8, 128),
    "SkinColor": (40, 16, 32768),
    "LipColor": (56, 16, 32768),
    "EyeColor": (72, 16, 32768),
    "HairColor[0]": (88, 16, 32768),
    "HairColor[1]": (104, 16, 32768),
    "HairColor[2]": (120, 16, 32768),
    "FeatureColor[0]": (136, 16, 32768),
    "FeatureColor[1]": (152, 16, 32768),
    "FeatureColor[2]": (168, 16, 32768),
    "DecalColor": (184, 16, 32768),
    "Personality": (200, 32, 0),
    "HelmetMode": (232, 2, 0),
}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--db", type=Path, required=True)
    parser.add_argument("--key", required=True)
    parser.add_argument("--field", choices=FIELDS, required=True)
    parser.add_argument("--expect", type=int, required=True)
    parser.add_argument("--value", type=int, required=True)
    parser.add_argument("--journal", type=Path, required=True)
    parser.add_argument("--apply", action="store_true")
    parser.add_argument("--trigger-roster", metavar="NONCE",
                        help="Publish an owned request for the separately qualified private P3 probe")
    args = parser.parse_args()
    if args.trigger_roster and not args.apply:
        raise ValueError("A native publication request requires an applied fixture mutation")

    offset, width, bias = FIELDS[args.field]
    encoded = args.value + bias
    if not 0 <= encoded < 1 << width:
        raise ValueError("Value exceeds the exact native codec width")

    database = sqlite3.connect(str(args.db))
    database.row_factory = sqlite3.Row
    database.execute("BEGIN IMMEDIATE" if args.apply else "BEGIN")
    row = database.execute(
        "SELECT id,account_id,class,race,gender,appearance_json FROM characters WHERE runtime_key_hex=?",
        (args.key,),
    ).fetchone()
    if row is None or row["account_id"] != "local-account":
        raise ValueError("This fixture must identify the isolated local account")
    selected = database.execute(
        "SELECT selected_character_id FROM accounts WHERE id=?", (row["account_id"],)
    ).fetchone()[0]
    if selected != row["id"]:
        raise ValueError("The fixture character is not selected")

    profile = json.loads(row["appearance_json"])
    before = bytes.fromhex(profile["schema_8080181a_hex"])
    if len(before) != 30 or before[-1] & 63:
        raise ValueError("Appearance size or transport padding failed")
    number = int.from_bytes(before, "big")
    shift = 240 - offset - width
    mask = ((1 << width) - 1) << shift
    previous = ((number & mask) >> shift) - bias
    if previous != args.expect:
        raise ValueError(f"Guard failed: {args.field} is {previous}, expected {args.expect}")
    after = ((number & ~mask) | (encoded << shift)).to_bytes(30, "big")
    changed = [bit for bit in range(240)
               if (before[bit // 8] ^ after[bit // 8]) & (1 << (7 - bit % 8))]
    if not changed or any(bit < offset or bit >= offset + width for bit in changed):
        raise ValueError("Mutation is empty or changes a different appearance leaf")

    record = {
        "fixture_only": True,
        "applied": args.apply,
        "timestamp_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
        "key": args.key,
        "character_id": row["id"],
        "identity_held": [row["class"], row["race"], row["gender"]],
        "field": args.field,
        "old_value": previous,
        "new_value": args.value,
        "bit_offset": offset,
        "bit_width": width,
        "changed_bits": changed,
        "before_hex": before.hex(),
        "after_hex": after.hex(),
        "before_sha256": hashlib.sha256(before).hexdigest(),
        "after_sha256": hashlib.sha256(after).hexdigest(),
        "limit": "No native publication, sensitive observer or visible semantics follows from this DB edit alone",
    }
    if args.apply:
        if args.trigger_roster:
            record["publication_requested"] = args.trigger_roster
        profile["schema_8080181a_hex"] = after.hex()
        database.execute(
            "UPDATE characters SET appearance_json=?,updated_at=? WHERE id=?",
            (json.dumps(profile, separators=(",", ":")), record["timestamp_utc"], row["id"]),
        )
        database.commit()
        with args.journal.open("a") as stream:
            stream.write(json.dumps(record) + "\n")
        if args.trigger_roster:
            request = {"nonce": args.trigger_roster, "account_id": row["account_id"],
                       "character_key": args.key, "appearance_hex": after.hex()}
            directory = Path("/run/experiment")
            temporary = directory / "roster-refresh.tmp"
            temporary.write_text(json.dumps(request) + "\n")
            temporary.replace(directory / "roster-refresh.json")
    else:
        database.rollback()
    database.close()
    print(json.dumps(record, indent=2))


if __name__ == "__main__":
    main()
