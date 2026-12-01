#!/usr/bin/env python3
"""Preserve Siege Engine carry/rig entities and qualified component metadata.

The map names only the hard-mode parts as explicit F4 placements. This source
export does not turn those placements into ordinary-mode pickups, invent an
owner/deadline, or supply a repair/socket completion report.
"""

import argparse
import hashlib
import json
from pathlib import Path

from roi_strike_collectible_layout import legacy_fields, native_fields
from roi_strike_contract import Tags, pointer, read_json, rows, u32, write_json
from roi_raid_foundry_contract import endpoint


ENTITIES = (0x8179F62F, 0x8179F655, 0x8179F657, 0x8179F659, 0x8179F61D)
LAYOUTS = {
    "80802be9": (0x3710E814, 0x011089F8),
    "80800610": (0xF0CAF4C6, 0x011523A0),
    "80802818": (0x0FBE1C48, 0x010F9EE0),
}


def export(source, tags):
    result = dict(version=1, registry="89ee93a7", map_bubble=23,
                  scope="Source-only Siege rig, hard parts and dissolve holder; ordinary pickup/socket producer unresolved.",
                  controllers=[], entities={}, components={})
    for controller in source["controllers"]:
        if controller.get("key") == "89ee93a7" and (
                controller["variant"] == 4 and controller["index"] in (0, 34, 35, 36) or
                "carry_object" in controller["name"] or "repair_time" in controller["name"]):
            result["controllers"].append(controller)
    for tag in ENTITIES:
        blob = tags.get(tag, 0x80800734)
        if blob is None:
            continue
        components = [u32(blob, at) for at in rows(blob, 32, 0x80800715, 12)]
        bindings = [dict(input=endpoint(blob, at), output=endpoint(blob, at + 40),
                         output_index=u32(blob, at + 80)) for at in rows(blob, 48, 0x8080054E, 88)]
        result["entities"][f"{tag:08x}"] = dict(components=[f"{c:08x}" for c in components], bindings=bindings)
        for component in components:
            key = f"{component:08x}"
            if key in result["components"]:
                continue
            data = tags.get(component, 0x80800861)
            if data is None:
                continue
            root, runtime = pointer(data, 24), pointer(data, 16)
            row = dict(definition=f"{u32(data, root - 4):08x}", root=root,
                       runtime_schema=f"{u32(data, runtime - 4):08x}", runtime_offset=runtime)
            if row["definition"] == "80802be9":
                # Exact complete typed metadata join below qualifies these
                # offsets; no gameplay meaning is assigned to their values.
                row["unnamed_hash_64"] = f"{u32(data, root + 100):08x}"
                row["unnamed_hash_68"] = f"{u32(data, root + 104):08x}"
            result["components"][key] = row
    result["source_hashes"] = tags.sources
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--tags", action="append", type=Path, required=True)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--legacy-elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    tags = Tags(args.tags[0])
    for directory in args.tags[1:]:
        for tag, entry in Tags(directory).paths.items():
            if tag in tags.paths:
                old, kind = tags.paths[tag]
                if kind != entry[1] or old.read_bytes() != entry[0].read_bytes():
                    raise ValueError("conflicting installed tag revisions")
            else:
                tags.paths[tag] = entry
    result = export(read_json(args.source), tags)
    image = args.native_image.read_bytes()
    result["native_image_sha256"] = hashlib.sha256(image).hexdigest()
    with args.legacy_elf.open("rb") as handle:
        result["legacy_image_sha256"] = hashlib.file_digest(handle, "sha256").hexdigest()
    result["layouts"] = {}
    for schema, (guid, va) in LAYOUTS.items():
        native_descriptor, table, native = native_fields(image, guid)
        legacy_descriptor, legacy = legacy_fields(args.legacy_elf, va, guid)
        same = [(f["kind"], f["extra"]) for f in native] == [(f["kind"], f["extra"]) for f in legacy]
        if not same:
            raise ValueError("Siege component typed field order changed")
        result["layouts"][schema] = dict(guid=f"{guid:08x}", same_typed_field_order=same,
                                         native_descriptor=native_descriptor, native_field_table=table,
                                         legacy_descriptor=legacy_descriptor, native=native, legacy=legacy)
    result["unqualified_layouts"] = {
        "80802580": "Legacy carry definition GUIDfae72798 absent from native image; old table includes unsupported kind11 metadata.",
        "80802089": "Legacy carry-effect definition GUID absent from native image.",
    }
    if tags.missing:
        raise ValueError("Siege source component dependencies missing")
    write_json(args.output, result)
    print(f"{len(result['entities'])} entities, {len(result['components'])} components; no gameplay producer inferred")


if __name__ == "__main__":
    main()
