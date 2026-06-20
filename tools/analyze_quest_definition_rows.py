#!/usr/bin/env python3
"""Summarize quest-side package definition rows from local extracts.

This intentionally stays at the package row level. It is useful for comparing
D1 ``0x80801806`` inventory/quest definition rows, ``0x80803484`` localized
display rows, and compact u16-list rows such as ``0x81060798`` without treating
any of those values as proven BAP runtime selectors.
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path
import sys


SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from item_kind_catalog import KindTableHit, detect_kind_table_row  # noqa: E402
from analyze_quest_support_mapping import (  # noqa: E402
    DEFAULT_RUNTIME_LENGTH,
    collect_runtime_observations,
    collect_selected_observations,
    iter_jsonl_paths,
    runtime_keys,
)
from scan_pkg_row_refs import iter_bins, parse_row_name, ref_label  # noqa: E402


INV_ITEM_REF = 0x80801806
DISPLAY_REF = 0x80803484
U16_ARRAY_MARKER = 0x80800184
U16_ARRAY_REF = 0x8080000A
QUEST_INDEX_ARRAY_REF = 0x808018EA
QUEST_INDEX_TRAILER_REF = 0x80801875

KNOWN_HASH_LABELS = {
    0x8639835C: "The Black Garden",
    0x55F93DB5: "The Black Garden",
    0x679F807E: "The Black Garden description",
    0xBBF83B1E: "Quest Step/Quest",
    0xB8E4C7F2: "Abandon",
    0x87950886: "Complete",
}


@dataclass(frozen=True)
class Row:
    path: Path
    tag: int | None
    ref: int | None
    data: bytes


def parse_int(text: str) -> int:
    return int(text, 0)


def word_at(data: bytes, offset: int) -> int | None:
    if offset < 0 or offset + 4 > len(data):
        return None
    return int.from_bytes(data[offset : offset + 4], "big")


def u16_at(data: bytes, offset: int) -> int | None:
    if offset < 0 or offset + 2 > len(data):
        return None
    return int.from_bytes(data[offset : offset + 2], "big")


def fmt_word(value: int | None) -> str:
    if value is None:
        return "-"
    return f"0x{value:08x}"


def fmt_u16(value: int | None) -> str:
    if value is None:
        return "-"
    return f"0x{value:04x}"


def shape_word_text(data: bytes) -> str:
    value = word_at(data, 0x00)
    text = fmt_word(value)
    if value == len(data):
        text += "(matches_len)"
    return text


def triplet_part(value: int | None) -> str:
    if value is None:
        return "-"
    lane = value >> 24
    index = value & 0xFFFF
    return f"lane={lane}:idx=0x{index:04x}:raw=0x{value:08x}"


def hash_label(value: int | None) -> str:
    if value is None:
        return ""
    label = KNOWN_HASH_LABELS.get(value)
    return f"({label})" if label else ""


def row_label(row: Row) -> str:
    if row.tag is None or row.ref is None:
        return str(row.path)
    return f"0x{row.tag:08x}/ref=0x{row.ref:08x}{ref_label(row.ref)}"


def kind_table_hits_by_row_tag(path: Path | None) -> dict[int, list[KindTableHit]]:
    if path is None:
        return {}
    data = path.read_bytes()
    row_base, count, entries_start = detect_kind_table_row(data)
    hits: dict[int, list[KindTableHit]] = {}
    for decoded_index in range(count):
        offset = entries_start + decoded_index * 12
        public_hash = int.from_bytes(data[offset : offset + 4], "big")
        middle = int.from_bytes(data[offset + 4 : offset + 8], "big")
        row_tag = int.from_bytes(data[offset + 8 : offset + 12], "big")
        hit = KindTableHit(
            compact_kind=decoded_index | 0x8000,
            decoded_index=decoded_index,
            public_hash=public_hash,
            middle=middle,
            row_tag=row_tag,
            offset=offset,
            row_base=row_base,
        )
        hits.setdefault(row_tag, []).append(hit)
    return hits


def runtime_observation_counts_by_kind(
    jsonl_paths: list[Path],
    *,
    length: int | None,
    kind_min: int,
    kind_max: int,
) -> tuple[dict[int, int], dict[int, int]]:
    if not jsonl_paths:
        return {}, {}
    keys = runtime_keys(jsonl_paths, length)
    selected = collect_selected_observations(
        jsonl_paths,
        keys,
        kind_min=kind_min,
        kind_max=kind_max,
    )
    runtime = collect_runtime_observations(
        jsonl_paths,
        length=length,
        kind_min=kind_min,
        kind_max=kind_max,
    )
    return (
        {kind: len(observations) for kind, observations in selected.items()},
        {kind: len(observations) for kind, observations in runtime.items()},
    )


def iter_rows(paths: list[Path]) -> list[Row]:
    rows: list[Row] = []
    for path in iter_bins(paths):
        parsed = parse_row_name(path)
        tag = parsed[0] if parsed is not None else None
        ref = parsed[1] if parsed is not None else None
        rows.append(Row(path=path, tag=tag, ref=ref, data=path.read_bytes()))
    return rows


def u16_array_blocks(data: bytes) -> list[tuple[int, int, list[int]]]:
    blocks: list[tuple[int, int, list[int]]] = []
    for offset in range(0, max(0, len(data) - 20)):
        if word_at(data, offset) != U16_ARRAY_MARKER:
            continue
        count = word_at(data, offset + 4)
        if count is None or count > 0x1000:
            continue
        if word_at(data, offset + 8) != U16_ARRAY_REF:
            continue
        if word_at(data, offset + 12) != 0 or word_at(data, offset + 16) != 0:
            continue
        start = offset + 20
        end = start + count * 2
        if end > len(data):
            continue
        values = [u16_at(data, start + i * 2) for i in range(count)]
        if any(value is None for value in values):
            continue
        blocks.append((offset, count, [value for value in values if value is not None]))
    return blocks


def quest_index_block(data: bytes) -> tuple[int, int, list[int], int | None] | None:
    for offset in range(0, max(0, len(data) - 20)):
        if word_at(data, offset) != U16_ARRAY_MARKER:
            continue
        count = word_at(data, offset + 4)
        if count is None or count > 0x20:
            continue
        if word_at(data, offset + 8) != QUEST_INDEX_ARRAY_REF:
            continue
        if word_at(data, offset + 12) != 0 or word_at(data, offset + 16) != 0:
            continue
        start = offset + 20
        end = start + count * 4
        if end + 4 > len(data):
            continue
        if word_at(data, end) != QUEST_INDEX_TRAILER_REF:
            continue
        values = [word_at(data, start + i * 4) for i in range(count)]
        if any(value is None for value in values):
            continue
        return (offset, count, [value for value in values if value is not None], word_at(data, end))
    return None


def summarize_inv_item(
    row: Row,
    kind_hits: list[KindTableHit] | None = None,
    *,
    selected_counts: dict[int, int] | None = None,
    runtime_counts: dict[int, int] | None = None,
) -> None:
    data = row.data
    quest_indices = quest_index_block(data)
    print(f"row {row_label(row)} len=0x{len(data):x}")
    print(
        "  "
        f"shape_or_size_00={shape_word_text(data)} "
        f"hash_or_id_30={fmt_word(word_at(data, 0x30))} "
        f"hash_or_id_34={fmt_word(word_at(data, 0x34))} "
        f"word70={fmt_word(word_at(data, 0x70))}"
    )
    if kind_hits is not None:
        if kind_hits:
            rendered_hits = " ".join(
                "raw_kind=0x{kind:04x}:decoded=0x{decoded:04x}:public_hash=0x{public:08x}:offset=0x{offset:x}:selected_refs={selected}:runtime_rows={runtime}".format(
                    kind=hit.compact_kind,
                    decoded=hit.decoded_index,
                    public=hit.public_hash,
                    offset=hit.offset,
                    selected=(selected_counts or {}).get(hit.compact_kind, 0),
                    runtime=(runtime_counts or {}).get(hit.compact_kind, 0),
                )
                for hit in kind_hits
            )
            print(f"  active_kind_table={rendered_hits}")
        else:
            print("  active_kind_table=-")
    if quest_indices is None:
        print("  quest_index_block=-")
    else:
        offset, count, values, trailer_ref = quest_indices
        rendered = ";".join(triplet_part(value) for value in values)
        print(
            "  "
            f"quest_index_block@0x{offset:x}=count:{count} values:{rendered} "
            f"trailer_ref={fmt_word(trailer_ref)}{ref_label(trailer_ref)}"
        )
    refs = []
    for offset in range(0, len(data) - 3, 4):
        value = word_at(data, offset)
        if value is not None and 0x80800000 <= value <= 0x81FFFFFF:
            refs.append((offset, value))
    rendered_refs = " ".join(
        f"+0x{offset:x}=0x{value:08x}{ref_label(value)}" for offset, value in refs[:16]
    )
    print(f"  embedded_refs={rendered_refs if rendered_refs else '-'}")


def summarize_display(row: Row) -> None:
    data = row.data
    print(f"row {row_label(row)} len=0x{len(data):x}")
    for label, family_offset, hash_offset in (
        ("title", 0x30, 0x34),
        ("type", 0x38, 0x3C),
        ("description", 0x40, 0x44),
        ("flavor_or_misc", 0x48, 0x4C),
    ):
        family = word_at(data, family_offset)
        value = word_at(data, hash_offset)
        print(
            "  "
            f"{label}=family:{fmt_word(family)} hash:{fmt_word(value)}{hash_label(value)}"
        )


def summarize_u16_arrays(row: Row, targets: set[int]) -> None:
    blocks = u16_array_blocks(row.data)
    if not blocks:
        return
    print(f"row {row_label(row)} len=0x{len(row.data):x} u16_arrays={len(blocks)}")
    for offset, count, values in blocks:
        hits = [value for value in values if value in targets] if targets else []
        if targets and not hits:
            continue
        rendered = " ".join(f"{value:04x}" for value in values[:64])
        if len(values) > 64:
            rendered += f" ...(+{len(values) - 64})"
        hit_text = " ".join(f"0x{value:04x}" for value in hits) if hits else "-"
        print(f"  array@0x{offset:x} count={count} hits={hit_text} values={rendered}")


def target_u16_hits(data: bytes, targets: set[int], *, max_hits: int = 24) -> list[tuple[int, int]]:
    if not targets:
        return []
    hits: list[tuple[int, int]] = []
    for offset in range(0, len(data) - 1, 2):
        value = u16_at(data, offset)
        if value in targets:
            hits.append((offset, value))
            if len(hits) >= max_hits:
                break
    return hits


def summarize_generic(row: Row, targets: set[int]) -> None:
    data = row.data
    print(f"row {row_label(row)} len=0x{len(data):x}")
    first_words = []
    for offset in range(0, min(len(data), 0x40), 4):
        first_words.append(f"+0x{offset:02x}={fmt_word(word_at(data, offset))}")
    print(f"  first_words={' '.join(first_words) if first_words else '-'}")

    hits = target_u16_hits(data, targets)
    if targets:
        rendered_hits = " ".join(f"0x{value:04x}@0x{offset:x}" for offset, value in hits)
        print(f"  target_u16_hits={rendered_hits if rendered_hits else '-'}")

    refs = []
    for offset in range(0, len(data) - 3, 4):
        value = word_at(data, offset)
        if value is not None and 0x80800000 <= value <= 0x81FFFFFF:
            refs.append((offset, value))
    rendered_refs = " ".join(
        f"+0x{offset:x}=0x{value:08x}{ref_label(value)}" for offset, value in refs[:16]
    )
    print(f"  embedded_refs={rendered_refs if rendered_refs else '-'}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("paths", nargs="+", type=Path, help="row files or directories")
    parser.add_argument(
        "--target-u16",
        action="append",
        type=parse_int,
        default=[],
        help="only print u16 array blocks containing this value; may be repeated",
    )
    parser.add_argument(
        "--all-u16-arrays",
        action="store_true",
        help="print every recognized u16-array block, not only target hits",
    )
    parser.add_argument(
        "--kind",
        action="append",
        type=parse_int,
        default=[],
        help="only include rows whose low 16-bit tag matches this value; may be repeated",
    )
    parser.add_argument(
        "--tag",
        action="append",
        type=parse_int,
        default=[],
        help="only include rows whose full 32-bit tag matches this value; may be repeated",
    )
    parser.add_argument(
        "--dedupe-tags",
        action="store_true",
        help="print only the first matching row for each full tag/ref pair",
    )
    parser.add_argument(
        "--kind-table-row",
        type=Path,
        help="optional extracted active 0x80a5f178 row; annotates rows present in the raw compact-kind table",
    )
    parser.add_argument(
        "--jsonl",
        action="append",
        type=Path,
        default=[],
        help="decrypted BAP JSONL to scan for selected/runtime observations of package-side raw kinds",
    )
    parser.add_argument(
        "--traffic-root",
        action="append",
        type=Path,
        default=[],
        help="traffic root to scan for selected/runtime observations of package-side raw kinds",
    )
    parser.add_argument(
        "--traffic-kind-min",
        type=parse_int,
        default=0x8000,
        help="minimum raw kind to include when scanning traffic observations",
    )
    parser.add_argument(
        "--traffic-kind-max",
        type=parse_int,
        default=0x98FF,
        help="maximum raw kind to include when scanning traffic observations",
    )
    parser.add_argument(
        "--runtime-length",
        type=parse_int,
        default=DEFAULT_RUNTIME_LENGTH,
        help="runtime row body length to count for traffic observations; use -1 for all lengths",
    )
    args = parser.parse_args()

    rows = iter_rows(args.paths)
    kinds = {kind & 0xFFFF for kind in args.kind}
    tags = {tag & 0xFFFFFFFF for tag in args.tag}
    targets = {value & 0xFFFF for value in args.target_u16}
    if args.all_u16_arrays:
        targets = set()
    kind_hits_by_tag = kind_table_hits_by_row_tag(args.kind_table_row)
    runtime_length = None if args.runtime_length < 0 else args.runtime_length
    jsonl_paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    selected_counts, runtime_counts = runtime_observation_counts_by_kind(
        jsonl_paths,
        length=runtime_length,
        kind_min=args.traffic_kind_min,
        kind_max=args.traffic_kind_max,
    )
    seen_tag_refs: set[tuple[int | None, int | None]] = set()

    for row in sorted(rows, key=lambda item: str(item.path)):
        if tags and (row.tag is None or row.tag not in tags):
            continue
        if kinds and (row.tag is None or (row.tag & 0xFFFF) not in kinds):
            continue
        if args.dedupe_tags:
            key = (row.tag, row.ref)
            if key in seen_tag_refs:
                continue
            seen_tag_refs.add(key)
        if row.ref == INV_ITEM_REF:
            kind_hits = None
            if args.kind_table_row is not None and row.tag is not None:
                kind_hits = kind_hits_by_tag.get(row.tag, [])
            summarize_inv_item(
                row,
                kind_hits=kind_hits,
                selected_counts=selected_counts,
                runtime_counts=runtime_counts,
            )
        elif row.ref == DISPLAY_REF:
            summarize_display(row)
        elif args.all_u16_arrays or targets:
            summarize_u16_arrays(row, targets)
            if tags or kinds:
                summarize_generic(row, targets)
        elif tags or kinds:
            summarize_generic(row, targets)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
