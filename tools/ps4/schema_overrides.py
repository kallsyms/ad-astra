#!/usr/bin/env python3
"""Export reachable Orbis report descriptors whose wire layout differs from 1.24."""

import argparse
import json
from pathlib import Path


def definition(row):
    fields = []
    for member in row["fields"]:
        if not member["present"]:
            raise ValueError("missing native field descriptor")
        kind = member["kind"] & 255
        field = {"presence": bool(member["kind"] >> 8)}
        if kind == 1:
            field["nested"] = member["child_tag"]
            if member["raw_parameter0"] == 1:
                field["counted"] = True
        elif kind in (34, 41):
            field["dynamic"] = True
        else:
            bits = member["raw_bits_or_count_offset"]
            bits = 1 if kind == 2 else bits or {11: 32, 35: 64}.get(kind, 0)
            if not 0 < bits <= 64:
                raise ValueError(f"unsupported scalar {kind} at {row['tag']:#x}")
            field["width"] = bits
        fields.append(field)
    result = {"fields": fields}
    if row["array_capacity"]:
        result["capacity"] = row["array_capacity"]
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("descriptors", type=Path, help="d1-eboot descriptors --index --with-fields --json")
    parser.add_argument("baseline", type=Path, help="internal/bapwire/schema.json")
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    rows = {r["tag"]: r for r in json.loads(args.descriptors.read_text())}
    old = json.loads(args.baseline.read_text())
    unseen = [0x8080193C, 0x80800D06, 0x80802F50, 0x80802C30, 0x808022A5,
              0x808008D0, 0x808007D9, 0x80801714, 0x80801732, 0x808017FD, 0x808019A8,
              0x808018C7, 0x80801810]
    reached = {}
    while unseen:
        tag = unseen.pop()
        if tag in reached:
            continue
        current = definition(rows[tag])
        reached[tag] = current
        unseen.extend(f["nested"] for f in current["fields"] if "nested" in f)
    diffs = {str(k): v for k, v in sorted(reached.items()) if v != old.get(str(k))}
    args.output.write_text(json.dumps(diffs, indent=2) + "\n", encoding="utf-8")
    print(f"{len(reached)} reachable descriptors, {len(diffs)} build-specific definitions")


if __name__ == "__main__":
    main()
