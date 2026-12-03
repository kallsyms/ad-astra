#!/usr/bin/env python3
"""Check the native managed-object Source construction boundary.

This describes a creation branch. It does not invent an adoption API for
autonomous cannon/charge drops or change any managed-object publication.
"""

import argparse
from pathlib import Path

from orbis_ownership_contract import Image
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index
from roi_strike_contract import u32, write_json


def export(image_path):
    image = Image(image_path)
    return inspect(image)


def inspect(image):
    types = native_type_index(image.blob)
    definition, table, fields = native_fields_for_schema(image.blob, 0x808007D9, types)
    if fields[0]["offset"] != 12 or fields[0]["kind"] != 12:
        raise ValueError("native managed-object Source field changed")
    if (types[0x8080092E]["guid"] != "cf83f60b" or
            image.relative[0x1916EA8] != 0x123DB0 or
            u32(image.read(0x1916EB8, 4), 0) != 0x12D35EAD):
        raise ValueError("native managed-object class/getter changed")
    functions = {}
    checks = (
        (0x124E10, (
            (0x124F22, "call", "0x308fd0"),
            (0x124F44, "call", "0x100fd30"),
            (0x124F4C, "lea", "rbx, [r15 + 0xc]"),
            (0x124F53, "call", "0x1076c0"),
            (0x124F5C, "lea", "rsi, [r14 + 0x20]"),
            (0x124F63, "call", "0x109880"),
            (0x124F7F, "mov", "rdi, r14"),
            (0x124F8C, "call", "0x32e080"))),
        (0x32E080, (
            (0x32E091, "mov", "rbx, rdi"),
            (0x32E0E0, "mov", "rdi, rbx"),
            (0x32E0E3, "call", "0x32dbf0"),
            (0x32E0E8, "mov", "ebx, eax"),
            (0x32E12B, "mov", "r14d, ebx"),
            (0x32E12E, "mov", "eax, r14d"))),
        (0x32DBF0, (
            (0x32DC34, "call", "0x6e750"),
            (0x32DC39, "mov", "ebx, eax"),
            (0x32DD02, "vmovaps", "xmmword ptr [r13 + r12], xmm0"),
            (0x32DD40, "lea", "rsi, [r15 + 0x20]"),
            (0x32DDA1, "mov", "rax, qword ptr [r15 + 0x80]"),
            (0x32DDA8, "mov", "qword ptr [r13 + r12 + 0xa0], rax"))),
        (0x109880, ()),
    )
    for start, expected in checks:
        function = image.function(start)
        by_rva = {int(row["rva"], 16): row for row in function["instructions"]}
        for address, operation, operands in expected:
            actual = by_rva.get(address)
            if actual is None or (actual["operation"], actual["operands"]) != (operation, operands):
                raise ValueError(f"native managed-object creation changed at {address:08x}")
        functions[f"{start:08x}"] = function
    return dict(version=1, native_image_sha256=image.sha256,
        authority_type=types[0x808007D9], definition_rva=definition,
        field_table_rva=table, fields=fields, source_offset=12,
        construction_context_destination=32, context_instance_identity_offset=128,
        entity_instance_identity_offset=160, functions=functions,
        semantics=("Creation124e10 obtains the source placement construction context, applies "
                   "the optional authority Source reference to context+20 through109880, then "
                   "calls32e080/32dbf0. The latter allocates via6e750, initializes a fresh entity "
                   "record and copies context+80 to that record's+a0 instance identity."),
        limits=("This creation branch does not adopt an autonomous existing drop. Other "
                "managed-object placement/selection branches are not generalized here. "
                "The single authored relic prototype cannot be relabeled as every cannon "
                "or charge allocation on this proof, and no possession, throw or impact "
                "receipt is established."))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    write_json(args.output, export(args.native_image))


if __name__ == "__main__":
    main()
