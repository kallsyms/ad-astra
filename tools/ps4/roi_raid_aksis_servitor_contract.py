#!/usr/bin/env python3
"""Join Aksis Servitor destination monitors to their actual native volumes."""

import argparse
import hashlib
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_strike_contract import pointer, read_json, u32, write_json


REGISTRY = 0x3B251237


def export(args, mutations=None):
    image = Image(args.native_image)
    tags = merged_tags(args.tags)
    scene = read_json(args.source)
    controllers = {row["index"]: row for row in scene["controllers"] if row["key"] == f"{REGISTRY:08x}"}
    volumes = read_json(args.volumes)
    if volumes["native_image_sha256"] != image.sha256:
        raise ValueError("volume and native builds differ")
    volumes = {row["key"]: row for row in volumes["volumes"]}
    source_hashes = {}

    def geometry(row):
        return tuple(row[key] for key in ("minimum", "maximum", "transform", "vertices"))

    def config(index, family, map_bubble, schema, runtime, sense, authority):
        row = controllers[index]
        if (row["variant"], row["map_bubble"]) != (family, map_bubble):
            raise ValueError("native registry controller binding differs")
        tag = int(row["config_tag"], 16)
        blob = (mutations or {}).get(tag) or tags.get(tag, 0x80800861)
        root = pointer(blob, 24)
        if (u32(blob, root - 4), u32(blob, root + 16), *struct.unpack_from("<IIi", blob, root + 64),
                u32(blob, root + 84), u32(blob, root + 88)) != (
                schema, runtime, REGISTRY, index << 16 | family, map_bubble, sense, authority):
            raise ValueError("native monitor or filter definition differs")
        source_hashes[f"{tag:08x}"] = hashlib.sha256(blob).hexdigest()
        return dict(index=index, name=row["name"], config=f"{tag:08x}", definition_offset=root), blob

    def monitor(index, volume):
        row, blob = config(index, 27, 9, 0x80800733, 0x808007CC, 0x8080077E, 0x80800671)
        if struct.unpack_from("<II", blob, row["definition_offset"] + 104) != (REGISTRY, volume << 16 | 58):
            raise ValueError("native monitor fixed volume differs")
        source = volumes[f"{REGISTRY:08x}:58:{volume}"]
        if source["map_bubble"] != 9:
            raise ValueError("native destination volume belongs to a foreign map")
        return dict(row, volume=volume, **{key: source[key] for key in ("minimum", "maximum", "transform", "vertices")})

    def object_filter(index):
        row, _ = config(index, 33, -1, 0x8080069E, 0x8080071C, 0xFFFFFFFF, 0x80800750)
        return row

    destinations, cannons = [], []
    for lane in range(3):
        for direction in range(3):
            row = monitor(178 + lane * 6 + direction, 249 + lane * 13 + direction)
            row.update(lane=lane, direction=direction, filter=object_filter(181 + lane * 6 + direction))
            destinations.append(row)
        for element in range(3):
            row = monitor(160 + lane * 6 + element, (210, 223, 235)[lane])
            row.update(lane=lane, element=("arc", "solar", "void")[element], filter=object_filter(163 + lane * 6 + element))
            cannons.append(row)

    for direction in range(3):
        if any(geometry(row) != geometry(destinations[direction]) for row in destinations[direction::3]):
            raise ValueError("native destination prefab geometry differs between lanes")
    if any(geometry(row) != geometry(cannons[0]) for row in cannons[1:]):
        raise ValueError("cannon monitor volume differs between elements or lanes")

    filter_indices = {row["filter"]["index"] for row in destinations}
    for row in controllers.values():
        tag = int(row["config_tag"], 16)
        blob = (mutations or {}).get(tag) or tags.get(tag, 0x80800861)
        for index in filter_indices:
            reference = struct.pack("<II", REGISTRY, index << 16 | 33)
            offset = blob.find(reference)
            if (row["index"] == index and (offset != pointer(blob, 24) + 64 or blob.count(reference) != 1)) or (
                    row["index"] != index and offset >= 0):
                raise ValueError("destination filter has another explicit source consumer")

    if (image.relative[0x191A630], image.relative[0x1927960], u32(image.read(0x1927968, 4), 0)) != (
            0x269CA80, 0x269CA80, 0x1A36FA57):
        raise ValueError("native actor-filter class registration differs")
    functions = {f"{address:08x}": image.function(address) for address in (0x1258D0, 0x126240, 0x1BD450, 0x137C00)}
    instructions = {int(row["rva"], 16): (row["operation"], row["operands"])
                    for function in functions.values() for row in function["instructions"]}
    expected = {
        0x12594A: ("lea", "r8, [rip + 0x17f4cdf]"),
        0x125988: ("mov", "r14, qword ptr [r8]"),
        0x125A6A: ("lea", "r12, [rip + 0x7cf]"),
        0x125A88: ("mov", "edi, dword ptr [r14]"),
        0x125AAD: ("mov", "qword ptr [rcx + rsi + 0x10], r12"),
        0x126278: ("call", "0x109760"),
        0x1262D1: ("call", "0x1bd450"),
        0x1262F6: ("call", "0x137c00"),
        0x126330: ("test", "dl, dl"),
        0x126352: ("mov", "dword ptr [rbx + rdx*4 + 4], eax"),
        0x1BD450: ("mov", "eax, dword ptr [rdi + 0x218]"),
        0x137C00: ("mov", "eax, dword ptr [rdi + 0x3c]"),
    }
    for address, instruction in expected.items():
        if instructions.get(address) != instruction:
            raise ValueError(f"native actor-filter operation differs at {address:08x}: {instructions.get(address)}")
    native_monitor = read_json(args.monitor_proof)
    for address, row in native_monitor["functions"].items():
        if hashlib.sha256(image.read(int(address, 16), row["length"])).hexdigest() != row["sha256"]:
            raise ValueError("qualified F27 count/echo producer differs")

    return dict(version=1, build="56578.17.04.12.1251.evil", image_sha256=image.sha256,
                source_hashes=source_hashes, destinations=destinations, cannon_monitors=cannons,
                actor_filter=dict(schema="8080091d", guid="1a36fa57", registration="01927960",
                                  got="0191a630", callback="00126240", functions=functions),
                monitor_proof_sha256=hashlib.sha256(args.monitor_proof.read_bytes()).hexdigest(),
                limits=["Each F27 count is an aggregate within its fixed volume. An exact singleton F2 filter establishes an individual allocation only after current native publication and feedback.",
                        "Cannon monitor names and the common volume do not establish a carried cannon instance or element.",
                        "Source geometry and consumers establish no live arrival or wipe."])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--volumes", type=Path, required=True)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--monitor-proof", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--validation", type=Path)
    args = parser.parse_args()
    write_json(args.output, export(args))
    if args.validation:
        tags = merged_tags(args.tags)
        controls = []
        for name, tag, offset, replacement in (
                ("monitor-index", 0x8179E2D7, 68, 179 << 16 | 27),
                ("monitor-map", 0x8179E2D7, 72, 8),
                ("monitor-volume", 0x8179E2D7, 108, 250 << 16 | 58),
                ("cannon-volume", 0x8179E2CE, 108, 249 << 16 | 58),
                ("filter-index", 0x8179E286, 68, 182 << 16 | 33),
                ("filter-domain", 0x8179E286, 72, 9),
                ("other-filter-consumer", 0x8179E2D7, 112, (REGISTRY, 181 << 16 | 33))):
            blob = bytearray(tags.get(tag, 0x80800861))
            at = pointer(blob, 24) + offset
            if isinstance(replacement, tuple):
                struct.pack_into("<II", blob, at, *replacement)
            else:
                struct.pack_into("<I", blob, at, replacement)
            try:
                export(args, {tag: bytes(blob)})
            except ValueError as error:
                controls.append(dict(name=name, tag=f"{tag:08x}", offset=at, reason=str(error)))
            else:
                raise ValueError(f"mutated source was unexpectedly accepted: {name}")
        write_json(args.validation, dict(version=1, rejected=controls))


if __name__ == "__main__":
    main()
