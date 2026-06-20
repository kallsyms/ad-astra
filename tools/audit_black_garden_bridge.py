#!/usr/bin/env python3
"""Audit the current Black Garden package-to-runtime bridge evidence.

This is a synthesis helper for the open Black Garden deliverable. It keeps the
three evidence channels visible in one place:

- readable/package definition rows and their active kind-table raw kinds;
- the best package-side support-row lead, 0x80aa94b7;
- observed selected-character runtime/selected rows from decrypted captures.
"""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
from dataclasses import dataclass
import hashlib
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from analyze_quest_definition_rows import (  # noqa: E402
    fmt_word,
    kind_table_hits_by_row_tag,
    quest_index_block,
    word_at,
)
from analyze_pkg_support_parent_tables import flat_runs, tag_hits  # noqa: E402
from analyze_quest_support_mapping import (  # noqa: E402
    collect_parent_memberships,
    collect_selected_observations,
    iter_jsonl_paths,
    runtime_keys,
    summarize_parent,
    summarize_selected,
)
from analyze_quest_tail_selectors import index_support_rows  # noqa: E402
from scan_pkg_row_refs import iter_bins, parse_row_name, ref_label  # noqa: E402
from summarize_runtime_rows import iter_runtime_rows  # noqa: E402


BLACK_GARDEN_DEFINITION_TAGS = (0x80A61334, 0x80A61346, 0x80A61769)
BLACK_GARDEN_DISPLAY_TAG = 0x80A616CB
BLACK_GARDEN_SUPPORT_KIND = 0x94B7
ACTIVE_PARENT_TAG = 0x80AA9895
ACTIVE_PARENT_REF = 0x80801B37
BLACK_GARDEN_PACKAGE_RAW_KINDS = (
    0x8BF7,
    0x8C09,
    0x9016,
    0x9270,
    0x9271,
    0x9272,
    0x92C6,
    0x92C7,
    0x92C8,
)
OBSERVED_CONTROL_KINDS = (0x98B5, 0x98BA, 0x98C1, 0x98F3)
BLACK_GARDEN_ANCHOR_WORDS = (
    0x000001DA,
    0x80A61334,
    0x80A61346,
    0x80A61769,
    0x80A616CB,
    0x8639835C,
    0x55F93DB5,
    0x679F807E,
)


@dataclass(frozen=True)
class PackageRow:
    path: Path
    tag: int
    ref: int
    data: bytes


def parse_int(text: str) -> int:
    return int(text, 0)


def fmt_hex(value: int | None, width: int = 4) -> str:
    if value is None:
        return "-"
    return f"0x{value:0{width}x}"


def iter_package_rows(paths: list[Path]) -> dict[int, list[PackageRow]]:
    rows: dict[int, list[PackageRow]] = defaultdict(list)
    for path in iter_bins(paths):
        parsed = parse_row_name(path)
        if parsed is None:
            continue
        tag, ref = parsed
        rows[tag].append(PackageRow(path=path, tag=tag, ref=ref, data=path.read_bytes()))
    return rows


def collect_runtime_counts(jsonl_paths: list[Path]) -> tuple[Counter[int], dict[int, Counter[int | None]]]:
    counts: Counter[int] = Counter()
    tails: dict[int, Counter[int | None]] = defaultdict(Counter)
    for row in iter_runtime_rows(jsonl_paths, contexts=None):
        if row.compact_kind is None:
            continue
        counts[row.compact_kind] += 1
        tails[row.compact_kind][row.tail_selector] += 1
    return counts, tails


def fmt_tail_counts(tails: Counter[int | None]) -> str:
    if not tails:
        return "-"
    parts = []
    for tail, count in sorted(tails.items(), key=lambda item: (-item[1], -1 if item[0] is None else item[0])):
        parts.append(f"{fmt_hex(tail, 4)}:{count}")
    return ",".join(parts)


def find_word_offsets(data: bytes, value: int) -> list[int]:
    needle = value.to_bytes(4, "big")
    offsets: list[int] = []
    start = 0
    while True:
        offset = data.find(needle, start)
        if offset < 0:
            break
        offsets.append(offset)
        start = offset + 1
    return offsets


def support_family_text(support) -> str:
    if support is None:
        return "missing"
    return f"{fmt_hex(support.words.get(0x0C), 8)}/{fmt_hex(support.words.get(0x70), 8)}"


def print_definition_rows(
    rows_by_tag: dict[int, list[PackageRow]],
    kind_hits_by_tag: dict[int, list],
    selected_counts: Counter[int],
    runtime_counts: Counter[int],
) -> set[int]:
    print("black_garden_definition_rows:")
    raw_kinds: set[int] = set()
    for tag in BLACK_GARDEN_DEFINITION_TAGS:
        rows = rows_by_tag.get(tag, [])
        if not rows:
            print(f"  tag=0x{tag:08x} row=-")
            continue
        row = rows[0]
        hits = kind_hits_by_tag.get(tag, [])
        hit_parts = []
        for hit in hits:
            raw_kinds.add(hit.compact_kind)
            hit_parts.append(
                f"raw=0x{hit.compact_kind:04x}:public=0x{hit.public_hash:08x}:"
                f"selected={selected_counts[hit.compact_kind]}:runtime={runtime_counts[hit.compact_kind]}"
            )
        index_block = quest_index_block(row.data)
        if index_block is None:
            index_text = "-"
        else:
            offset, count, values, trailer_ref = index_block
            rendered = ",".join(f"0x{value:08x}" for value in values)
            index_text = (
                f"off=0x{offset:x}:count={count}:values={rendered}:"
                f"trailer=0x{trailer_ref:08x}"
            )
        print(
            f"  tag=0x{tag:08x}/ref=0x{row.ref:08x}{ref_label(row.ref)} "
            f"len=0x{len(row.data):x} family_or_len={fmt_word(word_at(row.data, 0x00))} "
            f"kind_table={';'.join(hit_parts) if hit_parts else '-'} "
            f"quest_index={index_text}"
        )
    return raw_kinds


def print_display_row(rows_by_tag: dict[int, list[PackageRow]]) -> None:
    print("black_garden_display_row:")
    rows = rows_by_tag.get(BLACK_GARDEN_DISPLAY_TAG, [])
    if not rows:
        print(f"  tag=0x{BLACK_GARDEN_DISPLAY_TAG:08x} row=-")
        return
    row = rows[0]
    print(
        f"  tag=0x{row.tag:08x}/ref=0x{row.ref:08x}{ref_label(row.ref)} "
        f"title_family={fmt_word(word_at(row.data, 0x30))} "
        f"title_hash={fmt_word(word_at(row.data, 0x34))} "
        f"type_hash={fmt_word(word_at(row.data, 0x3c))} "
        f"description_hash={fmt_word(word_at(row.data, 0x44))}"
    )


def print_kind_row(
    kind: int,
    *,
    selected,
    runtime_counts: Counter[int],
    runtime_tails: dict[int, Counter[int | None]],
    support_rows,
    parent_memberships,
    label: str,
) -> None:
    support = support_rows.get(kind)
    if support is None:
        support_text = "support=-"
    else:
        tail = support.two_part_tail_candidate
        support_text = (
            f"support=0x{support.tag:08x}/ref=0x{support.ref:08x}{ref_label(support.ref)}"
            f":len=0x{support.length:x}:w04={fmt_hex(support.words.get(0x04), 8)}"
            f":w0c={fmt_hex(support.words.get(0x0C), 8)}"
            f":w70={fmt_hex(support.words.get(0x70), 8)}"
            f":tail_candidate={fmt_hex(tail, 4)}"
        )
    print(
        f"  kind=0x{kind:04x} {label} "
        f"selected={summarize_selected(selected.get(kind, []))} "
        f"runtime_rows={runtime_counts[kind]} runtime_tails={fmt_tail_counts(runtime_tails[kind])} "
        f"{support_text} parents={summarize_parent(parent_memberships.get(kind, []))}"
    )


def print_active_parent_band(
    rows_by_tag: dict[int, list[PackageRow]],
    *,
    selected_counts: Counter[int],
    runtime_counts: Counter[int],
    runtime_tails: dict[int, Counter[int | None]],
    support_rows,
    extra_kinds: set[int],
) -> None:
    print("active_parent_band:")
    rows = [row for row in rows_by_tag.get(ACTIVE_PARENT_TAG, []) if row.ref == ACTIVE_PARENT_REF]
    if not rows:
        print(
            f"  parent=0x{ACTIVE_PARENT_TAG:08x}/ref=0x{ACTIVE_PARENT_REF:08x}"
            f"{ref_label(ACTIVE_PARENT_REF)} row=-"
        )
        return

    seen_payloads: set[tuple[int, str]] = set()
    for row in rows:
        payload_key = (row.ref, hashlib.sha256(row.data).hexdigest())
        if payload_key in seen_payloads:
            continue
        seen_payloads.add(payload_key)
        runs = flat_runs(tag_hits(row.data))
        if not runs:
            print(f"  parent=0x{row.tag:08x}/ref=0x{row.ref:08x}{ref_label(row.ref)} flat_run=-")
            continue
        for run in runs:
            children = [hit.tag for hit in run]
            family_counts: Counter[str] = Counter()
            bg_family_children: list[int] = []
            bg_anchor_hits: dict[int, list[str]] = defaultdict(list)
            missing_support = 0
            for tag in children:
                kind = tag & 0xFFFF
                support = support_rows.get(kind)
                if support is None:
                    missing_support += 1
                    family_counts["missing"] += 1
                    continue
                family = support_family_text(support)
                family_counts[family] += 1
                if support.words.get(0x0C) == 0x000001DA or support.words.get(0x70) == 0x000001DA:
                    bg_family_children.append(tag)
                data = support.path.read_bytes()
                for anchor in BLACK_GARDEN_ANCHOR_WORDS:
                    offsets = find_word_offsets(data, anchor)
                    if offsets:
                        rendered = ",".join(f"+0x{offset:x}" for offset in offsets[:4])
                        if len(offsets) > 4:
                            rendered += f",...(+{len(offsets) - 4})"
                        bg_anchor_hits[tag].append(f"0x{anchor:08x}@{rendered}")

            family_text = ",".join(
                f"{family}:{count}" for family, count in sorted(family_counts.items(), key=lambda item: (-item[1], item[0]))
            )
            observed = [
                tag
                for tag in children
                if selected_counts[tag & 0xFFFF] or runtime_counts[tag & 0xFFFF] or (tag & 0xFFFF) in extra_kinds
            ]
            print(
                f"  parent=0x{row.tag:08x}/ref=0x{row.ref:08x}{ref_label(row.ref)} "
                f"run_start=0x{run[0].offset:x} count={len(children)} "
                f"first=0x{children[0]:08x} last=0x{children[-1]:08x} "
                f"support_missing={missing_support}"
            )
            print(f"    family_counts {family_text}")
            print(
                "    black_garden_anchor_check "
                f"family_0x01da_children={len(bg_family_children)} "
                f"anchor_word_children={len(bg_anchor_hits)}"
            )
            if bg_family_children:
                print("    family_0x01da_children " + ",".join(f"0x{tag:08x}" for tag in bg_family_children))
            if bg_anchor_hits:
                for tag, hits in sorted(bg_anchor_hits.items()):
                    print(f"    anchor_child=0x{tag:08x} hits=" + ";".join(hits))
            for tag in sorted(observed):
                kind = tag & 0xFFFF
                support = support_rows.get(kind)
                tail_candidate = support.two_part_tail_candidate if support is not None else None
                support_text = (
                    "support=-"
                    if support is None
                    else (
                        f"support=ref=0x{support.ref:08x}{ref_label(support.ref)}"
                        f":len=0x{support.length:x}:w04={fmt_hex(support.words.get(0x04), 8)}"
                        f":family={support_family_text(support)}"
                        f":tail_candidate={fmt_hex(tail_candidate, 4)}"
                    )
                )
                print(
                    f"    child=0x{tag:08x} kind=0x{kind:04x} "
                    f"selected={selected_counts[kind]} runtime_rows={runtime_counts[kind]} "
                    f"runtime_tails={fmt_tail_counts(runtime_tails[kind])} {support_text}"
                )


def print_all_active_parent_family_scan(
    rows_by_tag: dict[int, list[PackageRow]],
    *,
    selected_counts: Counter[int],
    runtime_counts: Counter[int],
    support_rows,
    extra_kinds: set[int],
) -> None:
    print("all_active_parent_family_scan:")

    seen_payloads: set[tuple[int, int, str]] = set()
    parent_rows = 0
    flat_run_count = 0
    child_count = 0
    support_missing = 0
    family_counts: Counter[str] = Counter()
    bg_family_children: dict[int, list[int]] = defaultdict(list)
    bg_anchor_hits: dict[int, dict[int, list[str]]] = defaultdict(lambda: defaultdict(list))
    observed_children: set[int] = set()

    for rows in rows_by_tag.values():
        for row in rows:
            if row.ref != ACTIVE_PARENT_REF:
                continue
            payload_key = (row.tag, row.ref, hashlib.sha256(row.data).hexdigest())
            if payload_key in seen_payloads:
                continue
            seen_payloads.add(payload_key)
            parent_rows += 1
            for run in flat_runs(tag_hits(row.data)):
                flat_run_count += 1
                children = [hit.tag for hit in run]
                child_count += len(children)
                for tag in children:
                    kind = tag & 0xFFFF
                    if selected_counts[kind] or runtime_counts[kind] or kind in extra_kinds:
                        observed_children.add(tag)
                    support = support_rows.get(kind)
                    if support is None:
                        support_missing += 1
                        family_counts["missing"] += 1
                        continue
                    family_counts[support_family_text(support)] += 1
                    if support.words.get(0x0C) == 0x000001DA or support.words.get(0x70) == 0x000001DA:
                        bg_family_children[row.tag].append(tag)
                    data = support.path.read_bytes()
                    for anchor in BLACK_GARDEN_ANCHOR_WORDS:
                        offsets = find_word_offsets(data, anchor)
                        if not offsets:
                            continue
                        rendered = ",".join(f"+0x{offset:x}" for offset in offsets[:4])
                        if len(offsets) > 4:
                            rendered += f",...(+{len(offsets) - 4})"
                        bg_anchor_hits[row.tag][tag].append(f"0x{anchor:08x}@{rendered}")

    top_families = ",".join(
        f"{family}:{count}" for family, count in sorted(family_counts.items(), key=lambda item: (-item[1], item[0]))[:12]
    )
    if len(family_counts) > 12:
        top_families += f",...(+{len(family_counts) - 12} families)"
    print(
        f"  parent_rows=0x{parent_rows:x} flat_runs=0x{flat_run_count:x} "
        f"children=0x{child_count:x} support_missing=0x{support_missing:x} "
        f"observed_or_requested_children=0x{len(observed_children):x}"
    )
    print(
        "  black_garden_anchor_check "
        f"family_0x01da_parent_rows={len(bg_family_children)} "
        f"family_0x01da_children={sum(len(tags) for tags in bg_family_children.values())} "
        f"anchor_word_parent_rows={len(bg_anchor_hits)} "
        f"anchor_word_children={sum(len(tags) for tags in bg_anchor_hits.values())}"
    )
    print(f"  top_family_counts {top_families or '-'}")
    if bg_family_children:
        for parent_tag, children in sorted(bg_family_children.items()):
            print(
                f"  family_0x01da_parent=0x{parent_tag:08x} children="
                + ",".join(f"0x{tag:08x}" for tag in sorted(set(children)))
            )
    if bg_anchor_hits:
        for parent_tag, child_hits in sorted(bg_anchor_hits.items()):
            for tag, hits in sorted(child_hits.items()):
                print(f"  anchor_parent=0x{parent_tag:08x} child=0x{tag:08x} hits=" + ";".join(hits))


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--row-dir", action="append", type=Path, required=True)
    parser.add_argument("--support-row-dir", action="append", type=Path, default=[])
    parser.add_argument("--parent-row-dir", action="append", type=Path, default=[])
    parser.add_argument("--traffic-root", action="append", type=Path, default=[])
    parser.add_argument("--jsonl", action="append", type=Path, default=[])
    parser.add_argument("--kind-table-row", type=Path, required=True)
    parser.add_argument(
        "--extra-kind",
        action="append",
        type=parse_int,
        default=[],
        help="extra low-word kind to include in the observed-kind table",
    )
    args = parser.parse_args()

    jsonl_paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    rows_by_tag = iter_package_rows(args.row_dir)
    kind_hits_by_tag = kind_table_hits_by_row_tag(args.kind_table_row)
    runtime_counts, runtime_tails = collect_runtime_counts(jsonl_paths)
    keys = runtime_keys(jsonl_paths, None)
    selected = collect_selected_observations(
        jsonl_paths,
        keys,
        kind_min=0x8000,
        kind_max=0x98FF,
    )
    selected_counts = Counter({kind: len(observations) for kind, observations in selected.items()})
    support_rows = index_support_rows(args.support_row_dir)
    parent_memberships = collect_parent_memberships(args.parent_row_dir)

    print(f"inputs: row_dirs={len(args.row_dir)} jsonl_paths={len(jsonl_paths)}")
    print_display_row(rows_by_tag)
    raw_kinds = print_definition_rows(rows_by_tag, kind_hits_by_tag, selected_counts, runtime_counts)

    print("black_garden_package_raw_kind_observations:")
    for kind in sorted(set(BLACK_GARDEN_PACKAGE_RAW_KINDS) | raw_kinds):
        print(
            f"  kind=0x{kind:04x} selected={selected_counts[kind]} "
            f"runtime_rows={runtime_counts[kind]} runtime_tails={fmt_tail_counts(runtime_tails[kind])}"
        )

    print_active_parent_band(
        rows_by_tag,
        selected_counts=selected_counts,
        runtime_counts=runtime_counts,
        runtime_tails=runtime_tails,
        support_rows=support_rows,
        extra_kinds={item & 0xFFFF for item in args.extra_kind},
    )
    print_all_active_parent_family_scan(
        rows_by_tag,
        selected_counts=selected_counts,
        runtime_counts=runtime_counts,
        support_rows=support_rows,
        extra_kinds={item & 0xFFFF for item in args.extra_kind},
    )

    print("support_and_runtime_contrast:")
    print_kind_row(
        BLACK_GARDEN_SUPPORT_KIND,
        selected=selected,
        runtime_counts=runtime_counts,
        runtime_tails=runtime_tails,
        support_rows=support_rows,
        parent_memberships=parent_memberships,
        label="black_garden_support_candidate",
    )
    for kind in sorted(set(OBSERVED_CONTROL_KINDS) | {item & 0xFFFF for item in args.extra_kind}):
        print_kind_row(
            kind,
            selected=selected,
            runtime_counts=runtime_counts,
            runtime_tails=runtime_tails,
            support_rows=support_rows,
            parent_memberships=parent_memberships,
            label="observed_or_requested_control",
        )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
