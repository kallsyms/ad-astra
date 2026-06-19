#!/usr/bin/env python3
"""Summarize extracted package support parent-table rows.

This is intentionally small and pattern-oriented. It does not attempt to decode
the whole Tiger schema; it reports the table shapes that matter for quest
runtime selector work:

- all 0x80aa.... tag references and offsets;
- long flat runs of adjacent 0x80aa tags;
- repeated 0x24-byte records whose first word is a 0x80aa tag.
"""

from __future__ import annotations

import argparse
from collections import Counter
from dataclasses import dataclass
from pathlib import Path
from typing import Iterable

from scan_pkg_row_refs import iter_bins, parse_row_name, ref_label


def parse_int(text: str) -> int:
    return int(text, 0)


def word_at(data: bytes, offset: int) -> int:
    return int.from_bytes(data[offset : offset + 4], "big")


def is_80aa_tag(value: int) -> bool:
    return (value & 0xFFFF0000) == 0x80AA0000


@dataclass(frozen=True)
class TagHit:
    offset: int
    tag: int


@dataclass(frozen=True)
class RecordGroup:
    start: int
    stride: int
    count: int
    words: int
    records: list[tuple[int, list[int]]]


def tag_hits(data: bytes) -> list[TagHit]:
    out: list[TagHit] = []
    for offset in range(0, len(data) - 3, 4):
        value = word_at(data, offset)
        if is_80aa_tag(value):
            out.append(TagHit(offset, value))
    return out


def flat_runs(hits: list[TagHit], *, min_count: int = 6) -> list[list[TagHit]]:
    runs: list[list[TagHit]] = []
    current: list[TagHit] = []
    for hit in hits:
        if not current:
            current = [hit]
            continue
        prev = current[-1]
        if hit.offset == prev.offset + 4 and hit.tag == prev.tag + 1:
            current.append(hit)
            continue
        if len(current) >= min_count:
            runs.append(current)
        current = [hit]
    if len(current) >= min_count:
        runs.append(current)
    return runs


def record_groups(data: bytes, *, stride: int = 0x24, min_count: int = 3) -> list[RecordGroup]:
    groups: list[RecordGroup] = []
    for start in range(0, max(0, len(data) - stride + 1), 4):
        records: list[tuple[int, list[int]]] = []
        offset = start
        while offset + stride <= len(data):
            first = word_at(data, offset)
            if not is_80aa_tag(first):
                break
            words = [word_at(data, offset + i * 4) for i in range(stride // 4)]
            # Avoid reporting every 0x24th element of a flat 0x80aa tag array
            # as if it were a structured record table.
            if len(records) > 0 and is_80aa_tag(words[1]):
                break
            records.append((offset, words))
            offset += stride
        if len(records) >= min_count:
            groups.append(RecordGroup(start=start, stride=stride, count=len(records), words=stride // 4, records=records))
    # Prefer the longest group, then suppress shifted subgroups that start on a
    # later record boundary inside that same table.
    groups.sort(key=lambda group: (-group.count, group.start))
    deduped: list[RecordGroup] = []
    covered_offsets: set[int] = set()
    for group in groups:
        offsets = {offset for offset, _ in group.records}
        if offsets.issubset(covered_offsets):
            continue
        covered_offsets.update(offsets)
        deduped.append(group)
    return deduped


def format_tag_list(tags: Iterable[int]) -> str:
    return ",".join(f"0x{tag:08x}" for tag in tags)


def child_tags(data: bytes) -> set[int]:
    children: set[int] = set()
    for run in flat_runs(tag_hits(data)):
        children.update(hit.tag for hit in run)
    for group in record_groups(data):
        children.update(words[0] for _, words in group.records)
    return children


def has_target(
    parsed: tuple[int, int] | None,
    hits: list[TagHit],
    groups: list[RecordGroup],
    target_tags: set[int],
) -> bool:
    if not target_tags:
        return True
    if parsed is not None and parsed[0] in target_tags:
        return True
    if any(hit.tag in target_tags for hit in hits):
        return True
    return any(words[0] in target_tags for group in groups for _, words in group.records)


def summarize_path(
    path: Path,
    target_tags: set[int],
    *,
    show_records: bool,
    only_target_hits: bool,
) -> None:
    data = path.read_bytes()
    parsed = parse_row_name(path)
    hits = tag_hits(data)
    runs = flat_runs(hits)
    groups = record_groups(data)
    if only_target_hits and not has_target(parsed, hits, groups, target_tags):
        return

    if parsed is None:
        print(f"path={path} len=0x{len(data):x}")
    else:
        tag, ref = parsed
        print(f"path={path} tag=0x{tag:08x} ref=0x{ref:08x}{ref_label(ref)} len=0x{len(data):x}")

    print(f"  tag_refs={len(hits)}")
    if hits:
        counts = Counter(hit.tag for hit in hits)
        for tag, count in sorted(counts.items()):
            offsets = [hit.offset for hit in hits if hit.tag == tag]
            marker = " target" if tag in target_tags else ""
            offset_text = ",".join(f"0x{offset:x}" for offset in offsets[:12])
            if len(offsets) > 12:
                offset_text += f",...(+{len(offsets) - 12})"
            print(f"    tag=0x{tag:08x} count={count} offsets={offset_text}{marker}")

    for run in runs:
        print(
            "  flat_run "
            f"start=0x{run[0].offset:x} count={len(run)} "
            f"first=0x{run[0].tag:08x} last=0x{run[-1].tag:08x}"
        )

    for group in groups[:4]:
        counts = Counter(words[0] for _, words in group.records)
        print(
            "  record_group "
            f"start=0x{group.start:x} stride=0x{group.stride:x} "
            f"records={group.count} unique_tags={len(counts)}"
        )
        for tag, count in sorted(counts.items()):
            marker = " target" if tag in target_tags else ""
            print(f"    record_tag=0x{tag:08x} count={count}{marker}")
        if show_records:
            for offset, words in group.records:
                if not target_tags or words[0] in target_tags:
                    print(f"    record@0x{offset:x} " + " ".join(f"{word:08x}" for word in words))


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("paths", nargs="+", type=Path, help="extracted .bin row files or directories")
    parser.add_argument(
        "--target-tag",
        action="append",
        type=parse_int,
        default=[],
        help="highlight this full 0x80aa.... tag; may be repeated",
    )
    parser.add_argument(
        "--show-records",
        action="store_true",
        help="print record words for target records; if no targets are supplied, print all records",
    )
    parser.add_argument(
        "--only-target-hits",
        action="store_true",
        help="print only rows whose filename tag, embedded tag refs, or record tags match --target-tag",
    )
    parser.add_argument(
        "--child-tags-only",
        action="store_true",
        help="print unique flat-run/record child tags as space-separated 8-digit hex values and exit",
    )
    args = parser.parse_args()

    target_tags = {tag & 0xFFFFFFFF for tag in args.target_tag}
    if args.child_tags_only:
        tags: set[int] = set()
        for path in iter_bins(args.paths):
            tags.update(child_tags(path.read_bytes()))
        print(" ".join(f"{tag:08x}" for tag in sorted(tags)))
        return 0

    for path in iter_bins(args.paths):
        summarize_path(
            path,
            target_tags,
            show_records=args.show_records,
            only_target_hits=args.only_target_hits,
        )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
