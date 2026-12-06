#!/usr/bin/env python3
"""Join public definitions to installed Orbis item and character-history registries."""

import argparse
import gzip
import hashlib
import json
from pathlib import Path
import sqlite3

INVESTMENT = Path(__file__).resolve().parents[2] / "v2/internal/investment"
FIELDS = (
    "itemHash", "itemName", "icon", "itemTypeName", "bucketTypeHash", "classType",
    "equippable", "nonTransferrable", "maxStackSize", "tierType", "itemType",
    "itemSubType", "talentGridHash", "objectiveHashes", "questlineItemHash",
)
VISUAL_FIELDS = (
    "weaponSandboxPatternIndex", "gearArtArrangementIndex", "arrangements",
    "defaultDyes", "lockedDyes", "customDyes",
)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("world", type=Path, help="English D1 public world SQLite database")
    parser.add_argument("--output", type=Path, default=INVESTMENT / "orbis56578_import_items.json.gz")
    parser.add_argument("--completions-output", type=Path,
                        default=INVESTMENT / "orbis56578_activity_completions.csv")
    args = parser.parse_args()
    source = INVESTMENT / "orbis56578_items.txt"
    order = [int(line) for line in source.read_text().splitlines()]
    with gzip.open(INVESTMENT / "api_items.json.gz") as stream:
        shared = {row["itemHash"] for row in json.load(stream)["items"]}
    with sqlite3.connect(args.world.resolve().as_uri() + "?mode=ro", uri=True) as database:
        public = {row["itemHash"]: row for (raw,) in database.execute(
            "SELECT json FROM DestinyInventoryItemDefinition") for row in [json.loads(raw)]}
        activities = {int(line) for line in (INVESTMENT / "orbis56578_activities.txt").read_text().splitlines()}
        flags = {int(line) for line in (INVESTMENT / "orbis56578_history.txt").read_text().splitlines()}
        completions = []
        for (raw,) in database.execute("SELECT json FROM DestinyActivityDefinition"):
            row = json.loads(raw)
            if row["activityHash"] in activities and row["completionFlagHash"] in flags:
                completions.append((row["activityHash"], row["completionFlagHash"]))
    if len(order) != len(set(order)) or not shared <= set(order):
        raise ValueError("shared and installed item registries disagree")
    items = []
    for item_hash in order:
        if item_hash in shared:
            continue
        row = public[item_hash]
        item = {key: row[key] for key in FIELDS if key in row}
        if block := row.get("equippingBlock"):
            item["visualDefinition"] = {key: block[key] for key in VISUAL_FIELDS if key in block}
        items.append(item)
    with args.world.open("rb") as world:
        digest = hashlib.file_digest(world, "sha256").hexdigest()
    artifact = {"manifestSHA256": digest, "hashOrderSHA256": hashlib.sha256(source.read_bytes()).hexdigest(),
                "items": items}
    raw = json.dumps(artifact, separators=(",", ":")).encode() + b"\n"
    args.output.write_bytes(gzip.compress(raw, compresslevel=9, mtime=0))
    args.completions_output.write_text("".join(
        f"{activity},{flag}\n" for activity, flag in sorted(completions)), encoding="ascii")



if __name__ == "__main__":
    main()
