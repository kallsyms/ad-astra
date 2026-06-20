#!/usr/bin/env python3
"""Scan extracted package rows for exact 32-bit tag/word references."""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
import re
from pathlib import Path
from typing import Iterable


ROW_NAME_RE = re.compile(
    r"^(?P<tag>[0-9a-fA-F]{8})_ref-(?P<ref>[0-9a-fA-F]{8})_type-"
)

REF_LABELS = {
    # Cross-checked against the local Charm D1 Rise of Iron schema source.
    0x80801AB5: "D1 SEntityModel/B51A8080",
    0x80801806: "D1 InventoryItemDefinition/06188080",
    0x80801933: "D1 InventoryItemDefinition table/33198080",
    0x808016BD: "D1 InventoryItemDefinition entry/BD168080",
    0x80803484: "D1 string/display data/84348080",
    0x808034C7: "D1 string table/C7348080",
}


def parse_int(text: str) -> int:
    return int(text, 0)


def ref_label(ref: int | None) -> str:
    if ref is None:
        return ""
    label = REF_LABELS.get(ref)
    return f"({label})" if label else ""


def parse_row_name(path: Path) -> tuple[int, int] | None:
    match = ROW_NAME_RE.match(path.name)
    if match is None:
        return None
    return int(match.group("tag"), 16), int(match.group("ref"), 16)


def iter_bins(paths: Iterable[Path]) -> Iterable[Path]:
    for path in paths:
        if path.is_file() and path.suffix == ".bin":
            yield path
        elif path.is_dir():
            yield from sorted(child for child in path.rglob("*.bin") if child.is_file())


def find_offsets(data: bytes, needle: bytes, *, max_offsets: int) -> list[int]:
    out: list[int] = []
    start = 0
    while True:
        pos = data.find(needle, start)
        if pos < 0:
            return out
        out.append(pos)
        if len(out) >= max_offsets:
            return out
        start = pos + 1


def format_offsets(offsets: list[int]) -> str:
    return ",".join(f"0x{offset:x}" for offset in offsets)


def format_ref(ref: int | None) -> str:
    if ref is None:
        return "<unparsed>"
    return f"0x{ref:08x}{ref_label(ref)}"


def collect_target_values(args: argparse.Namespace) -> list[int]:
    targets: dict[int, None] = {}
    for value in args.target or []:
        targets[value & 0xFFFFFFFF] = None
    for target_dir in args.target_row_dir or []:
        for path in iter_bins([target_dir]):
            parsed = parse_row_name(path)
            if parsed is not None:
                targets[parsed[0]] = None
    return sorted(targets)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("paths", nargs="+", type=Path, help="extracted package row .bin files or directories")
    parser.add_argument(
        "--target",
        action="append",
        type=parse_int,
        help="32-bit value to search for; may be repeated",
    )
    parser.add_argument(
        "--target-row-dir",
        action="append",
        type=Path,
        help="collect row tags from every .bin filename in this directory as targets",
    )
    parser.add_argument(
        "--max-offsets",
        type=int,
        default=8,
        help="maximum payload offsets to print per endian/value hit",
    )
    parser.add_argument(
        "--summary-only",
        action="store_true",
        help="suppress per-file hit lines and print target/ref hit summaries",
    )
    parser.add_argument(
        "--ref-summary-limit",
        type=int,
        default=12,
        help="maximum refs to print per target in summary mode",
    )
    args = parser.parse_args()

    targets = collect_target_values(args)
    if not targets:
        raise SystemExit("no targets supplied; use --target or --target-row-dir")

    scanned = 0
    hit_files = 0
    target_hit_files: Counter[int] = Counter()
    target_ref_counts: dict[int, Counter[int | None]] = defaultdict(Counter)
    for path in iter_bins(args.paths):
        scanned += 1
        parsed = parse_row_name(path)
        row_hits: list[str] = []
        hit_targets: set[int] = set()
        if parsed is not None:
            tag, ref = parsed
            if tag in targets:
                row_hits.append(f"filename-tag=0x{tag:08x}")
                hit_targets.add(tag)
            if ref in targets:
                row_hits.append(f"filename-ref=0x{ref:08x}")
                hit_targets.add(ref)

        data = path.read_bytes()
        payload_hits: list[str] = []
        for target in targets:
            be = find_offsets(data, target.to_bytes(4, "big"), max_offsets=args.max_offsets)
            le = find_offsets(data, target.to_bytes(4, "little"), max_offsets=args.max_offsets)
            if be:
                payload_hits.append(f"0x{target:08x}:be@{format_offsets(be)}")
                hit_targets.add(target)
            if le and target.to_bytes(4, "little") != target.to_bytes(4, "big"):
                payload_hits.append(f"0x{target:08x}:le@{format_offsets(le)}")
                hit_targets.add(target)

        if row_hits or payload_hits:
            hit_files += 1
            parsed_ref = parsed[1] if parsed is not None else None
            for target in hit_targets:
                target_hit_files[target] += 1
                target_ref_counts[target][parsed_ref] += 1
            detail = "; ".join(row_hits + payload_hits)
            if not args.summary_only:
                print(f"{path}: {detail}")

    print(f"scanned_files={scanned} targets={len(targets)} hit_files={hit_files}")
    if args.summary_only:
        print("target_hit_summary:")
        for target in targets:
            print(f"  0x{target:08x}: hit_files={target_hit_files[target]}")
            for ref, count in target_ref_counts[target].most_common(args.ref_summary_limit):
                print(f"    ref={format_ref(ref)} hit_files={count}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
