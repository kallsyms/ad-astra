#!/usr/bin/env python3
"""List scenario object tables or identify authored sensor slots in those tables."""

import argparse
import json
from pathlib import Path
import struct

from activity_index import array
from scenario_index import native_string, u32


def tables(blob):
    if struct.unpack_from("<Q", blob)[0] != len(blob):
        raise ValueError("invalid resource list size")
    for group in range(3):
        field = 8 + group * 16
        count, relative = struct.unpack_from("<Qq", blob, field)
        if count == 0 and relative == 0:
            continue
        for index in array(blob, field, 0x808040D3, 4):
            yield group, u32(blob, index)


def slots(blob):
    if struct.unpack_from("<Q", blob)[0] != len(blob):
        raise ValueError("invalid object table size")
    count, relative = struct.unpack_from("<Qq", blob, 24)
    if count == 0 and relative == 0:
        return
    for index, offset in enumerate(array(blob, 24, 0x808007D3, 16)):
        family = u32(blob, offset)
        if family > 126:
            raise ValueError("invalid sensor family")
        name = native_string(blob, offset + 8) if struct.unpack_from("<q", blob, offset + 8)[0] else ""
        yield dict(index=index, family=family, name=name)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("resource_list", type=Path)
    parser.add_argument("--objects", type=Path, help="directory with the extracted object tags")
    args = parser.parse_args()
    for group, tag in tables(args.resource_list.read_bytes()):
        if not args.objects:
            print(f"{tag:08x}")
            continue
        matches = list(args.objects.glob(f"{tag:08x}_ref-8080076e_*.bin"))
        if len(matches) != 1:
            raise ValueError(f"expected one object resource for {tag:08x}")
        blob = matches[0].read_bytes()
        print(json.dumps(dict(group=group, tag=f"{tag:08x}", registry=f"{u32(blob, 12):08x}",
                              slots=list(slots(blob)))))


if __name__ == "__main__":
    main()
