#!/usr/bin/env python3
"""Compare 0x80801ab5 package record-table entries to observed BAP runtime rows.

This is intentionally narrow for the quest/item compact-kind bridge work. It
extracts 0x24-byte parent-table records whose first word is a target 0x80aa tag,
then checks whether the corresponding low-word compact kind is observed in
0x0eb6ac38 runtime rows and whether record words appear verbatim in those
runtime bodies.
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

from scan_pkg_row_refs import iter_bins, parse_row_name  # noqa: E402
from summarize_runtime_rows import RuntimeRow, iter_runtime_rows  # noqa: E402
from summarize_selected_refs import SelectedRefEntry, iter_selected_bodies, parse_selected_refs  # noqa: E402


RECORD_STRIDE = 0x24
RECORD_WORDS = RECORD_STRIDE // 4
DEFAULT_IGNORE_WORDS = {
    0x00000000,
    0x0000FFFF,
    0xFFFF0005,
    0x01000000,
}


@dataclass(frozen=True)
class ParentRecord:
    path: Path
    parent_tag: int | None
    parent_ref: int | None
    offset: int
    words: tuple[int, ...]

    @property
    def tag(self) -> int:
        return self.words[0]

    @property
    def kind(self) -> int:
        return self.tag & 0xFFFF


def parse_int(text: str) -> int:
    return int(text, 0)


def iter_jsonl_paths(paths: list[Path], traffic_roots: list[Path]) -> list[Path]:
    seen: set[Path] = set()
    out: list[Path] = []
    for path in paths:
        resolved = path
        if resolved not in seen:
            seen.add(resolved)
            out.append(resolved)
    for root in traffic_roots:
        for path in sorted(root.rglob("decrypted_bap.jsonl")):
            if path not in seen:
                seen.add(path)
                out.append(path)
    return out


def word_at(data: bytes, offset: int) -> int:
    return int.from_bytes(data[offset : offset + 4], "big")


def is_80aa_tag(value: int) -> bool:
    return (value & 0xFFFF0000) == 0x80AA0000


def iter_parent_records(paths: list[Path], target_tags: set[int] | None) -> list[ParentRecord]:
    records: list[ParentRecord] = []
    for path in iter_bins(paths):
        parsed = parse_row_name(path)
        parent_tag, parent_ref = parsed if parsed is not None else (None, None)
        data = path.read_bytes()
        for offset in range(0, max(0, len(data) - RECORD_STRIDE + 1), 4):
            first = word_at(data, offset)
            if not is_80aa_tag(first):
                continue
            if target_tags is not None and first not in target_tags:
                continue
            words = tuple(word_at(data, offset + index * 4) for index in range(RECORD_WORDS))
            # Avoid treating a flat run of tags as a structured 0x24-byte record.
            if is_80aa_tag(words[1]):
                continue
            records.append(
                ParentRecord(
                    path=path,
                    parent_tag=parent_tag,
                    parent_ref=parent_ref,
                    offset=offset,
                    words=words,
                )
            )
    return records


def word_hits(data: bytes, word: int) -> tuple[list[int], list[int]]:
    be = word.to_bytes(4, "big")
    le = word.to_bytes(4, "little")
    be_hits: list[int] = []
    le_hits: list[int] = []
    start = 0
    while True:
        hit = data.find(be, start)
        if hit < 0:
            break
        be_hits.append(hit)
        start = hit + 1
    if le != be:
        start = 0
        while True:
            hit = data.find(le, start)
            if hit < 0:
                break
            le_hits.append(hit)
            start = hit + 1
    return be_hits, le_hits


def format_parent(record: ParentRecord) -> str:
    parent = "-"
    if record.parent_tag is not None and record.parent_ref is not None:
        parent = f"0x{record.parent_tag:08x}/ref=0x{record.parent_ref:08x}"
    words = " ".join(f"{word:08x}" for word in record.words)
    return (
        f"{record.path} parent={parent} offset=0x{record.offset:x} "
        f"tag=0x{record.tag:08x} kind=0x{record.kind:04x} words={words}"
    )


def format_runtime(row: RuntimeRow) -> str:
    tail = "-" if row.tail_selector is None else f"0x{row.tail_selector:04x}"
    return (
        f"{row.path}:ctx={row.context}/seq=0x{row.sequence:x}/"
        f"frame={row.frame_order if row.frame_order is not None else '-'} "
        f"key=0x{row.key:016x} len={len(row.body)} tail={tail}"
    )


def collect_selected_entries(paths: list[Path]) -> list[tuple[Path, int, int, SelectedRefEntry]]:
    entries: list[tuple[Path, int, int, SelectedRefEntry]] = []
    for path in paths:
        for context, sequence, body in iter_selected_bodies(path, None):
            try:
                _, parsed_entries, _ = parse_selected_refs(body)
            except (EOFError, ValueError):
                continue
            for entry in parsed_entries:
                entries.append((path, context, sequence, entry))
    return entries


def format_selected(path: Path, context: int, sequence: int, entry: SelectedRefEntry) -> str:
    key = "-" if entry.key is None else f"0x{entry.key:016x}"
    meta = ",".join("-" if value is None else str(value) for value in entry.meta)
    return (
        f"{path}:ctx={context}/seq=0x{sequence:x} slot={entry.slot} "
        f"key={key} meta={meta}"
    )


def print_record_summary(
    record: ParentRecord,
    runtime_rows: list[RuntimeRow],
    selected_entries: list[tuple[Path, int, int, SelectedRefEntry]],
    *,
    ignore_words: set[int],
    ignore_small_word_max: int,
    max_rows: int,
    max_hits: int,
) -> None:
    rows = [row for row in runtime_rows if row.compact_kind == record.kind]
    print(format_parent(record))
    if rows:
        tails = Counter(row.tail_selector for row in rows)
        tail_text = ", ".join(
            f"{'-' if tail is None else f'0x{tail:04x}'}:{count}"
            for tail, count in sorted(tails.items(), key=lambda item: (-item[1], -1 if item[0] is None else item[0]))
        )
        print(f"  runtime_rows={len(rows)} tails={tail_text}")
        for row in rows[:max_rows]:
            print(f"    {format_runtime(row)}")
        if len(rows) > max_rows:
            print(f"    ... +{len(rows) - max_rows} runtime rows")
    else:
        print("  runtime_rows=0")

    selected = [
        item
        for item in selected_entries
        if item[3].kind == record.kind
    ]
    if selected:
        print(f"  selected_refs={len(selected)}")
        for item in selected[:max_rows]:
            print(f"    {format_selected(*item)}")
        if len(selected) > max_rows:
            print(f"    ... +{len(selected) - max_rows} selected refs")
    else:
        print("  selected_refs=0")

    candidate_words = [
        (index, word)
        for index, word in enumerate(record.words[1:], 1)
        if word not in ignore_words and not (0 <= word <= ignore_small_word_max)
    ]
    if not candidate_words:
        print("  record_word_hits=-")
        return

    hit_lines: list[str] = []
    for word_index, word in candidate_words:
        per_word: list[str] = []
        for row in rows:
            be_hits, le_hits = word_hits(row.body, word)
            pieces: list[str] = []
            if be_hits:
                pieces.append("be@" + ",".join(f"0x{hit:x}" for hit in be_hits[:max_hits]))
            if le_hits:
                pieces.append("le@" + ",".join(f"0x{hit:x}" for hit in le_hits[:max_hits]))
            if pieces:
                per_word.append(f"key=0x{row.key:016x}:" + "/".join(pieces))
        if per_word:
            joined = "; ".join(per_word[:max_rows])
            if len(per_word) > max_rows:
                joined += f"; ... +{len(per_word) - max_rows}"
            hit_lines.append(f"w{word_index}=0x{word:08x} {joined}")
    if hit_lines:
        print("  record_word_hits:")
        for line in hit_lines:
            print(f"    {line}")
    else:
        print("  record_word_hits=none-in-runtime-bodies")

    selected_hit_lines: list[str] = []
    for word_index, word in candidate_words:
        per_word: list[str] = []
        for path, context, sequence, entry in selected:
            values = [entry.slot, *[value for value in entry.meta if value is not None]]
            if word in values:
                per_word.append(format_selected(path, context, sequence, entry))
        if per_word:
            joined = "; ".join(per_word[:max_rows])
            if len(per_word) > max_rows:
                joined += f"; ... +{len(per_word) - max_rows}"
            selected_hit_lines.append(f"w{word_index}=0x{word:08x} {joined}")
    if selected_hit_lines:
        print("  record_word_selected_hits:")
        for line in selected_hit_lines:
            print(f"    {line}")
    else:
        print("  record_word_selected_hits=none-in-slot-or-metadata")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("parent_table", nargs="+", type=Path, help="parent-table .bin files or directories")
    parser.add_argument("--jsonl", action="append", type=Path, default=[], help="decrypted_bap.jsonl capture")
    parser.add_argument(
        "--traffic-root",
        action="append",
        type=Path,
        default=[],
        help="directory to search recursively for decrypted_bap.jsonl captures",
    )
    parser.add_argument(
        "--target-tag",
        action="append",
        type=parse_int,
        default=[],
        help="full 0x80aa.... tag to summarize; may be repeated",
    )
    parser.add_argument(
        "--ignore-word",
        action="append",
        type=parse_int,
        default=[],
        help="additional 32-bit record word to ignore for hit checks",
    )
    parser.add_argument(
        "--ignore-small-word-max",
        type=parse_int,
        default=-1,
        help="ignore record words <= this value for hit checks, e.g. 0xff for generic small constants",
    )
    parser.add_argument("--max-rows", type=int, default=4)
    parser.add_argument("--max-hits", type=int, default=8)
    args = parser.parse_args()

    target_tags = {tag & 0xFFFFFFFF for tag in args.target_tag} if args.target_tag else None
    records = iter_parent_records(args.parent_table, target_tags)
    if not records:
        print("records=0")
        return 0

    jsonl_paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    runtime_rows = list(iter_runtime_rows(jsonl_paths, None)) if jsonl_paths else []
    selected_entries = collect_selected_entries(jsonl_paths) if jsonl_paths else []
    by_tag: dict[int, list[ParentRecord]] = defaultdict(list)
    for record in records:
        by_tag[record.tag].append(record)

    print(
        f"records={len(records)} target_tags={len(by_tag)} "
        f"jsonl_paths={len(jsonl_paths)} runtime_rows={len(runtime_rows)} "
        f"selected_refs={len(selected_entries)}"
    )
    ignore_words = set(DEFAULT_IGNORE_WORDS)
    ignore_words.update(word & 0xFFFFFFFF for word in args.ignore_word)
    for tag, tag_records in sorted(by_tag.items()):
        print(f"tag=0x{tag:08x} kind=0x{tag & 0xffff:04x} record_count={len(tag_records)}")
        for record in sorted(tag_records, key=lambda item: (str(item.path), item.offset)):
            print_record_summary(
                record,
                runtime_rows,
                selected_entries,
                ignore_words=ignore_words,
                ignore_small_word_max=args.ignore_small_word_max,
                max_rows=args.max_rows,
                max_hits=args.max_hits,
            )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
