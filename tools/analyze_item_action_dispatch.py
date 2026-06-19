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

from elf_ppc_refs import Section, find_branch_hits, parse_sections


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

    return 1 if failures else 0


if __name__ == "__main__":
    raise SystemExit(main())
