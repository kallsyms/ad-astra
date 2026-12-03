#!/usr/bin/env python3
"""Verify the installed Aksis cannon release and SIVA pickup gate."""

import argparse
import hashlib
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_raid_carry_incident_contract import reject
from roi_strike_collectible_layout import native_type_index
from roi_strike_contract import pointer, rows, u32, write_json


def effect_lifetime(blob, identifier, duration):
    root = pointer(blob, 24)
    if (root != 600 or u32(blob, root - 4) != 0x80802698 or
            u32(blob, root + 0x28C) != identifier or u32(blob, root + 0x2B0) != 0x808027B5):
        raise ValueError("effect definition, identifier or lifetime interface changed")
    code = bytes(blob[at] for at in rows(blob, root + 0x318, 0x80800009, 1))
    values = [struct.unpack_from("<4f", blob, at) for at in rows(blob, root + 0x328, 0x80800090, 16)]
    if code != bytes.fromhex("34003e00") or values != [(duration,) * 4]:
        raise ValueError("effect lost its constant lifetime expression")
    return dict(view=root, schema="80802698", identifier=f"{identifier:08x}",
                lifetime_expression=code.hex(), constants=values[0])


def pickup_criteria(blob):
    root = pointer(blob, 24)
    runtime = pointer(blob, 16)
    if (root, u32(blob, root - 4), u32(blob, runtime - 4)) != (1464, 0x80802580, 0x80802719):
        raise ValueError("SIVA carry definition or runtime changed")
    group_mode = blob[root + 0x138]
    criteria = []
    for entry in rows(blob, root + 0x140, 0x808003AE, 16):
        target = pointer(blob, entry + 8)
        if target is None or u32(blob, target - 4) != 0x8080233A:
            raise ValueError("SIVA pickup predicate type changed")
        criteria.append((u32(blob, entry), u32(blob, target)))
    if group_mode != 0 or criteria != [(1, 0xB2CBC023), (1, 0x4D0EA064)]:
        raise ValueError("SIVA pickup predicate mode, polarity or identifier changed")
    return dict(definition_view=root, group_offset=0x130, array_offset=0x140, group_mode=group_mode,
                predicates=[dict(operation=operation, identifier=f"{identifier:08x}")
                            for operation, identifier in criteria])


def native_witnesses(image):
    native_types = native_type_index(image.blob)
    if native_types[0x80802719]["parent"] != "80802bb9":
        raise ValueError("carry no longer inherits the interactable eligibility method")
    method_name = 0xB19FF145
    carry_methods = [u32(image.read(0x19ADFC0 + ordinal * 24 + 16, 4), 0) for ordinal in range(39)]
    if (image.relative[0x199BFB8] != 0x3C5550 or u32(image.read(0x199BFC8, 4), 0) != method_name or
            method_name in carry_methods or image.relative[0x1936B38] != 0x1040260):
        raise ValueError("native eligibility method or predicate dispatcher changed")
    if (image.relative[0x19E00E0], image.relative[0x19B2F30], u32(image.read(0x19E00E8, 4), 0)) != (
            0x28F9080, 0x28F9080, 0xD400B9F2):
        raise ValueError("native attached-identifier predicate registration changed")
    expected = {
        0x6615D0: {
            0x6619F9: ("lea", "rsi, [rdx + rax + 0x4b0]"),
            0x661A0D: ("mov", "r13d, dword ptr [rsi]"),
            0x661B6B: ("call", "0x325cb0"),
            0x661B93: ("mov", "edi, eax"),
            0x661B95: ("mov", "esi, r13d"),
            0x661B98: ("mov", "edx, eax"),
            0x661B9A: ("call", "0x32ea00"),
        },
        0x6B4140: {
            0x6B4B7D: ("xor", "edx, edx"),
            0x6B4B94: ("call", "0xbf06d0"),
        },
        0xBF06D0: {
            0xBF0719: ("movzx", "edx, dl"),
            0xBF071C: ("call", "r14"),
        },
        0x3C5550: {
            0x3C570E: ("test", "al, 0x10"),
            0x3C5710: ("jne", "0x3c572e"),
            0x3C5712: ("lea", "rdi, [r13 + r14 + 0x130]"),
            0x3C571A: ("mov", "edx, dword ptr [r15 + 0x2c]"),
            0x3C571E: ("mov", "esi, r12d"),
            0x3C5721: ("call", "0x117770"),
            0x3C5728: ("je", "0x3c57e6"),
        },
        0x117770: {
            0x11780E: ("call", "qword ptr [rax + 8]"),
            0x117815: ("cmp", "cl, 1"),
            0x11781A: ("xor", "al, 1"),
            0x117839: ("mov", "bl, byte ptr [rdx + 8]"),
            0x11783E: ("or", "dl, al"),
            0x117840: ("je", "0x117858"),
        },
        0x1040260: {0x104026B: ("call", "0x3f2330")},
        0x3F2330: {0x3F24CA: ("call", "0x353f60")},
    }
    witnesses = {}
    for start, instructions in expected.items():
        function = image.function(start)
        decoded = {int(row["rva"], 16): (row["operation"], row["operands"])
                   for row in function["instructions"]}
        if any(decoded.get(address) != instruction for address, instruction in instructions.items()):
            raise ValueError(f"native cannon release or pickup instruction changed at {start:08x}")
        witnesses[function["start"]] = dict(sha256=function["sha256"], instructions={
            f"{address:08x}": instruction for address, instruction in instructions.items()})
    return witnesses


def export(image, tags):
    sources = {}

    def resource(tag, schema):
        blob = tags.get(tag, schema)
        if blob is None:
            raise ValueError(f"missing lockout dependency {tag:08x}")
        sources[f"{tag:08x}"] = dict(schema=f"{schema:08x}", sha256=hashlib.sha256(blob).hexdigest())
        return blob

    def entity_owns(entity, component):
        blob = resource(entity, 0x80800734)
        components = [u32(blob, at) for at in rows(blob, 32, 0x80800715, 12)]
        if components.count(component) != 1:
            raise ValueError(f"release dependency changed for entity {entity:08x}")

    for tag in (0x8179E5E0, 0x8179E5E2, 0x8179E5E4):
        blob = resource(tag, 0x80800861)
        root = pointer(blob, 24)
        if u32(blob, root - 4) != 0x80802580 or u32(blob, root + 0x4B0) != 0x8179E804:
            raise ValueError("elemental cannon lost its authored release entity")
    entity_owns(0x8179E804, 0x8179E8CA)
    release_component = resource(0x8179E8CA, 0x80800861)
    root = pointer(release_component, 24)
    if u32(release_component, root - 4) != 0x808028B6 or u32(release_component, root + 0x68) != 0x8179EA72:
        raise ValueError("cannon release component lost its authored pattern")
    pattern = resource(0x8179EA72, 0x80800576)
    entry, = rows(pattern, 8, 0x808007D2, 16)
    action = pointer(pattern, entry + 8)
    if (u32(pattern, action - 4), u32(pattern, action), u32(pattern, action + 8)) != (
            0x80802388, 0x20, 0x817A9BB0):
        raise ValueError("cannon release pattern lost its effect attachment")
    entity_owns(0x817A9BB0, 0x817A9BB2)
    entity_owns(0x817EC390, 0x817EC398)
    entity_owns(0x817EC390, 0x817EC399)
    entity_owns(0x817A9BA7, 0x817A9BA8)
    effects = {f"{tag:08x}": effect_lifetime(resource(tag, 0x80800861), identifier, duration)
               for tag, identifier, duration in ((0x817A9BB2, 0x4D0EA064, 30.0),
                                                 (0x817EC398, 0x4D0EA064, -1.0),
                                                 (0x817EC399, 0x244E6500, -1.0),
                                                 (0x817A9BA8, 0xB2CBC023, -1.0))}
    criteria = pickup_criteria(resource(0x817EC384, 0x80800861))
    return dict(build=56578, image_sha256=image.sha256, sources=sources,
                release_attachment_offset=action, pickup_criteria=criteria,
                effects=effects, native=native_witnesses(image))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--validation", type=Path)
    args = parser.parse_args()
    image, tags = Image(args.native_image), merged_tags(args.tags)
    write_json(args.output, export(image, tags))
    if args.validation:
        controls = []
        effect = tags.get(0x817A9BB2, 0x80800861)
        root = pointer(effect, 24)
        constant, = rows(effect, root + 0x328, 0x80800090, 16)
        changed = bytearray(effect)
        struct.pack_into("<4f", changed, constant, *([29.0] * 4))
        controls.append(reject("changed release duration", lambda: effect_lifetime(changed, 0x4D0EA064, 30.0)))
        carry = tags.get(0x817EC384, 0x80800861)
        root = pointer(carry, 24)
        first, second = rows(carry, root + 0x140, 0x808003AE, 16)
        for label, offset, value in (("aggregation mode", root + 0x138, 1), ("predicate polarity", first, 0),
                                     ("predicate identifier", pointer(carry, second + 8), 0x244E6500)):
            changed = bytearray(carry)
            struct.pack_into("<I", changed, offset, value)
            controls.append(reject(label, lambda: pickup_criteria(changed)))
        image.relative[0x199BFB8] = 0x3C5551
        controls.append(reject("changed inherited eligibility", lambda: native_witnesses(image)))
        write_json(args.validation, controls)


if __name__ == "__main__":
    main()
