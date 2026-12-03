#!/usr/bin/env python3
"""Join legacy incident indices to Orbis client startup incidents by name hash."""

import argparse
import json
from pathlib import Path
import struct

from activity_index import array


def native_incidents(registry):
    records = []
    for index, offset in enumerate(array(registry, 0x20, 0x808003D3, 32)):
        name_hash, = struct.unpack_from("<I", registry, offset)
        records.append((index, name_hash))
    if not records or len(records) > 4096 or len({name for _, name in records}) != len(records):
        raise ValueError("duplicate hash or invalid Orbis incident count")
    return records


def join_incidents(legacy, registry):
    targets = {name_hash: index for index, name_hash in native_incidents(registry)}

    indices = []
    seen = set()
    for index, row in enumerate(legacy["records"]):
        name_hash = int(row["name_hash"], 16)
        if row["index"] != index or name_hash in seen or index >= 4096:
            raise ValueError("invalid legacy incident ordering or duplicate name hash")
        seen.add(name_hash)
        indices.append(str(targets.get(name_hash, "-")))
    if len(indices) != legacy["record_count"] or not indices:
        raise ValueError("invalid legacy incident count")
    return indices


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("legacy", type=Path, help="1.24 incident catalog report JSON")
    parser.add_argument("registry", type=Path, help="installed 80800659 tag referenced by client_startup_globals")
    parser.add_argument("output", type=Path)
    parser.add_argument("--native-only-output", type=Path, help="preserve native-only identities after the legacy canonical range")
    args = parser.parse_args()
    legacy = json.loads(args.legacy.read_text())
    registry = args.registry.read_bytes()
    indices = join_incidents(legacy, registry)
    args.output.write_text("".join(f"{index}\n" for index in indices), encoding="ascii")
    if args.native_only_output:
        old_hashes = {int(row["name_hash"], 16) for row in legacy["records"]}
        additions = [(index, name) for index, name in native_incidents(registry) if name not in old_hashes]
        if len(indices) + len(additions) > 4096:
            raise ValueError("combined incident namespace exceeds the wire capacity")
        args.native_only_output.write_text("".join(f"{index} {name:08x}\n" for index, name in additions), encoding="ascii")


if __name__ == "__main__":
    main()
