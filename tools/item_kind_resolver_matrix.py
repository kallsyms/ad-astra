#!/usr/bin/env python3
"""Compare package-side item IDs against proven BAP compact item kinds.

This is a negative-control workbench for resolver shortcuts that looked tempting
before the active kind table was identified:

    public/API item hash or name -> BAP 0x0eb6ac38.root.3 compact kind

The current static resolver is the active 0x80a5f241 kind table. This script
keeps the older denied shortcuts easy to check: public-index tuple ordinals,
investment-row public-list indices, descriptor lows, and live metadata tag
arithmetic.
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent))

from item_kind_catalog import (  # noqa: E402
    InvestmentRowAnalysis,
    analyze_investment_row,
    compact_kind_candidate_tag,
    scan_public_index_row,
)


DEFAULT_PUBLIC_INDEX_ROW = Path(
    ".d1/runlogs/item-kind-probes/pkg-extract-base/80a58051_ref-80801933_type-10_subtype-00.bin"
)
DEFAULT_PUBLIC_LIST_ROW = Path(
    ".d1/runlogs/item-kind-probes/pkg-extract-base/80a58060_ref-808016fe_type-10_subtype-00.bin"
)


@dataclass(frozen=True)
class MatrixItem:
    label: str
    public_hash: int
    investment_tag: int
    investment_row: Path
    known_raw_kind: int | None = None
    known_runtime_metadata_base: int | None = None
    notes: str = ""


DEFAULT_ITEMS = (
    MatrixItem(
        label="Khvostov 7G-02",
        public_hash=0x1CBA8A98,
        investment_tag=0x80A5E02F,
        investment_row=Path(
            ".d1/runlogs/item-kind-probes/pkg-extract-base/80a5e02f_ref-80801806_type-10_subtype-00.bin"
        ),
        known_raw_kind=0x8E0E,
        known_runtime_metadata_base=0x80A600F6,
        notes="UI-proven compact kind; coherent rewrite target from Marshal-A",
    ),
    MatrixItem(
        label="Marshal-A",
        public_hash=0x6873AE9C,
        investment_tag=0x80A5DBB0,
        investment_row=Path(
            ".d1/runlogs/item-kind-probes/pkg-extract-base-marshal/80a5dbb0_ref-80801806_type-10_subtype-00.bin"
        ),
        known_raw_kind=0x8E17,
        known_runtime_metadata_base=0x80A60111,
        notes="UI-proven compact kind; captured equipped primary",
    ),
    MatrixItem(
        label="Gjallarhorn",
        public_hash=0x4BF4BE3F,
        investment_tag=0x80A5DBF3,
        investment_row=Path(
            ".d1/runlogs/item-kind-probes/pkg-extract-gjallarhorn/80a5dbf3_ref-80801806_type-10_subtype-00.bin"
        ),
        known_raw_kind=0x8825,
        known_runtime_metadata_base=None,
        notes="active 0x80a5f241 kind table maps public hash 0x4bf4be3f to decoded 0x0825/raw 0x8825",
    ),
)


def fmt_hex(value: int | None, width: int = 4) -> str:
    if value is None:
        return "-"
    return f"0x{value:0{width}x}"


def raw_from_decoded(decoded: int | None) -> int | None:
    if decoded is None:
        return None
    return 0x8000 | (decoded & 0x7FFF)


def verdict(got: int | None, want: int | None) -> str:
    if got is None or want is None:
        return "-"
    return "yes" if (got & 0xFFFF) == (want & 0xFFFF) else "no"


def candidate_from_metadata_base(tag: int | None) -> int | None:
    """Invert the observed compact-kind -> 3-row metadata-base arithmetic.

    Live table probes showed:

        raw 0x8e0e -> 0x80a600f6, 0x80a600f7, 0x80a600f8
        raw 0x8e17 -> 0x80a60111, 0x80a60112, 0x80a60113

    The relation is useful as a negative test: if a public/update row is
    mistaken for this metadata-base row, the inverted compact kind should be
    tested against known controls before using it as an equip ID.
    """

    if tag is None:
        return None
    base = 0x80A456CC
    delta = tag - base
    if delta < 0 or delta % 3 != 0:
        return None
    return delta // 3


def row_for_item(
    item: MatrixItem,
    *,
    public_index_row: Path,
    public_list_row: Path,
) -> tuple[InvestmentRowAnalysis, int | None]:
    analysis = analyze_investment_row(
        item.investment_row,
        expected_public_hash=item.public_hash,
        compact_kind=item.known_raw_kind,
        public_list_row=public_list_row,
    )
    hits = scan_public_index_row(public_index_row, item.public_hash)
    tuple_index = hits[0].tuple_index if hits else None
    return analysis, tuple_index


def emit_matrix(args: argparse.Namespace) -> int:
    public_index_row = args.public_index_row
    public_list_row = args.public_list_row

    print("# Item Kind Resolver Matrix")
    print()
    print("| item | public hash | investment tag | public-index tuple | tuple as raw | public-list index | list as raw | descriptor lows as raw | known raw kind | candidate tag | control match |")
    print("| --- | --- | --- | ---: | --- | --- | --- | --- | --- | --- | --- |")

    analyses: list[tuple[MatrixItem, InvestmentRowAnalysis, int | None]] = []
    for item in DEFAULT_ITEMS:
        if not item.investment_row.exists():
            print(f"missing investment row for {item.label}: {item.investment_row}", file=sys.stderr)
            return 1
        analysis, tuple_index = row_for_item(
            item,
            public_index_row=public_index_row,
            public_list_row=public_list_row,
        )
        analyses.append((item, analysis, tuple_index))

        tuple_raw = raw_from_decoded(tuple_index)
        list_raw = raw_from_decoded(analysis.public_list_index)
        desc_a_raw = raw_from_decoded(analysis.subtype_pair_a & 0xFFFF if analysis.subtype_pair_a is not None else None)
        desc_b_raw = raw_from_decoded(analysis.subtype_pair_b & 0xFFFF if analysis.subtype_pair_b is not None else None)
        descriptor_raws = f"{fmt_hex(desc_a_raw)}/{fmt_hex(desc_b_raw)}"
        candidate_tag = (
            fmt_hex(compact_kind_candidate_tag(item.known_raw_kind), 8)
            if item.known_raw_kind is not None
            else "-"
        )
        matches = []
        if item.known_raw_kind is not None:
            matches.append(f"tuple={verdict(tuple_raw, item.known_raw_kind)}")
            matches.append(f"list={verdict(list_raw, item.known_raw_kind)}")
            matches.append(f"descA={verdict(desc_a_raw, item.known_raw_kind)}")
            matches.append(f"descB={verdict(desc_b_raw, item.known_raw_kind)}")
        else:
            matches.append("no-known-raw-kind")

        print(
            f"| {item.label} | `{fmt_hex(item.public_hash, 8)}` | "
            f"`{fmt_hex(item.investment_tag, 8)}` | "
            f"{tuple_index if tuple_index is not None else '-'} | "
            f"`{fmt_hex(tuple_raw)}` | "
            f"`{fmt_hex(analysis.public_list_index)}` | "
            f"`{fmt_hex(list_raw)}` | "
            f"`{descriptor_raws}` | "
            f"`{fmt_hex(item.known_raw_kind)}` | "
            f"`{candidate_tag}` | "
            f"{', '.join(matches)} |"
        )

    print()
    print("## Per-Item Row Details")
    print()
    for item, analysis, tuple_index in analyses:
        public_list_match = (
            "match" if analysis.public_list_hash_matches else "no-match"
            if analysis.public_list_hash_matches is not None
            else "unknown"
        )
        stats = " ".join(f"0x{k:02x}=0x{v:x}" for k, v in analysis.stat_pairs) or "-"
        print(f"### {item.label}")
        print()
        print(f"- public hash at investment row `0x20`: `{fmt_hex(analysis.public_hash_at_0x20, 8)}`")
        print(f"- public-index tuple index: `{tuple_index if tuple_index is not None else '-'}`")
        print(
            "- investment `0x9c` public-list word: "
            f"`{fmt_hex(analysis.public_list_word, 8)}` "
            f"(index `{fmt_hex(analysis.public_list_index)}`, hash-at-offset "
            f"`{fmt_hex(analysis.public_list_hash_at_offset, 8)}`, {public_list_match})"
        )
        print(
            "- descriptor pair at `0x100/0x104`: "
            f"`{fmt_hex(analysis.subtype_pair_a, 8)}` / `{fmt_hex(analysis.subtype_pair_b, 8)}`"
        )
        print(f"- stat pairs from `0x150`: `{stats}`")
        if item.known_raw_kind is not None:
            print(
                f"- known compact raw `{fmt_hex(item.known_raw_kind)}` "
                f"candidate globals tag `{fmt_hex(compact_kind_candidate_tag(item.known_raw_kind), 8)}`"
            )
            print(
                "- compact byte hits inside investment row: "
                f"raw-be={len(analysis.compact_kind_be_hits)}, "
                f"raw-le={len(analysis.compact_kind_le_hits)}, "
                f"tag-be={len(analysis.compact_tag_be_hits)}, "
                f"tag-le={len(analysis.compact_tag_le_hits)}"
            )
        print(f"- notes: {item.notes}")
        print()

    print("## Resolver Verdicts")
    print()
    print("- Public-index tuple ordinals do not match known compact kinds.")
    print("- Investment-row `0x9c` public-list indices do not match known compact kinds.")
    print("- Descriptor lows at `0x100/0x104` do not match known compact kinds; for Gjallarhorn the corrected raw forms `0x8fd3`/`0x8fd4` were empirically rejected.")
    print("- Known investment rows do not embed their proven compact raw kinds or full `0x80aa....` compact tags.")
    print("- Current static resolver: active table 0x80a5f241 maps public_hash to decoded index; raw BAP kind is decoded_index|0x8000.")
    print("- This matrix remains useful as a regression check that the old tuple/list/descriptor shortcuts are not wire IDs.")
    return 0


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--public-index-row",
        type=Path,
        default=DEFAULT_PUBLIC_INDEX_ROW,
        help="extracted 0x80a58051 public hash -> investment tag row",
    )
    parser.add_argument(
        "--public-list-row",
        type=Path,
        default=DEFAULT_PUBLIC_LIST_ROW,
        help="extracted 0x80a58060 public/list row referenced by investment offset 0x9c",
    )
    return parser.parse_args()


def main() -> int:
    args = parse_args()
    for row_path in (args.public_index_row, args.public_list_row):
        if not row_path.exists():
            print(f"missing row file: {row_path}", file=sys.stderr)
            return 1
    return emit_matrix(args)


if __name__ == "__main__":
    raise SystemExit(main())
