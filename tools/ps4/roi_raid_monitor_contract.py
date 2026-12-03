#!/usr/bin/env python3
"""Retain the direct build56578 monitor method table and report producer.

Uses the ELF's type index, GUID class registry, SCE relative relocations and
actual x86 instructions to join the installed class to its report producer.
Run with: uv run --with capstone python tools/ps4/roi_raid_monitor_contract.py.
"""

import argparse
import hashlib
import json
from pathlib import Path
import re
import struct

from capstone import Cs, CS_ARCH_X86, CS_MODE_64

from roi_strike_contract import Tags, pointer, u32
from roi_strike_collectible_layout import native_type_index


IMAGE_SHA256 = "8f0009a268f5ebd13ae38bac0dd752a95df737574af720e01ac97570d535b660"
METHOD_TABLE = 0x1917DE0
NETWORK_SHA256 = "50c1bc63f03c627e555c54d88559fe3e5bf644f5ad0eabe7b62949ee3c53372d"


def network_schemas(path):
    source = path.read_bytes()
    if hashlib.sha256(source).hexdigest() != NETWORK_SHA256:
        raise ValueError("unsupported native network descriptor source")
    rows = {row["tag"]: row for row in json.loads(source)}
    schemas, todo = {}, [0x80800671, 0x8080077E]
    while todo:
        tag = todo.pop()
        if f"{tag:08x}" in schemas:
            continue
        row = rows[tag]
        if not all(field["present"] for field in row["fields"]):
            raise ValueError("incomplete monitor network descriptor")
        schemas[f"{tag:08x}"] = row
        todo.extend(field["child_tag"] for field in row["fields"] if field["kind"] & 255 == 1)
    return dict(source_sha256=NETWORK_SHA256, schemas=schemas)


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
    image = image_path.read_bytes()
    decoder = Cs(CS_ARCH_X86, CS_MODE_64)

    # The native type index stores bank and ordinal in separate little-endian
    # shorts. Its GUID can change between builds even when a source tag stays.
    index = native_type_index(image)
    types = {}
    for schema in (0x80800733, 0x808007CC):
        row = index[schema]
        types[f"{schema:08x}"] = dict(index_file_offset=f"{row['index_offset']:08x}",
            descriptor_file_offset=f"{row['descriptor_offset']:08x}", guid=row["guid"],
            size=row["size"], parent=row["parent"])
    runtime_guid = int(types["808007cc"]["guid"], 16)
    guid_registry = [slot for slot, target in relocations.items() if target == 0x269D980
                     and slot < 0x1A21530 and struct.unpack_from("<I", read(slot, 16), 8)[0] == runtime_guid]
    if len(guid_registry) != 1:
        raise ValueError("monitor type GUID lacks a unique runtime class registration")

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
    # The initializer interleaves several class loads and method rows. Retain
    # the complete straight-line RBX lifetime rather than associating a table
    # with the next GOT load, which belongs to another class.
    class_load = instructions(0x356378, 0x1EA)
    if [(row["operation"], row["operands"]) for row in class_load[:2]] != [
            ("lea", "rax, [rip + 0x15c4489]"), ("mov", "rbx, qword ptr [rax]")]:
        raise ValueError("monitor class load changed")
    if any(row["operation"].startswith("j") or row["operation"] == "call" or
           re.match(r"(?:rbx|ebx|bx|bl|bh)(?:,|$)", row["operands"]) for row in class_load[2:]):
        raise ValueError("monitor class register no longer survives to its method row")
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
                class_load_to_registration=class_load,
                native_types=types, class_guid_registry_rva=f"{guid_registry[0]:08x}",
                class_guid_registry_target_rva="0269d980",
                examined_getter_count=len(candidates), getter_fingerprint_matches=[f"{value:08x}" for value in matches],
                functions=functions, installed_monitors=monitors, source_hashes=tags.sources,
                authority=dict(filter_offset=0x1AC, identifier_offset=0x1B4, size=12),
                report=dict(count_offset=0x1B8, identifier_offset=0x1BC, size=8),
                evidence_limit="The installed class ordinal joins its native GUID, class registry handle and reflected method table. No inherited PS3 GUID or emulator observation supplies this proof.",
                remaining="The report carries count and echoed identifier only. It supplies no player identity, voltage stack, consumed deposit or spawned charge acknowledgement.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--image", type=Path, required=True)
    parser.add_argument("--tags", type=Path, required=True)
    parser.add_argument("--network-descriptors", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = export(args.image, args.tags)
    result["network"] = network_schemas(args.network_descriptors)
    args.output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
