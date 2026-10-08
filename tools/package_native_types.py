#!/usr/bin/env python3
"""Resolve PS3 1.24 package schema identities and inheritance from the static ELF.

The executable embeds a GUID-sorted type index. Each eight-byte entry contains
an entry-relative descriptor pointer and a bank/index pair, not a file offset.
This is separate from the wire-codec registry and needs no running game.
"""
import argparse
import hashlib
import json
from pathlib import Path
import struct

ELF_SHA256 = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
ADDRESS_DELTA = 0x10000
INDEX_START = 0x010A8140
INDEX_COUNT = 14621
ABSENT = 0xFFFFFFFF


def decode_index(read, start, count):
    """Decode the embedded index through a bounded address reader."""
    result = {}
    last_guid = -1
    for entry in range(start, start + count * 8, 8):
        relative, packed = struct.unpack(">iI", read(entry, 8))
        descriptor = entry + relative
        span, guid, name, parent, size, flags = struct.unpack(">6I", read(descriptor, 24))
        bank, index = packed >> 16, packed & 0xFFFF
        if bank > 2 or index >= 8192 or span < 32 or guid <= last_guid:
            raise ValueError(f"invalid native type index at {entry:08x}")
        read(descriptor, span)
        schema = 0x80800000 | bank << 13 | index
        key = f"{schema:08x}"
        if key in result:
            raise ValueError(f"duplicate native schema {key}")
        result[key] = dict(schema=key, guid=f"{guid:08x}",
                           parent=None if parent == ABSENT else f"{parent:08x}",
                           size=size, flags=f"{flags:08x}", name_token=f"{name:08x}",
                           index_address=f"{entry:08x}", descriptor_address=f"{descriptor:08x}")
        last_guid = guid
    return result


def load(path):
    blob = path.read_bytes()
    digest = hashlib.sha256(blob).hexdigest()
    if digest != ELF_SHA256:
        raise ValueError("unsupported ELF revision; validate its index layout before using this profile")

    def read(address, size):
        offset = address - ADDRESS_DELTA
        if offset < 0 or size < 0 or offset + size > len(blob):
            raise ValueError("native type descriptor lies outside ELF")
        return blob[offset:offset + size]

    return decode_index(read, INDEX_START, INDEX_COUNT)


def ancestry(types, schema):
    chain, seen = [], set()
    while schema is not None:
        if schema in seen:
            raise ValueError(f"cyclic inheritance at {schema}")
        seen.add(schema)
        row = types[schema]
        chain.append(row)
        schema = row["parent"]
    return chain


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--schema", action="append", default=[])
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    types = load(args.elf)
    selected = types if not args.schema else {
        row["schema"]: row for schema in args.schema
        for row in ancestry(types, f"{int(schema, 16):08x}")}
    args.output.write_text(json.dumps(dict(elf_sha256=ELF_SHA256, types=selected), indent=2) + "\n")
    print(f"{len(selected)} types; {len(types)} verified index entries")


if __name__ == "__main__":
    main()
