#!/usr/bin/env python3
"""Qualify native personal pillar queries through exact F28/F58 source.

This joins authored pillar references, the native volume-filter callback and
the actual player-monitor count/echo producer. It does not observe occupancy,
qualify player footing or establish a completed density survival.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_strike_collectible_layout import native_type_index
from roi_strike_contract import pointer, read_json, rows, u32, write_json


REGISTRY = 0x3B251237
PILLARS = (211, 220, 229, 238)


def export(args):
    image = Image(args.native_image)
    types = native_type_index(image.blob)
    tags = merged_tags(args.tags)
    sources = {}

    def config(tag, family, index, authority):
        blob = tags.get(tag, 0x80800861)
        if blob is None:
            raise ValueError("missing native pillar source config")
        root = pointer(blob, 24)
        if root is None:
            raise ValueError("native pillar config lacks a definition")
        registry, packed, map_bubble = struct.unpack_from("<IIi", blob, root + 64)
        if (registry, packed & 255, packed >> 16, map_bubble, u32(blob, root + 88)) != (
                REGISTRY, family, index, 9, authority):
            raise ValueError("native pillar controller binding changed")
        sources[f"{tag:08x}"] = dict(size=len(blob), sha256=hashlib.sha256(blob).hexdigest())
        return blob, root

    pillars = []
    for index, (tag, volume) in enumerate(zip(range(0x8179E2CA, 0x8179E2CE), PILLARS)):
        blob, root = config(tag, 29, 156 + index, 0x80800463)
        refs = list(rows(blob, root + 104, 0x808004B1, 8))
        if len(refs) != 1 or struct.unpack_from("<II", blob, refs[0]) != (REGISTRY, volume << 16 | 58):
            raise ValueError("authored balcony trigger lost its exact volume")
        pillars.append(dict(pillar=index, trigger=f"3b251237:29:{156 + index}",
                            config=f"{tag:08x}", volume=f"3b251237:58:{volume}"))
    blob, root = config(0x8179E2E0, 28, 196, 0x808006EB)
    if u32(blob, root + 16) != 0x808006D5 or u32(blob, root + 84) != 0x808005C3 or struct.unpack_from(
            "<II", blob, root + 104) != (REGISTRY, 279 << 16 | 58):
        raise ValueError("native pm_charge monitor binding changed")

    scene = read_json(args.source)
    objects = [row for row in scene["objects"] if row["key"] == "3b251237"]
    if len(objects) != 1:
        raise ValueError("native Aksis registry is absent or ambiguous")
    controller_tags = sorted({int(binding["config_tag"], 16)
                              for placement in objects[0]["placements"]
                              for binding in placement["bindings"]})
    filter_references = {163: [], 200: []}
    for tag in controller_tags:
        blob = tags.get(tag, 0x80800861)
        if blob is None:
            raise ValueError("native Aksis controller closure is incomplete")
        sources[f"{tag:08x}"] = dict(size=len(blob), sha256=hashlib.sha256(blob).hexdigest())
        for index, found in filter_references.items():
            needle = struct.pack("<II", REGISTRY, index << 16 | 33)
            start = 0
            while (offset := blob.find(needle, start)) >= 0:
                found.append(dict(config=f"{tag:08x}", offset=offset))
                start = offset + 1
    if filter_references != {163: [dict(config="8179e27d", offset=1016)],
                             200: [dict(config="8179e28f", offset=1016)]}:
        raise ValueError("native Aksis explicit filter references changed")

    geometry = read_json(args.volumes)
    volumes = {row["key"]: row for row in geometry["volumes"]}
    broad = volumes["3b251237:58:279"]

    def identity(row):
        return row["transform"] == dict(quaternion=[0.0, 0.0, 0.0, 1.0],
                                         position=[0.0, 0.0, 0.0], scale=1.0)

    def inside_polygon(point, polygon):
        cross = [(end[0] - start[0]) * (point[1] - start[1]) -
                 (end[1] - start[1]) * (point[0] - start[0])
                 for start, end in zip(polygon, polygon[1:] + polygon[:1])]
        return all(value >= -0.001 for value in cross) or all(value <= 0.001 for value in cross)

    if not identity(broad) or len(broad["vertices"]) != 4:
        raise ValueError("native broad monitor volume transform or polygon changed")
    for pillar in pillars:
        row = volumes[pillar["volume"]]
        if (not identity(row) or len(row["vertices"]) != 4 or
                row["minimum"][2] < broad["minimum"][2] or row["maximum"][2] > broad["maximum"][2] or
                any(not inside_polygon(vertex, broad["vertices"]) for vertex in row["vertices"])):
            raise ValueError("native broad monitor does not contain a complete authored pillar")

    registrations = {}
    for schema, registry, got, target in (
            (0x8080046E, 0x192EB10, 0x191A638, 0x269CAA0),
            (0x808006D5, 0x192E480, 0x191A7A0, 0x269D620)):
        if (image.relative[registry] != target or image.relative[got] != target or
                u32(image.read(registry + 8, 4), 0) != int(types[schema]["guid"], 16)):
            raise ValueError("native pillar consumer registration changed")
        registrations[f"{schema:08x}"] = dict(type=types[schema], registry=f"{registry:08x}",
            got=f"{got:08x}", target=f"{target:08x}")
    methods = []
    for index, address in enumerate((0x1298A0, 0x116AD0, 0x129F00, 0x129A00, 0x116AD0)):
        at = 0x1917AC0 + index * 24
        if image.relative[at] != address:
            raise ValueError("native player-monitor method table changed")
        name, signature = struct.unpack("<II", image.read(at + 16, 8))
        methods.append(dict(table=f"{at:08x}", function=f"{address:08x}",
                            name_hash=f"{name:08x}", signature=signature))

    code = {}
    for start, size in ((0x1258D0, 0x270), (0x126390, 0x270), (0x12F550, 0xE0),
                        (0x35624E, 0x210), (0x129A00, 0x500), (0x129F00, 0x80),
                        (0x12A800, 0x470), (0x12AC70, 0x1C0)):
        body = image.read(start, size)
        code[f"{start:08x}"] = dict(length=size, sha256=hashlib.sha256(body).hexdigest(),
            instructions=[dict(rva=f"{row.address:08x}", operation=row.mnemonic, operands=row.op_str)
                          for row in image.decoder.disasm(body, start)])
    actual = {int(row["rva"], 16): (row["operation"], row["operands"])
              for block in code.values() for row in block["instructions"]}
    expected = {
        0x125AB2: ("mov", "ecx, dword ptr [r11]"),
        0x125AD0: ("mov", "qword ptr [rsi + rdi + 0x10], r9"),
        0x12646D: ("call", "0x12f550"),
        0x126475: ("movzx", "ecx, byte ptr [r12 + 0x11]"),
        0x12647F: ("mov", "dword ptr [r14 + rbx*4 + 4], 0xffffffff"),
        0x129DD1: ("and", "r13d, eax"),
        0x129DD4: ("setne", "byte ptr [r15 + 0x1b8]"),
        0x129E3F: ("mov", "dword ptr [r15 + 0x1bc], ecx"),
        0x129E46: ("mov", "eax, dword ptr [r15 + 0x1b4]"),
        0x129E4D: ("mov", "dword ptr [r15 + 0x1c0], eax"),
    }
    if any(actual.get(at) != value for at, value in expected.items()):
        raise ValueError("native volume-filter or monitor count/echo consumer changed")
    descriptor_bytes = args.network_fields.read_bytes()
    descriptions = {row["tag"]: row for row in json.loads(descriptor_bytes)}
    schemas, todo = {}, [0x8080046E, 0x808005F2, 0x808006EB, 0x808005C3]
    while todo:
        tag = todo.pop()
        if f"{tag:08x}" in schemas:
            continue
        row = descriptions[tag]
        if any(not field["present"] for field in row["fields"]):
            raise ValueError("native personal query has an absent wire field")
        schemas[f"{tag:08x}"] = row
        todo.extend(field["child_tag"] for field in row["fields"] if field["kind"] & 255 == 1)
    return dict(version=1, native_image_sha256=image.sha256, sources=sources, pillars=pillars,
        monitor=dict(controller="3b251237:28:196", name="pm_charge", config="8179e2e0",
                     runtime="808006d5", source_volume="3b251237:58:279",
                     any_offset=0x1B8, all_offset=0x1B9, count_offset=0x1BC,
                     authority_identifier_offset=0x1B4, sense_identifier_offset=0x1C0),
        geometry=geometry, geometry_sha256=hashlib.sha256(args.volumes.read_bytes()).hexdigest(),
        broad_monitor_contains_complete_pillars=True, registrations=registrations, methods=methods,
        query_filter_lease=dict(controller="3b251237:33:163", config="8179e27d",
            covered_registry="3b251237", covered_controller_configs=len(controller_tags),
            explicit_filter_references={str(key): value for key, value in filter_references.items()},
            source_sha256=hashlib.sha256(args.source.read_bytes()).hexdigest(),
            limits="The complete registry controller closure has only each filter's own declaration as an explicit packed reference. Original script control is not recovered. Runtime publication must still refuse any current holder targeting borrowed filter163 and preserve the source's own prior authority. Filter200 remains dedicated to gameplay."),
        volume_filter=dict(callback="00126390", operation_offset=0x10, inside_offset=0x11,
            reference_offset=0x14, membership_consumer="0012f550",
            meaning="Exclude removes current candidates whose cached volume membership equals Inside; Exclude/Inside=false retains only insiders."),
        code=code, native_schemas=schemas, network_fields_sha256=hashlib.sha256(descriptor_bytes).hexdigest(),
        limits="Source/query contract only. No native occupancy or supported footing is observed. A genuine personal report still needs exact current source F12, whole filter/monitor write, fresh echoed challenge and committed current-life count0/1; entry alone cannot grant later survival.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", required=True, type=Path)
    parser.add_argument("--tags", required=True, action="append", type=Path)
    parser.add_argument("--source", required=True, type=Path)
    parser.add_argument("--volumes", required=True, type=Path)
    parser.add_argument("--network-fields", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    write_json(args.output, export(args))


if __name__ == "__main__":
    main()
