#!/usr/bin/env python3
"""Preserve native carry-episode selectors and the intrinsic pickup entry point.

This does not join the local pickup command to its C12 publisher, identify a
selected ground allocation, or authorize a pickup/throw/impact policy event.
"""

import argparse
import hashlib
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_strike_collectible_layout import native_type_index
from roi_strike_contract import pointer, read_json, rows, u32, write_json


INCIDENTS = ((717, 0x316C179F, 3), (1920, 0x7F697195, 3), (843, 0x3836BCB7, 0))


def catalogue(registry):
    records = list(rows(registry, 32, 0x808003D3, 32))
    names = [u32(registry, at) for at in records]
    if len(records) != 3902 or names != sorted(set(names)):
        raise ValueError("native incident catalogue extent/order changed")
    result = []
    for number, name, selector in INCIDENTS:
        at = records[number]
        words = list(struct.unpack_from("<8I", registry, at))
        if words[0] != name or words[6] != selector:
            raise ValueError("carry-episode incident identity/selector changed")
        result.append(dict(native_event=number, identifier=f"{name:08x}",
                           selector=selector, source_offset=at, words=words))
    return result


def carry_component(blob):
    definition, runtime = pointer(blob, 24), pointer(blob, 16)
    if (definition, u32(blob, definition - 4), u32(blob, runtime - 4)) != (
            1464, 0x80802580, 0x80802719):
        raise ValueError("actual common charge carry definition/runtime changed")
    return dict(tag="817ec384", definition="80802580", runtime="80802719",
                definition_view=definition, runtime_view=runtime)


def native_pickup(image):
    index = native_type_index(image.blob)
    runtime = index[0x80802719]
    if (runtime["guid"], runtime["parent"], runtime["size"]) != (
            "52c278fa", "80802bb9", 1328):
        raise ValueError("native carry runtime type changed")
    for at, target in ((0x19D3990, 0x2909460), (0x19B4060, 0x2909460),
                       (0x19AE0B0, 0x661130), (0x190AB08, 0x2651D20)):
        if image.relative.get(at) != target:
            raise ValueError("native carry/default player factory changed")
    if u32(image.read(0x19D3998, 4), 0) != 0x52C278FA or image.read(0x1939018, 8) != bytes(8):
        raise ValueError("native carry registration or selector3 override changed")
    methods = []
    for ordinal in range(39):
        at = 0x19ADFC0 + ordinal * 24
        name, flags = struct.unpack("<II", image.read(at + 16, 8))
        methods.append(dict(ordinal=ordinal, target=f"{image.relative.get(at, 0):08x}",
                            identifier=f"{name:08x}", flags=flags))
    if methods[10] != dict(ordinal=10, target="00661130", identifier="445966ad", flags=1):
        raise ValueError("native intrinsic accepted-use method changed")
    activation = image.function(0x661130)
    wanted = {(0x6611CE, "call", "0xbd6c90"), (0x661232, "call", "0x3b5d30"),
              (0x66124A, "mov", "byte ptr [rbp - 0x78], 0x26"),
              (0x661251, "mov", "dword ptr [rbp - 0x74], r15d"),
              (0x661270, "call", "0x353610")}
    actual = {(int(row["rva"], 16), row["operation"], row["operands"])
              for row in activation["instructions"]}
    if not wanted <= actual:
        raise ValueError("native intrinsic pickup command changed")
    initializer = image.function(0xBFBDCE)
    selected = [row for row in initializer["instructions"]
                if 0xBFBDCE <= int(row["rva"], 16) <= 0xBFBFD8]
    required = {(0xBFBDD5, "mov", "rdx, qword ptr [rdx]"),
                (0xBFBFB8, "mov", "edx, dword ptr [rdx]"),
                (0xBFBFC0, "lea", "rdx, [rip + 0xdb1ff9]"),
                (0xBFBFD8, "mov", "dword ptr [rip + 0x1ce5ad6], 0x27")}
    actual = {(int(row["rva"], 16), row["operation"], row["operands"]) for row in selected}
    if not required <= actual:
        raise ValueError("native carry method-table initializer changed")
    for row in selected:
        if (0xBFBDD5 < int(row["rva"], 16) < 0xBFBFB8 and
                row["operands"].split(",", 1)[0] in ("rdx", "edx", "dx", "dl", "dh")):
            raise ValueError("native carry class register was overwritten")
    return dict(type=runtime, registration="019d3990", got="019b4060", bss="02909460",
                method_table="019adfc0", methods=methods, accepted_use=activation,
                initializer={key: value for key, value in initializer.items() if key != "instructions"},
                selected_initializer=selected, local_command=38,
                default_player_factory="02651d20", selector3_override=None)


def reject(label, operation):
    try:
        operation()
    except ValueError as error:
        return dict(control=label, rejected=True, reason=str(error))
    raise ValueError(f"actual-source mutation was accepted: {label}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--named-player-contract", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--validation", type=Path)
    args = parser.parse_args()
    image, tags = Image(args.native_image), merged_tags(args.tags)

    def resource(tag, schema):
        value = tags.get(tag, schema)
        if value is None:
            raise ValueError(f"missing scoped carry source {tag:08x}")
        return value

    root = resource(0x80B1A000, 0x810620E2)
    if u32(root, 60) != 0x81656598:
        raise ValueError("installed incident catalogue root changed")
    registry = resource(0x81656598, 0x80800659)
    carry = resource(0x817EC384, 0x80800861)
    named = read_json(args.named_player_contract)
    if (named["build"], named["wire"]["selector"], named["wire"]["schema"],
            named["wire"]["bytes"], named["wire"]["bits"]) != (56578, 3, "80800854", 38, 303):
        raise ValueError("independent default player-payload source changed")
    result = dict(version=1, build=56578, image_sha256=image.sha256,
                  catalogue=catalogue(registry), carry_component=carry_component(carry),
                  native_pickup=native_pickup(image), sources=tags.sources,
                  player_wire=named["wire"],
                  player_wire_source_sha256=hashlib.sha256(args.named_player_contract.read_bytes()).hexdigest(),
                  established="Source selectors and current native intrinsic carry accepted-use entry point; original native C12 observations are retained separately.",
                  missing_producers=["Local command0x26 receiver through the native717 publisher.",
                      "Native held-weapon/R2 path through1920 and843; target-specific impact attribution.",
                      "Player payloads contain no selected ground-object allocation identity."],
                  limits="No new named-player allowlist, ownership assignment, charge consumption, hit permission, checkpoint or reward is authorized by this export.")
    write_json(args.output, result)
    if args.validation:
        controls = []
        for label, offset in (("pickup-name", 0x5A20), ("pickup-selector", 0x5A20 + 24)):
            changed = bytearray(registry)
            struct.pack_into("<I", changed, offset, u32(changed, offset) ^ 1)
            controls.append(reject(label, lambda value=changed: catalogue(value)))
        changed = bytearray(carry)
        struct.pack_into("<I", changed, pointer(changed, 16) - 4, 0x80802718)
        controls.append(reject("carry-runtime", lambda: carry_component(changed)))
        for label, slot in (("accepted-use-method", 0x19AE0B0), ("default-player-factory", 0x190AB08)):
            original = image.relative[slot]
            try:
                image.relative[slot] = original + 1
                controls.append(reject(label, lambda: native_pickup(image)))
            finally:
                image.relative[slot] = original
        write_json(args.validation, dict(version=1, build=56578, controls=controls,
                                         contract_sha256=hashlib.sha256(args.output.read_bytes()).hexdigest()))
    print(f"3 original incident selectors; intrinsic carry method; {len(result['missing_producers'])} explicit missing producer joins")


if __name__ == "__main__":
    main()
