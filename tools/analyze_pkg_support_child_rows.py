#!/usr/bin/env python3
"""Summarize extracted 0x80aa support child rows.

This complements analyze_pkg_support_parent_tables.py. It focuses on
0x80801b4c support rows and reports fixed words that have been useful for
quest-runtime work:

- word +0x0c and +0x70, where observed support rows carry family IDs;
- word +0x34 and +0x48, which can derive a diagnostic runtime tail selector
  for the two-part support-row layout;
- exact target-word payload occurrences.
"""

from __future__ import annotations

import argparse
from pathlib import Path
from typing import Iterable

from scan_pkg_row_refs import iter_bins, parse_row_name


def parse_int(text: str) -> int:
    return int(text, 0)


def word_at(data: bytes, offset: int) -> int | None:
    if offset + 4 > len(data):
        return None
    return int.from_bytes(data[offset : offset + 4], "big")


def format_word(value: int | None) -> str:
    if value is None:
        return "-"
    return f"0x{value:08x}"


def find_offsets(data: bytes, needle: bytes) -> list[int]:
    out: list[int] = []
    start = 0
    while True:
        offset = data.find(needle, start)
        if offset < 0:
            return out
        out.append(offset)
        start = offset + 1


SUPPORT_REF = 0x80801B4C


def tail_candidate(ref: int | None, data: bytes) -> int | None:
    if ref != SUPPORT_REF or word_at(data, 0x04) != 2:
        return None
    w34 = word_at(data, 0x34)
    w48 = word_at(data, 0x48)
    if w34 is None or w48 is None:
        return None
    return ((((w34 >> 16) & 0xFFFF) + ((w48 >> 16) & 0xFFFF) + 1) << 3) | (w48 & 0x7)


def target_hit_texts(data: bytes, targets: Iterable[int]) -> list[str]:
    hit_texts: list[str] = []
    for target in targets:
        be_offsets = find_offsets(data, target.to_bytes(4, "big"))
        le_offsets = find_offsets(data, target.to_bytes(4, "little"))
        if be_offsets:
            hit_texts.append(f"0x{target:08x}:be@" + ",".join(f"0x{o:x}" for o in be_offsets[:8]))
        if le_offsets and target.to_bytes(4, "little") != target.to_bytes(4, "big"):
            hit_texts.append(f"0x{target:08x}:le@" + ",".join(f"0x{o:x}" for o in le_offsets[:8]))
    return hit_texts


def family_hit_text(data: bytes, families: Iterable[int]) -> str:
    family_set = {family & 0xFFFFFFFF for family in families}
    hits = []
    for offset in (0x0C, 0x70):
        value = word_at(data, offset)
        if value in family_set:
            hits.append(f"+0x{offset:x}=0x{value:08x}")
    return ",".join(hits) if hits else "-"


def summarize_path(
    path: Path,
    targets: Iterable[int],
    families: Iterable[int],
    *,
    only_target_hits: bool,
    only_family_hits: bool,
) -> None:
    parsed = parse_row_name(path)
    data = path.read_bytes()
    hit_texts = target_hit_texts(data, targets)
    if only_target_hits and not hit_texts:
        return
    family_hits = family_hit_text(data, families)
    if only_family_hits and family_hits == "-":
        return

    tag_text = "tag=- ref=-"
    kind_text = "kind=-"
    ref: int | None = None
    if parsed is not None:
        tag, ref = parsed
        tag_text = f"tag=0x{tag:08x} ref=0x{ref:08x}"
        kind_text = f"kind=0x{tag & 0xFFFF:04x}"

    tail = tail_candidate(ref, data)
    if tail is None:
        tail_text = "two_part_tail_candidate=-"
    else:
        tail_text = f"two_part_tail_candidate=0x{tail:04x} index=0x{tail >> 3:04x} flags=0x{tail & 7:x}"

    hits = ";".join(hit_texts) if hit_texts else "-"

    print(
        f"{path} {tag_text} len=0x{len(data):x} {kind_text} "
        f"w04={format_word(word_at(data, 0x04))} "
        f"w0c={format_word(word_at(data, 0x0c))} "
        f"w34={format_word(word_at(data, 0x34))} "
        f"w48={format_word(word_at(data, 0x48))} "
        f"w70={format_word(word_at(data, 0x70))} "
        f"{tail_text} family_hits={family_hits} hits={hits}"
    )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("paths", nargs="+", type=Path, help="extracted .bin row files or directories")
    parser.add_argument(
        "--kind",
        action="append",
        type=parse_int,
        default=[],
        help="low 16-bit compact kind/tag to include; may be repeated",
    )
    parser.add_argument(
        "--tag",
        action="append",
        type=parse_int,
        default=[],
        help="full 32-bit package tag to include; may be repeated",
    )
    parser.add_argument(
        "--target",
        action="append",
        type=parse_int,
        default=[],
        help="32-bit value to search for in each row; may be repeated",
    )
    parser.add_argument(
        "--family",
        action="append",
        type=parse_int,
        default=[],
        help="32-bit support family value to match at fixed support offsets +0x0c/+0x70; may be repeated",
    )
    parser.add_argument(
        "--only-target-hits",
        action="store_true",
        help="print only rows that contain at least one --target value",
    )
    parser.add_argument(
        "--only-family-hits",
        action="store_true",
        help="print only rows whose fixed support family offsets match at least one --family value",
    )
    args = parser.parse_args()

    targets = [target & 0xFFFFFFFF for target in args.target]
    if args.only_target_hits and not targets:
        parser.error("--only-target-hits requires at least one --target")
    families = [family & 0xFFFFFFFF for family in args.family]
    if args.only_family_hits and not families:
        parser.error("--only-family-hits requires at least one --family")

    kinds = {kind & 0xFFFF for kind in args.kind}
    tags = {tag & 0xFFFFFFFF for tag in args.tag}
    for path in iter_bins(args.paths):
        parsed = parse_row_name(path)
        if kinds or tags:
            if parsed is None:
                continue
            tag, _ = parsed
            if kinds and (tag & 0xFFFF) not in kinds:
                continue
            if tags and tag not in tags:
                continue
        summarize_path(
            path,
            targets,
            families,
            only_target_hits=args.only_target_hits,
            only_family_hits=args.only_family_hits,
        )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
