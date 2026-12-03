#!/usr/bin/env python3
"""Export scoped build-56578 F58 geometry after complete typed layout joins.

This is a read-only source decoder. Authored bounds/vertices are not supported
player floor, live occupancy, a safe teleport or an enabled interaction.
"""

import argparse
import hashlib
import json
import math
from pathlib import Path
import struct
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from package_native_types import load as legacy_type_index
from roi_raid_aksis_input_contract import merged_tags
from roi_strike_collectible_layout import legacy_fields, native_fields_for_schema, native_type_index
from roi_strike_contract import pointer, read_json, rows, u32, write_json


def joined_layouts(native_image, legacy_image):
    image = native_image.read_bytes()
    native_types = native_type_index(image)
    legacy_types = legacy_type_index(legacy_image)
    layouts = {}
    for tag in (0x8080067A, 0x8080082A, 0x80800937):
        old_type = legacy_types[f"{tag:08x}"]
        old_descriptor, old = legacy_fields(legacy_image, int(old_type["descriptor_address"], 16), int(old_type["guid"], 16))
        descriptor, table, native = native_fields_for_schema(image, tag, native_types)
        if [(field["kind"], field["extra"]) for field in old] != [(field["kind"], field["extra"]) for field in native]:
            raise ValueError(f"complete volume layout changed for {tag:08x}")
        layouts[f"{tag:08x}"] = dict(legacy=old, native=native,
            legacy_descriptor=old_descriptor, native_descriptor=descriptor, native_field_table=table,
            legacy_guid=old_type["guid"], native_guid=native_types[tag]["guid"],
            legacy_size=old_type["size"], native_size=native_types[tag]["size"], same_complete_typed_order=True)
    return layouts, hashlib.sha256(image).hexdigest()


def joined_offset(layouts, tag, old_offset):
    layout = layouts[f"{tag:08x}"]
    indices = [field["index"] for field in layout["legacy"] if field["offset"] == old_offset]
    if len(indices) != 1:
        raise ValueError(f"source offset {old_offset:x} has no unique typed join")
    return layout["native"][indices[0]]["offset"]


def native_offsets(layouts):
    # Scalar transforms/bounds are fixed float blocks immediately before
    # independently joined typed fields, not transplanted absolute offsets.
    # The old decoder locates the final32 bytes before the placement tag and
    # the two aligned float4 bounds before the vertex-array header.
    tag_field = joined_offset(layouts, 0x8080082A, 80)
    vertex_pointer = joined_offset(layouts, 0x8080082A, 196)
    vertex_header = vertex_pointer - 8
    result = dict(volume_stride=layouts["8080082a"]["native_size"],
        volume_array=joined_offset(layouts, 0x8080067A, 44) - 8,
        name=joined_offset(layouts, 0x8080082A, 0),
        registry=joined_offset(layouts, 0x8080082A, 8),
        quaternion=tag_field - 32, position=tag_field - 16, scale=tag_field - 4,
        minimum=vertex_header - 32, maximum=vertex_header - 16, vertices=vertex_header)
    result["packed"] = result["registry"] + 4
    result["map_bubble"] = result["packed"] + 4
    if result != dict(volume_stride=288, volume_array=64, name=0, registry=12,
        quaternion=64, position=80, scale=92, minimum=176, maximum=192, vertices=208, packed=16, map_bubble=20):
        raise ValueError("qualified volume block boundaries differ")
    return result


def floats(blob, at, count):
    if at < 0 or at + count * 4 > len(blob):
        raise ValueError("volume float block exceeds source")
    value = list(struct.unpack_from(f"<{count}f", blob, at))
    if not all(math.isfinite(part) for part in value):
        raise ValueError("volume contains nonfinite geometry")
    return value


def decode_volume(blob, at, offsets):
    registry = u32(blob, at + offsets["registry"])
    packed = u32(blob, at + offsets["packed"])
    if packed & 0xFFFF != 58:
        raise ValueError("volume key is not an ordinary family58 reference")
    start = pointer(blob, at + offsets["name"])
    end = blob.find(b"\0", start, min(start + 4096, len(blob))) if start is not None else -1
    if end < 0:
        raise ValueError("volume name is absent or unterminated")
    name = blob[start:end].decode("ascii")
    low, high = floats(blob, at + offsets["minimum"], 3), floats(blob, at + offsets["maximum"], 3)
    vertices = [floats(blob, row, 3) for row in rows(blob, at + offsets["vertices"], 0x80800094, 16)]
    rotation = floats(blob, at + offsets["quaternion"], 4)
    position, scale = floats(blob, at + offsets["position"], 3), floats(blob, at + offsets["scale"], 1)[0]
    if any(a > b for a, b in zip(low, high)) or abs(sum(value * value for value in rotation) - 1) > 0.0001 or scale <= 0:
        raise ValueError("volume has inverted bounds or an invalid transform")
    if any(any(value < low[axis] - 0.001 or value > high[axis] + 0.001 for axis, value in enumerate(vertex)) for vertex in vertices):
        raise ValueError("volume vertices disagree with its authored bounds")
    return dict(key=f"{registry:08x}:58:{packed >> 16}", name=name, record_offset=at,
        map_bubble=struct.unpack_from("<i", blob, at + offsets["map_bubble"])[0], minimum=low, maximum=high,
        vertices=vertices, transform=dict(quaternion=rotation, position=position, scale=scale))


def export(args):
    source = read_json(args.source)
    declared = {f"{slot['key']}:58:{slot['index']}": slot["name"] for obj in source["objects"] for slot in obj["slots"] if slot["variant"] == 58}
    requested = set(args.sensor)
    if not requested or not requested <= declared.keys():
        raise ValueError("provide exact F58 sensors declared in the native source")
    layouts, image_hash = joined_layouts(args.native_image, args.legacy_elf)
    offsets = native_offsets(layouts)
    tags = merged_tags(args.tags)
    selected, hashes = {}, {}
    for tag, (path, kind) in tags.paths.items():
        if kind != 0x80800861:
            continue
        # Inspect the header/root before reading a potentially large config.
        with path.open("rb") as handle:
            head = handle.read(32)
            if len(head) != 32:
                continue
            root = 24 + struct.unpack_from("<q", head, 24)[0]
            if root < 4 or root + 20 > path.stat().st_size:
                continue
            handle.seek(root - 4)
            typed = handle.read(24)
        if u32(typed, 0) != 0x8080067A or u32(typed, 20) != 0x80800937:
            continue
        blob = tags.get(tag, kind)
        for at in rows(blob, root + offsets["volume_array"], 0x8080082A, offsets["volume_stride"]):
            registry, packed = struct.unpack_from("<II", blob, at + offsets["registry"])
            key = f"{registry:08x}:{packed & 255}:{packed >> 16}"
            if key not in requested:
                continue
            row = decode_volume(blob, at, offsets)
            row.update(config=f"{tag:08x}", definition_offset=root, declared_name=declared[key])
            if row["name"] != declared[key] or key in selected:
                raise ValueError("volume identity/name is ambiguous or differs from its declared slot")
            selected[key] = row
            hashes[f"{tag:08x}"] = hashlib.sha256(blob).hexdigest()
    if set(selected) != requested:
        raise ValueError("missing native volume definitions: " + ", ".join(sorted(requested - selected.keys())))
    return dict(version=1, build="56578.17.04.12.1251.evil", source_sha256=hashlib.sha256(args.source.read_bytes()).hexdigest(),
        native_image_sha256=image_hash, legacy_image_sha256=hashlib.sha256(args.legacy_elf.read_bytes()).hexdigest(),
        offsets=offsets, layouts=layouts, source_hashes=hashes, volumes=[selected[key] for key in sorted(selected)],
        interpretation="Typed layout joins and native name/identity, finite unit-transform and vertex/bounds invariants qualify the source geometry. Scalar blocks are anchored relative to joined typed fields.",
        limits="Authored geometry only. No supported floor, live occupancy, activation, private-player ownership or safe teleport is established. Continuous personal occupancy requires its actual current native producer.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", required=True, type=Path)
    parser.add_argument("--native-image", required=True, type=Path)
    parser.add_argument("--legacy-elf", required=True, type=Path)
    parser.add_argument("--tags", required=True, action="append", type=Path)
    parser.add_argument("--sensor", required=True, action="append")
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    result = export(args)
    write_json(args.output, result)
    print(f"{len(result['volumes'])} scoped native volumes; no floor or occupancy inferred")


if __name__ == "__main__":
    main()
