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
from elf_ppc_refs import parse_sections  # noqa: E402


DEFAULT_KIND05_TABLE_VA = 0x01898168


@dataclass(frozen=True)
class StateRow:
    frame: Frame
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
    return True


def iter_state_rows(frames: list[Frame], args: argparse.Namespace) -> list[StateRow]:
    out: list[StateRow] = []
    for frame in frames:
        env = selected_account_envelope(frame)
        if env is None:
            continue
        if frame.direction != "server_to_client" or frame.id != 0x09:
            continue
        if env.kind != args.kind:
            continue
        if not in_clock_window(frame, frames, args):
            continue
        row = StateRow(frame=frame, body=env.body)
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


def kind05_lookup_key(data: bytes, offset: int = 0x24) -> tuple[int, int, int, int] | None:
    if offset + 4 > len(data):
        return None
    raw = int.from_bytes(data[offset : offset + 4], "big")
    shifted = srawi(raw, 13)
    mask = srwi(shifted, 18) | 0x3FF
    group = mask & shifted
    index = raw & 0x1FFF
    return raw, group, index, group << 6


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
        return (
            f":static=table[0x{index:x}]@0x{entry_va:08x}=0x{value:08x}:"
            f"first_entry=0x{first:08x}/0x{second:08x}{schema_suffix}"
        )
    return f":static=table[0x{index:x}]@0x{entry_va:08x}=0x{value:08x}"


def selected_account_kind_name(elf: ElfLookup | None, table_va: int, kind: int) -> str | None:
    if elf is None:
        return None
    value = elf.read_u32(table_va + kind * 4)
    if value is None:
        return None
    return elf.read_c_string(value)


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


def print_kind05_static_ranges(elf: ElfLookup, table_va: int, ranges: list[tuple[int, int]]) -> None:
    print(f"kind05_pointer_table base=0x{table_va:08x}")
    for start, end in ranges:
        for index in range(start, end + 1):
            print(static_index_row(elf, table_va, index))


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


def print_summary(rows: list[StateRow], args: argparse.Namespace, elf: ElfLookup | None) -> None:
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
            f"ctx={frame.context} len={len(row.body)} sha={sha8(row.body)} "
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
    parser.add_argument("--show-words", action="store_true")
    parser.add_argument(
        "--decode-kind05-lookup",
        action="store_true",
        help="append the current-ELF kind-0x05 body+0x24 group/index split",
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

    jsonl_paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    if not jsonl_paths:
        if args.dump_kind05_static_range:
            return 0
        parser.error("provide at least one jsonl path or --traffic-root")

    if args.global_summary:
        rows: list[StateRow] = []
        for jsonl_path in jsonl_paths:
            frames = load_frames(jsonl_path)
            rows.extend(iter_state_rows(frames, args))
        name = selected_account_kind_name(elf, args.kind05_table_va, args.kind)
        name_suffix = f" name={name}" if name is not None else ""
        print(
            f"GLOBAL: selected-account server kind=0x{args.kind:02x}{name_suffix} "
            f"captures={len(jsonl_paths)} rows={len(rows)}"
        )
        print_summary(rows, args, elf)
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
        name = selected_account_kind_name(elf, args.kind05_table_va, args.kind)
        name_suffix = f" name={name}" if name is not None else ""
        print(f"{jsonl_path}: selected-account server kind=0x{args.kind:02x}{name_suffix} rows={len(rows)}")
        print_summary(rows, args, elf)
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
