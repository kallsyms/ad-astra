#!/usr/bin/env python3
"""Validate the current v1.24 inventory item-action dispatcher anchors.

The RPCS3-installed EBOOT.BIN is the booted ELF for current live probes. The
older local Ghidra program can drift from it, so this script checks the static
addresses used by the inventory/new-item notes directly against an ELF file.
"""

from __future__ import annotations

import argparse
import hashlib
import struct
from dataclasses import dataclass
from pathlib import Path

from elf_ppc_refs import Section, find_be32_hits, find_be64_hits, find_branch_hits, parse_sections


DEFAULT_EBOOT = (
    Path.home()
    / "Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
)

EXPECTED_SHA256 = "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
COMPONENT_STRING = 0x0133EC0C
JUMP_TABLE = 0x0133EC40
SWITCH_KEY_LOAD = 0x007E1394
SUBMIT_HELPER = 0x0047676C
WRAPPER_TEMPLATE_LEN = 0x130

INVESTMENT_WIDGET_STRING = 0x0133E6B4
INVESTMENT_WIDGET_STATE_TABLE = 0x0133E8A0
LOOT_PICKUP_STRING = 0x0133A684
LOOT_PICKUP_STATE_TABLE = 0x0133A6C0
LOOT_PICKUP_DISPLAY_TABLE = 0x0133A6E0

INVESTMENT_WIDGET_RENDER = 0x007D70A8
INVESTMENT_WIDGET_STATE_MAPPER = 0x007D6FA0
INVESTMENT_WIDGET_HASH_INIT = 0x007D7000
INVESTMENT_WIDGET_ITEM_BY_BYTE = 0x004703C4
INVESTMENT_WIDGET_STATUS_HELPER = 0x004704E0
INVESTMENT_WIDGET_FLAG_HELPER = 0x00470554
INVESTMENT_WIDGET_STATUS_SYNC_HELPER = 0x0046FF4C
INVESTMENT_WIDGET_DEFERRED_ITEM_UPDATE = 0x007D7304
INVESTMENT_STATUS_MEMBERSHIP_HELPER = 0x00C44060
INVESTMENT_STATUS_EVENT_BUILDER = 0x00C440F8
INVESTMENT_STATUS_AGGREGATION = 0x00C44204
INVESTMENT_STATUS_TABLE = 0x013C27B0

INVESTMENT_WIDGET_HASH_GLOBALS = {
    0x01B42D20: 0x6AD8705F,
    0x01B42D24: 0x32C68F1D,
    0x01B42D28: 0xF2A68546,
    0x01B42D2C: 0x27CA77B0,
    0x01B42D30: 0xE948ADB6,
    0x01B42D34: 0xD77D16F5,
}

INVESTMENT_WIDGET_KEY_INSTRUCTIONS = [
    (0x007D70F8, 0x4BC992CD, "fallback byte-to-item lookup calls 0x004703c4"),
    (0x007D7118, 0x4BC9943D, "presentation flag helper call 0x00470554"),
    (0x007D713C, 0x8BC10928, "load flag byte from stack +0x928"),
    (0x007D7140, 0x57C307FE, "test flag bit 0"),
    (0x007D7178, 0x57C307BC, "test flag bit 1"),
    (0x007D71B8, 0x4BC99329, "status helper call 0x004704e0"),
    (0x007D71C4, 0x4BFFFDDD, "status enum mapper call 0x007d6fa0"),
    (0x007D72F0, 0x38600001, "stage deferred item-id status/update flag"),
    (0x007D72F4, 0x987E0072, "store deferred flag at widget +0x72"),
    (0x007D72F8, 0xB39E0070, "store deferred item id at widget +0x70"),
    (0x007D7324, 0x887F0072, "deferred path tests widget +0x72 flag"),
    (0x007D7350, 0xA07F0070, "deferred path reloads widget +0x70 item id"),
    (0x007D7358, 0x4BC98BF5, "deferred item status/update path calls 0x0046ff4c"),
    (0x007D7360, 0x987F0072, "deferred path clears widget +0x72 flag"),
    (0x0047049C, 0x88640040, "byte-to-item lookup reads definition byte +0x40"),
    (0x004704A4, 0x7C1F1800, "byte-to-item lookup compares requested byte"),
    (0x00470510, 0x8BE350D0, "status helper reads item/status byte +0x50d0"),
    (0x00470518, 0x480215B9, "status helper calls mode/range classifier 0x00491ad0"),
    (0x0047053C, 0x3BE00001, "status helper maps classifier range to enum 1"),
    (0x00470544, 0x3BE00002, "status helper maps classifier range to enum 2"),
    (0x0047F7E0, 0x887850D0, "status comparison path reads item/status byte +0x50d0"),
    (0x0047F7E8, 0x3063FFFC, "status comparison path checks +0x50d0 against enum 4"),
    (0x00C446FC, 0x38600005, "status aggregation prepares enum 5"),
    (0x00C44700, 0x987A50D0, "status aggregation stores enum 5 at +0x50d0"),
    (0x00470584, 0x4BEC2639, "flag helper builds local predicate object"),
    (0x0047058C, 0x4BCC0A9D, "flag helper predicate sets bit 0 when true"),
    (0x004705B4, 0x4BE324D1, "flag helper checks global/client state before bit 1"),
    (0x004705C4, 0x4BE37CC5, "flag helper checks selector 4 before bit 1"),
    (0x004705D8, 0x80A55DA4, "flag helper reads global hash/selector 0x01ad5da4"),
    (0x004705E0, 0x487ECB49, "flag helper predicate sets bit 1 when true"),
    (0x00470578, 0x987F0000, "flag helper initializes output byte"),
    (0x004705AC, 0x60630001, "flag helper ORs bit 0"),
    (0x00470600, 0x60630002, "flag helper ORs bit 1"),
    (0x00481DAC, 0x4BFEE87D, "item status builder calls compare helper for primary item def"),
    (0x00481DEC, 0x4BFEE83D, "item status builder calls compare helper for secondary item def"),
]

INVESTMENT_STATUS_AGGREGATION_KEY_INSTRUCTIONS = [
    (0x00C44204, 0x7C0802A6, "status aggregation function prologue"),
    (0x00C44244, 0x809A50CC, "status aggregation reads status/object change counter +0x50cc"),
    (0x00C44258, 0x907A50CC, "status aggregation increments status/object change counter +0x50cc"),
    (0x00C44354, 0x887A50D0, "status aggregation tests previous local status enum +0x50d0"),
    (0x00C44370, 0x408200A4, "status aggregation skips prior-status notification unless enum was 3"),
    (0x00C44414, 0x807250D4, "status aggregation reads per-status progress counter +0x50d4"),
    (0x00C44420, 0x408002E4, "status aggregation skips work when progress counter is complete"),
    (0x00C44468, 0x807F0000, "status aggregation loads completion count before copying into +0x50d4"),
    (0x00C44544, 0x807F0000, "status aggregation loads completion count after emitted chunk"),
    (0x00C445A4, 0x48000158, "status aggregation falls through to enum-5 store after partial progress"),
    (0x00C446DC, 0x807250D4, "status aggregation reads per-status counter +0x50d4"),
    (0x00C446E4, 0x907250D4, "status aggregation increments per-status counter +0x50d4"),
    (0x00C446F4, 0x2C130000, "status aggregation tests local match/progress flag before enum-5 fallback"),
    (0x00C446F8, 0x4082000C, "status aggregation skips enum-5 store when local match/progress flag is set"),
    (0x00C446FC, 0x38600005, "status aggregation prepares local status enum 5"),
    (0x00C44700, 0x987A50D0, "status aggregation stores enum 5 at +0x50d0"),
    (0x00C4470C, 0x887A50D0, "status aggregation reloads +0x50d0 for event copy"),
    (0x00C44710, 0x986F0010, "status aggregation copies status enum to event byte +0x10"),
    (0x00C44714, 0x89FA50D0, "status aggregation reloads +0x50d0 for enum table"),
    (0x00C44720, 0x280F0005, "status aggregation bounds status enum table to 0..5"),
    (0x00C44730, 0x306327B0, "status aggregation selects table 0x013c27b0"),
    (0x00C44774, 0x92810184, "status aggregation stores mapped display enum in event body"),
    (0x00C44778, 0x4800B64D, "status aggregation emits local status/event update via 0x00c4fdc4"),
]

STATUS_LOW16_OWNER_OVERRIDES = {
    0x002A0970: "global_init_0x01ab50d0",
    0x002A1ED8: "global_pointer_table_read_0x018e50d0",
    0x00890F94: "bulk_buffer_copy_loop",
    0x00890FA8: "bulk_buffer_copy_loop",
    0x008C27D8: "global_init_0x01b950d0",
    0x00EF3BC8: "global_table_read_0x018a50d0",
}

PPC_DFORM_MNEMONICS = {
    32: "lwz",
    34: "lbz",
    36: "stw",
    38: "stb",
    40: "lhz",
    42: "lha",
    44: "sth",
    46: "lmw",
    47: "stmw",
    58: "ld",
    62: "std",
}
PPC_MEMORY_DFORM_OPCODES = set(PPC_DFORM_MNEMONICS)

TOKEN_LOADS = {
    0x0192: 0x00471DDC,
    0x0193: 0x00471CA4,
    0x0194: 0x00471F0C,
    0x0195: 0x00472048,
    0x0196: 0x00472180,
    0x0385: 0x00472F90,
    0x0387: 0x00473348,
    0x0388: 0x004730D8,
    0x0389: 0x0047320C,
    0x0709: 0x00472C34,
}


@dataclass(frozen=True)
class ActionCase:
    code: int
    entry: int
    wrapper: int
    token: int
    callsite: int
    meaning: str


@dataclass(frozen=True)
class CallerContext:
    label: str
    callsite: int
    checks: tuple[tuple[int, int, str], ...]
    interpretation: str


ACTION_CASES = [
    ActionCase(0, 0x007E13C8, 0x00472F50, 0x0385, 0x007E148C, "observed Eververse/vendor purchase action"),
    ActionCase(1, 0x007E1544, 0x00473304, 0x0387, 0x007E1594, "unobserved adjacent reward-container action"),
    ActionCase(2, 0x007E15A0, 0x004731D0, 0x0389, 0x007E162C, "unobserved adjacent reward-container action"),
    ActionCase(3, 0x007E1638, 0x00471D9C, 0x0192, 0x007E1660, "observed reward package use/acquisition action"),
    ActionCase(4, 0x007E1638, 0x00471D9C, 0x0192, 0x007E1660, "same reward package use/acquisition branch as action code 3"),
    ActionCase(5, 0x007E166C, 0x00471C6C, 0x0193, 0x007E167C, "observed equip/apply item-key action"),
    ActionCase(6, 0x007E1688, 0x00471ED4, 0x0194, 0x007E1698, "unobserved adjacent item-key action"),
    ActionCase(7, 0x007E16A4, 0x00472004, 0x0195, 0x007E16D4, "observed item/container claim or transfer family"),
    ActionCase(8, 0x007E16E0, 0x00472140, 0x0196, 0x007E1754, "observed reward/progression acknowledgement action"),
    ActionCase(9, 0x007E16E0, 0x00472140, 0x0196, 0x007E1754, "same reward/progression acknowledgement branch as action code 8"),
    ActionCase(10, 0x007E1760, 0x00473088, 0x0388, 0x007E17A4, "observed vendor/quest/reward acceptance action"),
    ActionCase(11, 0x007E16E0, 0x00472140, 0x0196, 0x007E1754, "same reward/progression acknowledgement branch as action code 8"),
    ActionCase(12, 0x007E16E0, 0x00472140, 0x0196, 0x007E1754, "same reward/progression acknowledgement branch as action code 8"),
    ActionCase(13, 0x007E17AC, 0x00472BF8, 0x0709, 0x007E17E4, "unobserved adjacent reward-container action"),
    ActionCase(14, 0x007E17B0, 0x00472BF8, 0x0709, 0x007E17E4, "same adjacent reward-container branch as action code 13"),
]


ACTION_CASE_CALLSITES = {action.callsite for action in ACTION_CASES}

FLAG_HELPER_CALLER_CONTEXTS = [
    CallerContext(
        "object_property_dirty_flags",
        0x007A9FEC,
        (
            (0x007A9FE8, 0x30610070, "flag helper output stack byte at +0x70"),
            (0x007A9FEC, 0x4BCC6569, "call 0x00470554 flag helper"),
            (0x007AA010, 0x9899008B, "store projected bit 0 at object +0x8b"),
            (0x007AA01C, 0x38800001, "dirty/invalidate mask 1 for bit 0"),
            (0x007AA024, 0x88610070, "reload output flag byte from stack +0x70"),
            (0x007AA058, 0x9899008C, "store projected bit 1 at object +0x8c"),
            (0x007AA064, 0x38800001, "dirty/invalidate mask 1 for bit 1"),
        ),
        "projects helper bits into local object bytes and invalidates UI state",
    ),
    CallerContext(
        "render_object_build",
        0x007AD46C,
        (
            (0x007AD468, 0x306101A1, "flag helper output stack byte at +0x1a1"),
            (0x007AD46C, 0x4BCC30E9, "call 0x00470554 flag helper"),
            (0x007AD474, 0x386000A0, "allocate/render-object size 0xa0"),
            (0x007AD47C, 0x4856D465, "call allocator/constructor path"),
            (0x007AD484, 0x8BA101A1, "reload output flag byte from stack +0x1a1"),
            (0x007AD4C4, 0x57A307BC, "test helper bit 1"),
            (0x007AD52C, 0x4BFFC131, "call local render-object setup"),
        ),
        "uses helper bits while building local render/UI objects",
    ),
    CallerContext(
        "display_resource_select",
        0x007C2FB4,
        (
            (0x007C2FB0, 0x306100A6, "flag helper output stack byte at +0xa6"),
            (0x007C2FB4, 0x4BCAD5A1, "call 0x00470554 flag helper"),
            (0x007C2FC0, 0x888100A6, "reload output flag byte from stack +0xa6"),
            (0x007C2FC4, 0x548307FE, "test helper bit 0"),
            (0x007C2FE4, 0x80E62D2C, "bit 0 display global 0x01b42d2c"),
            (0x007C2FF8, 0x548307BC, "test helper bit 1"),
            (0x007C301C, 0x80E72D30, "bit 1 display global 0x01b42d30"),
            (0x007C3044, 0x4BCAD49D, "fallback status helper call 0x004704e0"),
            (0x007C3050, 0x48013F51, "fallback status mapper call 0x007d6fa0"),
        ),
        "selects local display resources from helper bits or local status enum",
    ),
    CallerContext(
        "investment_item_widget_render",
        0x007D7118,
        (
            (0x007D7114, 0x30610928, "flag helper output stack byte at +0x928"),
            (0x007D7118, 0x4BC9943D, "call 0x00470554 flag helper"),
            (0x007D713C, 0x8BC10928, "reload output flag byte from stack +0x928"),
            (0x007D7140, 0x57C307FE, "test helper bit 0"),
            (0x007D715C, 0x80A52D28, "bit 0 display global 0x01b42d28"),
            (0x007D7178, 0x57C307BC, "test helper bit 1"),
            (0x007D7194, 0x80A52D30, "bit 1 display global 0x01b42d30"),
            (0x007D71B8, 0x4BC99329, "fallback status helper call 0x004704e0"),
            (0x007D71C4, 0x4BFFFDDD, "fallback status mapper call 0x007d6fa0"),
        ),
        "main investment item widget render/update chooses local affordance display",
    ),
    CallerContext(
        "object_flag_projection",
        0x007DF528,
        (
            (0x007DF520, 0x6063AC92, "build dynamic stack address low half 0xac92"),
            (0x007DF524, 0x7C611814, "add dynamic flag-output address"),
            (0x007DF528, 0x4BC9102D, "call 0x00470554 flag helper"),
            (0x007DF538, 0x7CA128AE, "reload dynamic output flag byte"),
            (0x007DF540, 0xA0D9005C, "load object halfword flags +0x5c"),
            (0x007DF544, 0x60C60040, "set object flag bit 0x40 when helper succeeded"),
            (0x007DF554, 0x54A307BC, "test helper bit 1"),
            (0x007DF568, 0x60C50080, "set object flag bit 0x80 from helper bit 1"),
            (0x007DF570, 0xB0B9005C, "store object halfword flags +0x5c"),
        ),
        "projects helper result into local object flag bits, not a generated request",
    ),
]


def parse_int(text: str) -> int:
    return int(text, 0)


def find_section_for_va(sections: list[Section], va: int) -> Section | None:
    for section in sections:
        if section.addr <= va < section.addr + section.size:
            return section
    return None


def va_to_offset(sections: list[Section], va: int) -> int:
    section = find_section_for_va(sections, va)
    if section is None:
        raise ValueError(f"VA 0x{va:08x} is not in an ELF section")
    return section.offset + (va - section.addr)


def read_u32(data: bytes, sections: list[Section], va: int) -> int:
    offset = va_to_offset(sections, va)
    return struct.unpack_from(">I", data, offset)[0]


def read_cstr(data: bytes, sections: list[Section], va: int, max_len: int = 256) -> str:
    offset = va_to_offset(sections, va)
    end = data.find(b"\0", offset, offset + max_len)
    if end < 0:
        end = min(len(data), offset + max_len)
    return data[offset:end].decode("ascii", errors="replace")


def find_ascii(data: bytes, sections: list[Section], text: str) -> list[int]:
    needle = text.encode("ascii")
    hits = []
    start = 0
    while True:
        offset = data.find(needle, start)
        if offset < 0:
            break
        section = None
        for candidate in sections:
            if candidate.contains_file_offset(offset):
                section = candidate
                break
        if section is not None:
            hits.append(section.file_offset_to_va(offset))
        start = offset + 1
    return hits


def expect_word(data: bytes, sections: list[Section], va: int, expected: int, label: str) -> bool:
    actual = read_u32(data, sections, va)
    ok = actual == expected
    status = "ok" if ok else "MISMATCH"
    print(f"{status}: {label} at 0x{va:08x}: word=0x{actual:08x} expected=0x{expected:08x}")
    return ok


def print_table(data: bytes, sections: list[Section], label: str, va: int, count: int) -> None:
    entries = [read_u32(data, sections, va + index * 4) for index in range(count)]
    print(f"{label}: 0x{va:08x}")
    for index, entry in enumerate(entries):
        print(f"  case {index:2d} -> 0x{entry:08x}")


def decode_li(word: int, register: int) -> int | None:
    # addi rD,r0,imm is the PPC "li" pseudo-instruction.
    if (word & 0xFFFF0000) != (0x38000000 | (register << 21)):
        return None
    value = word & 0xFFFF
    if value & 0x8000:
        value -= 0x10000
    return value


def decode_investment_widget_state(data: bytes, sections: list[Section], entry: int) -> str:
    first = read_u32(data, sections, entry)
    value = decode_li(first, 5)
    store = read_u32(data, sections, 0x007D6FEC)
    if value is not None and store == 0x98A30000:
        return f"state_byte=0x{value & 0xff:02x} via stb r5,0(r3)"
    return "unclassified"


def decode_loot_pickup_state(data: bytes, sections: list[Section], entry: int) -> str:
    first = read_u32(data, sections, entry)
    second = read_u32(data, sections, entry + 4)
    value = decode_li(first, 6)
    if value is not None and second == 0x98DF0001:
        return f"state_byte=0x{value & 0xff:02x} via stb r6,1(r31)"
    return "unclassified"


def decode_loot_pickup_display(data: bytes, sections: list[Section], entry: int) -> str:
    first = read_u32(data, sections, entry)
    second = read_u32(data, sections, entry + 4)
    value = decode_li(first, 3)
    if value is not None and second == 0x987F0000:
        return f"display_byte=0x{value & 0xff:02x} via stb r3,0(r31)"
    return "unclassified"


def print_ui_table_decodes(data: bytes, sections: list[Section]) -> None:
    print("nearby_ui_state_decodes:")
    investment_entries = [read_u32(data, sections, INVESTMENT_WIDGET_STATE_TABLE + index * 4) for index in range(6)]
    print("  investment_item_widget_state_table:")
    for index, entry in enumerate(investment_entries):
        print(f"    case {index:2d} -> 0x{entry:08x} {decode_investment_widget_state(data, sections, entry)}")

    loot_state_entries = [read_u32(data, sections, LOOT_PICKUP_STATE_TABLE + index * 4) for index in range(5)]
    print("  loot_pickup_state_table:")
    for index, entry in enumerate(loot_state_entries):
        print(f"    case {index:2d} -> 0x{entry:08x} {decode_loot_pickup_state(data, sections, entry)}")

    loot_display_entries = [read_u32(data, sections, LOOT_PICKUP_DISPLAY_TABLE + index * 4) for index in range(5)]
    print("  loot_pickup_display_table:")
    for index, entry in enumerate(loot_display_entries):
        print(f"    case {index:2d} -> 0x{entry:08x} {decode_loot_pickup_display(data, sections, entry)}")


def format_addrs(addrs: list[int]) -> str:
    return ", ".join(f"0x{addr:08x}" for addr in addrs) or "<none>"


def format_branch_callers(data: bytes, sections: list[Section], target: int) -> str:
    callers = sorted(source for source, _link, _absolute, _word, _name in find_branch_hits(data, sections, target))
    return format_addrs(callers)


def iter_displacement_hits(
    data: bytes,
    sections: list[Section],
    displacement: int,
) -> list[tuple[int, str, int, int, int]]:
    hits: list[tuple[int, str, int, int, int]] = []
    for section in sections:
        if not (section.flags & 0x2 and section.flags & 0x4):
            continue
        end = section.offset + section.size
        for offset in range(section.offset, end - 3, 4):
            word = struct.unpack_from(">I", data, offset)[0]
            if (word & 0xFFFF) != displacement:
                continue
            opcode = word >> 26
            mnemonic = PPC_DFORM_MNEMONICS.get(opcode, f"op{opcode}")
            rt = (word >> 21) & 0x1F
            ra = (word >> 16) & 0x1F
            hits.append((section.file_offset_to_va(offset), mnemonic, rt, ra, word))
    return hits


def format_dform_hit(hit: tuple[int, str, int, int, int]) -> str:
    va, mnemonic, rt, ra, word = hit
    return f"0x{va:08x} {mnemonic} r{rt},+0x50d0(r{ra}) word=0x{word:08x}"


def inventory_status_hit_owner(va: int) -> str:
    if va in STATUS_LOW16_OWNER_OVERRIDES:
        return STATUS_LOW16_OWNER_OVERRIDES[va]
    if 0x004704E0 <= va < 0x00470554:
        return "investment_status_helper"
    if 0x0047F7D0 <= va < 0x0047F8A0:
        return "status_compare_or_membership_caller"
    if 0x00C44204 <= va < 0x00C4478C:
        return "status_aggregation"
    return "unclassified"


def format_pointer_hits(
    data: bytes,
    sections: list[Section],
    target: int,
) -> str:
    hits = []
    for _offset, va, name in find_be32_hits(data, sections, target):
        if va is not None:
            hits.append(f"0x{va:08x}({name})")
    for _offset, va, name in find_be64_hits(data, sections, target):
        if va is not None:
            hits.append(f"0x{va:08x}({name},qword)")
    return ", ".join(hits) if hits else "<none>"


def print_investment_widget_static_path(data: bytes, sections: list[Section]) -> int:
    print("investment_widget_static_path:")
    print(f"  render_or_update: 0x{INVESTMENT_WIDGET_RENDER:08x}")
    print(f"  state_mapper: 0x{INVESTMENT_WIDGET_STATE_MAPPER:08x}")
    print(f"  hash_initializer: 0x{INVESTMENT_WIDGET_HASH_INIT:08x}")
    print("  helper_callers:")
    helpers = [
        ("render_or_update", INVESTMENT_WIDGET_RENDER),
        ("state_mapper", INVESTMENT_WIDGET_STATE_MAPPER),
        ("fallback_item_lookup", INVESTMENT_WIDGET_ITEM_BY_BYTE),
        ("status_helper", INVESTMENT_WIDGET_STATUS_HELPER),
        ("flag_helper", INVESTMENT_WIDGET_FLAG_HELPER),
        ("deferred_item_status_sync_helper", INVESTMENT_WIDGET_STATUS_SYNC_HELPER),
        ("deferred_item_update_path", INVESTMENT_WIDGET_DEFERRED_ITEM_UPDATE),
    ]
    for label, target in helpers:
        print(f"    {label}: target=0x{target:08x} callers={format_branch_callers(data, sections, target)}")

    print("  runtime_hash_globals:")
    for addr, value in sorted(INVESTMENT_WIDGET_HASH_GLOBALS.items()):
        print(f"    0x{addr:08x} <- 0x{value:08x}")

    failures = 0
    print("  key_instruction_checks:")
    for va, expected, label in INVESTMENT_WIDGET_KEY_INSTRUCTIONS:
        if not expect_word(data, sections, va, expected, label):
            failures += 1

    print(
        "  note: this path is a client-local investment widget presentation/update "
        "path. Its flag helper writes a two-bit stack byte from global/UI "
        "predicates, while the deferred +0x72/+0x70 path is item-id keyed "
        "and clears the deferred flag after a local status/cache sync. "
        "The 0x0046ff4c branch target is a status/cache update helper, not "
        "a proven seen-clear mutator. "
        "It does not by itself identify a server-controlled selected-reference "
        "or runtime item-row shimmer bit."
    )
    return failures


def print_investment_flag_helper_caller_contexts(data: bytes, sections: list[Section]) -> int:
    print("investment_flag_helper_caller_contexts:")
    callers = sorted(
        source for source, _link, _absolute, _word, _name in find_branch_hits(data, sections, INVESTMENT_WIDGET_FLAG_HELPER)
    )
    expected_callers = sorted(context.callsite for context in FLAG_HELPER_CALLER_CONTEXTS)
    print(f"  direct_callers: {format_addrs(callers)}")
    failures = 0
    if callers != expected_callers:
        failures += 1
        print(f"MISMATCH: expected direct callers {format_addrs(expected_callers)}")

    for context in FLAG_HELPER_CALLER_CONTEXTS:
        print(f"  {context.label}: callsite=0x{context.callsite:08x}")
        for va, expected, label in context.checks:
            if not expect_word(data, sections, va, expected, label):
                failures += 1
        print(f"    interpretation: {context.interpretation}")

    print(
        "  note: all direct flag-helper callers re-read a caller-local stack byte "
        "or dynamic stack byte and then project the two helper bits into render "
        "resources, object properties, or local object flags. These anchored "
        "contexts do not contain a direct generated-request submit path and do "
        "not identify a persistent inventory-row shimmer field."
    )
    return failures


def print_investment_status_byte_static_path(data: bytes, sections: list[Section]) -> int:
    print("investment_status_byte_static_path:")
    print(f"  membership_helper: 0x{INVESTMENT_STATUS_MEMBERSHIP_HELPER:08x}")
    print(f"  event_builder: 0x{INVESTMENT_STATUS_EVENT_BUILDER:08x}")
    print(f"  status_aggregation: 0x{INVESTMENT_STATUS_AGGREGATION:08x}")
    print(f"  status_enum_table: 0x{INVESTMENT_STATUS_TABLE:08x}")
    print("  direct_callers:")
    helpers = [
        ("membership_helper", INVESTMENT_STATUS_MEMBERSHIP_HELPER),
        ("event_builder", INVESTMENT_STATUS_EVENT_BUILDER),
        ("status_aggregation", INVESTMENT_STATUS_AGGREGATION),
    ]
    for label, target in helpers:
        print(f"    {label}: target=0x{target:08x} callers={format_branch_callers(data, sections, target)}")

    hits = iter_displacement_hits(data, sections, 0x50D0)
    memory_hits = [hit for hit in hits if (hit[4] >> 26) in PPC_MEMORY_DFORM_OPCODES]
    by_mnemonic: dict[str, int] = {}
    for _va, mnemonic, _rt, _ra, _word in memory_hits:
        by_mnemonic[mnemonic] = by_mnemonic.get(mnemonic, 0) + 1
    print(f"  direct_low16_0x50d0_scan: total={len(hits)} memory_uses={len(memory_hits)}")
    summary = " ".join(f"{mnemonic}={count}" for mnemonic, count in sorted(by_mnemonic.items()))
    print(f"    memory_by_mnemonic: {summary}")
    print("    memory_hits:")
    for hit in memory_hits:
        print(f"      {format_dform_hit(hit)} owner={inventory_status_hit_owner(hit[0])}")
    byte_stores = [hit for hit in memory_hits if hit[1] == "stb"]
    print("    byte_stores:")
    for hit in byte_stores:
        print(f"      {format_dform_hit(hit)}")
    print(
        "    status_aggregation_pointer_refs: "
        + format_pointer_hits(data, sections, INVESTMENT_STATUS_AGGREGATION)
    )

    failures = 0
    if len(hits) != 19:
        failures += 1
        print(f"MISMATCH: expected 19 direct +0x50d0 executable hits, found {len(hits)}")
    expected_byte_store = [(0x00C44700, "stb", 3, 26, 0x987A50D0)]
    if byte_stores != expected_byte_store:
        failures += 1
        print(
            "MISMATCH: expected only the local enum-5 status aggregation "
            f"byte store, found {', '.join(format_dform_hit(hit) for hit in byte_stores) or '<none>'}"
        )

    print("  key_instruction_checks:")
    for va, expected, label in INVESTMENT_STATUS_AGGREGATION_KEY_INSTRUCTIONS:
        if not expect_word(data, sections, va, expected, label):
            failures += 1

    print(
        "  note: the only direct byte store to +0x50d0 is inside the local "
        "status aggregation routine. That routine also increments local "
        "+0x50cc/+0x50d4 counters and copies the status enum into a local "
        "event body before calling 0x00c4fdc4. This is not evidence of a "
        "BAP-selected-reference or runtime-item row field."
    )
    print(
        "  flow: the enum-5 write is reached from local progress/search loops: "
        "the routine reads +0x50d4 counters, tries local chunk/progress paths, "
        "tests a local match/progress flag at 0x00c446f4, and only stores "
        "status enum 5 when that local flag is clear. The stored byte is then "
        "reloaded into an event payload and emitted through 0x00c4fdc4."
    )
    return failures


def normalize_branch_word(word: int) -> int:
    opcode = word >> 26
    if opcode == 18:
        # b/bl: preserve opcode, AA, and LK; normalize relative displacement.
        return word & 0xFC000003
    if opcode == 16:
        # bc/bcl: preserve opcode, BO/BI, AA, and LK; normalize displacement.
        return word & 0xFFFF0003
    return word


def normalized_wrapper_template(
    data: bytes,
    sections: list[Section],
    action: ActionCase,
    *,
    length: int = WRAPPER_TEMPLATE_LEN,
) -> tuple[int, ...]:
    words: list[int] = []
    for offset in range(0, length, 4):
        va = action.wrapper + offset
        word = read_u32(data, sections, va)
        if va == TOKEN_LOADS[action.token]:
            # Normalize ``li r5,<token>`` so wrappers can be compared by
            # serializer shape instead of by generated request token.
            word = 0x38A00000
        else:
            word = normalize_branch_word(word)
        words.append(word)
    return tuple(words)


def wrapper_stack_shape(data: bytes, sections: list[Section], action: ActionCase) -> str:
    marker_words = []
    for offset in range(0, WRAPPER_TEMPLATE_LEN, 4):
        word = read_u32(data, sections, action.wrapper + offset)
        if word in (0x93610048, 0x9381004C, 0xE8C10048, 0x9BE10088, 0x9BE10098, 0x9BE100A0):
            marker_words.append(f"+0x{offset:03x}:0x{word:08x}")
    if (
        read_u32(data, sections, action.wrapper + 0xD0) == 0x93610048
        and read_u32(data, sections, action.wrapper + 0xEC) == 0x9381004C
        and read_u32(data, sections, action.wrapper + 0xF4) == 0xE8C10048
    ):
        return "u64_arg_from_r27_r28 " + ",".join(marker_words)
    return "other " + ",".join(marker_words)


def print_wrapper_template_groups(data: bytes, sections: list[Section]) -> None:
    groups: dict[tuple[int, ...], list[ActionCase]] = {}
    seen_wrappers: set[tuple[int, int]] = set()
    for action in ACTION_CASES:
        key = (action.wrapper, action.token)
        if key in seen_wrappers:
            continue
        seen_wrappers.add(key)
        groups.setdefault(normalized_wrapper_template(data, sections, action), []).append(action)

    ordered_groups = sorted(groups.values(), key=lambda values: min(action.token for action in values))
    print("wrapper_template_groups:")
    for index, actions in enumerate(ordered_groups, start=1):
        sorted_actions = sorted(actions, key=lambda action: action.token)
        tokens = ",".join(f"0x{action.token:04x}" for action in sorted_actions)
        wrappers = ",".join(f"0x{action.wrapper:08x}" for action in sorted_actions)
        shapes = sorted({wrapper_stack_shape(data, sections, action).split(" ", 1)[0] for action in actions})
        print(f"  group {index}: tokens={tokens} wrappers={wrappers} stack_shapes={','.join(shapes)}")

    token_to_group: dict[int, int] = {}
    for index, actions in enumerate(ordered_groups, start=1):
        for action in actions:
            token_to_group[action.token] = index
    if token_to_group.get(0x0193) == token_to_group.get(0x0194):
        print(
            "  note: tokens 0x0193 and 0x0194 share the same normalized wrapper "
            "template and both stage a u64 argument from r27/r28"
        )
    else:
        print("  note: tokens 0x0193 and 0x0194 do not share a normalized wrapper template")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("elf", nargs="?", type=Path, default=DEFAULT_EBOOT)
    parser.add_argument(
        "--expected-sha256",
        default=EXPECTED_SHA256,
        help="set to empty string to skip the default current-boot hash check",
    )
    parser.add_argument(
        "--component-string",
        default="cui::c_item_progression_reward_item_container",
        help="component string expected immediately before the action jump table",
    )
    parser.add_argument(
        "--dump-table-cases",
        nargs="*",
        type=parse_int,
        default=list(range(15)),
        help="jump-table action codes to print",
    )
    args = parser.parse_args()

    data = args.elf.read_bytes()
    sections = parse_sections(data)
    digest = hashlib.sha256(data).hexdigest()

    print(f"elf: {args.elf}")
    print(f"sha256: {digest}")
    if args.expected_sha256:
        if digest == args.expected_sha256:
            print("ok: sha256 matches current default RPCS3 boot ELF")
        else:
            print(f"MISMATCH: expected sha256 {args.expected_sha256}")

    failures = 0

    component = read_cstr(data, sections, COMPONENT_STRING)
    component_hits = find_ascii(data, sections, args.component_string)
    print(f"component_string: 0x{COMPONENT_STRING:08x} {component!r}")
    print("component_string_hits: " + ", ".join(f"0x{hit:08x}" for hit in component_hits))
    if component != args.component_string:
        failures += 1
        print(f"MISMATCH: expected component string {args.component_string!r}")

    if not expect_word(data, sections, SWITCH_KEY_LOAD, 0x80FB0064, "switch key load lwz r7,0x64(r27)"):
        failures += 1

    print(f"jump_table: 0x{JUMP_TABLE:08x}")
    for code in args.dump_table_cases:
        entry = read_u32(data, sections, JUMP_TABLE + code * 4)
        print(f"  case {code:2d} -> 0x{entry:08x}")

    print("token_loads:")
    for token, addr in sorted(TOKEN_LOADS.items()):
        expected = 0x38A00000 | token
        if not expect_word(data, sections, addr, expected, f"li r5,0x{token:04x}"):
            failures += 1

    print("action_cases:")
    wrapper_callers_by_token: dict[int, set[int]] = {}
    for action in ACTION_CASES:
        table_entry = read_u32(data, sections, JUMP_TABLE + action.code * 4)
        entry_ok = table_entry == action.entry
        if not entry_ok:
            failures += 1
        entry_status = "ok" if entry_ok else "MISMATCH"

        wrapper_hits = find_branch_hits(data, sections, action.wrapper)
        call_hit = any(source == action.callsite for source, _link, _absolute, _word, _name in wrapper_hits)
        if not call_hit:
            failures += 1
        call_status = "ok" if call_hit else "MISMATCH"

        print(
            f"  {entry_status}: case {action.code} table entry 0x{table_entry:08x}; "
            f"expected 0x{action.entry:08x}"
        )
        print(
            f"  {call_status}: case {action.code} callsite 0x{action.callsite:08x} "
            f"branches to wrapper 0x{action.wrapper:08x} token 0x{action.token:04x}"
        )
        callers = sorted(source for source, _link, _absolute, _word, _name in wrapper_hits)
        wrapper_callers_by_token.setdefault(action.token, set()).update(callers)
        print(f"       callers: {format_addrs(callers)}")
        print(f"       meaning: {action.meaning}")

    print("wrapper_callers_outside_action_table:")
    for token in sorted(wrapper_callers_by_token):
        callers = sorted(wrapper_callers_by_token[token])
        outside = [source for source in callers if source not in ACTION_CASE_CALLSITES]
        print(f"  token 0x{token:04x}: {format_addrs(outside)}")

    print_wrapper_template_groups(data, sections)

    submit_hits = find_branch_hits(data, sections, SUBMIT_HELPER)
    interesting_submits = [
        source
        for source, _link, _absolute, _word, _name in submit_hits
        if 0x00471000 <= source <= 0x00473850
    ]
    print("reward/action-family submit-helper callsites: " + ", ".join(f"0x{source:08x}" for source in interesting_submits))

    print("nearby_ui_state_tables:")
    investment_widget = read_cstr(data, sections, INVESTMENT_WIDGET_STRING)
    loot_pickup = read_cstr(data, sections, LOOT_PICKUP_STRING)
    print(f"  0x{INVESTMENT_WIDGET_STRING:08x} {investment_widget!r}")
    print_table(data, sections, "  investment_item_widget_state_table", INVESTMENT_WIDGET_STATE_TABLE, 6)
    print(f"  0x{LOOT_PICKUP_STRING:08x} {loot_pickup!r}")
    print_table(data, sections, "  loot_pickup_state_table", LOOT_PICKUP_STATE_TABLE, 6)
    print_table(data, sections, "  loot_pickup_display_table", LOOT_PICKUP_DISPLAY_TABLE, 5)
    print_ui_table_decodes(data, sections)
    failures += print_investment_widget_static_path(data, sections)
    failures += print_investment_flag_helper_caller_contexts(data, sections)
    failures += print_investment_status_byte_static_path(data, sections)

    print("interpretation:")
    print(
        "  action code 6 is a real item-action dispatcher branch to token 0x0194, "
        "but the nearby component string is a progression reward item container. "
        "The table also covers observed reward/acquisition/progression tokens "
        "0x0192, 0x0195, 0x0196, 0x0385, and 0x0388 plus unobserved neighbors. "
        "The 0x0194 wrapper has the same normalized serializer template as "
        "observed 0x0193 and stages the same u64 argument shape, but it still "
        "has no caller outside this action table. "
        "Without a captured 0x0194 request or UI proof, 0x0194 is not a proven "
        "ordinary hover/seen-clear path."
    )
    print(
        "  The nearby investment/loot UI state tables decode as local byte enum/display "
        "stores, not generated request builders."
    )
    print(
        "  The deeper investment widget presentation path narrows possible visible "
        "new-item affordance handling to client-local flag/status helpers and an "
        "item-id keyed deferred update, but it still does not expose a proven "
        "server row/field that controls shimmer/new state."
    )
    print(
        "  The +0x50d0 status byte remains a local item/status-object enum in "
        "current static evidence. The direct store writes constant enum 5 from "
        "the aggregation path; it is not currently tied to BAP decode or a "
        "persistent inventory seen/shimmer row field."
    )

    return 1 if failures else 0


if __name__ == "__main__":
    raise SystemExit(main())
