#!/usr/bin/env python3
"""Correlate quest-like runtime tail selectors with package support rows."""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path

from scan_pkg_row_refs import iter_bins, parse_row_name
from summarize_runtime_rows import RuntimeRow, iter_runtime_rows


DEFAULT_TAIL = 0xFFFB
SUPPORT_REF = 0x80801B4C


def parse_int(text: str) -> int:
    return int(text, 0)


def word_at(data: bytes, offset: int) -> int | None:
    if len(data) < offset + 4:
        return None
    return int.from_bytes(data[offset : offset + 4], "big")


@dataclass(frozen=True)
class SupportRow:
    path: Path
    tag: int
    ref: int
    length: int
    words: dict[int, int]

    @property
    def is_two_part_80801b4c(self) -> bool:
        return self.ref == SUPPORT_REF and self.words.get(0x04) == 2

    @property
    def two_part_tail_candidate(self) -> int | None:
        """Empirical diagnostic candidate from observed 0x98f3 two-part row.

        For observed kind 0x98f3, support row words +0x34=0x01b00002 and
        +0x48=0x0200000b produce runtime tail 0x1d8b as:

            (((0x01b0 + 0x0200 + 1) << 3) | (0x000b & 7))

        This is a candidate relation, not a proven general decoder.
        """
        if not self.is_two_part_80801b4c:
            return None
        w34 = self.words.get(0x34)
        w48 = self.words.get(0x48)
        if w34 is None or w48 is None:
            return None
        index = (w34 >> 16) + (w48 >> 16) + 1
        flags = w48 & 0x7
        return ((index << 3) | flags) & 0xFFFF


def index_support_rows(paths: list[Path]) -> dict[int, SupportRow]:
    rows: dict[int, SupportRow] = {}
    for path in iter_bins(paths):
        parsed = parse_row_name(path)
        if parsed is None:
            continue
        tag, ref = parsed
        if (tag & 0xFFFF0000) != 0x80AA0000:
            continue
        data = path.read_bytes()
        words = {
            offset: value
            for offset in (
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
            if (value := word_at(data, offset)) is not None
        }
        rows.setdefault(
            tag & 0xFFFF,
            SupportRow(path=path, tag=tag, ref=ref, length=len(data), words=words),
        )
    return rows


def collect_runtime_rows(paths: list[Path], length: int) -> dict[int, list[RuntimeRow]]:
    rows: dict[int, list[RuntimeRow]] = {}
    for row in iter_runtime_rows(paths, contexts=None):
        if len(row.body) != length:
            continue
        kind = row.compact_kind
        tail = row.tail_selector
        if kind is None or tail is None or tail == DEFAULT_TAIL:
            continue
        rows.setdefault(kind, []).append(row)
    return rows


def format_word(value: int | None) -> str:
    return "-" if value is None else f"0x{value:08x}"


def print_runtime_table(runtime_rows: dict[int, list[RuntimeRow]], support_rows: dict[int, SupportRow]) -> None:
    print("runtime_tail_selectors:")
    for kind, rows in sorted(runtime_rows.items()):
        tails = sorted({row.tail_selector for row in rows if row.tail_selector is not None})
        tail_text = ",".join(f"0x{tail:04x}" for tail in tails)
        if len(tails) == 1:
            tail = tails[0]
            index_text = f"0x{tail >> 3:04x}"
            flags_text = f"0x{tail & 0x7:x}"
            base_text = f"0x{(kind - (tail >> 3)) & 0xffff:04x}"
        else:
            index_text = flags_text = base_text = "mixed"
        support = support_rows.get(kind)
        if support is None:
            print(
                f"  kind=0x{kind:04x} tails={tail_text} rows={len(rows)} "
                f"index={index_text} flags={flags_text} kind_minus_index={base_text} support=-"
            )
            continue
        candidate = support.two_part_tail_candidate
        candidate_text = "-" if candidate is None else f"0x{candidate:04x}"
        print(
            f"  kind=0x{kind:04x} tails={tail_text} rows={len(rows)} "
            f"index={index_text} flags={flags_text} kind_minus_index={base_text} "
            f"support=0x{support.tag:08x}/ref=0x{support.ref:08x}/len=0x{support.length:x} "
            f"w0c={format_word(support.words.get(0x0c))} w70={format_word(support.words.get(0x70))} "
            f"w34={format_word(support.words.get(0x34))} w48={format_word(support.words.get(0x48))} "
            f"two_part_candidate={candidate_text}"
        )


def print_candidates(kinds: list[int], support_rows: dict[int, SupportRow]) -> None:
    if not kinds:
        return
    print("candidate_support_rows:")
    for kind in kinds:
        support = support_rows.get(kind)
        if support is None:
            print(f"  kind=0x{kind:04x} support=-")
            continue
        candidate = support.two_part_tail_candidate
        candidate_text = "-" if candidate is None else f"0x{candidate:04x}"
        print(
            f"  kind=0x{kind:04x} support=0x{support.tag:08x}/ref=0x{support.ref:08x}/len=0x{support.length:x} "
            f"w0c={format_word(support.words.get(0x0c))} w70={format_word(support.words.get(0x70))} "
            f"w34={format_word(support.words.get(0x34))} w48={format_word(support.words.get(0x48))} "
            f"two_part_candidate={candidate_text} path={support.path}"
        )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", nargs="+", type=Path, help="decrypted BAP JSONL capture(s)")
    parser.add_argument(
        "--pkg-row-dir",
        action="append",
        type=Path,
        default=[],
        help="directory of extracted package row .bin files; may be repeated",
    )
    parser.add_argument(
        "--candidate-kind",
        action="append",
        type=parse_int,
        default=[],
        help="print package support-row derived tail candidate for this raw kind",
    )
    parser.add_argument("--length", type=parse_int, default=155, help="runtime row body length to analyze")
    args = parser.parse_args()

    support_rows = index_support_rows(args.pkg_row_dir)
    runtime_rows = collect_runtime_rows(args.jsonl, args.length)
    print_runtime_table(runtime_rows, support_rows)
    print_candidates(args.candidate_kind, support_rows)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
