#!/usr/bin/env python3
"""Export the installed Rise of Iron chain and exact native NPC bindings.

Inputs are the verified 56578 item CSV, original English world database and
tag_meta extracts. The output distinguishes canonical server kinds from native
indices. It does not authorize an expansion entitlement or infer sword delivery.
"""

import argparse
import csv
import hashlib
import json
from pathlib import Path
import sqlite3
import struct

from activity_index import array


PARENT = 408185636
VENDORS = {120: 0x80A66252, 121: 0x80A66253, 122: 0x80A66254}
MISSION_ROWS = {
    0: ("king-of-the-mountain", 103493304),
    1: ("the-walls-come-down", 3220294246),
    6: ("the-plaguelands", 2446491566),
    8: ("download-complete", 1783107168),
    10: ("the-iron-tomb", 157980450),
}


def export(world, index, tags, chain="rise-of-iron"):
    parent_hash = PARENT if chain == "rise-of-iron" else 1977789875
    canonical_base = 0xA100 if chain == "rise-of-iron" else 0xA200
    mission_rows = MISSION_ROWS if chain == "rise-of-iron" else {1: ("wretched-eye", 3101766066)}
    sources = {}

    def resource(tag):
        paths = list(tags.glob(f"{tag:08x}_*.bin"))
        if len(paths) != 1:
            raise ValueError(f"missing or ambiguous tag {tag:08x}")
        data = paths[0].read_bytes()
        if struct.unpack_from("<Q", data)[0] != len(data):
            raise ValueError("resource size mismatch")
        sources[f"{tag:08x}"] = hashlib.sha256(data).hexdigest()
        return data

    with sqlite3.connect(world.resolve().as_uri() + "?mode=ro", uri=True) as db:
        items = {d["itemHash"]: d for (raw,) in db.execute(
            "SELECT json FROM DestinyInventoryItemDefinition") if (d := json.loads(raw))}
        objectives = {d["objectiveHash"]: d for (raw,) in db.execute(
            "SELECT json FROM DestinyObjectiveDefinition") if (d := json.loads(raw))}
    indices = {int(r["itemHash"]): r for r in csv.DictReader(index.open())}
    native_items = {int(r["contentIndex"]): int(r["itemHash"]) for r in indices.values()}
    parent = resource(int(indices[parent_hash]["definitionTag"]))
    child = 0x40 + struct.unpack_from("<q", parent, 0x40)[0]
    if struct.unpack_from("<I", parent, child - 4)[0] != 0x808019E0:
        raise ValueError("parent has no native quest chain")
    scalar, terminal_flag = struct.unpack_from("<HH", parent, child + 16)
    stages = []
    ordered_hashes = []
    for offset in array(parent, child, 0x80801A1B, 8):
        stage, compact = struct.unpack_from("<IH", parent, offset)
        stages.append(stage)
        ordered_hashes.append(native_items[compact])
    if ordered_hashes != items[parent_hash]["setItemHashes"]:
        raise ValueError("installed and public ordered quest identities differ")
    scalar_map = resource(0x80A5FFCE)
    scalar_slot = None
    for slot, offset in enumerate(array(scalar_map, 24, 0x80801A25, 8)):
        public, runtime, reserved = struct.unpack_from("<IHH", scalar_map, offset)
        if runtime == scalar and not reserved and public == parent_hash:
            scalar_slot = slot
    if scalar_slot is None:
        raise ValueError("quest scalar lacks a character source")
    objective_table = resource(0x80A5FFBF)
    native_objectives = list(array(objective_table, 8, 0x80801E83, 64))
    vendors = {i: resource(tag) for i, tag in VENDORS.items()}

    def item_definition(public, canonical):
        fields = ("itemHash", "itemName", "icon", "itemTypeName", "bucketTypeHash",
                  "classType", "equippable", "nonTransferrable", "maxStackSize",
                  "tierType", "itemType", "itemSubType", "talentGridHash",
                  "objectiveHashes", "questlineItemHash")
        definition = {key: items[public].get(key) for key in fields}
        definition["rawBAPKind"] = canonical
        return definition

    rows = []
    for order, public in enumerate(ordered_hashes):
        native = indices[public]
        data = resource(int(native["definitionTag"]))
        definition = items[public]
        hashes = definition["objectiveHashes"]
        if len(hashes) != 1:
            raise ValueError("expected one objective per campaign step")
        objective = objectives[hashes[0]]
        native_objective = native_objectives[objective["index"]]
        public_objective, selector = struct.unpack_from("<Ih", objective_table, native_objective)
        target = struct.unpack_from("<i", objective_table, native_objective + 32)[0]
        if (public_objective, target) != (hashes[0], objective["completionValue"]):
            raise ValueError("native objective identity or target differs")
        row = dict(item=item_definition(public, canonical_base + 1 + order),
                   nativeIndex=int(native["contentIndex"]), stage=stages[order],
                   tag=int(native["definitionTag"]),
                   objective=dict(hash=public_objective, selector=selector, target=target))
        if order in mission_rows:
            row["activityKind"], row["activityHash"] = mission_rows[order]
        for vendor_index, blob in vendors.items():
            for event_index, event in enumerate(array(blob, 0x38, 0x80801977, 40)):
                condition = [struct.unpack_from("<BxxxI", blob, p)
                             for p in array(blob, event, 0x80801776, 8)]
                wanted = [(10, scalar), (11, stages[order]), (8, 0xFFFFFFFF),
                          (10, selector), (11, 0), (8, 0xFFFFFFFF),
                          (1, terminal_flag), (2, 0), (4, 0xFFFFFFFF), (4, 0xFFFFFFFF)]
                if condition != wanted:
                    continue
                actions = list(array(blob, event + 16, 0x808019C1, 24))
                if len(actions) != 1 or struct.unpack_from("<I", blob, event + 32)[0] != 0xFFFFFFFF:
                    raise ValueError("NPC event is not a single dialog action")
                if "vendor" in row:
                    raise ValueError("ambiguous campaign NPC binding")
                row["vendor"] = dict(vendorIndex=vendor_index, eventIndex=event_index,
                                     actionIndex=0, saleIndex=-1,
                                     packageTag=VENDORS[vendor_index],
                                     packageSHA256=sources[f"{VENDORS[vendor_index]:08x}"])
        rows.append(row)
    result = dict(version=1, build="56578.17.04.12.1251.evil",
                  parent=item_definition(parent_hash, canonical_base), scalarRuntime=scalar,
                  scalarSlot=scalar_slot, terminalFlag=terminal_flag, steps=rows, sources=sources)
    if chain == "rise-of-iron":
        final = resource(rows[-1]["tag"])
        reward = 0x70 + struct.unpack_from("<q", final, 0x70)[0]
        if struct.unpack_from("<I", final, reward - 4)[0] != 0x80801908:
            raise ValueError("final step has no declared reward")
        count, compact, quantity = struct.unpack_from("<III", final, reward)
        if (count, native_items[compact], quantity) != (1, 3815757277, 1):
            raise ValueError("final reward is not one original SIVA Cache Key")
        result.update(cacheKey=item_definition(3815757277, 0xA10F),
                      sword=item_definition(1623420384, 0xA10E),
                      swordDelivery="Separate ending-cinematic award; not the final Tyra declaration")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("world", type=Path)
    parser.add_argument("index", type=Path)
    parser.add_argument("tags", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--chain", choices=("rise-of-iron", "koviks-sin"), default="rise-of-iron")
    args = parser.parse_args()
    result = export(args.world, args.index, args.tags, args.chain)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(f"Exported {len(result['steps'])} steps and exact NPC dialog actions")


if __name__ == "__main__":
    main()
