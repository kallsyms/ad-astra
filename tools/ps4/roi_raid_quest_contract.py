#!/usr/bin/env python3
"""Join the installed Metal and Flesh chain, native objectives and Shiro action.

Canonical a300..a302 are server identities, never native content indices.
No acquisition condition, raid loot pool or chest reward is inferred here.
"""

import argparse
import csv
import hashlib
import json
from pathlib import Path
import sqlite3
import struct

from activity_index import array


def export(world, index, tags):
    sources = {}

    def resource(tag):
        paths = list(tags.glob(f"{tag:08x}_*.bin"))
        if len(paths) != 1:
            raise ValueError(f"missing or ambiguous tag {tag:08x}")
        blob = paths[0].read_bytes()
        if struct.unpack_from("<Q", blob)[0] != len(blob):
            raise ValueError("resource length mismatch")
        sources[f"{tag:08x}"] = hashlib.sha256(blob).hexdigest()
        return blob

    with sqlite3.connect(world.resolve().as_uri() + "?mode=ro", uri=True) as db:
        items = {value["itemHash"]: value for (raw,) in db.execute(
            "SELECT json FROM DestinyInventoryItemDefinition") if (value := json.loads(raw))}
        objectives = {value["objectiveHash"]: value for (raw,) in db.execute(
            "SELECT json FROM DestinyObjectiveDefinition") if (value := json.loads(raw))}
    indices = {int(row["itemHash"]): row for row in csv.DictReader(index.open())}
    native_items = {int(row["contentIndex"]): int(row["itemHash"]) for row in indices.values()}
    parent_hash = 2601139673
    parent = resource(int(indices[parent_hash]["definitionTag"]))
    root = 0x40 + struct.unpack_from("<q", parent, 0x40)[0]
    if struct.unpack_from("<I", parent, root - 4)[0] != 0x808019E0:
        raise ValueError("parent has no typed chain")
    scalar, terminal = struct.unpack_from("<HH", parent, root + 16)
    chain = [(stage, native_items[compact]) for at in array(parent, root, 0x80801A1B, 8)
             for stage, compact in [struct.unpack_from("<IH", parent, at)]]
    if [public for _, public in chain] != items[parent_hash]["setItemHashes"]:
        raise ValueError("public and native chain order differ")
    scalar_map = resource(0x80A5FFCE)
    slots = [slot for slot, at in enumerate(array(scalar_map, 24, 0x80801A25, 8))
             if struct.unpack_from("<IHH", scalar_map, at) == (parent_hash, scalar, 0)]
    if len(slots) != 1:
        raise ValueError("missing or ambiguous character scalar source")
    objective_table = resource(0x80A5FFBF)
    native_objectives = list(array(objective_table, 8, 0x80801E83, 64))

    def item(public, kind):
        fields = ("itemHash", "itemName", "icon", "itemTypeName", "bucketTypeHash",
                  "classType", "equippable", "nonTransferrable", "maxStackSize",
                  "tierType", "itemType", "itemSubType", "talentGridHash",
                  "objectiveHashes", "questlineItemHash")
        return dict({key: items[public].get(key) for key in fields}, rawBAPKind=kind)

    steps = []
    for order, (stage, public) in enumerate(chain):
        data = resource(int(indices[public]["definitionTag"]))
        rows = []
        for objective_hash in items[public]["objectiveHashes"]:
            definition = objectives[objective_hash]
            at = native_objectives[definition["index"]]
            native_hash, selector = struct.unpack_from("<Ih", objective_table, at)
            target = struct.unpack_from("<i", objective_table, at + 32)[0]
            if (native_hash, target) != (objective_hash, definition["completionValue"]):
                raise ValueError("native objective differs from public source")
            rows.append(dict(hash=native_hash, selector=selector, target=target))
        step = dict(item=item(public, 0xA301 + order), stage=stage,
                    nativeIndex=int(indices[public]["contentIndex"]),
                    tag=int(indices[public]["definitionTag"]), objective=rows[0], objectives=rows)
        if order == 1:
            for vendor_index, tag in ((120, 0x80A66252), (121, 0x80A66253), (122, 0x80A66254)):
                vendor = resource(tag)
                for event_index, event in enumerate(array(vendor, 0x38, 0x80801977, 40)):
                    condition = [struct.unpack_from("<BxxxI", vendor, at)
                                 for at in array(vendor, event, 0x80801776, 8)]
                    wanted = [(10, scalar), (11, stage), (8, 0xFFFFFFFF),
                              (10, rows[0]["selector"]), (11, 0), (8, 0xFFFFFFFF),
                              (1, terminal), (2, 0), (4, 0xFFFFFFFF), (4, 0xFFFFFFFF)]
                    if condition != wanted:
                        continue
                    actions = list(array(vendor, event + 16, 0x808019C1, 24))
                    if len(actions) != 1 or "vendor" in step:
                        raise ValueError("ambiguous or unsupported Shiro action")
                    step["vendor"] = dict(vendorIndex=vendor_index, eventIndex=event_index,
                                          actionIndex=0, saleIndex=-1, packageTag=tag,
                                          packageSHA256=sources[f"{tag:08x}"])
            reward = 0x70 + struct.unpack_from("<q", data, 0x70)[0]
            if struct.unpack_from("<I", data, reward - 4)[0] != 0x80801908:
                raise ValueError("final step has no reward declaration")
            count, compact, quantity = struct.unpack_from("<III", data, reward)
            if (count, native_items[compact], quantity) != (1, 3815757277, 2):
                raise ValueError("final declaration is not two actual SIVA Cache Keys")
        steps.append(step)
    if len(steps) != 2 or "vendor" not in steps[1]:
        raise ValueError("installed chain has no unique final Shiro binding")
    return dict(version=1, build="56578.17.04.12.1251.evil", parent=item(parent_hash, 0xA300),
                scalarRuntime=scalar, scalarSlot=slots[0], terminalFlag=terminal, steps=steps,
                sources=sources)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("world", "index", "tags", "output"):
        parser.add_argument(name, type=Path)
    args = parser.parse_args()
    args.output.write_text(json.dumps(export(args.world, args.index, args.tags), indent=2) + "\n")


if __name__ == "__main__":
    main()
