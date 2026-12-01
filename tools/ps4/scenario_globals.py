#!/usr/bin/env python3
"""Resolve Orbis scenario filenames to installed private/public checksums and bubble counts."""

import argparse
from pathlib import Path
import struct

from activity_index import array
from package_catalog import Revision
from scenario_index import tag_file


def symbols(directory):
    latest = {}
    for path in sorted(directory.glob("ps4_*.pkg")):
        revision = Revision.read(path)
        if revision.language == 0 and (revision.package not in latest or
                                       revision.generation > latest[revision.package].generation):
            latest[revision.package] = revision
    result = {}
    suffix = b":scenario_client"
    for revision in latest.values():
        with revision.path.open("rb") as stream:
            stream.seek(0xEC)
            count, offset = struct.unpack("<II", stream.read(8))
            if offset + 68 * count > revision.path.stat().st_size:
                raise ValueError(f"symbol table outside {revision.path}")
            stream.seek(offset)
            for tag, kind, raw in struct.iter_unpack("<II60s", stream.read(68 * count)):
                name = raw.partition(b"\0")[0]
                if kind == 0x80800616 and name.endswith(suffix):
                    key = name.removesuffix(suffix).decode("ascii")
                    if result.setdefault(key, tag) != tag:
                        raise ValueError(f"ambiguous client scenario {key}")
    if not result:
        raise ValueError("no neutral client scenarios found")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("packages", type=Path)
    parser.add_argument("--rows", type=Path, help="extracted scenario tags, including cross-package entries")
    args = parser.parse_args()
    for name, tag in sorted(symbols(args.packages).items()):
        if args.rows is None:
            print(f"{tag:08x}")
            continue
        payload = tag_file(args.rows, tag)
        private, public = struct.unpack_from("<II", payload, 12)
        bubbles = array(payload, 0x48, 0x8080060C, 24)
        if not 0 < len(bubbles) <= 64:
            raise ValueError(f"invalid bubble count for {name}")
        print(f"{name},{private:08x},{public:08x},{len(bubbles)}")


if __name__ == "__main__":
    main()
