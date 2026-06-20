#!/usr/bin/env python3
"""Summarize selected-account server state rows.

This is a focused companion to analyze_selected_account_offers.py. It is used
for Tower/NPC work where the client-selected 0x15 branch appears to be caused
by preceding selected-account 0x09 state rows.
"""

from __future__ import annotations

import argparse
from collections import Counter
from dataclasses import dataclass
import hashlib
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from diff_bap_capture import (  # noqa: E402
    Frame,
    frame_clock,
    load_frames,
    parse_time_hms,
    selected_account_envelope,
)
from elf_ppc_refs import find_be32_hits, find_branch_hits, parse_sections  # noqa: E402


DEFAULT_KIND05_TABLE_VA = 0x01898168


@dataclass(frozen=True)
class StateRow:
    frame: Frame
    kind: int
    body: bytes


@dataclass(frozen=True)
class ElfLookup:
    data: bytes
    sections: tuple

    def offset_for_va(self, va: int) -> int | None:
        for section in self.sections:
            if section.addr <= va < section.addr + section.size:
                return section.offset + (va - section.addr)
        return None

    def read_u32(self, va: int) -> int | None:
        offset = self.offset_for_va(va)
        if offset is None or offset + 4 > len(self.data):
            return None
        return int.from_bytes(self.data[offset : offset + 4], "big")

    def read_c_string(self, va: int, max_len: int = 96) -> str | None:
        offset = self.offset_for_va(va)
        if offset is None:
            return None
        raw = self.data[offset : min(len(self.data), offset + max_len)]
        end = raw.find(b"\0")
        if end < 0:
            return None
        text = raw[:end]
        if not text:
            return None
        if any(byte < 0x20 or byte > 0x7e for byte in text):
            return None
        return text.decode("ascii", errors="replace")


@dataclass(frozen=True)
class VectorConversionRoutine:
    va: int
    name: str
    role: str


@dataclass(frozen=True)
class VectorConversionDescriptor:
    index: int
    name: str


VECTORCONVERSION_ROUTINES = (
    VectorConversionRoutine(
        0x00253800,
        "init_default",
        "initializes conversion byte=0, halfword=-1, flag byte=0, and clears the span",
    ),
    VectorConversionRoutine(
        0x0025383C,
        "set_conversion_byte",
        "sets conversion byte from input, resets halfword=-1, and clears flag byte",
    ),
    VectorConversionRoutine(
        0x0025388C,
        "copy_tuple",
        "copies the vectorConversion tuple",
    ),
    VectorConversionRoutine(
        0x002538D0,
        "copy_tuple_and_span",
        "copies tuple plus optional trailing vector/span data",
    ),
    VectorConversionRoutine(
        0x00253944,
        "compare_tuple_and_span",
        "compares conversion byte, span bytes, and halfword",
    ),
    VectorConversionRoutine(
        0x002539C8,
        "get_flag_bit1",
        "reads bit 1 from byte +0x58",
    ),
    VectorConversionRoutine(
        0x002539D4,
        "set_flag_bit1",
        "sets bit 1 in byte +0x58",
    ),
    VectorConversionRoutine(
        0x00253A60,
        "map_conversion_descriptor",
        "maps signed conversion byte through a global descriptor table",
    ),
    VectorConversionRoutine(
        0x00253A94,
        "copy_byte_halfword_tuple",
        "copies byte +0x54 and halfword +0x56 into the generated tuple",
    ),
)


VECTORCONVERSION_DESCRIPTORS = (
    VectorConversionDescriptor(0x082, "xander_compare_span_0x1f4"),
    VectorConversionDescriptor(0x083, "compare_span_0x800"),
    VectorConversionDescriptor(0x1A8, "build_from_input_flag0"),
    VectorConversionDescriptor(0x1D2, "build_from_input_flag1"),
    VectorConversionDescriptor(0x2A4, "copy_then_dispatch"),
    VectorConversionDescriptor(0x2F8, "resolve_then_compare_span"),
)


def parse_int(text: str) -> int:
    return int(text, 0)


def parse_index_range(text: str) -> tuple[int, int]:
    if ":" not in text:
        value = parse_int(text)
        return value, value
    start_text, end_text = text.split(":", 1)
    start = parse_int(start_text)
    end = parse_int(end_text)
    if end < start:
        raise argparse.ArgumentTypeError(f"range end before start: {text}")
    return start, end


def iter_jsonl_paths(paths: list[Path], traffic_roots: list[Path]) -> list[Path]:
    seen: set[Path] = set()
    out: list[Path] = []
    for path in paths:
        if path not in seen:
            seen.add(path)
            out.append(path)
    for root in traffic_roots:
        for path in sorted(root.rglob("decrypted_bap.jsonl")):
            if path not in seen:
                seen.add(path)
                out.append(path)
    return out


def sha8(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()[:8]


def in_clock_window(frame: Frame, frames: list[Frame], args: argparse.Namespace) -> bool:
    if frame.frame_ts is None:
        return False
    start = parse_time_hms(args.start, frames) if args.start else None
    end = parse_time_hms(args.end, frames) if args.end else None
    if start is not None and frame.frame_ts < start:
        return False
    if end is not None and frame.frame_ts > end:
        return False
    return True


def matches_filters(row: StateRow, args: argparse.Namespace) -> bool:
    if args.frame_order and row.frame.frame_order not in args.frame_order:
        return False
    if args.body_len is not None and len(row.body) != args.body_len:
        return False
    for needle in args.contains:
        if bytes.fromhex(needle) not in row.body:
            return False
    if args.lookup_low:
        decoded = lookup_key(row.body, args.lookup_offset)
        if decoded is None or decoded[2] not in args.lookup_low:
            return False
    return True


def iter_state_rows(frames: list[Frame], args: argparse.Namespace) -> list[StateRow]:
    out: list[StateRow] = []
    for frame in frames:
        env = selected_account_envelope(frame)
        if env is None:
            continue
        if frame.direction != "server_to_client" or frame.id != 0x09:
            continue
        if not args.any_kind and env.kind != args.kind:
            continue
        if not in_clock_window(frame, frames, args):
            continue
        row = StateRow(frame=frame, kind=env.kind, body=env.body)
        if matches_filters(row, args):
            out.append(row)
    return out


def tail_text(data: bytes, length: int) -> str:
    if length <= 0 or not data:
        return ""
    return data[-min(length, len(data)) :].hex()


def word_at(data: bytes, offset: int) -> str:
    if offset + 4 <= len(data):
        return f"0x{int.from_bytes(data[offset:offset + 4], 'big'):08x}"
    if offset < len(data):
        return "0x" + data[offset:].hex()
    return "-"


def byte_at(data: bytes, offset: int) -> str:
    if offset < len(data):
        return f"0x{data[offset]:02x}"
    return "-"


def u32(value: int) -> int:
    return value & 0xFFFFFFFF


def s32(value: int) -> int:
    value &= 0xFFFFFFFF
    return value - 0x100000000 if value & 0x80000000 else value


def srawi(value: int, shift: int) -> int:
    return u32(s32(value) >> shift)


def srwi(value: int, shift: int) -> int:
    return (value & 0xFFFFFFFF) >> shift


def lookup_key(data: bytes, offset: int = 0x24) -> tuple[int, int, int, int] | None:
    if offset + 4 > len(data):
        return None
    raw = int.from_bytes(data[offset : offset + 4], "big")
    shifted = srawi(raw, 13)
    mask = srwi(shifted, 18) | 0x3FF
    group = mask & shifted
    index = raw & 0x1FFF
    return raw, group, index, group << 6


def kind05_lookup_key(data: bytes, offset: int = 0x24) -> tuple[int, int, int, int] | None:
    return lookup_key(data, offset)


def load_elf_lookup(path: Path | None) -> ElfLookup | None:
    if path is None:
        return None
    data = path.read_bytes()
    return ElfLookup(data=data, sections=tuple(parse_sections(data)))


def describe_kind05_static_index(
    elf: ElfLookup | None,
    table_va: int,
    index: int,
) -> str:
    if elf is None:
        return ""
    entry_va = table_va + index * 4
    value = elf.read_u32(entry_va)
    if value is None:
        return f":static=table[0x{index:x}]@0x{entry_va:08x}=unmapped"

    text = elf.read_c_string(value)
    if text is not None:
        return f":static=table[0x{index:x}]@0x{entry_va:08x}=0x{value:08x}:name={text}"

    first = elf.read_u32(value)
    second = elf.read_u32(value + 4)
    if first is not None and second is not None:
        schema = describe_schema_field(elf, second)
        schema_suffix = f":{schema}" if schema else ""
        schema_hint = describe_schema_hints(elf, second)
        schema_hint_suffix = f":{schema_hint}" if schema_hint else ""
        routine = classify_descriptor_routine(elf, first)
        routine_suffix = f":{routine}" if routine else ""
        return (
            f":static=table[0x{index:x}]@0x{entry_va:08x}=0x{value:08x}:"
            f"first_entry=0x{first:08x}/0x{second:08x}"
            f"{schema_suffix}{schema_hint_suffix}{routine_suffix}"
        )
    return f":static=table[0x{index:x}]@0x{entry_va:08x}=0x{value:08x}"


def selected_account_kind_name(elf: ElfLookup | None, table_va: int, kind: int) -> str | None:
    if elf is None:
        return None
    value = elf.read_u32(table_va + kind * 4)
    if value is None:
        return None
    return elf.read_c_string(value)


def pointer_c_string(elf: ElfLookup | None, va: int) -> str | None:
    if elf is None:
        return None
    ptr = elf.read_u32(va)
    if ptr is None:
        return None
    return elf.read_c_string(ptr)


def static_index_row(elf: ElfLookup, table_va: int, index: int) -> str:
    entry_va = table_va + index * 4
    value = elf.read_u32(entry_va)
    if value is None:
        return f"index=0x{index:02x} entry_va=0x{entry_va:08x} ptr=unmapped"

    text = elf.read_c_string(value)
    first = elf.read_u32(value)
    second = elf.read_u32(value + 4)
    parts = [
        f"index=0x{index:02x}",
        f"entry_va=0x{entry_va:08x}",
        f"ptr=0x{value:08x}",
    ]
    if text is not None:
        parts.append(f"name={text}")
    elif first is not None and second is not None:
        parts.append(f"first_entry=0x{first:08x}/0x{second:08x}")
        schema = describe_schema_field(elf, second)
        if schema:
            parts.append(schema)
        schema_hint = describe_schema_hints(elf, second)
        if schema_hint:
            parts.append(schema_hint)
        routine = classify_descriptor_routine(elf, first)
        if routine:
            parts.append(routine)
    return " ".join(parts)


def describe_schema_field(elf: ElfLookup | None, va: int) -> str:
    if elf is None:
        return ""
    kind = elf.read_u32(va)
    offset = elf.read_u32(va + 4)
    name_ptr = elf.read_u32(va + 0x0C)
    if kind is None or offset is None or name_ptr is None:
        return ""
    name = elf.read_c_string(name_ptr)
    if name is None:
        return ""
    return f"schema0=kind=0x{kind:08x}:offset=0x{offset:x}:name={name}"


def describe_schema_hints(elf: ElfLookup | None, va: int) -> str:
    if elf is None:
        return ""

    action_offset = elf.read_u32(va + 0x04)
    action_name = pointer_c_string(elf, va + 0x0C)
    target_offset = elf.read_u32(va + 0x1C)
    target_name = pointer_c_string(elf, va + 0x24)
    vector_offset = elf.read_u32(va + 0x34)
    vector_name = pointer_c_string(elf, va + 0x44)
    if (
        action_offset is not None
        and target_offset is not None
        and vector_offset is not None
        and action_name == "actions"
        and target_name == "targetPlatform"
        and vector_name == "vectorConversion"
    ):
        return (
            "schema_hint="
            f"{action_name}@0x{action_offset:x},"
            f"{target_name}@0x{target_offset:x},"
            f"{vector_name}@0x{vector_offset:x}"
        )
    return ""


def classify_descriptor_routine(elf: ElfLookup | None, va: int) -> str:
    if elf is None:
        return ""
    known_by_va = {
        0x00E3E54C: "descriptor_fn=build_compare_action_vectorConversion_span_0x1f4:generated_tuple=byte,u16,u16:compare_helper=0x00e3e318",
        0x00E3E62C: "descriptor_fn=build_compare_action_vectorConversion_span_0x800:generated_tuple=s16,s8,u8",
        0x00E456D4: "descriptor_fn=build_action_vectorConversion_from_input_flag0",
        0x00E46594: "descriptor_fn=build_action_vectorConversion_from_input_flag1",
        0x00E48E58: "descriptor_fn=copy_action_vectorConversion_then_dispatch",
        0x00E4945C: "descriptor_fn=resolve_action_vectorConversion_then_compare_span",
    }
    if va in known_by_va:
        return known_by_va[va]

    words = [elf.read_u32(va + offset) for offset in range(0, 0x80, 4)]
    if any(word is None for word in words[:4]):
        return ""

    direct_copy_by_prefix = {
        (0x88630000, 0x98640000, 0x4E800020): "copy_u8",
        (0xA0630000, 0xB0640000, 0x4E800020): "copy_u16",
        (0x80630000, 0x90640000, 0x4E800020): "copy_u32",
        (0xE8630000, 0xF8640000, 0x4E800020): "copy_u64",
        (0xC0230000, 0xD0240000, 0x4E800020): "copy_f32",
        (0xC8230000, 0xD8240000, 0x4E800020): "copy_f64",
    }
    direct_copy = direct_copy_by_prefix.get(tuple(words[:3]))
    if direct_copy:
        return f"descriptor_fn={direct_copy}"

    if words[:8] == [
        0xF821FF91,
        0x7C0802A6,
        0xF8010080,
        0x3CA0012E,
        0x60660000,
        0x60830000,
        0x60C40000,
        0x80A54B08,
    ]:
        return "descriptor_fn=copy_global_slot_0x4b08"

    if words[8] is not None and words[:8] == [
        0xF821FF91,
        0x7C0802A6,
        0xF8010080,
        0x3CA0012E,
        0x60660000,
        0x30A54B08,
        0x60830000,
        0x60C40000,
    ] and (words[8] & 0xFFFF0000) == 0x80A50000:
        slot_offset = words[8] & 0xFFFF
        return f"descriptor_fn=copy_global_slot_0x4b08+0x{slot_offset:x}"

    if words[:7] == [
        0xF821FF91,
        0x7C0802A6,
        0xF8010080,
        0x60650000,
        0x60830000,
        0x60A40000,
        0x4B43CA81,
    ]:
        return "descriptor_fn=copy_action_vectorConversion_via_helper_0x285950"

    prefix = tuple(words[:5])
    if prefix == (0x88630000, 0x88840000, 0x7C641810, 0x7C630034, 0x5463DFFE):
        return "descriptor_fn=u8_nonzero_diff"
    if prefix[:2] == (0x88630000, 0x88840000) and words[2:6] == [
        0x7C630774,
        0x7C840774,
        0x7C641810,
        0x7C630034,
    ]:
        return "descriptor_fn=s8_nonzero_diff"
    if prefix[:2] == (0xA0630000, 0xA0840000) and words[2:6] == [
        0x7C630734,
        0x7C840734,
        0x7C641810,
        0x7C630034,
    ]:
        return "descriptor_fn=s16_nonzero_diff"
    if prefix[:2] == (0xA0630000, 0xA0840000) and words[2:5] == [
        0x7C641810,
        0x7C630034,
        0x5463DFFE,
    ]:
        return "descriptor_fn=u16_nonzero_diff"

    immediates = [word & 0xFFFF for word in words if word is not None and (word & 0xFFFF0000) == 0x38C00000]
    if 0x01F4 in immediates:
        return "descriptor_fn=custom_action_vector_span_0x1f4:vectorConversion_tuple=+0x54,+0x56,+0x58.bit1"
    if 0x0800 in immediates:
        return "descriptor_fn=custom_action_vector_span_0x800:vectorConversion_tuple=+0x54,+0x56,+0x58.bit1"
    return ""


def print_kind05_static_ranges(elf: ElfLookup, table_va: int, ranges: list[tuple[int, int]]) -> None:
    print(f"kind05_pointer_table base=0x{table_va:08x}")
    for start, end in ranges:
        for index in range(start, end + 1):
            print(static_index_row(elf, table_va, index))


def format_addrs(values: list[int], limit: int) -> str:
    if not values:
        return "-"
    clipped = values[:limit]
    suffix = f",...(+{len(values) - limit})" if len(values) > limit else ""
    return ",".join(f"0x{value:08x}" for value in clipped) + suffix


def print_vectorconversion_static(elf: ElfLookup, table_va: int, limit: int) -> None:
    print("vectorConversion helper routines:")
    for routine in VECTORCONVERSION_ROUTINES:
        callers = sorted(source for source, _link, _absolute, _word, _name in find_branch_hits(elf.data, elf.sections, routine.va))
        word_hits = sorted(va for _offset, va, _name in find_be32_hits(elf.data, elf.sections, routine.va) if va is not None)
        print(
            f"  {routine.name}: va=0x{routine.va:08x} "
            f"direct_callers={len(callers)}[{format_addrs(callers, limit)}] "
            f"be32_refs={len(word_hits)}[{format_addrs(word_hits, limit)}] "
            f"role={routine.role}"
        )

    print()
    print("vectorConversion selected-account descriptor entries:")
    for descriptor in VECTORCONVERSION_DESCRIPTORS:
        print(f"  label={descriptor.name} " + static_index_row(elf, table_va, descriptor.index))


def fmt_kind05_lookup(data: bytes, elf: ElfLookup | None = None, table_va: int = DEFAULT_KIND05_TABLE_VA) -> str:
    decoded = kind05_lookup_key(data)
    if decoded is None:
        return "kind05_lookup24=-"
    raw, group, index, table_offset = decoded
    return (
        f"kind05_lookup24=raw=0x{raw:08x}:"
        f"group=0x{group:x}:index=0x{index:x}:table_off=0x{table_offset:x}"
        f"{describe_kind05_static_index(elf, table_va, index)}"
    )


def compact_kind05_static_label(elf: ElfLookup | None, table_va: int, index: int) -> str:
    static = describe_kind05_static_index(elf, table_va, index)
    if not static:
        return "-"
    for marker in (":descriptor_fn=", ":name="):
        if marker in static:
            return marker[1:] + static.split(marker, 1)[1].split(":", 1)[0]
    if ":schema_hint=" in static:
        return "schema_hint=" + static.split(":schema_hint=", 1)[1].split(":", 1)[0]
    return static.lstrip(":")


def compact_kind05_lookup_label(
    data: bytes,
    elf: ElfLookup | None,
    table_va: int,
    offset: int,
) -> str:
    decoded = kind05_lookup_key(data, offset)
    if decoded is None:
        return "lookup=-"
    raw, group, index, table_offset = decoded
    return (
        f"raw=0x{raw:08x}:group=0x{group:x}:index=0x{index:x}:"
        f"table_off=0x{table_offset:x}:"
        f"{compact_kind05_static_label(elf, table_va, index)}"
    )


def action_vector_wire_summary(data: bytes, offset: int = 0x24) -> str:
    decoded = kind05_lookup_key(data, offset)
    if decoded is None:
        return "action_vector_wire=-"

    raw, group, index, _table_offset = decoded
    payload = data[offset + 4 :]
    parts = [
        f"action_vector_wire=selector_raw=0x{raw:08x}",
        f"group=0x{group:x}",
        f"index=0x{index:x}",
        f"after_selector={payload.hex() or '-'}",
    ]
    if len(data) >= offset + 5:
        byte0 = data[offset + 4]
        parts.append(f"wire_b0=0x{byte0:02x}")
        parts.append(f"wire_b0_hi2=0x{byte0 >> 6:x}")
        parts.append(f"wire_b0_low6=0x{byte0 & 0x3f:02x}")
    if len(data) > 0x2D:
        byte2d = data[0x2D]
        parts.append(f"wire_b2d=0x{byte2d:02x}")
        parts.append(f"wire_b2d_hi=0x{byte2d >> 4:x}")
        parts.append(f"wire_b2d_low=0x{byte2d & 0x0f:x}")
    if len(data) >= 2:
        parts.append(f"tail16=0x{int.from_bytes(data[-2:], 'big'):04x}")
    if len(data) >= 6:
        parts.append(f"tail6={data[-6:].hex()}")
    return ":".join(parts)


def branch_signature(frame: Frame | None) -> str:
    if frame is None:
        return "next=-"
    env = selected_account_envelope(frame)
    if env is None:
        return "next=not-selected-account"
    suffix = branch_suffix(env.body)
    return (
        f"next=kind=0x{env.kind:02x}:len={len(env.body)}:"
        f"trailer={env.trailer.hex() or '-'}:suffix={suffix}"
    )


def branch_suffix(body: bytes) -> str:
    return body[-12:].hex() if len(body) >= 12 else body.hex()


def next_client_request(
    row: StateRow,
    frames: list[Frame],
    window_seconds: float,
    kind_filter: int | None,
) -> Frame | None:
    if row.frame.frame_ts is None:
        return None
    for frame in frames:
        if frame.frame_ts is None or frame.frame_ts <= row.frame.frame_ts:
            continue
        if frame.frame_ts - row.frame.frame_ts > window_seconds:
            return None
        if frame.conn_index != row.frame.conn_index:
            continue
        if frame.direction != "client_to_server" or frame.id != 0x08:
            continue
        env = selected_account_envelope(frame)
        if env is None:
            continue
        if kind_filter is not None and env.kind != kind_filter:
            continue
        return frame
    return None


def summarize_client_request(frame: Frame | None, row: StateRow) -> str:
    if frame is None:
        return "next_client=-"
    env = selected_account_envelope(frame)
    if env is None:
        return "next_client=not-selected-account"
    delta_ms = "-"
    if frame.frame_ts is not None and row.frame.frame_ts is not None:
        delta_ms = f"{(frame.frame_ts - row.frame.frame_ts) * 1000:.1f}ms"
    return (
        f"next_client=+{delta_ms}:fo{frame.frame_order}:ctx{frame.context}:"
        f"kind=0x{env.kind:02x}:body_len={len(env.body)}:"
        f"trailer={env.trailer.hex() or '-'}:suffix={branch_suffix(env.body)}"
    )


def lookup_branch_pairs(
    rows: list[StateRow],
    frames: list[Frame],
    args: argparse.Namespace,
) -> list[tuple[StateRow, Frame | None]]:
    return [
        (
            row,
            next_client_request(
                row,
                frames,
                args.next_client_window,
                args.next_client_kind,
            ),
        )
        for row in rows
    ]


def print_lookup_branch_summary(
    pairs: list[tuple[StateRow, Frame | None]],
    args: argparse.Namespace,
    elf: ElfLookup | None,
) -> None:
    if not pairs:
        print("lookup branch summary: rows=0")
        return

    groups: dict[str, Counter[str]] = {}
    examples: dict[tuple[str, str], list[str]] = {}
    for row, next_frame in pairs:
        lookup = compact_kind05_lookup_label(row.body, elf, args.kind05_table_va, args.lookup_offset)
        branch = branch_signature(next_frame)
        groups.setdefault(lookup, Counter())[branch] += 1
        if next_frame is None:
            example = (
                f"{frame_clock(row.frame)}/fo{row.frame.frame_order}/ctx{row.frame.context}->-"
            )
        else:
            example = (
                f"{frame_clock(row.frame)}/fo{row.frame.frame_order}/ctx{row.frame.context}"
                f"->fo{next_frame.frame_order}/ctx{next_frame.context}"
            )
        key = (lookup, branch)
        examples.setdefault(key, [])
        if len(examples[key]) < args.lookup_branch_examples:
            examples[key].append(example)

    print()
    print("lookup branch summary:")
    for lookup, branch_counts in sorted(groups.items(), key=lambda item: (-sum(item[1].values()), item[0])):
        print(f"  {lookup} rows={sum(branch_counts.values())}")
        for branch, count in branch_counts.most_common():
            example_text = ",".join(examples[(lookup, branch)])
            print(f"    {count:3d} {branch} examples={example_text}")


def print_summary(rows: list[StateRow], args: argparse.Namespace, elf: ElfLookup | None) -> None:
    if args.any_kind:
        print("kinds:")
        for kind, count in sorted(Counter(row.kind for row in rows).items()):
            name = selected_account_kind_name(elf, args.kind05_table_va, kind)
            name_suffix = f" name={name}" if name is not None else ""
            print(f"  kind=0x{kind:02x}: {count}{name_suffix}")
    print("lengths:")
    for length, count in sorted(Counter(len(row.body) for row in rows).items()):
        print(f"  len={length}: {count}")
    for offset in args.summary_word_offset:
        print()
        print(f"word@0x{offset:02x} groups:")
        groups: Counter[str] = Counter(word_at(row.body, offset) for row in rows)
        for value, count in groups.most_common():
            print(f"  {count:3d} {value}")
    if args.kind == 0x05 or args.decode_kind05_lookup:
        print()
        print("kind05 lookup@0x24 groups:")
        lookup_groups: Counter[str] = Counter(
            fmt_kind05_lookup(row.body, elf, args.kind05_table_va) for row in rows
        )
        for value, count in lookup_groups.most_common():
            print(f"  {count:3d} {value}")
    if args.decode_action_vector_wire:
        print()
        print(f"action-vector packed wire@0x{args.lookup_offset:02x} groups:")
        wire_groups: Counter[str] = Counter(
            action_vector_wire_summary(row.body, args.lookup_offset) for row in rows
        )
        for value, count in wire_groups.most_common():
            print(f"  {count:3d} {value}")


def iter_word_offsets(data: bytes, max_word_offset: int | None) -> range:
    if max_word_offset is None:
        limit = len(data)
    else:
        limit = min(len(data), max_word_offset)
    return range(0, limit, 4)


def print_rows(rows: list[StateRow], frames: list[Frame], args: argparse.Namespace, elf: ElfLookup | None) -> None:
    for row in rows:
        frame = row.frame
        line = (
            f"{frame_clock(frame)} frame_order={frame.frame_order} conn={frame.conn_index} "
            f"ctx={frame.context} kind=0x{row.kind:02x} len={len(row.body)} sha={sha8(row.body)} "
            f"w00={word_at(row.body, 0x00)} w04={word_at(row.body, 0x04)} "
            f"w08={word_at(row.body, 0x08)} w0c={word_at(row.body, 0x0c)} "
            f"tail{args.tail_len}={tail_text(row.body, args.tail_len)}"
        )
        if args.show_next_client:
            next_frame = next_client_request(
                row,
                frames,
                args.next_client_window,
                args.next_client_kind,
            )
            line += " " + summarize_client_request(next_frame, row)
        if args.decode_kind05_lookup:
            line += " " + fmt_kind05_lookup(row.body, elf, args.kind05_table_va)
        if args.decode_action_vector_wire:
            line += " " + action_vector_wire_summary(row.body, args.lookup_offset)
        print(line)
        if args.show_words:
            chunks: list[str] = []
            for offset in iter_word_offsets(row.body, args.max_word_offset):
                chunks.append(f"+0x{offset:02x}={word_at(row.body, offset)}")
            if args.max_word_offset is not None and len(row.body) > args.max_word_offset:
                chunks.append(f"...(+0x{len(row.body) - args.max_word_offset:x} bytes)")
            print("  " + " ".join(chunks))


def print_diff(rows: list[StateRow], max_word_offset: int | None) -> None:
    if len(rows) < 2:
        return
    max_len = max(len(row.body) for row in rows)
    if max_word_offset is not None:
        max_len = min(max_len, max_word_offset)
    print()
    print("offset diff:")
    labels = [
        f"{frame_clock(row.frame)}/ctx{row.frame.context}/fo{row.frame.frame_order}"
        for row in rows
    ]
    print("  rows: " + " | ".join(labels))
    for offset in range(0, max_len, 4):
        values = [word_at(row.body, offset) for row in rows]
        marker = "same" if len(set(values)) == 1 else "diff"
        print(f"  +0x{offset:02x} {marker:4s} " + " | ".join(values))
    longest = max(len(row.body) for row in rows)
    if max_word_offset is not None and longest > max_word_offset:
        print(f"  ... truncated at +0x{max_word_offset:x}; longest body is 0x{longest:x} bytes")


def print_byte_diff(rows: list[StateRow], max_byte_offset: int | None) -> None:
    if len(rows) < 2:
        return
    max_len = max(len(row.body) for row in rows)
    if max_byte_offset is not None:
        max_len = min(max_len, max_byte_offset)
    print()
    print("byte diff:")
    labels = [
        f"{frame_clock(row.frame)}/ctx{row.frame.context}/fo{row.frame.frame_order}"
        for row in rows
    ]
    print("  rows: " + " | ".join(labels))
    for offset in range(max_len):
        raw_values = [row.body[offset] if offset < len(row.body) else None for row in rows]
        if len(set(raw_values)) == 1:
            continue
        present = [value for value in raw_values if value is not None]
        diff_mask = 0
        if present:
            baseline = present[0]
            for value in present[1:]:
                diff_mask |= baseline ^ value
        values = [byte_at(row.body, offset) for row in rows]
        print(f"  +0x{offset:02x} mask=0x{diff_mask:02x} " + " | ".join(values))
    longest = max(len(row.body) for row in rows)
    if max_byte_offset is not None and longest > max_byte_offset:
        print(f"  ... truncated at +0x{max_byte_offset:x}; longest body is 0x{longest:x} bytes")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", nargs="*", type=Path)
    parser.add_argument("--traffic-root", action="append", type=Path, default=[])
    parser.add_argument("--kind", type=parse_int, default=0x05, help="selected-account response kind")
    parser.add_argument(
        "--any-kind",
        action="store_true",
        help="include all selected-account server response kinds instead of filtering by --kind",
    )
    parser.add_argument("--start", help="HH:MM:SS[.sss] start clock")
    parser.add_argument("--end", help="HH:MM:SS[.sss] end clock")
    parser.add_argument(
        "--frame-order",
        action="append",
        type=int,
        default=[],
        help="only include this decrypted frame_order; may be repeated",
    )
    parser.add_argument("--body-len", type=int, help="only include rows with this body length")
    parser.add_argument(
        "--contains",
        action="append",
        default=[],
        help="hex byte sequence that must occur in the body; may be repeated",
    )
    parser.add_argument("--summary-only", action="store_true")
    parser.add_argument(
        "--global-summary",
        action="store_true",
        help="aggregate matching rows across all inputs and print one summary",
    )
    parser.add_argument(
        "--only-nonempty",
        action="store_true",
        help="suppress per-capture output when no rows match",
    )
    parser.add_argument(
        "--summary-word-offset",
        action="append",
        type=parse_int,
        default=None,
        help="body word offset to group in summaries; may be repeated",
    )
    parser.add_argument(
        "--lookup-low",
        action="append",
        type=parse_int,
        default=[],
        help="only include rows whose lookup word low 13 bits match this value; may be repeated",
    )
    parser.add_argument(
        "--lookup-offset",
        type=parse_int,
        default=0x24,
        help="body word offset for --lookup-low filtering",
    )
    parser.add_argument("--show-words", action="store_true")
    parser.add_argument(
        "--decode-kind05-lookup",
        action="store_true",
        help="append the current-ELF kind-0x05 body+0x24 group/index split",
    )
    parser.add_argument(
        "--decode-action-vector-wire",
        action="store_true",
        help=(
            "append packed bytes after the action/vector selector; these are wire bytes, "
            "not the decoded comparator object layout"
        ),
    )
    parser.add_argument(
        "--lookup-branch-summary",
        action="store_true",
        help=(
            "group matching rows by decoded lookup and by the next same-connection "
            "selected-account client request"
        ),
    )
    parser.add_argument(
        "--lookup-branch-examples",
        type=int,
        default=3,
        help="maximum examples to print for each lookup/branch pair",
    )
    parser.add_argument(
        "--elf",
        type=Path,
        help="current 1.24 ELF/EBOOT for resolving --decode-kind05-lookup table entries",
    )
    parser.add_argument(
        "--kind05-table-va",
        type=parse_int,
        default=DEFAULT_KIND05_TABLE_VA,
        help="selected-account pointer-table VA used by the kind-0x05 lookup decoder",
    )
    parser.add_argument(
        "--dump-kind05-static-range",
        action="append",
        type=parse_index_range,
        default=[],
        metavar="START[:END]",
        help="print selected-account pointer-table entries by index; requires --elf and may be used without JSONL input",
    )
    parser.add_argument(
        "--dump-vectorconversion-static",
        action="store_true",
        help="print the known actions.vectorConversion helper cluster and descriptor-table entries; requires --elf",
    )
    parser.add_argument(
        "--static-ref-limit",
        type=int,
        default=12,
        help="maximum direct caller/reference addresses to print per static helper",
    )
    parser.add_argument(
        "--show-next-client",
        action="store_true",
        help="append the next same-connection selected-account client request after each row",
    )
    parser.add_argument(
        "--next-client-window",
        type=float,
        default=1.0,
        help="seconds after each row to search for --show-next-client",
    )
    parser.add_argument(
        "--next-client-kind",
        type=parse_int,
        help="only report the next same-connection client request with this selected-account kind",
    )
    parser.add_argument("--diff-by-offset", action="store_true")
    parser.add_argument(
        "--diff-by-byte",
        action="store_true",
        help="print only differing byte offsets, with an ORed xor mask against the first present value",
    )
    parser.add_argument("--tail-len", type=int, default=12)
    parser.add_argument(
        "--max-word-offset",
        type=parse_int,
        default=0x100,
        help="maximum body offset for --show-words/--diff-by-offset; use 0 for full body",
    )
    parser.add_argument(
        "--max-byte-offset",
        type=parse_int,
        default=0x100,
        help="maximum body offset for --diff-by-byte; use 0 for full body",
    )
    args = parser.parse_args()
    if args.summary_word_offset is None:
        args.summary_word_offset = [0x08]
    if args.max_word_offset == 0:
        args.max_word_offset = None
    if args.max_byte_offset == 0:
        args.max_byte_offset = None
    elf = load_elf_lookup(args.elf)

    if args.dump_kind05_static_range:
        if elf is None:
            parser.error("--dump-kind05-static-range requires --elf")
        print_kind05_static_ranges(elf, args.kind05_table_va, args.dump_kind05_static_range)
    if args.dump_vectorconversion_static:
        if elf is None:
            parser.error("--dump-vectorconversion-static requires --elf")
        if args.dump_kind05_static_range:
            print()
        print_vectorconversion_static(elf, args.kind05_table_va, args.static_ref_limit)

    jsonl_paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    if not jsonl_paths:
        if args.dump_kind05_static_range or args.dump_vectorconversion_static:
            return 0
        parser.error("provide at least one jsonl path or --traffic-root")

    if args.global_summary:
        rows: list[StateRow] = []
        branch_pairs: list[tuple[StateRow, Frame | None]] = []
        for jsonl_path in jsonl_paths:
            frames = load_frames(jsonl_path)
            path_rows = iter_state_rows(frames, args)
            rows.extend(path_rows)
            if args.lookup_branch_summary:
                branch_pairs.extend(lookup_branch_pairs(path_rows, frames, args))
        if args.any_kind:
            kind_label = "any-kind"
        else:
            name = selected_account_kind_name(elf, args.kind05_table_va, args.kind)
            name_suffix = f" name={name}" if name is not None else ""
            kind_label = f"kind=0x{args.kind:02x}{name_suffix}"
        print(f"GLOBAL: selected-account server {kind_label} captures={len(jsonl_paths)} rows={len(rows)}")
        print_summary(rows, args, elf)
        if args.lookup_branch_summary:
            print_lookup_branch_summary(branch_pairs, args, elf)
        return 0

    printed_any = False
    for jsonl_path in jsonl_paths:
        frames = load_frames(jsonl_path)
        rows = iter_state_rows(frames, args)
        if args.only_nonempty and not rows:
            continue
        if printed_any:
            print()
        printed_any = True
        if args.any_kind:
            kind_label = "any-kind"
        else:
            name = selected_account_kind_name(elf, args.kind05_table_va, args.kind)
            name_suffix = f" name={name}" if name is not None else ""
            kind_label = f"kind=0x{args.kind:02x}{name_suffix}"
        print(f"{jsonl_path}: selected-account server {kind_label} rows={len(rows)}")
        print_summary(rows, args, elf)
        if args.lookup_branch_summary:
            print_lookup_branch_summary(lookup_branch_pairs(rows, frames, args), args, elf)
        if not args.summary_only:
            print()
            print_rows(rows, frames, args, elf)
        if args.diff_by_offset:
            print_diff(rows, args.max_word_offset)
        if args.diff_by_byte:
            print_byte_diff(rows, args.max_byte_offset)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
