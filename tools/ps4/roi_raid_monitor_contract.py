#!/usr/bin/env python3
"""Retain the direct build56578 monitor method table and report producer.

Uses the ELF's SCE relative relocations and actual x86 instructions. The
method-interface fingerprint and source field contract identify the producer;
the package class to dynamic runtime type-ID join remains explicitly bounded.
Run with: uv run --with capstone python tools/ps4/roi_raid_monitor_contract.py.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from capstone import Cs, CS_ARCH_X86, CS_MODE_64

from roi_strike_contract import Tags, pointer, u32


IMAGE_SHA256 = "8f0009a268f5ebd13ae38bac0dd752a95df737574af720e01ac97570d535b660"
METHOD_TABLE = 0x1917DE0


def load_image(path):
    image = path.read_bytes()
    if hashlib.sha256(image).hexdigest() != IMAGE_SHA256:
        raise ValueError("unsupported monitor executable")
    phoff = struct.unpack_from("<Q", image, 32)[0]
    stride, count = struct.unpack_from("<HH", image, 54)
    headers = [struct.unpack_from("<IIQQQQQQ", image, phoff + index * stride)
               for index in range(count)]
    loads = [(address, size, offset) for kind, _, offset, address, _, size, _, _ in headers if kind == 1]
    dynamic = [(offset, size) for kind, _, offset, _, _, size, _, _ in headers if kind == 2]
    dynlib = [offset for kind, _, offset, _, _, _, _, _ in headers if kind == 0x61000000]
    if len(dynamic) != 1 or len(dynlib) != 1:
        raise ValueError("missing unique SCE dynamic tables")
    start, size = dynamic[0]
    tags = dict(struct.unpack_from("<QQ", image, at) for at in range(start, start + size, 16))
    if tags[0x61000033] != 24:
        raise ValueError("unsupported SCE relocation stride")
    start, size = dynlib[0] + tags[0x6100002F], tags[0x61000031]
    relocations = {}
    for at in range(start, start + size, 24):
        target, info, addend = struct.unpack_from("<QQq", image, at)
        if info & 0xFFFFFFFF == 8:
            relocations[target] = addend

    def read(address, length):
        matches = [image[offset + address - base:offset + address - base + length]
                   for base, size, offset in loads if base <= address and address + length <= base + size]
        if len(matches) != 1:
            raise ValueError("code/data span lacks a unique image mapping")
        return matches[0]

    return read, relocations


def export(image_path, tags_path):
    read, relocations = load_image(image_path)
    decoder = Cs(CS_ARCH_X86, CS_MODE_64)

    def instructions(address, size):
        return [dict(rva=f"{row.address:08x}", operation=row.mnemonic, operands=row.op_str)
                for row in decoder.disasm(read(address, size), address)]

    methods = []
    for index, (name, address, signature) in enumerate((
            (0x67774671, 0x127B40, 2), (0x4D7DDECB, 0x127C90, 2),
            (0x12D35EAD, 0x127D00, 1), (0x3088896A, 0x116AD0, 0x10000))):
        row = METHOD_TABLE + 24 * index
        actual_name, actual_signature = struct.unpack_from("<II", read(row, 24), 16)
        if (actual_name, actual_signature, relocations[row]) != (name, signature, address):
            raise ValueError("native monitor method registration changed")
        methods.append(dict(table_rva=f"{row:08x}", name_hash=f"{name:08x}",
                            signature_word=signature, function_rva=f"{address:08x}"))
    handles = {}
    for name, slot, expected in (("authority_schema_handle", 0x191A7F8, 0x269D920),
                                 ("sense_schema_handle", 0x191A800, 0x269D940),
                                 ("runtime_type_handle", 0x191A808, 0x269D980)):
        if relocations[slot] != expected:
            raise ValueError("monitor runtime handle relocation changed")
        handles[name] = dict(got_rva=f"{slot:08x}", target_rva=f"{expected:08x}")
    initializer = instructions(0x356562, 0x2A)
    spans = [(0x127B40, 0x141), (0x127C90, 0x63), (0x127D00, 0x5D3)]
    functions = {f"{address:08x}": dict(length=size,
                 sha256=hashlib.sha256(read(address, size)).hexdigest(), instructions=instructions(address, size))
                 for address, size in spans}
    selected = {
        0x127D8F: ("mov", "eax, dword ptr [r15 + r13 + 0x68]"),
        0x127D9A: ("mov", "eax, dword ptr [r15 + r13 + 0x6c]"),
        0x127DBC: ("lea", "rbx, [r12 + 0x1ac]"),
        0x127E6F: ("cmp", "eax, 4"),
        0x127E78: ("cmp", "eax, 0x3a"),
        0x1280F1: ("cmp", "eax, 0x37"),
        0x128038: ("mov", "dword ptr [r12 + 0x1b8], 0"),
        0x1280C7: ("call", "0x126a20"),
        0x1280D0: ("inc", "dword ptr [r12 + 0x1b8]"),
        0x128201: ("inc", "dword ptr [r12 + 0x1b8]"),
        0x12829C: ("mov", "eax, dword ptr [r12 + 0x1b4]"),
        0x1282A4: ("mov", "dword ptr [r12 + 0x1bc], eax"),
    }
    actual = {int(row["rva"], 16): (row["operation"], row["operands"])
              for row in functions["00127d00"]["instructions"]}
    if any(actual.get(address) != expected for address, expected in selected.items()):
        raise ValueError("native count/identifier producer instructions changed")
    # Enumerate concrete handlers of this same reflected method interface.
    # Stop at each handler's first return; do not borrow a neighbouring
    # function's instructions to manufacture a matching consumer signature.
    data_base = 0x18D8000
    data = read(data_base, 0x149530)
    candidates, matches, cursor = set(), [], 0
    while (cursor := data.find(struct.pack("<I", 0x12D35EAD), cursor)) >= 0:
        slot = data_base + cursor - 16
        cursor += 4
        if slot in relocations:
            candidates.add(relocations[slot])
    for address in sorted(candidates):
        body = []
        for instruction in decoder.disasm(read(address, 0x2000), address):
            body.append((instruction.mnemonic, instruction.op_str))
            if instruction.mnemonic == "ret":
                break
        wanted = {("cmp", "eax, 4"), ("cmp", "eax, 0x3a"), ("cmp", "eax, 0x37"),
                  ("inc", "dword ptr [r12 + 0x1b8]")}
        if wanted.issubset(set(body)):
            matches.append(address)
    if matches != [0x127D00]:
        raise ValueError("count/echo getter fingerprint is no longer unique")
    tags = Tags(tags_path)
    monitors = []
    for index, tag in enumerate((0x8179EE79, 0x8179EE7A, 0x8179EE7B)):
        blob = tags.get(tag, 0x80800861)
        root = pointer(blob, 24)
        registry, packed, map_bubble = struct.unpack_from("<IIi", blob, root + 64)
        sense, authority = struct.unpack_from("<II", blob, root + 84)
        target_registry, target_packed = struct.unpack_from("<II", blob, root + 104)
        if (u32(blob, root + 16), registry, packed & 255, packed >> 16, map_bubble, sense, authority) != (
                0x808007CC, 0x9248431D, 27, 89 + index, 21, 0x8080077E, 0x80800671):
            raise ValueError("installed Foundry monitor source binding changed")
        if (target_registry, target_packed & 255, target_packed >> 16) != (0x9248431D, 58, 124 + index):
            raise ValueError("installed monitor target reference changed")
        monitors.append(dict(config=f"{tag:08x}", root=root,
                             controller=f"{registry:08x}:27:{packed >> 16}",
                             component_class="808007cc", authority_schema="80800671", sense_schema="8080077e",
                             target=f"{target_registry:08x}:58:{target_packed >> 16}"))
    return dict(version=1, build="56578.17.04.12.1251.evil", executable_sha256=IMAGE_SHA256,
                address_space="ELF virtual offsets; no emulator load base added",
                methods=methods, runtime_handles=handles, registry_initializer=initializer,
                examined_getter_count=len(candidates), getter_fingerprint_matches=[f"{value:08x}" for value in matches],
                functions=functions, installed_monitors=monitors, source_hashes=tags.sources,
                authority=dict(filter_offset=0x1AC, identifier_offset=0x1B4, size=12),
                report=dict(count_offset=0x1B8, identifier_offset=0x1BC, size=8),
                evidence_limit="The method-interface table, unique count/echo body and exact source operand shape identify this consumer. The numeric dynamic runtime type-ID to package class808007cc mapping was not independently resolved; no inherited PS3 GUID is used as that proof.",
                remaining="The report carries count and echoed identifier only. It supplies no player identity, voltage stack, consumed deposit or spawned charge acknowledgement.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--image", type=Path, required=True)
    parser.add_argument("--tags", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    args.output.write_text(json.dumps(export(args.image, args.tags), indent=2) + "\n")


if __name__ == "__main__":
    main()
