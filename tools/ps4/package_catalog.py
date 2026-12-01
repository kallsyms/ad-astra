#!/usr/bin/env python3
"""Describe the installed English CUSA00219 package revisions needed by the latest tags."""

import argparse
from collections import defaultdict
from dataclasses import dataclass
import hashlib
import json
from pathlib import Path
import struct
import uuid


BLOCK_SIZE = 0x40000
BASE_NAMESPACE = 0xD00000BB


@dataclass(frozen=True)
class Revision:
    path: Path
    package: int
    guid: int
    generation: int
    language: int
    entries: tuple[int, int]
    blocks: tuple[int, int]

    @classmethod
    def read(cls, path):
        with path.open("rb") as stream:
            header = stream.read(0xD8)
        if len(header) != 0xD8:
            raise ValueError(f"{path}: truncated package header")
        if struct.unpack_from("<HH", header) != (24, 7):
            raise ValueError(f"{path}: expected a Destiny PS4 package")
        return cls(path, struct.unpack_from("<H", header, 4)[0],
                   struct.unpack_from("<Q", header, 8)[0],
                   *struct.unpack_from("<HH", header, 0x20),
                   struct.unpack_from("<II", header, 0xB4),
                   struct.unpack_from("<II", header, 0xD0))

    def storage_generations(self):
        def table(stream, extent, stride):
            count, offset = extent
            if count * stride + offset > self.path.stat().st_size:
                raise ValueError(f"{self.path}: table outside file")
            stream.seek(offset)
            return stream.read(count * stride)

        with self.path.open("rb") as stream:
            entries = table(stream, self.entries, 16)
            blocks = table(stream, self.blocks, 32)
        generations = {self.generation}
        for _, location in struct.iter_unpack("<QQ", entries):
            size = (location >> 28) & 0x3FFFFFFF
            if size == 0:
                continue
            first = location & 0x3FFF
            offset = ((location >> 14) & 0x3FFF) * 16
            after = first + (offset + size + BLOCK_SIZE - 1) // BLOCK_SIZE
            if after > self.blocks[0]:
                raise ValueError(f"{self.path}: entry points beyond block table")
            for block in range(first, after):
                generations.add(struct.unpack_from("<H", blocks, block * 32 + 8)[0])
        return generations


def select(directory):
    revisions = [Revision.read(path) for path in sorted(directory.glob("ps4_*.pkg"))]
    if not revisions:
        raise ValueError("no PS4 packages")
    engine_registered = {r.package for r in revisions if
                         any(s in r.path.name for s in ("_unp3_", "_unp4_", "_unpatchable_"))}
    groups = defaultdict(dict)
    for r in revisions:
        if r.package in engine_registered or r.language not in (0, 1):
            continue
        group = groups[r.package, r.language]
        if r.generation in group:
            raise ValueError(f"{r.path}: duplicate package revision")
        group[r.generation] = r
    for key, group in sorted(groups.items()):
        needed = group[max(group)].storage_generations()
        if missing := needed - group.keys():
            raise ValueError(f"{key}: missing storage generations {sorted(missing)}")
        for generation in sorted(needed):
            yield group[generation]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("packages", type=Path)
    parser.add_argument("output", type=Path, help="unsigned manifest document for the local installation")
    args = parser.parse_args()
    rows = [{"namespace": BASE_NAMESPACE, "id": r.package, "name": r.path.name, "header_id": r.guid}
            for r in select(args.packages)]
    digest = hashlib.sha256(json.dumps(rows, separators=(",", ":")).encode()).hexdigest()
    guid = str(uuid.uuid5(uuid.NAMESPACE_URL, f"urn:ad-astra:orbis:packages:{digest}"))
    document = {"content": {"packages": rows, "guid": guid}}
    args.output.write_text(json.dumps(document, indent=2) + "\n", encoding="utf-8")
    print(f"{len(rows)} required English package revisions, catalog {guid}")


if __name__ == "__main__":
    main()
