#!/usr/bin/env python3
"""Compare 0x80801ab5 parent-table records with package and BAP evidence.

This is a narrow companion to analyze_pkg_support_parent_tables.py. It keeps
the full 0x24-byte record words visible, but joins each record's 0x80aa child
tag to:

- extracted support-child row fixed words such as family ids and tail
  candidates;
- durable BAP runtime-row counts for the child low word;
- sparse selected-reference counts for the same low word.

The goal is to distinguish real materialized compact kinds from package-only
parent-table entries before attempting live Quest UI pushes.
"""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
from dataclasses import dataclass
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from analyze_pkg_support_child_rows import SUPPORT_REF, tail_candidate, word_at as support_word_at  # noqa: E402
from analyze_pkg_support_parent_tables import record_groups  # noqa: E402
from scan_pkg_row_refs import iter_bins, parse_row_name, ref_label  # noqa: E402
from summarize_runtime_rows import iter_runtime_rows  # noqa: E402
from summarize_selected_refs import iter_selected_bodies, parse_selected_refs  # noqa: E402


@dataclass(frozen=True)
class ParentRecord:
    path: Path
    parent_tag: int | None
    parent_ref: int | None
    group_start: int
    offset: int
    words: tuple[int, ...]

    @property
    def tag(self) -> int:
        return self.words[0]

    @property
    def kind(self) -> int:
        return self.tag & 0xFFFF


@dataclass(frozen=True)
class SupportRow:
    path: Path
    tag: int
    ref: int
    length: int
    w04: int | None
    w0c: int | None
    w34: int | None
    w48: int | None
    w70: int | None
    tail: int | None


def parse_int(text: str) -> int:
    return int(text, 0)


def iter_jsonl_paths(paths: list[Path], traffic_roots: list[Path]) -> list[Path]:
    seen: set[Path] = set()
    out: list[Path] = []
    for path in paths:
        if path not in seen:
            seen.add(path)
            out.append(path)
    for root in traffic_roots:
        for path in sorted(root.rglob("decrypted_bap.jsonl")):
            if path not in seen:
                seen.add(path)
                out.append(path)
    return out


def iter_parent_records(paths: list[Path]) -> list[ParentRecord]:
    records: list[ParentRecord] = []
    for path in iter_bins(paths):
        parsed = parse_row_name(path)
        parent_tag, parent_ref = parsed if parsed is not None else (None, None)
        data = path.read_bytes()
        for group in record_groups(data):
            for offset, words in group.records:
                records.append(
                    ParentRecord(
                        path=path,
                        parent_tag=parent_tag,
                        parent_ref=parent_ref,
                        group_start=group.start,
                        offset=offset,
                        words=tuple(words),
                    )
                )
    return records


def collect_support_rows(paths: list[Path]) -> dict[int, SupportRow]:
    rows: dict[int, SupportRow] = {}
    for path in iter_bins(paths):
        parsed = parse_row_name(path)
        if parsed is None:
            continue
        tag, ref = parsed
        data = path.read_bytes()
        rows[tag] = SupportRow(
            path=path,
            tag=tag,
            ref=ref,
            length=len(data),
            w04=support_word_at(data, 0x04),
            w0c=support_word_at(data, 0x0C),
            w34=support_word_at(data, 0x34),
            w48=support_word_at(data, 0x48),
            w70=support_word_at(data, 0x70),
            tail=tail_candidate(ref, data),
        )
    return rows


def collect_runtime_counts(jsonl_paths: list[Path]) -> tuple[Counter[int], dict[int, Counter[int | None]]]:
    counts: Counter[int] = Counter()
    tails: dict[int, Counter[int | None]] = defaultdict(Counter)
    for row in iter_runtime_rows(jsonl_paths, None):
        if row.compact_kind is None:
            continue
        counts[row.compact_kind] += 1
        tails[row.compact_kind][row.tail_selector] += 1
    return counts, tails


def collect_selected_counts(jsonl_paths: list[Path]) -> Counter[int]:
    counts: Counter[int] = Counter()
    for path in jsonl_paths:
        for _context, _sequence, body in iter_selected_bodies(path, None):
            try:
                _count, entries, _residual = parse_selected_refs(body)
            except (EOFError, ValueError):
                continue
            for entry in entries:
                if entry.kind is not None:
                    counts[entry.kind] += 1
    return counts


def fmt_hex(value: int | None, width: int = 8) -> str:
    if value is None:
        return "-"
    return f"0x{value:0{width}x}"


def fmt_support(row: SupportRow | None) -> str:
    if row is None:
        return "support=-"
    tail = "-" if row.tail is None else f"0x{row.tail:04x}"
    return (
        f"support=ref={fmt_hex(row.ref)} len=0x{row.length:x} "
        f"w04={fmt_hex(row.w04)} w0c={fmt_hex(row.w0c)} "
        f"w34={fmt_hex(row.w34)} w48={fmt_hex(row.w48)} "
        f"w70={fmt_hex(row.w70)} tail={tail}"
    )


def fmt_tail_counts(tails: Counter[int | None]) -> str:
    if not tails:
        return "-"
    parts: list[str] = []
    for tail, count in sorted(tails.items(), key=lambda item: (-item[1], -1 if item[0] is None else item[0])):
        tail_text = "-" if tail is None else f"0x{tail:04x}"
        parts.append(f"{tail_text}:{count}")
    return ",".join(parts)


def should_print_record(record: ParentRecord, target_tags: set[int], target_kinds: set[int]) -> bool:
    if not target_tags and not target_kinds:
        return True
    return record.tag in target_tags or record.kind in target_kinds


def print_column_summary(records: list[ParentRecord]) -> None:
    print(f"records={len(records)}")
    for index in range(1, 9):
        values = Counter(record.words[index] for record in records)
        top = " ".join(f"0x{value:08x}:{count}" for value, count in values.most_common(8))
        print(f"  word{index} unique={len(values)} top={top}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("parent_table", nargs="+", type=Path, help="parent-table .bin files or directories")
    parser.add_argument("--support-row-dir", action="append", type=Path, default=[], help="directories with 0x80aa support child rows")
    parser.add_argument("--jsonl", action="append", type=Path, default=[], help="decrypted_bap.jsonl capture")
    parser.add_argument("--traffic-root", action="append", type=Path, default=[], help="search recursively for decrypted_bap.jsonl")
    parser.add_argument("--target-tag", action="append", type=parse_int, default=[], help="print only this full 0x80aa tag")
    parser.add_argument("--target-kind", action="append", type=parse_int, default=[], help="print only this low-word kind")
    parser.add_argument("--show-all", action="store_true", help="print all records even when no runtime/selected evidence exists")
    args = parser.parse_args()

    records = iter_parent_records(args.parent_table)
    target_tags = {tag & 0xFFFFFFFF for tag in args.target_tag}
    target_kinds = {kind & 0xFFFF for kind in args.target_kind}
    jsonl_paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    runtime_counts, runtime_tails = collect_runtime_counts(jsonl_paths) if jsonl_paths else (Counter(), defaultdict(Counter))
    selected_counts = collect_selected_counts(jsonl_paths) if jsonl_paths else Counter()
    support_rows = collect_support_rows(args.support_row_dir)

    print(
        f"parent_records={len(records)} support_rows={len(support_rows)} "
        f"jsonl_paths={len(jsonl_paths)} observed_runtime_kinds={len(runtime_counts)} "
        f"observed_selected_kinds={len(selected_counts)}"
    )

    by_parent: dict[tuple[Path, int | None, int | None, int], list[ParentRecord]] = defaultdict(list)
    for record in records:
        by_parent[(record.path, record.parent_tag, record.parent_ref, record.group_start)].append(record)

    for (path, parent_tag, parent_ref, group_start), group_records in sorted(by_parent.items(), key=lambda item: (str(item[0][0]), item[0][3])):
        parent = "-"
        if parent_tag is not None and parent_ref is not None:
            parent = f"0x{parent_tag:08x}/ref=0x{parent_ref:08x}{ref_label(parent_ref)}"
        print(f"path={path} parent={parent} group_start=0x{group_start:x}")
        print_column_summary(group_records)
        for record in sorted(group_records, key=lambda item: item.offset):
            runtime_count = runtime_counts[record.kind]
            selected_count = selected_counts[record.kind]
            if not args.show_all and not should_print_record(record, target_tags, target_kinds):
                if runtime_count == 0 and selected_count == 0:
                    continue
            if not should_print_record(record, target_tags, target_kinds):
                continue
            support = support_rows.get(record.tag)
            words = " ".join(f"{word:08x}" for word in record.words)
            print(
                f"  record@0x{record.offset:x} tag=0x{record.tag:08x} "
                f"kind=0x{record.kind:04x} runtime={runtime_count} "
                f"runtime_tails={fmt_tail_counts(runtime_tails[record.kind])} "
                f"selected={selected_count} {fmt_support(support)} words={words}"
            )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
