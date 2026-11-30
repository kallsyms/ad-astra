#!/usr/bin/env python3
"""Extract only PS3 customization hash/index mappings, never palette assets.

Use the active 1.24 012f_4 view: face hashes 80a5e20d (808016fe),
color hashes 80a5e20f (80801906). See notes/bungie-import-fidelity.md.
"""
import argparse
import hashlib
import struct
from pathlib import Path

from json_artifact import write_json


def hashes(path):
    data = path.read_bytes()
    count = struct.unpack_from(">I", data, 4)[0]
    if len(data) != 32 + count * 4 or struct.unpack_from(">I", data, 16)[0] != count:
        raise ValueError(f"unexpected hash table layout: {path}")
    return list(struct.unpack_from(f">{count}I", data, 32))


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--faces", type=Path, required=True)
    p.add_argument("--colors", type=Path, required=True)
    p.add_argument("--channels", type=Path, required=True)
    p.add_argument("--output", type=Path, required=True)
    args = p.parse_args()
    result = {"faces": hashes(args.faces), "colors": hashes(args.colors), "channels": hashes(args.channels)}
    result["sources"] = {f.name: hashlib.sha256(f.read_bytes()).hexdigest() for f in (args.faces, args.colors, args.channels)}
    write_json(args.output, result, separators=(",", ":"))


if __name__ == "__main__":
    main()
