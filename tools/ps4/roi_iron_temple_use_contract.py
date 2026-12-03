#!/usr/bin/env python3
"""Qualify native56578 Temple ordinary Use incidents without changing source.

Run with Capstone and private installed extracts. Reuses the independently
qualified selector3 wire/factory contract, while proving this component's own
executor and saved method argument. Output contains no raw package payloads.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_campaign_sources import raw_tag
from roi_strike_collectible_layout import native_type_index
from roi_strike_contract import pointer, read_json, rows, u32


TORCHES = (
    (9, 0x81813548, 0xBC3294BF, 2884, 0x8181351D),
    (10, 0x8181354A, 0xBC3294BC, 2882, 0x8181351E),
    (11, 0x8181354C, 0xBC3294BD, 2883, 0x8181351F),
)
SPANS = {
    0x3C6B10: ((0x3C6B9D, 0x3C6BF1),),
    0x72050: ((0x72050, 0x720AB),),
    0x71F60: ((0x71F60, 0x71FDC),),
    0x3C6C10: ((0x3C6CAA, 0x3C6D25),),
    0x3C60C0: ((0x3C6103, 0x3C612B), (0x3C620C, 0x3C6280)),
    0x256230: ((0x256230, 0x256252),),
    0x24F4C0: ((0x24F560, 0x24F5D4),),
    0x1C0910: ((0x1C0910, 0x1C0915),),
    0x256270: ((0x256270, 0x256295),),
    0x24BC80: ((0x24BCA7, 0x24BCF4),),
    0x258DA0: ((0x258F2E, 0x258F5D),),
    0x1015560: ((0x1015560, 0x101556D),),
    0xBF5670: ((0xBF81A4, 0xBF81AE), (0xBF838E, 0xBF83B8)),
    0x123DB0: ((0x123E25, 0x123E33),),
}


def require(functions, address, operation, operands):
    if not any(int(row["rva"], 16) == address and
               (row["operation"], row["operands"]) == (operation, operands)
               for function in functions.values() for row in function["instructions"]):
        raise ValueError(f"native Use instruction changed at {address:08x}")


def native_use(image, runtime=None):
    if runtime is None:
        runtime = native_type_index(image.blob)[0x808028DB]
    if runtime["guid"] != "bdf4c86a":
        raise ValueError("native Temple runtime GUID changed")
    relocations = (
        (0x19DDF00, 0x28F5940), (0x19B2A98, 0x28F5940),
        (0x19A3150, 0x3C6B10), (0x191AFF0, 0x26AB140),
        (0x190AB08, 0x2651D20), (0x190B678, 0x1015560),
        (0x190BBD0, 0x1C0910), (0x190BBD8, 0x256270),
        (0x190BBE0, 0x2562A0), (0x190BBE8, 0x2562D0),
    )
    for slot, target in relocations:
        if image.relative.get(slot) != target:
            raise ValueError(f"native Use registration changed at {slot:08x}")
    if (u32(image.read(0x19DDF08, 4), 0) != 0xBDF4C86A or
            struct.unpack("<II", image.read(0x19A3160, 8)) != (0x445966AD, 1) or
            image.read(0x1939018, 8) != bytes(8)):
        raise ValueError("native Use method or selector3 factory changed")

    complete = {address: image.function(address) for address in SPANS}
    # The accepted method's incoming ESI reaches the versioned-reference
    # constructor unchanged. The component's own object handle is not substituted.
    for row in complete[0x3C6B10]["instructions"]:
        if int(row["rva"], 16) >= 0x3C6BBC:
            break
        destination = row["operands"].split(",", 1)[0]
        if destination in ("rsi", "esi", "si", "sil"):
            raise ValueError("Use method no longer preserves incoming player argument")
    checks = (
        (0x3C6BBC, "call", "0x72050"),
        (0x3C6BD1, "mov", "qword ptr [r14 + 0x304], rdx"),
        (0x3C6BEC, "call", "0x3c6c10"),
        (0x71FCC, "cmp", "ecx, dword ptr [rdi]"),
        (0x3C6CAA, "mov", "eax, dword ptr [r12 + r13 + 0x2dc]"),
        (0x3C6CCF, "call", "0x71f60"),
        (0x3C6CDB, "mov", "edx, eax"),
        (0x3C6CDD, "call", "0x3c60c0"),
        (0x3C6112, "call", "0x24eef0"),
        (0x3C620C, "lea", "rcx, [rip + 0x1554ddd]"),
        (0x3C621A, "cmp", "r14d, -1"),
        (0x3C6240, "mov", "esi, r14d"),
        (0x3C6243, "call", "0x256230"),
        (0x3C6254, "call", "0x24edd0"),
        (0x3C6263, "call", "0x24f4c0"),
        (0x3C6278, "mov", "dword ptr [rbp - 0xe0], eax"),
        (0x3C627E, "jmp", "0x3c62e8"),
        (0x256230, "mov", "dword ptr [rdi + 0x10], esi"),
        (0x256239, "lea", "rax, [rip + 0x2433340]"),
        (0x256248, "mov", "rax, qword ptr [rsi + rax + 0x18]"),
        (0x25624D, "mov", "qword ptr [rdi + 8], rax"),
        (0x1C0910, "lea", "rax, [rdi + 8]"),
        (0x24F566, "call", "qword ptr [rax]"),
        (0x24F568, "mov", "rax, qword ptr [rax]"),
        (0x24F56B, "mov", "qword ptr [r12], rax"),
        (0x24BCEF, "call", "0x258da0"),
        (0x258F47, "call", "0x24af30"),
        (0x258F5A, "call", "qword ptr [rcx + 8]"),
        (0x1015560, "lea", "rax, [rip + 0x905a89]"),
        (0xBF81A4, "lea", "rcx, [rip + 0xdba8ed]"),
        (0xBF8396, "lea", "rcx, [rip + 0xdaad83]"),
        (0xBF83AE, "mov", "dword ptr [rip + 0x1ce7528], 9"),
        (0x123E25, "cmp", "byte ptr [rdx + rsi + 0xa4], 0"),
        (0x123E2D, "je", "0x124230"),
    )
    for address, operation, operands in checks:
        require(complete, address, operation, operands)
    # Both branches of the same executor converge at this ordinary dispatcher.
    dispatch = image.function(0x3C60C0)
    require({0: dispatch}, 0x3C62ED, "call", "0x24bc80")
    selected = {}
    for address, spans in SPANS.items():
        function = complete[address]
        selected[f"{address:08x}"] = {
            key: function[key] for key in ("start", "end", "sha256")}
        selected[f"{address:08x}"]["instructions"] = [
            row for row in function["instructions"]
            if any(low <= int(row["rva"], 16) < high for low, high in spans)]
    selected["003c60c0"]["instructions"].extend(
        row for row in dispatch["instructions"] if 0x3C62E8 <= int(row["rva"], 16) < 0x3C62F4)
    return dict(runtime=runtime, registration="019ddf00", guid_slot="019ddf08",
                method_table="019a3120", use_method_slot="019a3150",
                use_identifier="445966ad", use_flags=1,
                saved_argument_offset="304", player_table="02689580",
                player_adaptor_vtable="0190bbd0", functions=selected)


def installed(directory, mutations=None):
    mutations = mutations or {}
    sources = {}

    def resource(tag):
        _, blob = raw_tag(directory, tag)
        sources[f"{tag:08x}"] = dict(size=len(blob), sha256=hashlib.sha256(blob).hexdigest())
        return mutations.get(tag, blob)

    registry = resource(0x81656598)
    records = list(rows(registry, 32, 0x808003D3, 32))
    identifiers = [u32(registry, at) for at in records]
    if len(records) != 3902 or identifiers != sorted(set(identifiers)):
        raise ValueError("installed incident catalogue extent/order changed")
    result = []
    for slot, tag, identifier, event, f4 in TORCHES:
        blob, disabled = resource(tag), resource(f4)
        root, runtime = pointer(blob, 24), pointer(blob, 16)
        if (root, runtime, u32(blob, root - 4), u32(blob, runtime - 4)) != (
                920, 128, 0x8080298A, 0x808028DB):
            raise ValueError("Temple ordinary interaction source changed")
        if u32(blob, root + 0x2DC) != identifier or blob[root + 0x2D8] != 0:
            raise ValueError("Temple ordinary Use message/mode changed")
        at = records[event]
        if (u32(registry, at), u32(registry, at + 24)) != (identifier, 3):
            raise ValueError("Temple Use incident identity/selector changed")
        f4root = pointer(disabled, 24)
        if (f4root, u32(disabled, f4root - 4), disabled[f4root + 0xA4]) != (
                1048, 0x808007DD, 0):
            raise ValueError("Temple immutable disabled F4 source changed")
        result.append(dict(slot=slot, interaction_tag=f"{tag:08x}", definition_root=root,
                           accepted_message_offset=root + 0x2DC,
                           identifier=f"{identifier:08x}", native_event=event,
                           catalogue_offset=at, selector=3, activation_mode=0,
                           excluded_f4=dict(tag=f"{f4:08x}", root=f4root,
                                            gate_offset=f4root + 0xA4, gate=0)))
    return dict(sources=sources, torches=result)


def player_wire(path):
    contract = read_json(path)
    wire = contract["wire"]
    if (contract["build"], wire["selector"], wire["schema"], wire["bits"],
            wire["bytes"], wire["padding_bits"]) != (56578, 3, "80800854", 303, 38, 1):
        raise ValueError("independent selector3 wire contract changed")
    expected = ((0, 1, 0x8080056F), (24, 1, 0x80800D28))
    if tuple((field["offset"], field["kind"], field["child_tag"])
             for field in wire["schemas"]["80800854"]["fields"]) != expected:
        raise ValueError("independent header/player schema changed")
    return dict(source="progress_logs/ps4-port/roi-raid-named-incident-source-v2.json.gz",
                source_sha256=hashlib.sha256(path.read_bytes()).hexdigest(), contract=wire)


def rejected(label, operation):
    try:
        operation()
    except ValueError as error:
        return dict(control=label, rejected=True, reason=str(error))
    raise ValueError(f"source mutation accepted: {label}")


def validation(image, directory, source):
    controls = []
    for torch in source["torches"]:
        tag = int(torch["interaction_tag"], 16)
        _, blob = raw_tag(directory, tag)
        changed = bytearray(blob)
        struct.pack_into("<I", changed, torch["accepted_message_offset"], 0x811C9DC5)
        controls.append(rejected(f"use-name-{tag:08x}",
                                 lambda: installed(directory, {tag: changed})))
    _, blob = raw_tag(directory, 0x81656598)
    changed = bytearray(blob)
    struct.pack_into("<I", changed, source["torches"][0]["catalogue_offset"] + 24, 0)
    controls.append(rejected("wrong-payload-selector",
                             lambda: installed(directory, {0x81656598: changed})))
    _, blob = raw_tag(directory, 0x81813548)
    changed = bytearray(blob)
    struct.pack_into("<I", changed, pointer(changed, 16) - 4, 0x808028DA)
    controls.append(rejected("wrong-interaction-runtime",
                             lambda: installed(directory, {0x81813548: changed})))
    _, blob = raw_tag(directory, 0x8181351D)
    changed = bytearray(blob)
    changed[pointer(changed, 24) + 0xA4] = 1
    controls.append(rejected("enabled-excluded-f4",
                             lambda: installed(directory, {0x8181351D: changed})))
    for label, slot in (("wrong-use-executor", 0x19A3150),
                        ("wrong-player-factory", 0x190AB08)):
        original = image.relative[slot]
        try:
            image.relative[slot] = original + 1
            controls.append(rejected(label, lambda: native_use(image)))
        finally:
            image.relative[slot] = original
    # Alter only an in-memory source image, never the installed image file.
    # Retain the already qualified type metadata so its whole-image hash guard
    # does not mask the independent executor instruction check being tested.
    runtime = native_type_index(image.blob)[0x808028DB]
    original = image.blob
    changed = bytearray(original)
    address = 0x3C6263
    offset = next(offset + address - base for base, size, offset in image.loads
                  if base <= address < base + size)
    changed[offset + 1] ^= 1
    try:
        image.blob = bytes(changed)
        controls.append(rejected("wrong-player-builder-call", lambda: native_use(image, runtime)))
    finally:
        image.blob = original
    return controls


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--tags", type=Path, required=True)
    parser.add_argument("--named-player-contract", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--validate", action="store_true")
    args = parser.parse_args()
    image = Image(args.native_image)
    source = installed(args.tags)
    result = dict(version=1, build=56578, image_sha256=image.sha256, **source,
                  native_use=native_use(image), player_wire=player_wire(args.named_player_contract),
                  established=("Each ordinary Use method saves its incoming native handle as a "
                      "versioned reference. The executor validates that saved reference, builds "
                      "selector3 player data from that handle and dispatches the installed +2dc "
                      "message through the ordinary incident manager. It does not derive the "
                      "payload character from a C12 reporter or from the component owner."),
                  excluded_f4=("All three authored F4 definitions have immutable +a4=0. "
                      "GetSense00123db0 exits on that zero before producing F4 feedback. "
                      "The ordinary Use incident is a separate producer; no F4 patch is needed."),
                  limits=("The native method receives its player handle as ESI; this bounded "
                      "audit does not reconstruct every upstream dynamic caller of Use. "
                      "Payload80800854 has header/player only, no device, map or position. "
                      "Quest ownership, admitted activity and current character must be checked "
                      "separately. This source export alone is not a gameplay receipt."))
    if args.validate:
        result["validation"] = validation(image, args.tags, source)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(),
                          torches=len(result["torches"]), rejected_mutations=len(result.get("validation", [])))))


if __name__ == "__main__":
    main()
