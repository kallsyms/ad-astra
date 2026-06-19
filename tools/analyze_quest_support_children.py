#!/usr/bin/env python3
"""Summarize child-reference graphs for quest support rows.

This is a narrow package-side helper for the active quest/runtime bridge work.
It compares 0x80aa.... support rows such as observed active quest rows and
Black Garden candidates, then follows the main child-reference slots one hop
or two hops through already-extracted package rows.
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass
import hashlib
from pathlib import Path
import re
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from analyze_pkg_support_child_rows import tail_candidate  # noqa: E402
from scan_pkg_row_refs import iter_bins, ref_label  # noqa: E402


ROW_NAME_RE = re.compile(
    r"^(?P<tag>[0-9a-fA-F]{8})_ref-(?P<ref>[0-9a-fA-F]{8})_type-"
    r"(?P<type>[0-9a-fA-F]{2})_subtype-(?P<subtype>[0-9a-fA-F]{2})\.bin$"
)

SUPPORT_CHILD_OFFSETS = (0x18, 0x1C, 0x60, 0x64)
HEADER_WORD_OFFSETS = (
    0x00,
    0x04,
    0x08,
    0x0C,
    0x10,
    0x14,
    0x18,
    0x1C,
    0x28,
    0x2C,
    0x30,
    0x34,
    0x40,
    0x48,
    0x60,
    0x64,
    0x70,
)


@dataclass(frozen=True)
class Row:
    path: Path
    tag: int
    ref: int
    row_type: int
    subtype: int
    data: bytes

    @property
    def sha8(self) -> str:
        return hashlib.sha1(self.data).hexdigest()[:8]


def parse_int(text: str) -> int:
    return int(text, 0)


def parse_row(path: Path) -> Row | None:
    match = ROW_NAME_RE.match(path.name)
    if match is None:
        return None
    return Row(
        path=path,
        tag=int(match.group("tag"), 16),
        ref=int(match.group("ref"), 16),
        row_type=int(match.group("type"), 16),
        subtype=int(match.group("subtype"), 16),
        data=path.read_bytes(),
    )


def collect_rows(paths: list[Path]) -> dict[int, Row]:
    rows: dict[int, Row] = {}
    for path in iter_bins(paths):
        row = parse_row(path)
        if row is None:
            continue
        rows.setdefault(row.tag, row)
    return rows


def word_at(data: bytes, offset: int) -> int | None:
    if offset < 0 or len(data) < offset + 4:
        return None
    return int.from_bytes(data[offset : offset + 4], "big")


def fmt_word(value: int | None) -> str:
    if value is None:
        return "-"
    return f"0x{value:08x}"


def row_label(row: Row | None) -> str:
    if row is None:
        return "-"
    return (
        f"0x{row.tag:08x}/ref=0x{row.ref:08x}{ref_label(row.ref)}/type=0x{row.row_type:02x}/"
        f"sub=0x{row.subtype:02x}/len=0x{len(row.data):x}/sha={row.sha8}"
    )


def find_anchor_hits(data: bytes, anchors: list[int], max_hits: int) -> list[str]:
    hits: list[str] = []
    for anchor in anchors:
        be = anchor.to_bytes(4, "big")
        le = anchor.to_bytes(4, "little")
        be_offsets = find_bytes(data, be, max_hits)
        le_offsets = find_bytes(data, le, max_hits) if le != be else []
        if be_offsets:
            hits.append(f"0x{anchor:08x}:be@{fmt_offsets(be_offsets)}")
        if le_offsets:
            hits.append(f"0x{anchor:08x}:le@{fmt_offsets(le_offsets)}")
    return hits


def find_bytes(data: bytes, needle: bytes, max_hits: int) -> list[int]:
    offsets: list[int] = []
    start = 0
    while True:
        found = data.find(needle, start)
        if found < 0:
            return offsets
        offsets.append(found)
        if len(offsets) >= max_hits:
            return offsets
        start = found + 1


def fmt_offsets(offsets: list[int]) -> str:
    return ",".join(f"0x{offset:x}" for offset in offsets)


def ref_targets(row: Row) -> list[int]:
    targets: list[int] = []
    if row.ref != 0xFFFFFFFF:
        targets.append(row.ref)
    for offset in range(0, max(0, len(row.data) - 3), 4):
        value = word_at(row.data, offset)
        if value is not None and (value & 0xFFFF0000) in (0x80AA0000, 0x80A50000, 0x80A60000, 0x80D00000, 0x81060000):
            targets.append(value)
    seen: dict[int, None] = {}
    for target in targets:
        seen.setdefault(target, None)
    return list(seen)


def print_child(
    rows: dict[int, Row],
    parent: Row,
    offset: int,
    anchors: list[int],
    max_hits: int,
    depth: int,
) -> None:
    tag = word_at(parent.data, offset)
    child = rows.get(tag) if tag is not None else None
    print(f"  child@0x{offset:02x} tag={fmt_word(tag)} row={row_label(child)}")
    if child is None:
        return
    hits = find_anchor_hits(child.data, anchors, max_hits)
    if hits:
        print(f"    anchor_hits={' ; '.join(hits)}")
    else:
        print("    anchor_hits=-")
    if depth <= 1:
        return
    targets = ref_targets(child)
    if not targets:
        return
    printed = 0
    for target in targets:
        target_row = rows.get(target)
        if target_row is None:
            continue
        target_hits = find_anchor_hits(target_row.data, anchors, max_hits)
        suffix = f" anchor_hits={' ; '.join(target_hits)}" if target_hits else " anchor_hits=-"
        print(f"    ref row={row_label(target_row)}{suffix}")
        printed += 1
        if printed >= 8:
            remaining = len([target for target in targets if rows.get(target) is not None]) - printed
            if remaining > 0:
                print(f"    ... +{remaining} resolved ref rows")
            break


def print_support_row(rows: dict[int, Row], kind: int, anchors: list[int], max_hits: int, depth: int) -> None:
    tag = kind if (kind & 0xFFFF0000) else 0x80AA0000 | (kind & 0xFFFF)
    row = rows.get(tag)
    print(f"support kind=0x{kind & 0xffff:04x} tag=0x{tag:08x} row={row_label(row)}")
    if row is None:
        return
    tail = tail_candidate(row.ref, row.data)
    words = " ".join(f"w{offset:02x}={fmt_word(word_at(row.data, offset))}" for offset in HEADER_WORD_OFFSETS)
    print(f"  tail_candidate={'-' if tail is None else f'0x{tail:04x}'} {words}")
    hits = find_anchor_hits(row.data, anchors, max_hits)
    print(f"  support_anchor_hits={' ; '.join(hits) if hits else '-'}")
    for offset in SUPPORT_CHILD_OFFSETS:
        print_child(rows, row, offset, anchors, max_hits, depth)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("row_dir", nargs="+", type=Path, help="extracted package row files or directories")
    parser.add_argument("--kind", action="append", type=parse_int, default=[], help="support low-word or full tag to inspect")
    parser.add_argument("--anchor", action="append", type=parse_int, default=[], help="32-bit title/activity/support value to search for")
    parser.add_argument("--max-hits", type=int, default=6)
    parser.add_argument("--depth", type=int, default=2, help="resolved child-reference depth, 1 or 2")
    args = parser.parse_args()

    if not args.kind:
        parser.error("provide at least one --kind")

    rows = collect_rows(args.row_dir)
    print(f"rows={len(rows)} anchors={len(args.anchor)}")
    for kind in args.kind:
        print_support_row(rows, kind, args.anchor, args.max_hits, max(1, args.depth))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
