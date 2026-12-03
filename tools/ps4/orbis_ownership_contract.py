#!/usr/bin/env python3
"""Inspect build 56578 ownership calls without modifying the executable.

Uses SCE import/relative relocations and ELF unwind function boundaries. RVA
arguments are native ELF virtual offsets, without an emulator load base.
Requires capstone; bulk disassembly should remain in the ignored lab directory.
"""

import argparse
import bisect
import gzip
import hashlib
import json
from pathlib import Path
import struct

from capstone import Cs, CS_ARCH_X86, CS_MODE_64


IMAGE_HASHES = {
    "8f0009a268f5ebd13ae38bac0dd752a95df737574af720e01ac97570d535b660",
    "672f03411c0503dfbcda804cbb9fb27cdd9a8d73a8bcb71bf0c4f688073b0833",
}
LIBC_SHA256 = "c464526471be636de799780112d7f2f91e57164e75a8d53d1117d480d6203937"
IMPORTS = {
    "xnd8BJzAxmk": "sceAppContentGetAddcontInfoList",
    "XTWR0UXvcgs": "sceAppContentGetEntitlementKey",
    "m47juOmH0VE": "sceAppContentGetAddcontInfo",
    "R9lA82OraNs": "sceAppContentInitialize",
    "VANhIWcqYak": "sceAppContentAddcontMount",
    "3rHWaV-1KC4": "sceAppContentAddcontUnmount",
    "1G3lF1Gg1k8": "sceKernelOpen",
    "Cg4srZ6TKbU": "sceKernelRead",
}


class Image:
    def __init__(self, path, expected_hashes=IMAGE_HASHES):
        self.blob = path.read_bytes()
        self.sha256 = hashlib.sha256(self.blob).hexdigest()
        if self.sha256 not in expected_hashes:
            raise ValueError("unsupported 56578 executable")
        phoff = struct.unpack_from("<Q", self.blob, 32)[0]
        stride, count = struct.unpack_from("<HH", self.blob, 54)
        self.headers = [struct.unpack_from("<IIQQQQQQ", self.blob, phoff + i * stride)
                        for i in range(count)]
        self.loads = [(address, size, offset) for kind, _, offset, address, _, size, _, _
                      in self.headers if kind == 1]
        dynamic = [(offset, size) for kind, _, offset, _, _, size, _, _ in self.headers if kind == 2]
        dynlibs = [offset for kind, _, offset, _, _, _, _, _ in self.headers if kind == 0x61000000]
        if len(dynamic) != 1 or len(dynlibs) != 1:
            raise ValueError("missing unique SCE dynamic tables")
        start, size = dynamic[0]
        tags = dict(struct.unpack_from("<QQ", self.blob, at) for at in range(start, start + size, 16))
        dynlib = dynlibs[0]
        self.relative = {}
        start, size = dynlib + tags[0x6100002F], tags[0x61000031]
        for at in range(start, start + size, 24):
            target, info, addend = struct.unpack_from("<QQq", self.blob, at)
            if info & 0xFFFFFFFF == 8:
                self.relative[target] = addend
        strings = dynlib + tags[0x61000035]
        self.symbols = []
        self.symbol_details = []
        start, size = dynlib + tags[0x61000039], tags[0x6100003F]
        for at in range(start, start + size, 24):
            name, info, other, section, value, size = struct.unpack_from("<IBBHQQ", self.blob, at)
            name += strings
            symbol = self.blob[name:self.blob.index(0, name)].decode("ascii")
            self.symbols.append(symbol)
            self.symbol_details.append(dict(name=symbol, value=value, size=size))
        self.imports = []
        start, size = dynlib + tags[0x61000029], tags[0x6100002D]
        for at in range(start, start + size, 24):
            target, info, _ = struct.unpack_from("<QQq", self.blob, at)
            symbol = self.symbols[info >> 32]
            nid = symbol.split("#", 1)[0]
            if nid in IMPORTS:
                self.imports.append(dict(name=IMPORTS[nid], symbol=symbol, got=target))
        eh = [address for kind, _, _, address, _, _, _, _ in self.headers if kind == 0x6474E550]
        if len(eh) != 1:
            raise ValueError("missing unique unwind index")
        base = eh[0]
        header = self.read(base, 12)
        if header[:4] != bytes([1, 0x1B, 3, 0x3B]):
            raise ValueError("unsupported unwind index encoding")
        count = struct.unpack_from("<I", header, 8)[0]
        table = self.read(base + 12, 8 * count)
        self.starts = sorted({base + struct.unpack_from("<i", table, 8 * i)[0] for i in range(count)})
        self.decoder = Cs(CS_ARCH_X86, CS_MODE_64)

    def read(self, address, length):
        matches = [self.blob[offset + address - base:offset + address - base + length]
                   for base, size, offset in self.loads if base <= address and address + length <= base + size]
        if len(matches) != 1:
            raise ValueError(f"unmapped image span {address:x}+{length:x}")
        return matches[0]

    def function(self, address):
        index = bisect.bisect_right(self.starts, address) - 1
        if index < 0 or index + 1 >= len(self.starts):
            raise ValueError(f"no bounded unwind function at {address:x}")
        start, end = self.starts[index:index + 2]
        if end - start > 0x40000:
            raise ValueError("unreasonably large function")
        blob = self.read(start, end - start)
        return dict(start=f"{start:08x}", end=f"{end:08x}", sha256=hashlib.sha256(blob).hexdigest(),
                    instructions=[dict(rva=f"{row.address:08x}", operation=row.mnemonic, operands=row.op_str)
                                  for row in self.decoder.disasm(blob, start)])

    def calls_to(self, target):
        # Verify candidate opcodes with the actual decoder before reporting.
        text = self.read(0, 0x18D4394)
        result, at = [], 0
        while (at := text.find(b"\xe8", at)) >= 0:
            if at + 5 <= len(text) and at + 5 + struct.unpack_from("<i", text, at + 1)[0] == target:
                function = self.function(at)
                if any(int(row["rva"], 16) == at and row["operation"] == "call"
                       and row["operands"] == f"0x{target:x}" for row in function["instructions"]):
                    result.append(at)
            at += 1
        return result

    def references(self, needle):
        strings, at = [], 0
        while (at := self.blob.find(needle.encode(), at)) >= 0:
            for base, size, offset in self.loads:
                if offset <= at < offset + size:
                    begin = self.blob.rfind(b"\0", offset, at) + 1
                    strings.append((base + at - offset, base + begin - offset))
            at += len(needle)
        return [dict(string_rva=f"{value:08x}", start_rva=f"{begin:08x}",
                     pointer_relocations=[f"{slot:08x}" for slot, target in self.relative.items()
                                          if begin <= target <= value],
                     code_references=self.rip_references(begin, value + len(needle))) for value, begin in strings]

    def rip_references(self, begin, end=None):
        if end is None:
            end = begin + 1
        text = self.read(0, 0x18D4394)
        results = []
        for prefix in (b"\x48\x8d", b"\x4c\x8d", b"\x48\x8b", b"\x4c\x8b",
                       b"\x48\x89", b"\x4c\x89"):
            at = 0
            while (at := text.find(prefix, at)) >= 0:
                if at + 7 <= len(text) and text[at + 2] & 0xC7 == 5:
                    target = at + 7 + struct.unpack_from("<i", text, at + 3)[0]
                    if begin <= target < end:
                        results.append(dict(rva=f"{at:08x}", target=f"{target:08x}"))
                at += 2
        return sorted(results, key=lambda row: row["rva"])


def checked_array(blob, offset, element, stride):
    size = struct.unpack_from("<Q", blob)[0]
    count, displacement = struct.unpack_from("<Qq", blob, offset)
    start = offset + 8 + displacement
    if size != len(blob) or start < 0 or start + 16 + count * stride > size:
        raise ValueError("native ownership array extent is invalid")
    if struct.unpack_from("<QII", blob, start) != (count, element, 0):
        raise ValueError("native ownership array type differs")
    return range(start + 16, start + 16 + count * stride, stride)


def installed_contract(directory):
    sources = {}

    def resource(tag, expected_class):
        paths = list(directory.glob(f"{tag:08x}_ref-{expected_class:08x}_*.bin"))
        if len(paths) != 1:
            raise ValueError(f"missing unique ownership resource {tag:08x}")
        blob = paths[0].read_bytes()
        sources[f"{tag:08x}"] = dict(class_id=f"{expected_class:08x}", size=len(blob),
                                    sha256=hashlib.sha256(blob).hexdigest())
        return blob

    root = resource(0x80A58001, 0x80801750)
    if struct.unpack_from("<I", root, 0x2F8)[0] != 0x80A63A79:
        raise ValueError("native purchase table root differs")
    offers = resource(0x80A63A79, 0x80801822)
    rows = list(checked_array(offers, 8, 0x80801944, 40))
    selected = []
    for index, symbol, public, key in (
            (242, "purchase.entitlement_rise_of_iron", 0x1B927010, 0xE010002E),
            (252, "upsell.rise_of_iron", 0x67034586, 0xE0100032)):
        offset = rows[index]
        actual_public = struct.unpack_from("<I", offers, offset)[0]
        relative = struct.unpack_from("<q", offers, offset + 8)[0]
        address = offset + 8 + relative
        actual_symbol = offers[address:offers.index(0, address)].decode("ascii")
        actual_key = struct.unpack_from("<I", offers, offset + 16)[0]
        if (actual_public, actual_symbol, actual_key) != (public, symbol, key):
            raise ValueError("installed Rise of Iron purchase/upsell identity differs")
        flags = [struct.unpack_from("<I", offers, at)[0]
                 for at in checked_array(offers, offset + 24, 0x8080185C, 4)] if index == 242 else []
        if index == 242 and flags != [0x0002178D]:
            raise ValueError("installed Rise of Iron purchase flag differs")
        selected.append(dict(index=index, offset=f"{offset:08x}", public_hash=f"{public:08x}",
                             symbol=symbol, offer_key=f"{key:08x}", packed_flags=[f"{flag:08x}" for flag in flags]))
    metadata = resource(0x80A5FFCD, 0x8080179C)
    flags = list(checked_array(metadata, 8, 0x808018B8, 8))
    flag = 6029
    public, scope, slot = struct.unpack_from("<IHH", metadata, flags[flag])
    if (public, scope, slot) != (0xA40A00FD, 2, 254):
        raise ValueError("Rise of Iron account source metadata differs")
    mapping = resource(0x80A5FFCC, 0x8080189F)
    account = list(checked_array(mapping, 24, 0x8080183E, 8))
    if struct.unpack_from("<IHH", mapping, account[slot]) != (public, flag, 0):
        raise ValueError("Rise of Iron account offer source join differs")
    nodes = resource(0x80A63A73, 0x80801915)
    row = list(checked_array(nodes, 8, 0x808018A7, 16))[387]
    activity, pad, displacement = struct.unpack_from("<IIq", nodes, row)
    descriptor = row + 8 + displacement
    if (activity, pad, struct.unpack_from("<I", nodes, descriptor)[0]) != (103493304, 0, 103493304):
        raise ValueError("King normal activity identity differs")
    field = descriptor + 0x40
    requirement_root = field + struct.unpack_from("<q", nodes, field)[0]
    requirements = []
    for offset in (0, 16):
        expressions = []
        for field in checked_array(nodes, requirement_root + offset, 0x808016E4, 16):
            steps = [list(struct.unpack_from("<II", nodes, at))
                     for at in checked_array(nodes, field, 0x80801776, 8)]
            expressions.append(dict(offset=f"{field:08x}", steps=steps))
        if not any(row["steps"] == [[1, flag]] for row in expressions):
            raise ValueError("King lacks the installed Rise of Iron requirement")
        requirements.append(dict(field_offset=offset, expressions=expressions))
    return dict(sources=sources, client_root=dict(tag="80a58001", purchase_table_field="0x2f8"),
                offers=selected, account_offer=dict(flag=flag, public_hash=f"{public:08x}",
                                                   source_scope=scope, source_slot=slot),
                king=dict(node=387, public_hash=f"{activity:08x}", descriptor_offset=f"{descriptor:08x}",
                          requirements_root=f"{requirement_root:08x}", requirements=requirements),
                limit="Descriptive installed definitions and prerequisites do not authorize an ownership grant.")


def native_contract(image):
    expected = {
        0xBC17A: ("cmp", "dword ptr [rdx + rdi*8 + 0x14], 0"),
        0xBC1BA: ("call", "0x12ab200"),
        0xBC2FD: ("mov", "edx, 0x10"),
        0xBC302: ("call", "0x12aabb0"),
        0xBC30B: ("and", "ecx, 0xf0000000"),
        0xBC311: ("cmp", "ecx, 0xe0000000"),
        0xBC31F: ("mov", "dword ptr [r14 + 0x64], eax"),
        0xBC420: ("mov", "edx, dword ptr [rbx + 0x64]"),
        0xBC436: ("mov", "esi, 4"),
        0xBC443: ("call", "0xb94b0"),
        0xBBF10: ("cmp", "dword ptr [rax + rcx*8 + 0x14], 4"),
        0xBBF20: ("call", "0xbbd50"),
        0xBBD7F: ("call", "0x12ab1e0"),
        0xBBDCC: ("call", "0x12aad70"),
        0xBBDE3: ("call", "0x12aaea0"),
        0xBBDE8: ("cmp", "eax, 8"),
        0xBBE21: ("cmp", "ecx, 0xb0000000"),
        0xBBE36: ("call", "0x12ab1c0"),
        0xBC007: ("mov", "esi, 2"),
        0xBC014: ("call", "0xb94b0"),
        0xB81E9: ("mov", "r14d, dword ptr [rcx + 4]"),
        0x59F733: ("mov", "edi, 4"),
        0x59F73B: ("call", "0xb9710"),
        0x59F89B: ("call", "0xb8170"),
        0x59F8C3: ("mov", "dword ptr [rcx + rax*4], r14d"),
        0x5A03A6: ("cmp", "dword ptr [rip + 0x211d34f], 1"),
        0x5A03DA: ("cmp", "dword ptr [rsi], ecx"),
    }
    addresses = (0xBC0A0, 0xBC3A0, 0xBBE60, 0xBBD50, 0xBBF90, 0xB8170, 0x59F520, 0x5A03A0)
    functions = {}
    actual = {}
    for address in addresses:
        function = image.function(address)
        actual.update({int(row["rva"], 16): (row["operation"], row["operands"])
                       for row in function["instructions"]})
        functions[f"{address:08x}"] = {key: value for key, value in function.items() if key != "instructions"}
    for address, instruction in expected.items():
        if actual.get(address) != instruction:
            raise ValueError(f"native ownership consumer changed at {address:08x}")
    if image.read(0x1613E7E, 14) != b"offer_key.txt\0":
        raise ValueError("native installed ownership filename differs")
    format_string = b"%02x" * 16 + b"\0"
    if image.read(0x1613E3D, len(format_string)) != format_string:
        raise ValueError("native entitlement formatting differs")
    return dict(functions=functions,
                selected_instructions=[dict(rva=f"{address:08x}", operation=operation, operands=operands)
                                       for address, (operation, operands) in sorted(expected.items())],
                sdk_row=dict(stride=24, label_offset=0, label_storage_bytes=20, status_offset=20),
                entitlement=dict(status=0, status_name="NoExtraData", category=4,
                                 key_getter="sceAppContentGetEntitlementKey", output_size=16,
                                 formatting="16 consecutive lowercase two-digit hexadecimal byte conversions",
                                 parser_import="zlfEH8FmyUA#w#r", parser_base=16,
                                 accepted_high_nibble="e", label_to_offer_lookup=False),
                installed=dict(status=4, status_name="Installed", category=2,
                               path="<AppContent mountpoint>/offer_key.txt", bytes_requested=10,
                               minimum_bytes=8, parsed_ascii_characters=8, accepted_high_nibble="b"),
                orbit=dict(iterator_category=4, key_accessor="000b8170", array_rva="026bd5f8",
                           count_rva="026bd6f8", authority_rva="026bd6fc"),
                limit="No entitlement key bytes or installed offer payload are reconstructed or generated.")


def libc_parser_contract(path):
    image = Image(path, {LIBC_SHA256})
    symbols = [row for row in image.symbol_details if row["name"].startswith("zlfEH8FmyUA#")]
    if len(symbols) != 1 or (symbols[0]["value"], symbols[0]["size"]) != (0x1B590, 7):
        raise ValueError("native ownership parser export differs")
    expected = {
        0x1B443: ("movzx", "ebx, byte ptr [rax]"),
        0x1B446: ("cmp", "rbx, 0x30"),
        0x1B44A: ("je", "0x1b440"),
        0x1B498: ("imul", "r12, rbx"),
        0x1B4AA: ("add", "r12, r14"),
        0x1B532: ("mov", "r12, 0xffffffffffffffff"),
        0x1B54F: ("mov", "rax, r12"),
        0x1B590: ("xor", "ecx, ecx"),
        0x1B592: ("jmp", "0x1b340"),
    }
    instructions = {row.address: (row.mnemonic, row.op_str)
                    for row in image.decoder.disasm(image.read(0x1B340, 0x257), 0x1B340)}
    if any(instructions.get(address) != instruction for address, instruction in expected.items()):
        raise ValueError("native ownership parser width/overflow instructions differ")
    return dict(executable_sha256=image.sha256, export=symbols[0], parser_rva="0001b340",
                parser_span_sha256=hashlib.sha256(image.read(0x1B340, 0x250)).hexdigest(),
                selected_instructions=[dict(rva=f"{address:08x}", operation=operation, operands=operands)
                                       for address, (operation, operands) in sorted(expected.items())],
                semantics="Skips leading ASCII zeroes, accumulates an unsigned 64-bit value, returns UINT64_MAX on overflow.",
                width_bits=64, leading_zero_skip=True, overflow_result="ffffffffffffffff",
                representation_limit="A zero-padded big-endian encoding of a descriptive offer number is not a recovered retail entitlement key.")


def offer_projection_contract(directory, legacy_sources=None, legacy_demo=None):
    sources = {}

    def resource(tag, expected_class):
        paths = list(directory.glob(f"{tag:08x}_ref-{expected_class:08x}_*.bin"))
        if len(paths) != 1:
            raise ValueError(f"missing unique offer mapping resource {tag:08x}")
        blob = paths[0].read_bytes()
        sources[f"{tag:08x}"] = hashlib.sha256(blob).hexdigest()
        return blob

    client_root = resource(0x80A58001, 0x80801750)
    if struct.unpack_from("<I", client_root, 0x2F8)[0] != 0x80A63A79:
        raise ValueError("native purchase mapping root differs")
    definitions = resource(0x80A63A79, 0x80801822)
    metadata = resource(0x80A5FFCD, 0x8080179C)
    mapping = resource(0x80A5FFCC, 0x8080189F)
    flags = list(checked_array(metadata, 8, 0x808018B8, 8))
    account = list(checked_array(mapping, 24, 0x8080183E, 8))
    native_by_public = {}
    for slot, at in enumerate(account):
        public, runtime, reserved = struct.unpack_from("<IHH", mapping, at)
        if reserved or struct.unpack_from("<IHH", metadata, flags[runtime]) != (public, 2, slot):
            raise ValueError("native account mapping and metadata disagree")
        native_by_public[public] = dict(source_slot=slot, runtime_flag=runtime)
    offers, excluded = [], []
    for index, at in enumerate(checked_array(definitions, 8, 0x80801944, 40)):
        public, = struct.unpack_from("<I", definitions, at)
        relative, = struct.unpack_from("<q", definitions, at + 8)
        start = at + 8 + relative
        symbol = definitions[start:definitions.index(0, start)].decode("ascii")
        key, = struct.unpack_from("<I", definitions, at + 16)
        if key & 0xF0000000 != 0xE0000000:
            continue
        count, _ = struct.unpack_from("<Qq", definitions, at + 24)
        if symbol.startswith("upsell.") or ".test." in symbol or not count:
            excluded.append(dict(index=index, symbol=symbol, offer_key=f"{key:08x}"))
            continue
        targets, other_flags = [], []
        for field in checked_array(definitions, at + 24, 0x8080185C, 4):
            packed, = struct.unpack_from("<I", definitions, field)
            runtime = packed & 0xFFFF
            flag_public, scope, slot = struct.unpack_from("<IHH", metadata, flags[runtime])
            if scope != 2:
                other_flags.append(dict(packed=f"{packed:08x}", public_hash=f"{flag_public:08x}", scope=scope))
                continue
            expected = native_by_public.get(flag_public)
            if packed >> 16 != 2 or expected != dict(source_slot=slot, runtime_flag=runtime):
                raise ValueError("purchase operand and account source mapping disagree")
            targets.append(dict(public_hash=f"{flag_public:08x}", source_slot=slot,
                                runtime_flag=runtime, packed_operand=f"{packed:08x}",
                                packed_operand_offset=f"{field:08x}",
                                flag_metadata_offset=f"{flags[runtime]:08x}",
                                source_mapping_offset=f"{account[slot]:08x}"))
        if targets:
            offers.append(dict(definition_index=index, definition_offset=f"{at:08x}",
                               public_hash=f"{public:08x}", symbol=symbol,
                               offer_key=f"{key:08x}", account_offer_targets=targets, other_flags=other_flags))
    result = dict(version=1, build="56578.17.04.12.1251.evil", source_hashes=sources,
                  client_root=dict(tag="80a58001", purchase_table_field="000002f8"),
                  account_cache=dict(schema="808018c7", field=14, decoded_field_offset="00005428",
                                     cache_schema="80801807", entries_schema="80800302",
                                     decoded_entries_offset="00005430", capacity=512, active_sources=len(account),
                                     wire_width_bits=2, wire_bias=1, decoded_true=2, wire_true=3),
                  offers=offers, excluded=excluded,
                  authorization_policy=dict(
                      source_mappings_are_grants=False,
                      require_independent_authority_for_each_reported_key=True,
                      rise_of_iron_does_not_imply_taken_king=True,
                      rise_of_iron_key="e010002e", taken_king_key="e010000c",
                      preserve_existing_trusted_legacy_values=True,
                      legacy_wire_2_is_decoded_false_1=True),
                  limit="Descriptive key-to-source mappings only; a client key claim does not authorize a provider grant or account-cache write.")
    if legacy_sources is not None:
        blob = legacy_sources.read_bytes()
        expected_sha = "c94b217f8b694a821863a0bfb18df2889437d2621bc225627d92c6470eb32a95"
        if hashlib.sha256(blob).hexdigest() != expected_sha:
            raise ValueError("unqualified legacy offer source table")
        count, displacement = struct.unpack_from(">II", blob, 12)
        start = 16 + displacement
        if struct.unpack_from(">II", blob, start) != (count, 0x8080183E):
            raise ValueError("legacy account offer array type differs")
        joins = []
        demos = json.loads(gzip.decompress(legacy_demo.read_bytes())) if legacy_demo is not None else {}
        for slot in range(count):
            public, runtime, reserved = struct.unpack_from(">IHH", blob, start + 16 + 8 * slot)
            if reserved:
                raise ValueError("legacy offer source has reserved bits")
            if public not in native_by_public:
                continue
            row = dict(public_hash=f"{public:08x}", legacy_slot=slot, legacy_runtime=runtime,
                       legacy_source_offset=f"{start + 16 + 8 * slot:08x}",
                       native_slot=native_by_public[public]["source_slot"],
                       native_runtime=native_by_public[public]["runtime_flag"])
            if demos:
                row["demo_wire_values"] = {name: bytes.fromhex(value["offers_hex"])[slot]
                                            for name, value in demos.items()}
            joins.append(row)
        result["legacy_join"] = dict(source_sha256=expected_sha, entries=joins)
    return result


def export(image, functions, calls, tags=None, libc=None, comparison=None):
    text = image.read(0, 0x18D4394)
    for row in image.imports:
        row["stubs"] = []
        at = 0
        while (at := text.find(b"\xff\x25", at)) >= 0:
            if at + 6 <= len(text) and at + 6 + struct.unpack_from("<i", text, at + 2)[0] == row["got"]:
                row["stubs"].append(dict(rva=f"{at:08x}", callers=[f"{call:08x}" for call in image.calls_to(at)]))
            at += 2
        row["got"] = f"{row['got']:08x}"
    result = dict(version=1, build="56578.17.04.12.1251.evil", executable_sha256=image.sha256,
                address_space="ELF virtual offsets, without emulator load base", imports=image.imports,
                string_references={needle: image.references(needle) for needle in (
                    "recording locally determined offer key", "c_dlc_enumerate_entitlements_task",
                    "requesting ownership refresh from bap")},
                callers={f"{target:08x}": [f"{call:08x}" for call in image.calls_to(target)] for target in calls},
                functions={f"{address:08x}": image.function(address) for address in functions})
    if tags is not None:
        result["native_contract"] = native_contract(image)
        result["installed_contract"] = installed_contract(tags)
    if libc is not None:
        result["libc_parser_contract"] = libc_parser_contract(libc)
    if comparison is not None:
        original = Image(comparison)
        if original.loads != image.loads:
            raise ValueError("comparison image load segment mappings differ")
        segments = []
        for base, size, _ in image.loads:
            first, second = image.read(base, size), original.read(base, size)
            if first != second:
                raise ValueError("comparison image executable/data load segments differ")
            segments.append(dict(rva=f"{base:08x}", size=size, sha256=hashlib.sha256(first).hexdigest()))
        result["comparison"] = dict(executable_sha256=original.sha256, load_segments_identical=True, segments=segments)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--image", type=Path, required=True)
    parser.add_argument("--function", type=lambda value: int(value, 16), action="append", default=[])
    parser.add_argument("--calls-to", type=lambda value: int(value, 16), action="append", default=[])
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--tags", type=Path, help="qualify the compact native contract with installed investment extracts")
    parser.add_argument("--libc", type=Path, help="independently qualify the installed native numeric parser")
    parser.add_argument("--compare-image", type=Path, help="verify identical load segments against the original executable")
    parser.add_argument("--offer-projection-output", type=Path, help="export descriptive purchase-key/account-source joins separately")
    parser.add_argument("--legacy-sources", type=Path, help="qualify matching original PS3 account source identities")
    parser.add_argument("--legacy-demo", type=Path, help="annotate the legacy join with existing trusted demo wire values")
    args = parser.parse_args()
    result = export(Image(args.image), args.function, args.calls_to, args.tags, args.libc, args.compare_image)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    if args.offer_projection_output is not None:
        if args.tags is None:
            parser.error("--offer-projection-output requires --tags")
        projection = offer_projection_contract(args.tags, args.legacy_sources, args.legacy_demo)
        args.offer_projection_output.write_text(json.dumps(projection, indent=2) + "\n")


if __name__ == "__main__":
    main()
