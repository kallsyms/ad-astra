#!/usr/bin/env python3
"""Join package-wide scan CSVs by row tag and package.

The Black Garden package-wide scans are saved as simple CSV rows from raw word
searches. This helper asks whether a filtered primary candidate set, such as
support rows with fixed `0x01da` family-word offsets, co-occurs with title or
description hash hits in the same package row or at least the same package.
"""

from __future__ import annotations

import argparse
import csv
from collections import Counter, defaultdict
from dataclasses import dataclass, field
from pathlib import Path


@dataclass(frozen=True)
class ScanHit:
    tag: int
    pkg: int
    index: int
    ref: int
    row_type: int
    subtype: int
    size: int
    word: int
    endian: str
    offset: int

    @property
    def kind(self) -> int:
        return self.tag & 0xFFFF


@dataclass
class RowHits:
    tag: int
    hits: list[ScanHit] = field(default_factory=list)

    @property
    def first(self) -> ScanHit:
        return self.hits[0]

    @property
    def offsets(self) -> set[tuple[str, int]]:
        return {(hit.endian, hit.offset) for hit in self.hits}


def parse_int(text: str) -> int:
    return int(text, 0)


def parse_secondary(text: str) -> tuple[str, Path]:
    if "=" not in text:
        path = Path(text)
        return path.stem, path
    label, raw_path = text.split("=", 1)
    if not label:
        raise argparse.ArgumentTypeError("secondary label must not be empty")
    return label, Path(raw_path)


def load_scan(path: Path) -> dict[int, RowHits]:
    rows: dict[int, RowHits] = {}
    with path.open(newline="") as fh:
        reader = csv.DictReader(fh)
        for row in reader:
            hit = ScanHit(
                tag=parse_int(row["tag"]),
                pkg=parse_int(row["pkg"]),
                index=parse_int(row["index"]),
                ref=parse_int(row["ref"]),
                row_type=parse_int(row["type"]),
                subtype=parse_int(row["subtype"]),
                size=parse_int(row["size"]),
                word=parse_int(row["word"]),
                endian=row["endian"],
                offset=parse_int(row["offset"]),
            )
            rows.setdefault(hit.tag, RowHits(tag=hit.tag)).hits.append(hit)
    return rows


def filter_primary(
    rows: dict[int, RowHits],
    *,
    ref: int | None,
    size: int | None,
    word: int | None,
    required_offsets: set[int],
    endian: str | None,
) -> dict[int, RowHits]:
    out: dict[int, RowHits] = {}
    for tag, row in rows.items():
        first = row.first
        if ref is not None and first.ref != ref:
            continue
        if size is not None and first.size != size:
            continue
        if word is not None and first.word != word:
            continue
        offsets = {
            hit.offset
            for hit in row.hits
            if endian is None or hit.endian == endian
        }
        if required_offsets and not required_offsets.issubset(offsets):
            continue
        out[tag] = row
    return out


def row_text(row: RowHits) -> str:
    first = row.first
    offsets = ",".join(
        f"{endian}@0x{offset:x}" for endian, offset in sorted(row.offsets, key=lambda item: (item[1], item[0]))
    )
    return (
        f"tag=0x{first.tag:08x} pkg=0x{first.pkg:04x} index=0x{first.index:04x} "
        f"kind=0x{first.kind:04x} ref=0x{first.ref:08x} size=0x{first.size:x} "
        f"word=0x{first.word:08x} offsets={offsets}"
    )


def print_rows(title: str, rows: list[RowHits], limit: int) -> None:
    print(title)
    if not rows:
        print("  -")
        return
    for row in rows[:limit]:
        print(f"  {row_text(row)}")
    if len(rows) > limit:
        print(f"  ... +{len(rows) - limit}")


def print_nearest_pairs(primary: dict[int, RowHits], secondary: dict[int, RowHits], limit: int) -> None:
    print("nearest_pairs_by_pkg_index:")
    if not primary or not secondary:
        print("  -")
        return
    pairs: list[tuple[int, int, int, RowHits, RowHits]] = []
    for primary_row in primary.values():
        p = primary_row.first
        for secondary_row in secondary.values():
            s = secondary_row.first
            pkg_delta = abs(p.pkg - s.pkg)
            index_delta = abs(p.index - s.index)
            tag_delta = abs(p.tag - s.tag)
            pairs.append((pkg_delta, index_delta, tag_delta, primary_row, secondary_row))
    for pkg_delta, index_delta, tag_delta, primary_row, secondary_row in sorted(pairs)[:limit]:
        p = primary_row.first
        s = secondary_row.first
        print(
            f"  pkg_delta=0x{pkg_delta:x} index_delta=0x{index_delta:x} tag_delta=0x{tag_delta:x} "
            f"primary=0x{p.tag:08x}/pkg=0x{p.pkg:04x}/idx=0x{p.index:04x}/ref=0x{p.ref:08x} "
            f"secondary=0x{s.tag:08x}/pkg=0x{s.pkg:04x}/idx=0x{s.index:04x}/ref=0x{s.ref:08x}/word=0x{s.word:08x}"
        )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("primary_csv", type=Path)
    parser.add_argument(
        "--secondary",
        action="append",
        type=parse_secondary,
        default=[],
        metavar="LABEL=CSV",
        help="secondary scan CSV to join against the filtered primary rows",
    )
    parser.add_argument("--primary-ref", type=parse_int, default=0x80801B4C)
    parser.add_argument("--primary-size", type=parse_int, default=0x25A)
    parser.add_argument("--primary-word", type=parse_int, default=None)
    parser.add_argument(
        "--primary-require-offset",
        action="append",
        type=parse_int,
        default=[],
        help="primary row offset that must contain the primary scan word; may be repeated",
    )
    parser.add_argument("--primary-endian", choices=("be", "le"), default="be")
    parser.add_argument("--limit", type=int, default=12)
    parser.add_argument("--nearest", type=int, default=0, help="print N nearest primary/secondary pairs by package and row index")
    args = parser.parse_args()

    primary_all = load_scan(args.primary_csv)
    required_offsets = {
        offset & 0xFFFFFFFF
        for offset in (args.primary_require_offset if args.primary_require_offset else [0x0C, 0x70])
    }
    primary = filter_primary(
        primary_all,
        ref=args.primary_ref,
        size=args.primary_size,
        word=args.primary_word,
        required_offsets=required_offsets,
        endian=args.primary_endian,
    )
    primary_pkgs = {row.first.pkg for row in primary.values()}
    print(
        f"primary_rows={len(primary)} primary_pkgs={len(primary_pkgs)} "
        f"source_rows={len(primary_all)}"
    )
    print("primary_counts_by_pkg:")
    for pkg, count in sorted(Counter(row.first.pkg for row in primary.values()).items()):
        print(f"  0x{pkg:04x}: {count}")

    for label, path in args.secondary:
        secondary = load_scan(path)
        tag_hits = [secondary[tag] for tag in sorted(set(primary) & set(secondary))]
        pkg_hits_by_pkg: dict[int, list[RowHits]] = defaultdict(list)
        for row in secondary.values():
            if row.first.pkg in primary_pkgs:
                pkg_hits_by_pkg[row.first.pkg].append(row)
        pkg_hit_rows = [
            row
            for pkg in sorted(pkg_hits_by_pkg)
            for row in sorted(pkg_hits_by_pkg[pkg], key=lambda item: item.first.index)
        ]
        print()
        print(
            f"secondary={label} rows={len(secondary)} pkgs={len({row.first.pkg for row in secondary.values()})} "
            f"tag_intersections={len(tag_hits)} pkg_intersections={len(pkg_hits_by_pkg)} "
            f"pkg_intersection_rows={len(pkg_hit_rows)}"
        )
        print_rows("same_tag_rows:", tag_hits, args.limit)
        print_rows("same_pkg_rows:", pkg_hit_rows, args.limit)
        if args.nearest:
            print_nearest_pairs(primary, secondary, args.nearest)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
