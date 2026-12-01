#!/usr/bin/env python3
"""Join legacy incident indices to Orbis client startup incidents by name hash."""

import argparse
import json
from pathlib import Path
import struct

from activity_index import array


def join_incidents(legacy, registry):
    targets = {}
    for index, offset in enumerate(array(registry, 0x20, 0x808003D3, 32)):
        name_hash, = struct.unpack_from("<I", registry, offset)
        if name_hash in targets or index >= 4096:
            raise ValueError("duplicate hash or invalid Orbis incident index")
        targets[name_hash] = index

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
    args = parser.parse_args()
    indices = join_incidents(json.loads(args.legacy.read_text()), args.registry.read_bytes())
    args.output.write_text("".join(f"{index}\n" for index in indices), encoding="ascii")


if __name__ == "__main__":
    main()
