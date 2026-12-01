#!/usr/bin/env python3
"""Export installed Orbis campaign member alternatives and AI routing rows.

This consumes the independently exported placed-sensor source catalog. It does
not choose population counts, activation order, difficulty or player landings.
"""

import argparse
import gzip
import hashlib
import json
from pathlib import Path
import struct

from activity_index import array


def read_json(path):
    data = path.read_bytes()
    if path.suffix == ".gz":
        data = gzip.decompress(data)
    return json.loads(data)


def write_json(path, value):
    data = (json.dumps(value, indent=2) + "\n").encode()
    if path.suffix == ".gz":
        data = gzip.compress(data, mtime=0)
    path.write_bytes(data)


def u32(blob, offset):
    return struct.unpack_from("<I", blob, offset)[0]


def rows(blob, offset, kind, stride):
    if struct.unpack_from("<Qq", blob, offset) == (0, 0):
        return ()
    return array(blob, offset, kind, stride)


def raw_tag(directory, tag):
    paths = list(directory.glob(f"{tag:08x}_*.bin"))
    if len(paths) != 1:
        raise ValueError(f"extract one registered tag {tag:08x}")
    blob = paths[0].read_bytes()
    if struct.unpack_from("<Q", blob)[0] != len(blob):
        raise ValueError(f"native size mismatch {tag:08x}")
    return paths[0], blob


def squad_members(blob):
    members = []
    for member in rows(blob, 0x20, 0x808014D6, 56):
        alternatives = []
        for field in (member + 8, member + 24, member + 40):
            tier = []
            for candidate in rows(blob, field, 0x80801348, 16):
                placement = candidate + struct.unpack_from("<q", blob, candidate)[0]
                if u32(blob, placement - 4) != 0x80800406 or u32(blob, placement + 16) != 0x80800906:
                    raise ValueError("unsupported native squad placement")
                tier.append(f"{u32(blob, placement):08x}")
            alternatives.append(tier)
        members.append(dict(name_hash=f"{u32(blob, member):08x}", alternatives=alternatives))
    if not 0 < len(members) <= 8:
        raise ValueError("native member categories exceed authority vector")
    return members


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("--tags", type=Path, required=True)
    parser.add_argument("--missing", action="store_true")
    parser.add_argument("--candidates", type=Path)
    parser.add_argument("--routing", type=Path)
    args = parser.parse_args()
    source = read_json(args.source)
    descriptors = source["descriptors"]
    definitions = {}
    missing = set()
    routes = []
    for descriptor in descriptors:
        if descriptor["component_class"] not in ("808007bc", "80800560"):
            continue
        _, blob = raw_tag(args.tags, int(descriptor["config_tag"], 16))
        root = descriptor["descriptor_offset"]
        identity = descriptor["key"], descriptor["index"]
        if descriptor["component_class"] == "808007bc":
            tag = u32(blob, root + 104)
            if not list(args.tags.glob(f"{tag:08x}_*.bin")):
                missing.add(f"{tag:08x}")
                continue
            path, definition = raw_tag(args.tags, tag)
            if "_ref-808012d9_" not in path.name:
                raise ValueError("native squad definition class mismatch")
            row = dict(definition_tag=f"{tag:08x}", definition_sha256=hashlib.sha256(definition).hexdigest(),
                       members=squad_members(definition))
            if identity in definitions and definitions[identity] != row:
                raise ValueError("conflicting native squad definition")
            definitions[identity] = row
        else:
            selectors = [f"{u32(blob, offset):08x}" for offset in rows(blob, root + 104, 0x80800070, 4)]
            policies = []
            for index, offset in enumerate(rows(blob, root + 120, 0x8080050B, 40)):
                selector = u32(blob, offset + 12)
                if selector >= len(selectors):
                    raise ValueError("native AI selector out of bounds")
                policies.append(dict(row=index, selector=selector, name_hash=selectors[selector]))
            routes.append(dict(**descriptor, selectors=selectors, policies=policies))
    if args.missing:
        print("\n".join(sorted(missing)))
        return
    if missing or not args.candidates or not args.routing:
        raise ValueError("extract missing definitions and specify both output files")
    scenes = []
    for scene in source["scenario"]["scenes"]:
        squads = []
        for sensor in scene["sensors"]:
            if sensor["variant"] != 1 or not set(sensor["resource_groups"]).intersection((0, 2)):
                continue
            definition = definitions.get((sensor["key"], sensor["index"]))
            if definition:
                squads.append(dict(key=sensor["key"], index=sensor["index"], name=sensor["name"], **definition))
        scenes.append(dict(map_bubble=scene["map_bubble"], state_index=scene["state_index"],
                           state_hash=scene["state_hash"], squads=squads))
    write_json(args.candidates, dict(format_version=1, scenario_tag=source["scenario"]["tag"], scenes=scenes))
    write_json(args.routing, dict(format_version=1, scope="Authored policy pairs; scheduling and quantities remain server reconstruction.",
                                  source_sha256=hashlib.sha256(args.source.read_bytes()).hexdigest(), objectives=routes))


if __name__ == "__main__":
    main()
