#!/usr/bin/env python3
"""Compare raw selected-character reference windows between two captures."""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from summarize_selected_refs import (  # noqa: E402
    RawSelectedRefHit,
    collect_runtime_key_contexts,
    iter_selected_bodies,
    scan_raw_selected_refs,
)


@dataclass(frozen=True)
class Snapshot:
    label: str
    path: Path
    context: int
    sequence: int
    body: bytes
    hits: list[RawSelectedRefHit]


def parse_int(text: str) -> int:
    return int(text, 0)


def load_snapshot(path: Path, context: int, label: str, kind_min: int, kind_max: int) -> Snapshot:
    matches = list(iter_selected_bodies(path, {context}))
    if len(matches) != 1:
        raise SystemExit(f"{path}: expected one selected body for context {context}, found {len(matches)}")
    found_context, sequence, body = matches[0]
    keys = set(collect_runtime_key_contexts(path))
    hits = scan_raw_selected_refs(
        body,
        keys,
        kind_min=kind_min,
        kind_max=kind_max,
        show_invalid=False,
    )
    return Snapshot(
        label=label,
        path=path,
        context=found_context,
        sequence=sequence,
        body=body,
        hits=hits,
    )


def fmt_meta(hit: RawSelectedRefHit) -> str:
    return ",".join("-" if value is None else str(value) for value in hit.meta)


def print_snapshot(snapshot: Snapshot) -> None:
    print(
        f"{snapshot.label}: path={snapshot.path} ctx={snapshot.context} "
        f"seq=0x{snapshot.sequence:x} len={len(snapshot.body)} raw_hits={len(snapshot.hits)}"
    )
    for hit in snapshot.hits:
        print(
            f"  bit=0x{hit.bit:x} byte=0x{hit.bit // 8:x} end=0x{hit.end_bit:x} "
            f"kind=0x{hit.kind:04x} key=0x{hit.key:016x} meta={fmt_meta(hit)}"
        )


def diff_spans(left: bytes, right: bytes) -> list[tuple[int, int]]:
    limit = min(len(left), len(right))
    spans: list[tuple[int, int]] = []
    start: int | None = None
    for offset in range(limit):
        if left[offset] != right[offset]:
            if start is None:
                start = offset
            continue
        if start is not None:
            spans.append((start, offset))
            start = None
    if start is not None:
        spans.append((start, limit))
    return spans


def print_diff_summary(left: Snapshot, right: Snapshot, max_spans: int) -> None:
    spans = diff_spans(left.body, right.body)
    print(
        f"diff: spans={len(spans)} common_len={min(len(left.body), len(right.body))} "
        f"right_extra={len(right.body) - len(left.body)}"
    )
    if not spans or max_spans <= 0:
        return
    head = spans[:max_spans]
    tail = spans[-max_spans:] if len(spans) > max_spans else []
    print("diff_first:")
    for start, end in head:
        print(f"  0x{start:x}..0x{end:x} len=0x{end - start:x}")
    if tail:
        print("diff_last:")
        for start, end in tail:
            print(f"  0x{start:x}..0x{end:x} len=0x{end - start:x}")


def hit_window(snapshot: Snapshot, padding_bits: int) -> tuple[int, int] | None:
    if not snapshot.hits:
        return None
    start_bit = max(0, min(hit.bit for hit in snapshot.hits) - padding_bits)
    end_bit = min(len(snapshot.body) * 8, max(hit.end_bit for hit in snapshot.hits) + padding_bits)
    return start_bit // 8, (end_bit + 7) // 8


def print_hit_window(snapshot: Snapshot, padding_bits: int, hex_limit: int) -> None:
    window = hit_window(snapshot, padding_bits)
    if window is None:
        print(f"{snapshot.label}_window: -")
        return
    start, end = window
    print(f"{snapshot.label}_window: bytes=0x{start:x}..0x{end:x} len=0x{end - start:x}")
    if hex_limit <= 0:
        return
    shown_end = min(end, start + hex_limit)
    for offset in range(start, shown_end, 16):
        print(f"  {offset:04x}: {snapshot.body[offset:offset + 16].hex()}")
    if shown_end < end:
        print("  ...")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("left_jsonl", type=Path)
    parser.add_argument("right_jsonl", type=Path)
    parser.add_argument("--left-label", default="left")
    parser.add_argument("--right-label", default="right")
    parser.add_argument("--left-context", type=parse_int, required=True)
    parser.add_argument("--right-context", type=parse_int, required=True)
    parser.add_argument("--kind-min", type=parse_int, default=0x9700)
    parser.add_argument("--kind-max", type=parse_int, default=0x98FF)
    parser.add_argument("--window-padding-bits", type=parse_int, default=0x100)
    parser.add_argument("--max-diff-spans", type=int, default=12)
    parser.add_argument(
        "--hex-window-bytes",
        type=parse_int,
        default=0,
        help="print this many bytes from each raw-hit window; 0 prints only ranges",
    )
    args = parser.parse_args()

    left = load_snapshot(
        args.left_jsonl,
        args.left_context,
        args.left_label,
        args.kind_min,
        args.kind_max,
    )
    right = load_snapshot(
        args.right_jsonl,
        args.right_context,
        args.right_label,
        args.kind_min,
        args.kind_max,
    )

    print_snapshot(left)
    print_snapshot(right)
    print_diff_summary(left, right, args.max_diff_spans)
    print_hit_window(left, args.window_padding_bits, args.hex_window_bytes)
    print_hit_window(right, args.window_padding_bits, args.hex_window_bytes)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
