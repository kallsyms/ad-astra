#!/usr/bin/env python3
"""Retain the exact PS4 Foundry beacon contact-action consumer boundary.

This is source evidence, not a synthetic pickup/report translator. Run with
uv run --with capstone python tools/ps4/roi_raid_contact_contract.py.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from capstone import Cs, CS_ARCH_X86, CS_MODE_64

from roi_raid_monitor_contract import IMAGE_SHA256, load_image
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index
from roi_strike_contract import Tags, pointer, u32


def export(image_path, tags_path):
    image = image_path.read_bytes()
    read, relocations = load_image(image_path)
    decoder = Cs(CS_ARCH_X86, CS_MODE_64)

    def instructions(start, length):
        return [dict(rva=f"{row.address:08x}", operation=row.mnemonic, operands=row.op_str)
                for row in decoder.disasm(read(start, length), start)]

    # Exact reflected event-runtime class, then the ordinary action-kind
    # registration. The latter copies eleven qwords into one indexed row.
    index = native_type_index(image)
    runtime = index[0x8080079A]
    if runtime["guid"] != "2e2607d9" or relocations[0x1928820] != 0x26AC5C0 or u32(read(0x1928828, 4), 0) != int(runtime["guid"], 16):
        raise ValueError("event-runtime class GUID registration changed")
    method_rows = []
    for row in range(13):
        at = 0x1919E30 + row * 24
        name, signature = struct.unpack("<II", read(at + 16, 8))
        method_rows.append(dict(table_rva=f"{at:08x}", name_hash=f"{name:08x}",
                                signature=signature, function_rva=f"{relocations[at]:08x}"))
    spans = [(0x3576B2, 14), (0x357861, 27), (0x515FE2, 59),
             (0x2FB9C0, 25), (0x2F6885, 71), (0x517AB0, 174),
             (0x518840, 138), (0x5186B4, 35), (0x518EF0, 34)]
    code = {f"{start:08x}": dict(length=length,
            sha256=hashlib.sha256(read(start, length)).hexdigest(), instructions=instructions(start, length))
            for start, length in spans}
    wanted = {
        0x516010: ("mov", "edi, 0x1a"),
        0x516018: ("call", "0x2fb9c0"),
        0x2FB9C2: ("imul", "rax, rax, 0x58"),
        0x2FB9D5: ("rep movsq", "qword ptr [rdi], qword ptr [rsi]"),
        0x517B11: ("call", "0x5184c0"),
        0x5188BC: ("cmp", "qword ptr [r10 + 0x1c0], 0"),
        0x5188C4: ("jle", "0x518ef0"),
        0x5186D2: ("call", "0x518840"),
        0x518F11: ("ret", ""),
    }
    actual = {int(row["rva"], 16): (row["operation"], row["operands"])
              for span in code.values() for row in span["instructions"]}
    if any(actual.get(at) != value for at, value in wanted.items()):
        raise ValueError("contact registration, update or empty-payload guard changed")

    tags = Tags(tags_path)
    event = tags.get(0x8179EEE7, 0x80800861)
    root = pointer(event, 24)
    action = 0x1200
    if u32(event, root - 4) != 0x80800610 or u32(event, action - 4) != 0x808028A6 or event[action + 28] != 26:
        raise ValueError("installed beacon contact action changed")
    if struct.unpack_from("<Qq", event, action + 0x1C0) != (0, 0):
        raise ValueError("beacon action no longer has an empty target-payload list")
    descriptor, table, fields = native_fields_for_schema(image, 0x808028A6, index)
    if not any(row["offset"] == 0x1C8 and row["kind"] == 3 for row in fields):
        raise ValueError("contact target-payload pointer lacks native field metadata")
    siblings = {}
    for tag in (0x8179EEE4, 0x8179EEE6, 0x8179EEE8):
        component = tags.get(tag, 0x80800861)
        component_root = pointer(component, 24)
        definition, instance = u32(component, component_root - 4), u32(component, component_root + 16)
        siblings[f"{tag:08x}"] = dict(root=component_root, definition=f"{definition:08x}",
            runtime=f"{instance:08x}", definition_type=index[definition], runtime_type=index[instance])
    return dict(version=2, build="56578.17.04.12.1251.evil", executable_sha256=IMAGE_SHA256,
        address_space="ELF virtual offsets; no emulator load base added",
        event_runtime=runtime, event_runtime_class_registry_rva="01928820", event_method_rows=method_rows,
        event_registration_class_load_rva="003576b2", event_registration_row_rva="00357861",
        action_registration=dict(kind=26, row_stride=88, table_rva="02688220",
            register_function_rva="002fb9c0", start_rva="005168a0", update_rva="00517ab0",
            teardown_rva="00517b60", due_contact_processor_rva="005184c0", target_payload_dispatch_rva="00518840"),
        installed_action=dict(component="8179eee7", root=root, action_offset=action,
            schema="808028a6", native_descriptor_offset=descriptor, native_field_table_offset=table,
            native_size=index[0x808028A6]["size"], target_payload_count_offset=0x1C0,
            target_payload_pointer_offset=0x1C8, target_payload_count=0,
            context_resource=f"{u32(event, action + 0x238):08x}"),
        sibling_components=siblings, code=code, source_hashes=tags.sources,
        limit="The installed contact action has no target payloads. Its actual consumer bypasses target payload dispatch for that empty list. This does not establish a personal voltage pickup report, an attached voltage effect, a deposit, or a generic C12 contact receipt.",
        empty_branch="The empty-list branch reaches only the stack-canary epilogue and returns at00518f11; it has no unconditional personal-report callback after the payload loop.",
        remaining="Qualify the personal beacon-contact observation and its event/expression rearm/consumption path, including the retained sibling components. Native F27 station counts cannot substitute for that producer.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--image", type=Path, required=True)
    parser.add_argument("--tags", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    args.output.write_text(json.dumps(export(args.image, args.tags), indent=2) + "\n")


if __name__ == "__main__":
    main()
