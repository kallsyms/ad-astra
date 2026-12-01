#!/usr/bin/env python3
"""Join the CUSA00219 01.33 native inventory table to D1 public item hashes."""

import argparse
import csv
import json
import sqlite3
import struct
from pathlib import Path


HEADER = struct.Struct("<QQQIIQII")
ITEM = struct.Struct("<IIQII")


def read_index(data):
    size, count, displacement, reserved, array_type, repeated_count, element_type, tail = (
        HEADER.unpack_from(data)
    )
    if (size, repeated_count, displacement, reserved, array_type, element_type, tail) != (
        len(data), count, 16, 0, 0x80800184, 0x808016BD, 0
    ) or size != HEADER.size + count * ITEM.size:
        raise ValueError("unexpected PS4 item index header or extent")
    seen = set()
    for index, (item_hash, pad_a, pad_b, definition, pad_c) in enumerate(
        ITEM.iter_unpack(memoryview(data)[HEADER.size:])
    ):
        if item_hash in seen or pad_a or pad_b or pad_c:
            raise ValueError(f"unexpected PS4 item index record at {index}")
        seen.add(item_hash)
        yield index, item_hash, definition


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("table", type=Path, help="extracted tag 0x80a5ffbe")
    parser.add_argument("world", type=Path, help="unpacked English D1 world SQLite")
    parser.add_argument("output", type=Path)
    parser.add_argument("--hash-order", type=Path, help="write one public hash per native index for the server catalog")
    args = parser.parse_args()
    with sqlite3.connect(args.world.resolve().as_uri() + "?mode=ro", uri=True) as db:
        names = {}
        for (raw,) in db.execute("SELECT json FROM DestinyInventoryItemDefinition"):
            item = json.loads(raw)
            names[item["itemHash"]] = item.get("itemName", "")
    rows = [(i, h, tag, names[h]) for i, h, tag in read_index(args.table.read_bytes())]
    with args.output.open("w", encoding="utf-8", newline="") as out:
        writer = csv.writer(out)
        writer.writerow(("contentIndex", "itemHash", "definitionTag", "itemName"))
        writer.writerows(rows)
    if args.hash_order:
        args.hash_order.write_text("".join(f"{h}\n" for _, h, _, _ in rows), encoding="ascii")
    print(f"Matched {len(rows)} native item indices to public definitions")


if __name__ == "__main__":
    main()
