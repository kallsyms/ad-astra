#!/usr/bin/env python3
"""Export scoped Aksis controllers and native gate descriptors without game data.

The source and encounter inputs are independent package exports. Raw component
payloads and executables remain private; output contains identities, placements,
typed field descriptors and source hashes only. No native input is inferred from
an effect name or an aggregate monitor count.
"""

import argparse
import gzip
import hashlib
import json
from pathlib import Path
import struct


REGISTRIES = {"c51f1499", "3b251237"}
GATE_ENTITIES = {
    "817a49d5", "8179e32e", "8179e32f", "8179e331",
    "8179e32d", "8179e703", "8179e318", "8179e319", "8179e333",
}
SCHEMA_ROOTS = {0x8080065C, 0x80800750, 0x8080091D, 0x808004B1}


def load_json(path):
    if path.suffix == ".gz":
        with gzip.open(path, "rt") as handle:
            return json.load(handle)
    return json.loads(path.read_text())


def digest(path):
    with path.open("rb") as handle:
        return hashlib.file_digest(handle, "sha256").hexdigest()


def component(tag, directories):
    paths = [path for directory in directories for path in directory.glob(tag + "_*.bin")]
    if not paths:
        raise ValueError(f"missing component {tag}")
    blobs = {path.read_bytes() for path in paths}
    if len(blobs) != 1:
        raise ValueError(f"conflicting component {tag}")
    blob = blobs.pop()
    if len(blob) < 32 or struct.unpack_from("<Q", blob)[0] != len(blob):
        raise ValueError(f"invalid component span {tag}")
    roots = []
    for field in (8, 16, 24):
        delta = struct.unpack_from("<q", blob, field)[0]
        offset = field + delta
        if not delta:
            roots.append(None)
            continue
        if offset < 4 or offset + 20 > len(blob):
            raise ValueError(f"invalid component root {tag}")
        roots.append(dict(offset=offset, schema=f"{struct.unpack_from('<I', blob, offset - 4)[0]:08x}",
                          declared_runtime_type=f"{struct.unpack_from('<I', blob, offset + 16)[0]:08x}"))
    return dict(tag=tag, size=len(blob), sha256=hashlib.sha256(blob).hexdigest(),
                initial=roots[0], runtime=roots[1], definition=roots[2])


def export(source, encounter, native_fields, directories):
    objects = [row for row in source["objects"] if row["key"] in REGISTRIES]
    if {row["key"] for row in objects} != REGISTRIES:
        raise ValueError("Aksis registry closure is incomplete")
    controllers = [row for row in encounter["controllers"] if row["key"] in REGISTRIES
                   and row.get("component_class") is not None]
    boss = [row for row in controllers if row["key"] == "3b251237" and row["name"] == "boss.sq_boss__boss"]
    if len(boss) != 1 or (boss[0]["variant"], boss[0]["index"], boss[0]["map_bubble"]) != (2, 93, 9):
        raise ValueError("native final boss binding changed")
    entities = {tag: [component(child, directories) for child in encounter["entities"][tag]["components"]]
                for tag in sorted(GATE_ENTITIES)}
    rows = {row["tag"]: row for row in native_fields}
    schemas, pending = {}, list(SCHEMA_ROOTS)
    while pending:
        tag = pending.pop()
        if f"{tag:08x}" in schemas:
            continue
        row = rows[tag]
        if any(not field["present"] for field in row["fields"]):
            raise ValueError("native gate descriptor has an absent field")
        schemas[f"{tag:08x}"] = row
        pending.extend(field["child_tag"] for field in row["fields"] if field["kind"] & 255 == 1)
    firing_areas = {tag: row for tag, row in encounter["firing_areas"].items()
                    if any(area["key"].split(":")[0] in REGISTRIES for area in row["areas"])}
    return dict(version=1, build="56578.17.04.12.1251.evil", map_bubble=9, slice=72,
                registries=objects, controllers=controllers, entities=entities,
                firing_areas=firing_areas, native_gate_schemas=schemas,
                limits=["Controller names identify installed effects, not independently observed rendered behavior.",
                        "Captain/servitor candidates are alternatives; desired population and element rotation are server reconstruction.",
                        "No carry ownership, cannon hit, charged impact, empowered stun or safe-platform occupancy producer is established here.",
                        "Final stand needs current-life native terminal corroboration; no holder or actor allocation counts as a terminal."])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", required=True, type=Path)
    parser.add_argument("--encounter", required=True, type=Path)
    parser.add_argument("--native-fields", required=True, type=Path)
    parser.add_argument("--tags", required=True, action="append", type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    result = export(load_json(args.source), load_json(args.encounter), load_json(args.native_fields), args.tags)
    result["inputs"] = {name: dict(sha256=digest(getattr(args, name)))
                       for name in ("source", "encounter", "native_fields")}
    with gzip.GzipFile(filename=str(args.output), mode="wb", mtime=0) as handle:
        handle.write((json.dumps(result, separators=(",", ":")) + "\n").encode())
    print(f"{len(result['controllers'])} controllers, {len(result['native_gate_schemas'])} gate schemas; no payloads exported")


if __name__ == "__main__":
    main()
