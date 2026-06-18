#!/usr/bin/env python3
"""Build a BAP 0x7b selected-character reference delta push.

This is intentionally narrow: it emits one resource-list parent with one
0xeb4b8439/0x200000000ef35ec8 child, matching the selected-reference sparse
delta shape used by the Go diagnostic helpers.
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from analyze_bap7b_capture import parse_bap7b_payload  # noqa: E402


PARENT_TYPE = 4
PARENT_KEY = 0x4000000007BAD13F
SELECTED_TOKEN = 0xEB4B8439
SELECTED_KEY = 0x200000000EF35EC8
SLOT_COUNT = 0x140
COUNT_BIAS = 0x80000000
TOP_FIELD_COUNT = 18
FIRST_TAIL_FIELD = 4


@dataclass(frozen=True)
class Entry:
    slot: int
    kind: int | None
    key: int | None
    meta: tuple[int | None, int | None, int | None]


class BitWriter:
    def __init__(self) -> None:
        self.out = bytearray()
        self.nbit = 0

    def write_bit(self, value: bool) -> None:
        byte_index = self.nbit // 8
        if byte_index >= len(self.out):
            self.out.append(0)
        if value:
            self.out[byte_index] |= 1 << (7 - self.nbit % 8)
        self.nbit += 1

    def write_uint(self, value: int, width: int) -> None:
        if value < 0 or value >= (1 << width):
            raise ValueError(f"value {value:#x} does not fit in {width} bits")
        for shift in range(width - 1, -1, -1):
            self.write_bit(((value >> shift) & 1) != 0)

    def bytes(self) -> bytes:
        return bytes(self.out)


def parse_int(text: str) -> int:
    return int(text, 0)


def parse_optional_int(text: str) -> int | None:
    text = text.strip()
    if text in {"", "-"}:
        return None
    return parse_int(text)


def parse_entry(text: str) -> Entry:
    parts = text.split(":")
    if len(parts) != 4:
        raise argparse.ArgumentTypeError(
            "entry must be slot:kind:key:meta0,meta1,meta2; use '-' for absent fields"
        )
    slot = parse_int(parts[0])
    if slot < 0 or slot >= SLOT_COUNT:
        raise argparse.ArgumentTypeError(f"slot {slot} out of range 0..{SLOT_COUNT - 1}")
    meta_parts = parts[3].split(",")
    if len(meta_parts) != 3:
        raise argparse.ArgumentTypeError("metadata must have three comma-separated values")
    return Entry(
        slot=slot,
        kind=parse_optional_int(parts[1]),
        key=parse_optional_int(parts[2]),
        meta=tuple(parse_optional_int(value) for value in meta_parts),  # type: ignore[arg-type]
    )


def write_optional_uint(writer: BitWriter, value: int | None, width: int) -> None:
    if value is None:
        writer.write_bit(False)
        return
    writer.write_bit(True)
    writer.write_uint(value, width)


def write_optional_biased_i32(writer: BitWriter, value: int | None) -> None:
    if value is None:
        writer.write_bit(False)
        return
    if value < -(1 << 31) or value > (1 << 31) - 1:
        raise ValueError(f"metadata value {value} outside signed i32 range")
    writer.write_bit(True)
    writer.write_uint((value + COUNT_BIAS) & 0xFFFFFFFF, 32)


def selected_ref_body(count: int, entries: list[Entry]) -> bytes:
    if count < 0 or count > 0x7FFFFFFF:
        raise ValueError("count must fit the selected-reference biased i32 field")
    by_slot: dict[int, Entry] = {}
    for entry in entries:
        if entry.slot in by_slot:
            raise ValueError(f"duplicate slot {entry.slot}")
        by_slot[entry.slot] = entry

    writer = BitWriter()
    writer.write_bit(False)  # root.0.0 absent
    writer.write_bit(False)  # root.0.1 absent
    writer.write_bit(False)  # root.0.2 absent
    writer.write_bit(True)  # root.0.3 present
    writer.write_bit(True)  # root.0.3.0 present
    writer.write_uint(COUNT_BIAS + count, 32)
    writer.write_bit(True)  # root.0.3.1 present

    for slot in range(SLOT_COUNT):
        entry = by_slot.get(slot)
        if entry is None:
            for _ in range(5):
                writer.write_bit(False)
            continue
        write_optional_uint(writer, entry.kind, 16)
        write_optional_uint(writer, entry.key, 64)
        for value in entry.meta:
            write_optional_biased_i32(writer, value)

    for _ in range(FIRST_TAIL_FIELD, TOP_FIELD_COUNT):
        writer.write_bit(False)
    return writer.bytes()


def resource_list_payload(sequence: int, child_body: bytes, *, flags: int = 0) -> bytes:
    out = bytearray()
    out += (1).to_bytes(4, "big")
    out += PARENT_TYPE.to_bytes(4, "big")
    out += PARENT_KEY.to_bytes(8, "big")
    out += sequence.to_bytes(4, "big")
    out += flags.to_bytes(1, "big")
    out += (1).to_bytes(4, "big")
    out += SELECTED_TOKEN.to_bytes(4, "big")
    out += SELECTED_KEY.to_bytes(8, "big")
    out += len(child_body).to_bytes(4, "big")
    out += child_body
    return bytes(out)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sequence", type=parse_int, default=0x200)
    parser.add_argument("--count", type=parse_int, required=True)
    parser.add_argument(
        "--entry",
        action="append",
        type=parse_entry,
        required=True,
        help="slot:kind:key:meta0,meta1,meta2; use '-' for absent fields",
    )
    parser.add_argument("--bare", action="store_true", help="print only the resource-list payload hex")
    parser.add_argument("--no-prefix", action="store_true", help="omit the 0x7b: prefix")
    parser.add_argument("--check", action="store_true", help="parse the payload before printing")
    args = parser.parse_args()

    body = selected_ref_body(args.count, args.entry)
    payload = resource_list_payload(args.sequence, body)
    if args.check:
        doc = {"frame_order": 0, "context": 0, "frame_index": 0}
        parents = parse_bap7b_payload(doc, payload)
        if len(parents) != 1 or len(parents[0].children) != 1:
            raise SystemExit("round-trip parse returned unexpected parent/child count")
        child = parents[0].children[0]
        if child.token != SELECTED_TOKEN or child.key != SELECTED_KEY or child.payload != body:
            raise SystemExit("round-trip parse returned unexpected selected child")

    hex_payload = payload.hex()
    if args.bare or args.no_prefix:
        print(hex_payload)
    else:
        print(f"0x7b:{hex_payload}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
