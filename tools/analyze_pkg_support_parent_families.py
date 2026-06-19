#!/usr/bin/env python3
"""Join support parent tables to child support-row family fields."""

from __future__ import annotations

import argparse
from collections import Counter
from dataclasses import dataclass
from pathlib import Path

from analyze_pkg_support_child_rows import SUPPORT_REF, tail_candidate, word_at
from analyze_pkg_support_parent_tables import flat_runs, record_groups, tag_hits
from scan_pkg_row_refs import iter_bins, parse_row_name, ref_label


@dataclass(frozen=True)
class SupportRow:
    tag: int
    ref: int
    length: int
    w04: int | None
    w0c: int | None
    w34: int | None
    w48: int | None
    w70: int | None
    tail: int | None
    path: Path


@dataclass(frozen=True)
class ParentRow:
    tag: int
    ref: int
    data: bytes
    path: Path


def parse_int(text: str) -> int:
    return int(text, 0)


def fmt_tag(tag: int) -> str:
    return f"0x{tag:08x}"


def fmt_word(value: int | None) -> str:
    return "-" if value is None else f"0x{value:08x}"


def fmt_tail(value: int | None) -> str:
    return "-" if value is None else f"0x{value:04x}"


def family_key(row: SupportRow | None) -> str:
    if row is None:
        return "missing"
    return f"{fmt_word(row.w0c)}/{fmt_word(row.w70)}"


def has_target_family(row: SupportRow | None, target_families: set[int]) -> bool:
    if row is None:
        return False
    return any(value in target_families for value in (row.w0c, row.w70))


def collect_support_rows(paths: list[Path]) -> dict[int, SupportRow]:
    rows: dict[int, SupportRow] = {}
    for path in iter_bins(paths):
        parsed = parse_row_name(path)
        if parsed is None:
            continue
        tag, ref = parsed
        data = path.read_bytes()
        if ref != SUPPORT_REF:
            continue
        rows[tag] = SupportRow(
            tag=tag,
            ref=ref,
            length=len(data),
            w04=word_at(data, 0x04),
            w0c=word_at(data, 0x0C),
            w34=word_at(data, 0x34),
            w48=word_at(data, 0x48),
            w70=word_at(data, 0x70),
            tail=tail_candidate(ref, data),
            path=path,
        )
    return rows


def collect_parent_rows(paths: list[Path], parent_tags: set[int]) -> list[ParentRow]:
    rows: list[ParentRow] = []
    for path in iter_bins(paths):
        parsed = parse_row_name(path)
        if parsed is None:
            continue
        tag, ref = parsed
        if parent_tags and tag not in parent_tags:
            continue
        rows.append(ParentRow(tag=tag, ref=ref, data=path.read_bytes(), path=path))
    return sorted(rows, key=lambda row: (row.tag, row.path.as_posix()))


def child_line(
    tag: int,
    support_rows: dict[int, SupportRow],
    target_families: set[int],
    marked_kinds: set[int],
) -> str:
    row = support_rows.get(tag)
    markers: list[str] = []
    if (tag & 0xFFFF) in marked_kinds:
        markers.append("marked")
    if has_target_family(row, target_families):
        markers.append("target_family")
    marker_text = "" if not markers else " " + ",".join(markers)
    if row is None:
        return f"    child={fmt_tag(tag)} kind=0x{tag & 0xffff:04x} support=missing{marker_text}"
    return (
        f"    child={fmt_tag(tag)} kind=0x{tag & 0xffff:04x} "
        f"len=0x{row.length:x} family={family_key(row)} "
        f"w04={fmt_word(row.w04)} tail={fmt_tail(row.tail)}{marker_text}"
    )


def summarize_children(
    parent: ParentRow,
    label: str,
    child_tags: list[int],
    support_rows: dict[int, SupportRow],
    args: argparse.Namespace,
) -> None:
    unique_children = sorted(set(child_tags))
    support_present = [tag for tag in unique_children if tag in support_rows]
    missing = [tag for tag in unique_children if tag not in support_rows]
    family_counts = Counter(family_key(support_rows.get(tag)) for tag in unique_children)
    target_hits = [
        tag
        for tag in unique_children
        if has_target_family(support_rows.get(tag), args.target_family)
    ]
    marked_hits = [tag for tag in unique_children if (tag & 0xFFFF) in args.mark_kind]

    if args.only_target_family and not target_hits:
        return

    print(
        f"parent={fmt_tag(parent.tag)}/ref=0x{parent.ref:08x}{ref_label(parent.ref)} "
        f"{label} unique_children={len(unique_children)} records={len(child_tags)} "
        f"support_rows={len(support_present)} missing={len(missing)} "
        f"target_family_hits={len(target_hits)} marked_hits={len(marked_hits)}"
    )
    print(
        "  family_counts "
        + ",".join(
            f"{family}:{count}"
            for family, count in sorted(family_counts.items(), key=lambda item: (-item[1], item[0]))
        )
    )
    if target_hits:
        print("  target_children " + ",".join(fmt_tag(tag) for tag in target_hits))
    if marked_hits:
        print("  marked_children " + ",".join(fmt_tag(tag) for tag in marked_hits))
    if missing and args.show_missing:
        print("  missing_children " + ",".join(fmt_tag(tag) for tag in missing))
    if args.show_children:
        for tag in unique_children:
            print(child_line(tag, support_rows, args.target_family, args.mark_kind))


def summarize_parent(parent: ParentRow, support_rows: dict[int, SupportRow], args: argparse.Namespace) -> None:
    hits = tag_hits(parent.data)
    for run in flat_runs(hits):
        label = (
            f"flat_run start=0x{run[0].offset:x} count={len(run)} "
            f"first={fmt_tag(run[0].tag)} last={fmt_tag(run[-1].tag)}"
        )
        summarize_children(parent, label, [hit.tag for hit in run], support_rows, args)
    for group in record_groups(parent.data):
        child_tags = [words[0] for _, words in group.records]
        label = f"record_group start=0x{group.start:x} stride=0x{group.stride:x}"
        summarize_children(parent, label, child_tags, support_rows, args)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--support-row-dir",
        action="append",
        type=Path,
        required=True,
        help="directory containing extracted 0x80801b4c support child rows; may be repeated",
    )
    parser.add_argument(
        "--parent-row-dir",
        action="append",
        type=Path,
        required=True,
        help="directory containing extracted parent table rows; may be repeated",
    )
    parser.add_argument("--parent-tag", action="append", type=parse_int, default=[])
    parser.add_argument("--target-family", action="append", type=parse_int, default=[])
    parser.add_argument("--mark-kind", action="append", type=parse_int, default=[])
    parser.add_argument("--show-children", action="store_true")
    parser.add_argument("--show-missing", action="store_true")
    parser.add_argument(
        "--only-target-family",
        action="store_true",
        help="print only parent groups with at least one target-family child row",
    )
    args = parser.parse_args()
    args.parent_tag = {tag & 0xFFFFFFFF for tag in args.parent_tag}
    args.target_family = {family & 0xFFFFFFFF for family in args.target_family}
    args.mark_kind = {kind & 0xFFFF for kind in args.mark_kind}

    support_rows = collect_support_rows(args.support_row_dir)
    parent_rows = collect_parent_rows(args.parent_row_dir, args.parent_tag)
    print(
        f"support_rows={len(support_rows)} parent_rows={len(parent_rows)} "
        f"target_families="
        + (",".join(fmt_word(family) for family in sorted(args.target_family)) or "-")
    )
    for parent in parent_rows:
        summarize_parent(parent, support_rows, args)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
