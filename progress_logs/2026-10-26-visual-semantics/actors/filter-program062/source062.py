#!/usr/bin/env python3
"""Extract the bounded F33 ordered predicate-program consumer."""

import argparse
import hashlib
import json
from pathlib import Path
import struct


ELF_SHA256 = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
SPANS = [
    ("filter_receiver_reset_and_authority_copy", 0x215F18, 0x215F78),
    ("ordered_set_builder_iterator_and_membership", 0x215FC4, 0x2161C4),
    ("owned_player_membership_adapter", 0x2161C4, 0x21621C),
    ("registered_tag_dispatch_and_single_entity_set_operation", 0x286778, 0x2868D8),
    ("root80800750_descriptor_and_inline_codec", 0x1175274, 0x11752F4),
    ("counted_vector808042e0_inline_codec", 0x115D564, 0x115D5E4),
    ("tagged_array808043f9_descriptor_and_inline_codec", 0x115FE30, 0x115FEC0),
    ("receiver_schema_object_global", 0x18DEFFC, 0x18DF000),
]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    blob = args.elf.read_bytes()
    assert hashlib.sha256(blob).hexdigest() == ELF_SHA256
    phoff = struct.unpack_from(">Q", blob, 32)[0]
    phsize, phcount = struct.unpack_from(">HH", blob, 54)
    loads = []
    for index in range(phcount):
        entry = struct.unpack_from(">II6Q", blob, phoff + phsize * index)
        if entry[0] == 1:
            loads.append((entry[3], entry[2], entry[5]))

    def read(address, count):
        for base, offset, size in loads:
            if base <= address and address + count <= base + size:
                return blob[offset + address - base:offset + address - base + count]
        raise ValueError(f"unmapped file-backed range {address:08x}+{count}")

    spans = []
    for role, first, end in SPANS:
        raw = read(first, end - first)
        spans.append(dict(role=role, first=f"{first:08x}",
                          end_exclusive=f"{end:08x}", bytes=len(raw),
                          sha256=hashlib.sha256(raw).hexdigest(), raw_hex=raw.hex()))
    result = dict(status="canonical file-backed source only; no runtime execution",
                  elf_sha256=ELF_SHA256, spans=spans)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(f"{len(spans)} canonical PT_LOAD spans; {sum(s['bytes'] for s in spans)} bytes")


if __name__ == "__main__":
    main()
