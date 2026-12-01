#!/usr/bin/env python3
"""Follow an Orbis map's placement arguments to its authored player spawn groups."""

import argparse
import json
import math
from pathlib import Path
import struct

from activity_index import array
from scenario_index import u32


def rows(blob, offset, kind, stride):
    if struct.unpack_from("<Q", blob)[0] != len(blob):
        raise ValueError("map resource size mismatch")
    if struct.unpack_from("<Qq", blob, offset) == (0, 0):
        return ()
    return array(blob, offset, kind, stride)


def arguments(blob, placement):
    if u32(blob, placement + 16) != 0x80800906:
        raise ValueError("unexpected placement entity type")
    field = placement + 136
    seen = set()
    while delta := struct.unpack_from("<q", blob, field)[0]:
        node = field + delta
        if node < 4 or node + 12 > len(blob) or node in seen:
            raise ValueError("invalid placement argument chain")
        seen.add(node)
        if u32(blob, node - 4) == 0x808003DE:
            yield u32(blob, node + 12)
        field = node


def transform(blob, at):
    rotation = struct.unpack_from("<4f", blob, at)
    position = struct.unpack_from("<3f", blob, at + 16)
    if not all(math.isfinite(x) for x in (*rotation, *position)):
        raise ValueError("nonfinite spawn transform")
    return dict(position=position, rotation=rotation)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("map", type=Path)
    parser.add_argument("--tags", type=Path, action="append", default=[])
    parser.add_argument("--missing", action="store_true", help="print the next required child tags")
    args = parser.parse_args()
    missing = set()

    def resource(tag, kind):
        pattern = f"{tag:08x}_ref-{kind:08x}_*.bin"
        paths = [p for directory in args.tags for p in directory.glob(pattern)]
        if not paths:
            missing.add(tag)
            return None
        if len(paths) != 1:
            raise ValueError(f"ambiguous resource {tag:08x}")
        return paths[0].read_bytes()

    result = []
    visited_placements = set()
    root = args.map.read_bytes()
    for slot in rows(root, 8, 0x80800767, 4):
        container = resource(u32(root, slot), 0x80800343)
        if container is None:
            continue
        for ref in rows(container, 24, 0x80804109, 4):
            placement_tag = u32(container, ref)
            if placement_tag in visited_placements:
                continue
            visited_placements.add(placement_tag)
            table = resource(placement_tag, 0x808009A2)
            if table is None:
                continue
            for entry in rows(table, 8, 0x80800406, 144):
                for tag in arguments(table, entry):
                    spawn = resource(tag, 0x80800701)
                    if spawn is None:
                        continue
                    points = [dict(group=f"{u32(spawn, at + 32):08x}", **transform(spawn, at))
                              for at in rows(spawn, 8, 0x80800500, 48)]
                    result.append(dict(placementTag=f"{placement_tag:08x}", placementOffset=entry,
                                       transform=transform(table, entry + 32),
                                       spawnTag=f"{tag:08x}", points=points))
    if args.missing:
        for tag in sorted(missing):
            print(f"{tag:08x}")
    elif missing:
        parser.error(f"{len(missing)} missing resources; use --missing to list them")
    else:
        print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
