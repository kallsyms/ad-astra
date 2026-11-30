#!/usr/bin/env python3
"""Qualify native weapon Dismantle permission and Exotic full-XP thresholds.

The public action fields authorize deletion, not salvage amounts. Installed
native talent activation ranks and progression steps qualify XP availability;
they do not recover the retail server's dismantle reward table or random rolls.
"""

import argparse
import hashlib
import json
from pathlib import Path
import sqlite3
import struct

from item_kind_catalog import scan_kind_table_row
from json_artifact import read_json, write_json


def word(data, offset):
    return struct.unpack_from(">I", data, offset)[0]


def sha256(path):
    with path.open("rb") as source:
        return hashlib.file_digest(source, "sha256").hexdigest()


def native_progressions(data):
    count, start = word(data, 4), 8 + word(data, 8) + 16
    result = {}
    for index in range(count):
        offset = start + index * 32
        step_count = word(data, offset + 8)
        step_start = offset + 12 + word(data, offset + 12) + 16
        records = data[step_start:step_start + step_count * 8]
        if len(records) != step_count * 8:
            raise ValueError("native progression steps exceed their source")
        result[word(data, offset)] = {
            "index": index,
            "repeat": bool(data[offset + 5]),
            "amounts": [word(records, step * 8) for step in range(step_count)],
            "rowHex": data[offset:offset + 32].hex(),
            "stepRecordsHex": records.hex(),
        }
    return result


def full_xp_threshold(blob, public, progression):
    if word(blob, 8) != len(public["nodes"]):
        raise ValueError("native/public talent node counts differ")
    maximum_rank, evidence = 0, []
    for index, node in enumerate(public["nodes"]):
        offset = word(blob, 12) + 28 + index * 36
        if node["nodeIndex"] != index:
            raise ValueError("public talent node order differs")
        ranks = []
        for step in range(word(blob, offset + 12)):
            # 00c54a24: the activation follows the property header by 8 bytes.
            activation = offset + word(blob, offset + 16) + 40 + step * 64
            rank = blob[activation + 20]
            ranks.append(rank)
            evidence.append({
                "node": index,
                "step": step,
                "activationOffset": activation,
                "recordHex": blob[activation:activation + 56].hex(),
            })
            maximum_rank = max(maximum_rank, rank)
        # The API flattens random native properties; each native step's rank
        # may therefore occur more than once. Check the complete sequence.
        expected = []
        for step in range(word(blob, offset + 12)):
            header = offset + word(blob, offset + 16) + 32 + step * 64
            expected.extend([ranks[step]] * word(blob, header))
        actual = [step["activationRequirement"]["gridLevel"] for step in node["steps"]]
        if expected != actual:
            raise ValueError("native/public activation ranks differ")
    amounts = progression["amounts"]
    if maximum_rank == 0:
        # Some exotic definitions have no XP-gated talents. Their base Shard
        # remains supported; zero XP does not establish the completion bonus.
        return 0, 0, evidence
    if not amounts:
        raise ValueError("Exotic grid has no qualified progression steps")
    if maximum_rank > len(amounts) and not progression["repeat"]:
        raise ValueError("activation rank exceeds nonrepeating progression")
    minimum_xp = sum(amounts[:maximum_rank])
    if maximum_rank > len(amounts):
        minimum_xp += (maximum_rank - len(amounts)) * amounts[-1]
    if not 0 < minimum_xp <= 0x7fffffff:
        raise ValueError("invalid full-XP threshold")
    return maximum_rank, minimum_xp, evidence


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--items", type=Path, required=True)
    parser.add_argument("--kind-table", type=Path, required=True)
    parser.add_argument("--talent-table", type=Path, required=True)
    parser.add_argument("--grids", type=Path, required=True)
    parser.add_argument("--progressions", type=Path, required=True)
    parser.add_argument("--manifest", type=Path, required=True)
    parser.add_argument("--talent-catalog", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--fixture", type=Path, required=True)
    args = parser.parse_args()

    items = read_json(args.items)["items"]
    catalog = read_json(args.talent_catalog)
    catalog_grids = {grid["hash"]: grid for grid in catalog["grids"]}
    kinds = {hit.compact_kind: hit for hit in scan_kind_table_row(args.kind_table)}
    table = args.talent_table.read_bytes()
    if sha256(args.talent_table) != catalog["sources"][args.talent_table.name]:
        raise ValueError("talent table differs from the installed server catalog")
    grids = {
        word(table, 32 + index * 12): (index, word(table, 40 + index * 12))
        for index in range(word(table, 4))
    }
    native = native_progressions(args.progressions.read_bytes())
    with sqlite3.connect(args.manifest.resolve().as_uri() + "?mode=ro", uri=True) as db:
        public_items = {
            item["itemHash"]: item for (raw,) in db.execute(
                "SELECT json FROM DestinyInventoryItemDefinition") for item in [json.loads(raw)]
        }
        public_grids = {
            grid["gridHash"]: grid for (raw,) in db.execute(
                "SELECT json FROM DestinyTalentGridDefinition") for grid in [json.loads(raw)]
        }
        public_progressions = {
            progression["progressionHash"]: progression for (raw,) in db.execute(
                "SELECT json FROM DestinyProgressionDefinition") for progression in [json.loads(raw)]
        }

    permissions, exotic_xp, fixtures = [], [], []
    for item in sorted(items, key=lambda item: item["rawBAPKind"]):
        if item["itemType"] != 3:
            continue
        kind, item_hash = item["rawBAPKind"], item["itemHash"]
        if kinds[kind].public_hash != item_hash:
            raise ValueError("server item differs from active native kind table")
        public = public_items[item_hash]
        if not (public.get("actionName") == "Dismantle" and public.get("hasAction") is True
                and public.get("deleteOnAction") is True and public.get("allowActions") is True
                and public.get("instanced") is True):
            continue
        for field in ("itemType", "tierType", "talentGridHash", "bucketTypeHash"):
            if public[field] != item[field]:
                raise ValueError("public/server weapon identity differs")
        permissions.append({"rawKind": kind, "hash": item_hash, "name": item["itemName"]})
        if item["tierType"] != 6:
            continue
        grid_hash = item["talentGridHash"]
        if grid_hash not in catalog_grids:
            # An unexported talent grid cannot qualify the completion bonus.
            continue
        index, tag = grids[grid_hash]
        path = args.grids / f"{tag:08x}_ref-80801963_type-10_subtype-00.bin"
        blob = path.read_bytes()
        if sha256(path) != catalog["sources"][path.name]:
            raise ValueError("native grid differs from the installed server catalog")
        grid = public_grids[grid_hash]
        progression = native[grid["progressionHash"]]
        public_progression = public_progressions[grid["progressionHash"]]
        if (progression["amounts"] != [step["progressTotal"] for step in public_progression["steps"]]
                or progression["repeat"] != public_progression["repeatLastStep"]
                or progression["index"] != struct.unpack_from(">h", blob, 24)[0]):
            raise ValueError("native/public grid progression differs")
        rank, xp, evidence = full_xp_threshold(blob, grid, progression)
        if xp > 0:
            exotic_xp.append({
                "rawKind": kind, "gridHash": grid_hash, "gridIndex": index,
                "progressionIndex": progression["index"], "minimumGridRank": rank,
                "minimumXP": xp, "gridTag": f"{tag:08x}", "gridSHA256": sha256(path),
            })
        if item_hash in (1274330687, 57660787):
            fixtures.append({
                "rawKind": kind, "hash": item_hash, "gridHash": grid_hash,
                "gridIndex": index, "progressionIndex": progression["index"],
                "action": {field: public[field] for field in (
                    "actionName", "hasAction", "deleteOnAction", "allowActions", "instanced")},
                "progression": progression, "activations": evidence,
            })
    sources = {name: sha256(path) for name, path in {
        "kindTable": args.kind_table, "manifest": args.manifest,
        "talentTable": args.talent_table, "progressionTable": args.progressions,
    }.items()}
    write_json(args.output, {
        "formatVersion": 1, "sources": sources,
        "permissions": permissions, "exoticXP": exotic_xp,
    }, indent=2)
    args.fixture.write_text(json.dumps({"formatVersion": 1, "weapons": fixtures}, indent=2) + "\n")
    print(f"{len(permissions)} explicit Dismantle permissions; {len(exotic_xp)} native Exotic XP thresholds")


if __name__ == "__main__":
    main()
