#!/usr/bin/env python3
"""Mutate a selected-account BAP payload and emit a -bap-push-hex entry.

Offsets are relative to the selected-account body, not the BAP payload. This
keeps field-level replay probes reproducible when only a few bytes or words in
a captured selected-account row should change.
"""

from __future__ import annotations

import argparse
from dataclasses import replace
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from diff_bap_capture import (  # noqa: E402
    Frame,
    frame_clock,
    load_frames,
    selected_account_envelope,
)


def parse_int(text: str) -> int:
    return int(text, 0)


def parse_assignment(text: str) -> tuple[int, int]:
    if "=" not in text:
        raise argparse.ArgumentTypeError(f"{text!r} must be OFFSET=VALUE")
    offset_text, value_text = text.split("=", 1)
    try:
        return parse_int(offset_text), parse_int(value_text)
    except ValueError as exc:
        raise argparse.ArgumentTypeError(str(exc)) from exc


def frame_matches(frame: Frame, args: argparse.Namespace) -> bool:
    if args.direction and frame.direction != args.direction:
        return False
    if args.conn_index is not None and frame.conn_index != args.conn_index:
        return False
    if args.context is not None and frame.context != args.context:
        return False
    if args.id is not None and frame.id != args.id:
        return False
    if args.selected_account_kind is not None:
        env = selected_account_envelope(frame)
        if env is None or env.kind != args.selected_account_kind:
            return False
    return True


def find_frame(frames: list[Frame], frame_order: int, label: str, args: argparse.Namespace) -> Frame:
    matches = [
        frame
        for frame in frames
        if frame.frame_order == frame_order
        and selected_account_envelope(frame) is not None
        and frame_matches(frame, args)
    ]
    if not matches:
        raise SystemExit(f"{label} frame_order={frame_order} not found")
    if len(matches) > 1:
        raise SystemExit(f"{label} frame_order={frame_order} matched {len(matches)} frames")
    return matches[0]


def check_range(body: bytearray, offset: int, size: int) -> None:
    if offset < 0 or offset + size > len(body):
        raise SystemExit(f"body offset 0x{offset:x} size {size} outside body len 0x{len(body):x}")


def write_int(body: bytearray, offset: int, value: int, size: int) -> None:
    check_range(body, offset, size)
    if value < 0 or value >= 1 << (8 * size):
        raise SystemExit(f"value 0x{value:x} does not fit in {size} bytes")
    body[offset : offset + size] = value.to_bytes(size, "big")


def copy_int(body: bytearray, source_body: bytes, offset: int, size: int) -> tuple[int, int]:
    check_range(body, offset, size)
    if offset < 0 or offset + size > len(source_body):
        raise SystemExit(f"source body offset 0x{offset:x} size {size} outside source body")
    old = int.from_bytes(body[offset : offset + size], "big")
    new = int.from_bytes(source_body[offset : offset + size], "big")
    body[offset : offset + size] = source_body[offset : offset + size]
    return old, new


def describe_frame(frame: Frame, label: str) -> None:
    env = selected_account_envelope(frame)
    if env is None:
        print(f"{label}: not-selected-account")
        return
    tail = env.body[-12:].hex() if len(env.body) >= 12 else env.body.hex()
    print(
        f"{label}: {frame_clock(frame)} frame_order={frame.frame_order} "
        f"conn={frame.conn_index} ctx={frame.context} id=0x{frame.id:02x} "
        f"kind=0x{env.kind:02x} declared_len={env.declared_len} "
        f"body_len={len(env.body)} trailer={env.trailer.hex() or '-'} "
        f"tail12={tail}"
    )


def word_text(data: bytes, offset: int, size: int) -> str:
    if offset + size > len(data):
        return "-"
    return f"0x{int.from_bytes(data[offset:offset + size], 'big'):0{size * 2}x}"


def print_diffs(before: bytes, after: bytes) -> None:
    print("body_diffs:")
    for offset, (old, new) in enumerate(zip(before, after)):
        if old != new:
            print(f"  +0x{offset:02x}: 0x{old:02x} -> 0x{new:02x} xor=0x{old ^ new:02x}")
    if len(before) != len(after):
        print(f"  body length changed: {len(before)} -> {len(after)}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", type=Path)
    parser.add_argument("--frame-order", type=parse_int, required=True, help="base frame to mutate")
    parser.add_argument("--copy-from-frame-order", type=parse_int, help="source frame for --copy-* offsets")
    parser.add_argument("--direction", default="", help="optional frame direction filter")
    parser.add_argument("--conn-index", type=parse_int, help="optional BAP connection index filter")
    parser.add_argument("--context", type=parse_int, help="optional BAP context filter")
    parser.add_argument("--id", type=parse_int, help="optional BAP id filter, e.g. 0x09")
    parser.add_argument("--selected-account-kind", type=parse_int, help="optional selected-account kind filter")
    parser.add_argument("--set-byte", action="append", type=parse_assignment, default=[])
    parser.add_argument("--set-half", action="append", type=parse_assignment, default=[])
    parser.add_argument("--set-word", action="append", type=parse_assignment, default=[])
    parser.add_argument("--copy-byte", action="append", type=parse_int, default=[])
    parser.add_argument("--copy-half", action="append", type=parse_int, default=[])
    parser.add_argument("--copy-word", action="append", type=parse_int, default=[])
    parser.add_argument("--bare", action="store_true", help="print only the 0x<ID>:<hex> push entry")
    args = parser.parse_args()

    frames = load_frames(args.jsonl)
    base = find_frame(frames, args.frame_order, "base", args)
    base_env = selected_account_envelope(base)
    assert base_env is not None
    source: Frame | None = None
    source_env = None
    if args.copy_from_frame_order is not None:
        source = find_frame(frames, args.copy_from_frame_order, "source", args)
        source_env = selected_account_envelope(source)
        assert source_env is not None

    if (args.copy_byte or args.copy_half or args.copy_word) and source_env is None:
        raise SystemExit("--copy-from-frame-order is required for --copy-*")

    body = bytearray(base_env.body)
    before = bytes(body)
    copied: list[tuple[int, int, int, int]] = []

    for offset, value in args.set_byte:
        write_int(body, offset, value, 1)
    for offset, value in args.set_half:
        write_int(body, offset, value, 2)
    for offset, value in args.set_word:
        write_int(body, offset, value, 4)
    if source_env is not None:
        for offset in args.copy_byte:
            old, new = copy_int(body, source_env.body, offset, 1)
            copied.append((offset, 1, old, new))
        for offset in args.copy_half:
            old, new = copy_int(body, source_env.body, offset, 2)
            copied.append((offset, 2, old, new))
        for offset in args.copy_word:
            old, new = copy_int(body, source_env.body, offset, 4)
            copied.append((offset, 4, old, new))

    body_start = 17
    payload = base.payload[:body_start] + bytes(body) + base_env.trailer
    mutated = replace(base, payload=payload)
    mutated_env = selected_account_envelope(mutated)
    if mutated_env is None:
        raise SystemExit("mutated payload no longer parses as selected-account")
    if mutated_env.declared_len != base_env.declared_len or len(mutated_env.body) != len(base_env.body):
        raise SystemExit("mutated selected-account body length changed unexpectedly")
    entry = f"0x{mutated.id:x}:{mutated.payload.hex()}"

    if args.bare:
        print(entry)
        return 0

    describe_frame(base, "base")
    if source is not None:
        describe_frame(source, "source")
    describe_frame(mutated, "mutated")
    for offset, size, old, new in copied:
        print(f"copied +0x{offset:02x}/{size}: {old:#0{size * 2 + 2}x} -> {new:#0{size * 2 + 2}x}")
    print_diffs(before, bytes(body))
    print("words:")
    for offset in range(0, len(body), 4):
        if before[offset : offset + 4] != body[offset : offset + 4]:
            print(f"  +0x{offset:02x}: {word_text(before, offset, 4)} -> {word_text(body, offset, 4)}")
    print("push_entry:")
    print(entry)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
