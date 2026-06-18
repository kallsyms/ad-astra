#!/usr/bin/env python3
"""Group 0x0eb6ac38 runtime rows after normalizing known variable fields."""

from __future__ import annotations

import argparse
from collections import defaultdict
import hashlib
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from summarize_runtime_rows import (  # noqa: E402
    COMPACT_KIND_BIT,
    COMPACT_KIND_WIDTH,
    RUNTIME_KEY_BIT,
    TAIL_SELECTOR_OFFSET,
    RuntimeRow,
    fmt_opt_hex,
    iter_runtime_rows,
)


DEFAULT_TAIL = 0xFFFB


def parse_int(text: str) -> int:
    return int(text, 0)


def write_msb_uint_at(data: bytearray, bit: int, width: int, value: int) -> None:
    for offset in range(width):
        pos = bit + width - 1 - offset
        bit_value = (value >> offset) & 1
        mask = 1 << (7 - pos % 8)
        if bit_value:
            data[pos // 8] |= mask
        else:
            data[pos // 8] &= ~mask


def normalized_body(row: RuntimeRow, args: argparse.Namespace) -> bytes:
    body = bytearray(row.body)
    if args.normalize_key and len(body) * 8 >= RUNTIME_KEY_BIT + 64:
        write_msb_uint_at(body, RUNTIME_KEY_BIT, 64, 0)
    if args.normalize_kind and len(body) * 8 >= COMPACT_KIND_BIT + COMPACT_KIND_WIDTH:
        write_msb_uint_at(body, COMPACT_KIND_BIT, COMPACT_KIND_WIDTH, 0)
    if args.normalize_tail and len(body) >= TAIL_SELECTOR_OFFSET + 2:
        body[TAIL_SELECTOR_OFFSET : TAIL_SELECTOR_OFFSET + 2] = b"\x00\x00"
    return bytes(body)


def keep_row(row: RuntimeRow, args: argparse.Namespace) -> bool:
    if args.length is not None and len(row.body) not in args.length:
        return False
    if args.kind is not None and row.compact_kind not in args.kind:
        return False
    if args.non_default_tail and row.tail_selector == DEFAULT_TAIL:
        return False
    if args.default_tail and row.tail_selector != DEFAULT_TAIL:
        return False
    return True


def sha8(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()[:8]


def format_kind_tail(row: RuntimeRow) -> str:
    return f"{fmt_opt_hex(row.compact_kind, 4)}/{fmt_opt_hex(row.tail_selector, 4)}"


def print_group(index: int, rows: list[RuntimeRow], body: bytes, args: argparse.Namespace) -> None:
    pairs = sorted({format_kind_tail(row) for row in rows})
    pair_text = " ".join(pairs[:24])
    if len(pairs) > 24:
        pair_text += f" +{len(pairs) - 24}"
    keys = sorted({row.key for row in rows})
    key_text = " ".join(f"0x{key:016x}" for key in keys[:8])
    if len(keys) > 8:
        key_text += f" +{len(keys) - 8}"
    print(
        f"group={index} rows={len(rows)} len={len(rows[0].body)} "
        f"normalized_sha={sha8(body)} kind_tail_pairs={len(pairs)} {pair_text}"
    )
    print(f"  keys={key_text}")
    if not args.show_examples:
        return
    for row in rows[: args.example_limit]:
        print(
            f"  example {row.path}: ctx={row.context} seq=0x{row.sequence:x} "
            f"frame_order={row.frame_order if row.frame_order is not None else '-'} "
            f"key=0x{row.key:016x} kind_tail={format_kind_tail(row)}"
        )
    if len(rows) > args.example_limit:
        print(f"  ... {len(rows) - args.example_limit} more")


def print_diffs(groups: list[tuple[bytes, list[RuntimeRow]]], args: argparse.Namespace) -> None:
    if not args.show_group_diffs or len(groups) < 2:
        return
    base_body, base_rows = groups[0]
    print()
    print(f"diffs_against_group_0={sha8(base_body)}")
    for index, (body, rows) in enumerate(groups[1:], 1):
        offsets = [offset for offset, (a, b) in enumerate(zip(base_body, body)) if a != b]
        if len(base_body) != len(body):
            offsets.extend(range(min(len(base_body), len(body)), max(len(base_body), len(body))))
        text = " ".join(f"+0x{offset:x}:{base_body[offset]:02x}->{body[offset]:02x}" for offset in offsets[:32] if offset < len(base_body) and offset < len(body))
        if len(offsets) > 32:
            text += f" +{len(offsets) - 32}"
        print(
            f"  group={index} sha={sha8(body)} rows={len(rows)} "
            f"base_rows={len(base_rows)} diff_bytes={len(offsets)} {text}"
        )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", nargs="+", type=Path)
    parser.add_argument("--context", action="append", type=parse_int)
    parser.add_argument("--kind", action="append", type=parse_int)
    parser.add_argument("--length", action="append", type=parse_int, default=[155])
    parser.add_argument("--non-default-tail", action="store_true")
    parser.add_argument("--default-tail", action="store_true")
    parser.add_argument("--no-normalize-key", dest="normalize_key", action="store_false")
    parser.add_argument("--no-normalize-kind", dest="normalize_kind", action="store_false")
    parser.add_argument("--no-normalize-tail", dest="normalize_tail", action="store_false")
    parser.set_defaults(normalize_key=True, normalize_kind=True, normalize_tail=True)
    parser.add_argument("--show-examples", action="store_true")
    parser.add_argument("--example-limit", type=int, default=6)
    parser.add_argument("--show-group-diffs", action="store_true")
    args = parser.parse_args()

    if args.default_tail and args.non_default_tail:
        raise SystemExit("--default-tail and --non-default-tail are mutually exclusive")

    contexts = set(args.context) if args.context else None
    grouped: dict[bytes, list[RuntimeRow]] = defaultdict(list)
    rows = [row for row in iter_runtime_rows(args.jsonl, contexts) if keep_row(row, args)]
    for row in rows:
        grouped[normalized_body(row, args)].append(row)

    print(
        f"rows={len(rows)} groups={len(grouped)} "
        f"normalize_key={args.normalize_key} normalize_kind={args.normalize_kind} "
        f"normalize_tail={args.normalize_tail}"
    )
    groups = sorted(grouped.items(), key=lambda item: (-len(item[1]), sha8(item[0])))
    for index, (body, group_rows) in enumerate(groups):
        print_group(index, group_rows, body, args)
    print_diffs(groups, args)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
