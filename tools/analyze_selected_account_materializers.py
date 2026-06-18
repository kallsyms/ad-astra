#!/usr/bin/env python3
"""Compare selected-account 0x0b materializer rows in a BAP capture."""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from difflib import SequenceMatcher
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


OFFER_TAIL = bytes.fromhex("030000000040000811c9dc50")
ORDINARY_TAIL = bytes.fromhex("0c0000000100002047277140")


@dataclass(frozen=True)
class MaterializerRow:
    frame: Frame
    token: bytes
    body: bytes
    trailer: bytes


def sha8(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()[:8]


def parse_int(text: str) -> int:
    return int(text, 0)


def parse_hex(text: str) -> bytes:
    return bytes.fromhex(text)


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


def tail_class(body: bytes) -> str:
    if body.endswith(OFFER_TAIL):
        return "offer-tail"
    if body.endswith(ORDINARY_TAIL):
        return "ordinary-tail"
    return "other-tail"


def word_at(data: bytes, offset: int) -> str:
    if offset + 4 <= len(data):
        return f"0x{int.from_bytes(data[offset:offset + 4], 'big'):08x}"
    if offset < len(data):
        return "0x" + data[offset:].hex()
    return "-"


def iter_materializers(frames: list[Frame], args: argparse.Namespace) -> list[MaterializerRow]:
    rows: list[MaterializerRow] = []
    focus_orders = set(args.frame_order)
    tokens = {parse_hex(item) for item in args.selected_account_token}
    contains = [parse_hex(item) for item in args.contains]

    for frame in frames:
        env = selected_account_envelope(frame)
        if env is None:
            continue
        if frame.direction != "server_to_client" or frame.id != 0x09 or env.kind != 0x0B:
            continue
        if not in_clock_window(frame, frames, args):
            continue
        if focus_orders and frame.frame_order not in focus_orders:
            continue
        if tokens and env.token not in tokens:
            continue
        if args.body_len is not None and len(env.body) != args.body_len:
            continue
        if args.tail_class != "any" and tail_class(env.body) != args.tail_class:
            continue
        if any(needle not in env.body and needle not in env.trailer for needle in contains):
            continue
        rows.append(MaterializerRow(frame=frame, token=env.token, body=env.body, trailer=env.trailer))
    return rows


def row_label(row: MaterializerRow) -> str:
    frame = row.frame
    return f"{frame_clock(frame)}/fo{frame.frame_order}/ctx{frame.context}"


def print_row(row: MaterializerRow, args: argparse.Namespace) -> None:
    body = row.body
    head = body[: args.preview_bytes].hex()
    tail = body[-args.preview_bytes :].hex() if body else ""
    print(
        f"{row_label(row)} conn={row.frame.conn_index} token={row.token.hex()} "
        f"len={len(body)} sha={sha8(body)} class={tail_class(body)} "
        f"trailer={row.trailer.hex() or '-'}"
    )
    print(f"  head={head}")
    print(f"  tail={tail}")
    if args.show_words:
        offsets = [0x00, 0x04, 0x08, 0x0C, 0x10, 0x14, 0x18, 0x1C, len(body) - 16, len(body) - 12, len(body) - 8, len(body) - 4]
        chunks: list[str] = []
        for offset in offsets:
            if offset < 0:
                continue
            chunks.append(f"+0x{offset:04x}={word_at(body, offset)}")
        print("  words " + " ".join(chunks))


def common_prefix_len(left: bytes, right: bytes) -> int:
    limit = min(len(left), len(right))
    for index in range(limit):
        if left[index] != right[index]:
            return index
    return limit


def common_suffix_len(left: bytes, right: bytes, prefix_len: int) -> int:
    limit = min(len(left), len(right)) - prefix_len
    for count in range(limit):
        if left[len(left) - 1 - count] != right[len(right) - 1 - count]:
            return count
    return limit


def hexdump_range(data: bytes, start: int, end: int, *, max_bytes: int) -> str:
    start = max(0, start)
    end = min(len(data), end)
    if start >= end:
        return "-"
    chunk = data[start:end]
    if len(chunk) <= max_bytes:
        return chunk.hex()
    half = max_bytes // 2
    return f"{chunk[:half].hex()}...{chunk[-half:].hex()}"


def print_word_diff(focus: MaterializerRow, control: MaterializerRow, args: argparse.Namespace) -> None:
    max_len = min(max(len(focus.body), len(control.body)), args.word_diff_limit)
    print("  word diff:")
    for offset in range(0, max_len, 4):
        f_word = word_at(focus.body, offset)
        c_word = word_at(control.body, offset)
        if f_word != c_word:
            print(f"    +0x{offset:04x} focus={f_word} control={c_word}")


def print_sequence_blocks(focus: MaterializerRow, control: MaterializerRow, args: argparse.Namespace) -> None:
    matcher = SequenceMatcher(None, focus.body, control.body, autojunk=False)
    blocks = [block for block in matcher.get_matching_blocks() if block.size >= args.min_block]
    if not blocks:
        print(f"  no matching blocks >= {args.min_block} bytes")
        return
    print(f"  matching blocks >= {args.min_block} bytes:")
    for block in sorted(blocks, key=lambda item: item.size, reverse=True)[: args.max_blocks]:
        shift = block.a - block.b
        print(
            f"    focus+0x{block.a:04x} control+0x{block.b:04x} "
            f"len=0x{block.size:x} shift={shift:+d}"
        )


def print_comparison(focus: MaterializerRow, control: MaterializerRow, args: argparse.Namespace) -> None:
    prefix = common_prefix_len(focus.body, control.body)
    suffix = common_suffix_len(focus.body, control.body, prefix)
    ratio = SequenceMatcher(None, focus.body, control.body, autojunk=False).ratio()
    f_mid_end = len(focus.body) - suffix
    c_mid_end = len(control.body) - suffix
    print()
    print(f"compare focus {row_label(focus)} to control {row_label(control)}")
    print(
        f"  focus_len={len(focus.body)} control_len={len(control.body)} "
        f"ratio={ratio:.3f} common_prefix=0x{prefix:x} common_suffix=0x{suffix:x}"
    )
    print(
        f"  focus_mid[0x{prefix:x}:0x{f_mid_end:x}]="
        f"{hexdump_range(focus.body, prefix, f_mid_end, max_bytes=args.diff_preview_bytes)}"
    )
    print(
        f"  control_mid[0x{prefix:x}:0x{c_mid_end:x}]="
        f"{hexdump_range(control.body, prefix, c_mid_end, max_bytes=args.diff_preview_bytes)}"
    )
    print_sequence_blocks(focus, control, args)
    if args.word_diff:
        print_word_diff(focus, control, args)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", type=Path)
    parser.add_argument("--start", help="HH:MM:SS[.sss] start clock")
    parser.add_argument("--end", help="HH:MM:SS[.sss] end clock")
    parser.add_argument("--selected-account-token", action="append", default=[], help="hex token filter")
    parser.add_argument("--frame-order", type=parse_int, action="append", default=[], help="exact frame_order filter")
    parser.add_argument("--body-len", type=int)
    parser.add_argument("--tail-class", choices=("any", "offer-tail", "ordinary-tail", "other-tail"), default="any")
    parser.add_argument("--contains", action="append", default=[], help="hex sequence in body/trailer")
    parser.add_argument("--focus-frame-order", type=parse_int, help="frame_order to compare from")
    parser.add_argument("--control-frame-order", type=parse_int, action="append", default=[], help="frame_order to compare to")
    parser.add_argument("--preview-bytes", type=int, default=16)
    parser.add_argument("--diff-preview-bytes", type=int, default=96)
    parser.add_argument("--min-block", type=parse_int, default=0x40)
    parser.add_argument("--max-blocks", type=int, default=8)
    parser.add_argument("--show-words", action="store_true")
    parser.add_argument("--word-diff", action="store_true")
    parser.add_argument("--word-diff-limit", type=parse_int, default=0x80)
    args = parser.parse_args()

    frames = load_frames(args.jsonl)
    rows = iter_materializers(frames, args)
    by_order = {row.frame.frame_order: row for row in rows}

    if args.focus_frame_order is not None and args.focus_frame_order not in by_order:
        for frame in frames:
            env = selected_account_envelope(frame)
            if (
                env is not None
                and frame.frame_order == args.focus_frame_order
                and frame.direction == "server_to_client"
                and frame.id == 0x09
                and env.kind == 0x0B
            ):
                by_order[frame.frame_order] = MaterializerRow(frame=frame, token=env.token, body=env.body, trailer=env.trailer)
                break
    for order in args.control_frame_order:
        if order in by_order:
            continue
        for frame in frames:
            env = selected_account_envelope(frame)
            if (
                env is not None
                and frame.frame_order == order
                and frame.direction == "server_to_client"
                and frame.id == 0x09
                and env.kind == 0x0B
            ):
                by_order[frame.frame_order] = MaterializerRow(frame=frame, token=env.token, body=env.body, trailer=env.trailer)
                break

    rows = sorted(by_order.values(), key=lambda row: row.frame.frame_ts or 0.0)
    print(f"{args.jsonl}: selected-account 0x0b materializers={len(rows)}")
    for row in rows:
        print_row(row, args)

    if args.focus_frame_order is None:
        return 0
    focus = by_order.get(args.focus_frame_order)
    if focus is None:
        raise SystemExit(f"focus frame_order {args.focus_frame_order} was not found")

    if args.control_frame_order:
        controls = [by_order[order] for order in args.control_frame_order if order in by_order and order != args.focus_frame_order]
    else:
        controls = [row for row in rows if row.frame.frame_order != args.focus_frame_order]
    for control in controls:
        print_comparison(focus, control, args)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
