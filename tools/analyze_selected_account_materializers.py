#!/usr/bin/env python3
"""Compare selected-account 0x0b materializer rows in a BAP capture."""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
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


def parse_family_filter(text: str) -> str:
    if "/" not in text:
        raise argparse.ArgumentTypeError("family must be WORD/WORD, e.g. 0x05401d16/0x40aff800")
    left, right = text.split("/", 1)
    return f"0x{int(left, 0):08x}/0x{int(right, 0):08x}"


def iter_jsonl_paths(paths: list[Path], traffic_roots: list[Path]) -> list[Path]:
    seen: set[Path] = set()
    out: list[Path] = []
    for path in paths:
        children = sorted(path.rglob("decrypted_bap.jsonl")) if path.is_dir() else [path]
        for child in children:
            if child not in seen:
                seen.add(child)
                out.append(child)
    for root in traffic_roots:
        for child in sorted(root.rglob("decrypted_bap.jsonl")):
            if child not in seen:
                seen.add(child)
                out.append(child)
    return out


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


def family_key(body: bytes) -> str:
    if len(body) < 0x10:
        return "-"
    return f"{word_at(body, 0x08)}/{word_at(body, 0x0C)}"


def branch_suffix(body: bytes) -> str:
    return body[-12:].hex() if len(body) >= 12 else body.hex()


def previous_client_request(frames: list[Frame], row: MaterializerRow, window_seconds: float) -> Frame | None:
    if row.frame.frame_ts is None:
        return None
    for frame in reversed(frames):
        if frame.frame_ts is None or frame.frame_ts >= row.frame.frame_ts:
            continue
        if row.frame.frame_ts - frame.frame_ts > window_seconds:
            return None
        if frame.conn_index != row.frame.conn_index:
            continue
        if frame.direction != "client_to_server" or frame.id != 0x08:
            continue
        if selected_account_envelope(frame) is None:
            continue
        return frame
    return None


def summarize_client_request(frame: Frame | None, row: MaterializerRow) -> str:
    if frame is None:
        return "prev_client=-"
    env = selected_account_envelope(frame)
    if env is None:
        return "prev_client=not-selected-account"
    delta_ms = "-"
    if frame.frame_ts is not None and row.frame.frame_ts is not None:
        delta_ms = f"{(row.frame.frame_ts - frame.frame_ts) * 1000:.1f}ms"
    return (
        f"prev_client=-{delta_ms}:fo{frame.frame_order}:ctx{frame.context}:"
        f"kind=0x{env.kind:02x}:body_len={len(env.body)}:"
        f"trailer={env.trailer.hex() or '-'}:suffix={branch_suffix(env.body)}"
    )


def iter_materializers(frames: list[Frame], args: argparse.Namespace) -> list[MaterializerRow]:
    rows: list[MaterializerRow] = []
    focus_orders = set(args.frame_order)
    tokens = {parse_hex(item) for item in args.selected_account_token}
    contains = [parse_hex(item) for item in args.contains]
    family_filters = set(args.only_family)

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
        if family_filters and family_key(env.body) not in family_filters:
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
        f"len={len(body)} sha={sha8(body)} family={family_key(body)} class={tail_class(body)} "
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


def print_family_summary(rows: list[MaterializerRow], frames: list[Frame], args: argparse.Namespace) -> None:
    groups: dict[str, list[MaterializerRow]] = defaultdict(list)
    for row in rows:
        groups[family_key(row.body)].append(row)

    print()
    print("family summary:")
    for family, family_rows in sorted(
        groups.items(),
        key=lambda item: (-(len(item[1])), item[0]),
    ):
        if len(family_rows) < args.family_min_count:
            continue
        classes = Counter(tail_class(row.body) for row in family_rows)
        class_text = ",".join(f"{key}:{classes[key]}" for key in sorted(classes))
        print(f"family={family} count={len(family_rows)} classes={class_text}")
        for row in sorted(family_rows, key=lambda item: item.frame.frame_ts or 0.0):
            prev = previous_client_request(frames, row, args.previous_client_window)
            print(
                f"  {row_label(row)} conn={row.frame.conn_index} "
                f"len={len(row.body)} class={tail_class(row.body)} sha={sha8(row.body)} "
                f"w00={word_at(row.body, 0x00)} w04={word_at(row.body, 0x04)} "
                f"w10={word_at(row.body, 0x10)} w14={word_at(row.body, 0x14)} "
                f"w1c={word_at(row.body, 0x1C)} w20={word_at(row.body, 0x20)} "
                f"w24={word_at(row.body, 0x24)} w28={word_at(row.body, 0x28)} "
                f"w2c={word_at(row.body, 0x2C)} "
                f"{summarize_client_request(prev, row)}"
            )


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
    parser.add_argument("jsonl", nargs="*", type=Path)
    parser.add_argument("--traffic-root", action="append", type=Path, default=[])
    parser.add_argument("--start", help="HH:MM:SS[.sss] start clock")
    parser.add_argument("--end", help="HH:MM:SS[.sss] end clock")
    parser.add_argument("--selected-account-token", action="append", default=[], help="hex token filter")
    parser.add_argument("--frame-order", type=parse_int, action="append", default=[], help="exact frame_order filter")
    parser.add_argument("--body-len", type=int)
    parser.add_argument("--tail-class", choices=("any", "offer-tail", "ordinary-tail", "other-tail"), default="any")
    parser.add_argument(
        "--only-family",
        action="append",
        type=parse_family_filter,
        default=[],
        metavar="WORD/WORD",
        help="only include materializers whose body words 0x08/0x0c match this family",
    )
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
    parser.add_argument("--family-summary", action="store_true", help="group rows by body words 0x08/0x0c")
    parser.add_argument("--family-min-count", type=int, default=1)
    parser.add_argument(
        "--previous-client-window",
        type=float,
        default=1.2,
        help="seconds before each materializer for --family-summary previous request",
    )
    parser.add_argument("--summary-only", action="store_true", help="print aggregate summaries without per-row dumps")
    parser.add_argument("--only-nonempty", action="store_true", help="suppress capture paths with zero matching rows")
    args = parser.parse_args()

    paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    if not paths:
        raise SystemExit("provide at least one jsonl path, directory, or --traffic-root")

    printed_any = False
    for path in paths:
        frames = load_frames(path)
        rows = iter_materializers(frames, args)
        if args.only_nonempty and not rows:
            continue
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
                    row = MaterializerRow(frame=frame, token=env.token, body=env.body, trailer=env.trailer)
                    if not args.only_family or family_key(row.body) in set(args.only_family):
                        by_order[frame.frame_order] = row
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
                    row = MaterializerRow(frame=frame, token=env.token, body=env.body, trailer=env.trailer)
                    if not args.only_family or family_key(row.body) in set(args.only_family):
                        by_order[frame.frame_order] = row
                    break

        if args.focus_frame_order is not None and args.control_frame_order:
            wanted_orders = [args.focus_frame_order, *args.control_frame_order]
            rows = [
                by_order[order]
                for order in wanted_orders
                if order in by_order
            ]
        else:
            rows = sorted(by_order.values(), key=lambda row: row.frame.frame_ts or 0.0)
        if printed_any:
            print()
        printed_any = True
        print(f"{path}: selected-account 0x0b materializers={len(rows)}")
        if not args.summary_only:
            for row in rows:
                print_row(row, args)

        if args.family_summary:
            print_family_summary(rows, frames, args)

        if args.focus_frame_order is None:
            continue
        focus = by_order.get(args.focus_frame_order)
        if focus is None:
            if len(paths) == 1:
                raise SystemExit(f"focus frame_order {args.focus_frame_order} was not found")
            continue

        if args.control_frame_order:
            controls = [by_order[order] for order in args.control_frame_order if order in by_order and order != args.focus_frame_order]
        else:
            controls = [row for row in rows if row.frame.frame_order != args.focus_frame_order]
        for control in controls:
            print_comparison(focus, control, args)
    if args.only_nonempty and not printed_any:
        print("no captures matched selected-account 0x0b materializer filters")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
