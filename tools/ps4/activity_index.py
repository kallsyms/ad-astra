#!/usr/bin/env python3
"""Join the PS4 investment Director index to public activities and export history hash order."""

import argparse
import csv
import json
from pathlib import Path
import sqlite3
import struct


def array(blob, offset, element, stride):
    size, = struct.unpack_from("<Q", blob)
    count, displacement = struct.unpack_from("<Qq", blob, offset)
    start = offset + 8 + displacement
    if size != len(blob) or start < 0 or start + 16 + count * stride > size:
        raise ValueError("native table extent is invalid")
    if struct.unpack_from("<QII", blob, start) != (count, element, 0):
        raise ValueError("native element descriptor mismatch")
    return range(start + 16, start + 16 + count * stride, stride)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("nodes", type=Path, help="80a63a73 / 80801915")
    parser.add_argument("sources", type=Path, help="80a5ffcc / 8080189f")
    parser.add_argument("world", type=Path, help="unpacked D1 world SQLite")
    parser.add_argument("activities", type=Path)
    parser.add_argument("history_hash_order", type=Path)
    parser.add_argument("--activity-hash-order", type=Path)
    parser.add_argument("--progressions", type=Path, help="80a5ffc5 / 8080031c")
    parser.add_argument("--progression-index", type=Path)
    args = parser.parse_args()
    if bool(args.progressions) != bool(args.progression_index):
        parser.error("specify both progression paths")

    nodes = args.nodes.read_bytes()
    with sqlite3.connect(args.world.resolve().as_uri() + "?mode=ro", uri=True) as db:
        definitions = {d["activityHash"]: d for (raw,) in db.execute(
            "SELECT json FROM DestinyActivityDefinition") if (d := json.loads(raw))}
    rows = []
    for index, offset in enumerate(array(nodes, 8, 0x808018A7, 16)):
        activity, pad, displacement = struct.unpack_from("<IIq", nodes, offset)
        descriptor = offset + 8 + displacement
        if pad or descriptor < 0 or struct.unpack_from("<I", nodes, descriptor)[0] != activity:
            raise ValueError(f"invalid descriptor for Director node {index}")
        d = definitions[activity]
        rows.append((index, activity, d["activityTypeHash"], d["destinationHash"], d.get("activityName", "")))

    sources = args.sources.read_bytes()
    hashes = []
    runtime_ids = set()
    for offset in array(sources, 40, 0x8080183E, 8):
        flag, runtime_id, reserved = struct.unpack_from("<IHH", sources, offset)
        if reserved or runtime_id in runtime_ids:
            raise ValueError("invalid native history registry")
        runtime_ids.add(runtime_id)
        hashes.append(flag)
    if len(set(hashes)) != len(hashes):
        raise ValueError("duplicate native history hash")
    with args.activities.open("w", encoding="utf-8", newline="") as out:
        writer = csv.writer(out)
        writer.writerow(("contentIndex", "activityHash", "activityTypeHash", "destinationHash", "activityName"))
        writer.writerows(rows)
    if args.activity_hash_order:
        args.activity_hash_order.write_text("".join(f"{h}\n" for _, h, _, _, _ in rows), encoding="ascii")
    args.history_hash_order.write_text("".join(f"{h}\n" for h in hashes), encoding="ascii")
    if args.progressions:
        data = args.progressions.read_bytes()
        entries = [struct.unpack_from("<IHH", data, o) for o in array(data, 24, 0x80800313, 8)]
        if any(reserved for _, _, reserved in entries) or len({i for _, i, _ in entries}) != len(entries):
            raise ValueError("invalid native character progression table")
        args.progression_index.write_text("".join(f"{h},{i}\n" for h, i, _ in entries), encoding="ascii")
    print(f"Matched {len(rows)} Director nodes and decoded {len(hashes)} character history slots")


if __name__ == "__main__":
    main()
