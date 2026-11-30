#!/usr/bin/env python3
"""Export installed PS3 vendor quest predicates without executing unknown rules.

Consumes verified extracted rows. Native vendor/event/action/sale indices are
retained; public-manifest sales positions are not substituted for native ones.
Expression operands are annotated with known source namespaces and objectives.
"""
import argparse
import hashlib
import json
from pathlib import Path
import struct

from json_artifact import read_json
from package_director_groups import expression, objective_unlocks, source_flags
from package_sensor_catalog import array, word


def vendor_rows(table, rows, sources, objectives, item_catalog):
    if word(table, 0) != len(table):
        raise ValueError("vendor table size mismatch")
    items = {item["rawBAPKind"]: item for item in item_catalog["items"]}
    result = []
    # The root count and loader header are independently checked against the
    # existing 8080172b index array, rather than scanning for plausible hashes.
    indices = array(table, 4, 0x8080172b, 12)
    for vendor_index, index in enumerate(indices):
        vendor_hash, reserved, tag = struct.unpack_from(">III", table, index)
        if reserved:
            raise ValueError("nonzero vendor index reserved field")
        paths = list(rows.glob(f"{tag:08x}_ref-8080171c_*.bin"))
        if len(paths) != 1:
            raise ValueError(f"missing or ambiguous vendor row {tag:08x}")
        path = paths[0]
        blob = path.read_bytes()
        if word(blob, 0) != len(blob) or word(blob, 4) != vendor_hash:
            raise ValueError("vendor identity or size mismatch")
        vendor = dict(vendorIndex=vendor_index, vendorHash=vendor_hash,
                      packageTag=tag, packageSHA256=hashlib.sha256(blob).hexdigest(),
                      events=[], sales=[])
        for sale_index, sale in enumerate(array(blob, 0x1c, 0x808016df, 84)):
            kind = struct.unpack_from(">H", blob, sale + 40)[0] | 0x8000
            item = items.get(kind)
            costs = []
            for cost in array(blob, sale+12, 0x808019f7, 8):
                quantity, compact, reserved = struct.unpack_from(">IHH", blob, cost)
                if reserved or compact >= 0x8000:
                    raise ValueError("invalid native vendor currency identity")
                cost_kind = compact | 0x8000
                cost_item = items.get(cost_kind)
                costs.append(dict(quantity=quantity, rawKind=cost_kind,
                    hash=cost_item["itemHash"] if cost_item else None))
            prerequisites = []
            for field in (0, 68):
                for prerequisite in array(blob, sale+field, 0x808016e4, 8):
                    prerequisites.append(dict(field=field,
                        condition=expression(blob, prerequisite, sources, objectives)))
            vendor["sales"].append(dict(saleIndex=sale_index, rawKind=kind,
                itemHash=item["itemHash"] if item else None,
                itemName=item["itemName"] if item else None,
                itemLevel=word(blob, sale+20), quantity=word(blob, sale+44),
                category=blob[sale+52], offset=sale, costs=costs,
                prerequisites=prerequisites,
                raw=blob[sale:sale+84].hex()))
        for event_index, event in enumerate(array(blob, 0x24, 0x80801977, 20)):
            actions = []
            for action_index, action in enumerate(array(blob, event+8, 0x808019c1, 12)):
                flag = struct.unpack_from(">H", blob, action+10)[0]
                actions.append(dict(actionIndex=action_index, completionFlag=flag,
                    source=sources.get(flag), raw=blob[action:action+12].hex()))
            category = word(blob, event+16)
            vendor["events"].append(dict(eventIndex=event_index, offset=event,
                condition=expression(blob, event, sources, objectives),
                category=category, actions=actions,
                saleIndices=[sale["saleIndex"] for sale in vendor["sales"]
                             if sale["category"] == category] if category != 0xffffffff else [-1]))
        result.append(vendor)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--vendor-table", type=Path, required=True)
    parser.add_argument("--rows", type=Path, required=True)
    parser.add_argument("--unlock-sources", type=Path, required=True)
    parser.add_argument("--objectives", type=Path, required=True)
    parser.add_argument("--items", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    table = args.vendor_table.read_bytes()
    source = args.unlock_sources.read_bytes()
    objective = args.objectives.read_bytes()
    result = dict(formatVersion=1,
        vendorTableSHA256=hashlib.sha256(table).hexdigest(),
        sourceMappingSHA256=hashlib.sha256(source).hexdigest(),
        objectiveCatalogSHA256=hashlib.sha256(objective).hexdigest(),
        limits="Raw native predicates and action flags; annotations do not authorize grants. "
               "Unmapped runtime flags and source scopes remain explicit.",
        vendors=vendor_rows(table, args.rows, source_flags(source),
                            objective_unlocks(objective), read_json(args.items)))
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, indent=2)+"\n")
    print(json.dumps(dict(vendors=len(result["vendors"]),
        events=sum(len(v["events"]) for v in result["vendors"]),
        sales=sum(len(v["sales"]) for v in result["vendors"]))))


if __name__ == "__main__":
    main()
