#!/usr/bin/env python3
"""Summarize package-wide family-word scan CSVs.

The package-wide scans used for Black Garden work are saved as CSV rows from a
raw package search. This helper turns those raw hits into candidate package row
tags, optionally filters for fixed support-row offsets such as +0x0c/+0x70,
and joins the low 16-bit tag values against observed BAP selected refs and
runtime rows.
"""

from __future__ import annotations

import argparse
import csv
from collections import Counter, defaultdict
from dataclasses import dataclass, field
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from analyze_quest_state_refs import KIND_LABELS  # noqa: E402
from summarize_runtime_rows import iter_runtime_rows  # noqa: E402
from summarize_selected_refs import (  # noqa: E402
    RawSelectedRefHit,
    SelectedRefEntry,
    iter_selected_bodies,
    parse_selected_refs,
    scan_raw_selected_refs,
)


@dataclass
class FamilyCandidate:
    tag: int
    pkg: int
    index: int
    ref: int
    size: int
    word: int
    hits: list[tuple[str, int]] = field(default_factory=list)

    @property
    def kind(self) -> int:
        return self.tag & 0xFFFF


@dataclass(frozen=True)
class RuntimeHit:
    path: Path
    context: int
    sequence: int
    frame_order: int | None
    key: int
    tail: int | None


@dataclass(frozen=True)
class SelectedHit:
    path: Path
    context: int
    sequence: int
    key: int
    slot: int | None
    source: str


def parse_int(text: str) -> int:
    return int(text, 0)


def fmt_hex(value: int | None, width: int = 4) -> str:
    if value is None:
        return "-"
    return f"0x{value:0{width}x}"


def parse_csvs(paths: list[Path]) -> dict[int, FamilyCandidate]:
    candidates: dict[int, FamilyCandidate] = {}
    for path in paths:
        with path.open(newline="") as fh:
            reader = csv.DictReader(fh)
            for row in reader:
                tag = parse_int(row["tag"])
                candidate = candidates.get(tag)
                if candidate is None:
                    candidate = FamilyCandidate(
                        tag=tag,
                        pkg=parse_int(row["pkg"]),
                        index=parse_int(row["index"]),
                        ref=parse_int(row["ref"]),
                        size=parse_int(row["size"]),
                        word=parse_int(row["word"]),
                    )
                    candidates[tag] = candidate
                candidate.hits.append((row["endian"], parse_int(row["offset"])))
    return candidates


def offset_set(candidate: FamilyCandidate, endian: str | None) -> set[int]:
    return {
        offset
        for hit_endian, offset in candidate.hits
        if endian is None or hit_endian == endian
    }


def filter_candidates(
    candidates: dict[int, FamilyCandidate],
    *,
    ref: int | None,
    size: int | None,
    word: int | None,
    required_offsets: set[int],
    endian: str | None,
) -> list[FamilyCandidate]:
    out: list[FamilyCandidate] = []
    for candidate in candidates.values():
        if ref is not None and candidate.ref != ref:
            continue
        if size is not None and candidate.size != size:
            continue
        if word is not None and candidate.word != word:
            continue
        offsets = offset_set(candidate, endian)
        if required_offsets and not required_offsets.issubset(offsets):
            continue
        out.append(candidate)
    return sorted(out, key=lambda item: (item.pkg, item.index, item.tag))


def iter_jsonl_paths(paths: list[Path], traffic_roots: list[Path]) -> list[Path]:
    seen: set[Path] = set()
    out: list[Path] = []
    for path in paths:
        if path.is_dir():
            children = sorted(path.rglob("decrypted_bap.jsonl"))
        else:
            children = [path]
        for child in children:
            if child not in seen:
                seen.add(child)
                out.append(child)
    for root in traffic_roots:
        for child in sorted(root.rglob("decrypted_bap.jsonl")):
            if child not in seen:
                seen.add(child)
                out.append(child)
    return out


def collect_runtime_hits(paths: list[Path], kinds: set[int], length: int | None) -> dict[int, list[RuntimeHit]]:
    hits: dict[int, list[RuntimeHit]] = defaultdict(list)
    for row in iter_runtime_rows(paths, contexts=None):
        if length is not None and len(row.body) != length:
            continue
        if row.compact_kind not in kinds:
            continue
        hits[row.compact_kind].append(
            RuntimeHit(
                path=row.path,
                context=row.context,
                sequence=row.sequence,
                frame_order=row.frame_order,
                key=row.key,
                tail=row.tail_selector,
            )
        )
    return hits


def selected_from_entry(path: Path, context: int, sequence: int, entry: SelectedRefEntry) -> SelectedHit | None:
    if entry.kind is None or entry.key is None:
        return None
    return SelectedHit(
        path=path,
        context=context,
        sequence=sequence,
        key=entry.key,
        slot=entry.slot,
        source="sparse",
    )


def selected_from_raw(path: Path, context: int, sequence: int, hit: RawSelectedRefHit) -> SelectedHit:
    return SelectedHit(
        path=path,
        context=context,
        sequence=sequence,
        key=hit.key,
        slot=None,
        source="raw",
    )


def collect_selected_hits(
    paths: list[Path],
    kinds: set[int],
    runtime_hits: dict[int, list[RuntimeHit]],
) -> dict[int, list[SelectedHit]]:
    runtime_keys = {hit.key for hits in runtime_hits.values() for hit in hits}
    hits: dict[int, list[SelectedHit]] = defaultdict(list)
    seen: set[tuple[int, Path, int, int, int, int | None, str]] = set()
    kind_min = min(kinds) if kinds else 0
    kind_max = max(kinds) if kinds else 0
    for path in paths:
        for context, sequence, body in iter_selected_bodies(path, None):
            try:
                _count, entries, _bits = parse_selected_refs(body)
            except (EOFError, ValueError):
                entries = []
            for entry in entries:
                if entry.kind not in kinds:
                    continue
                hit = selected_from_entry(path, context, sequence, entry)
                if hit is None:
                    continue
                key = (entry.kind, hit.path, hit.context, hit.sequence, hit.key, hit.slot, hit.source)
                if key not in seen:
                    seen.add(key)
                    hits[entry.kind].append(hit)
            if runtime_keys:
                for raw in scan_raw_selected_refs(
                    body,
                    runtime_keys,
                    kind_min=kind_min,
                    kind_max=kind_max,
                    show_invalid=False,
                ):
                    if raw.kind not in kinds:
                        continue
                    hit = selected_from_raw(path, context, sequence, raw)
                    key = (raw.kind, hit.path, hit.context, hit.sequence, hit.key, hit.slot, hit.source)
                    if key not in seen:
                        seen.add(key)
                        hits[raw.kind].append(hit)
    return hits


def summarize_runtime(hits: list[RuntimeHit]) -> str:
    if not hits:
        return "-"
    tails = sorted({hit.tail for hit in hits if hit.tail is not None})
    tail_text = ",".join(fmt_hex(tail) for tail in tails) if tails else "-"
    return f"rows={len(hits)} tails={tail_text}"


def summarize_selected(hits: list[SelectedHit]) -> str:
    if not hits:
        return "-"
    pieces: list[str] = []
    for hit in hits[:3]:
        slot = "-" if hit.slot is None else str(hit.slot)
        pieces.append(f"{hit.source}:ctx{hit.context}:slot{slot}")
    if len(hits) > 3:
        pieces.append(f"+{len(hits) - 3}")
    return ";".join(pieces)


def print_summary(candidates: list[FamilyCandidate], runtime: dict[int, list[RuntimeHit]], selected: dict[int, list[SelectedHit]]) -> None:
    by_pkg = Counter(candidate.pkg for candidate in candidates)
    by_size = Counter(candidate.size for candidate in candidates)
    runtime_kinds = {kind for kind, hits in runtime.items() if hits}
    selected_kinds = {kind for kind, hits in selected.items() if hits}
    print(
        f"candidates={len(candidates)} "
        f"pkgs={len(by_pkg)} sizes={','.join(f'0x{size:x}:{count}' for size, count in sorted(by_size.items()))} "
        f"runtime_kinds={len(runtime_kinds)} selected_kinds={len(selected_kinds)}"
    )
    print("candidate_counts_by_pkg:")
    for pkg, count in sorted(by_pkg.items()):
        print(f"  0x{pkg:04x}: {count}")


def print_candidates(
    candidates: list[FamilyCandidate],
    runtime: dict[int, list[RuntimeHit]],
    selected: dict[int, list[SelectedHit]],
    *,
    only_observed: bool,
    limit: int | None,
) -> None:
    printed = 0
    print("candidates:")
    for candidate in candidates:
        runtime_text = summarize_runtime(runtime.get(candidate.kind, []))
        selected_text = summarize_selected(selected.get(candidate.kind, []))
        if only_observed and runtime_text == "-" and selected_text == "-":
            continue
        label = KIND_LABELS.get(candidate.kind, "-").replace(" ", "_")
        offsets = ",".join(
            f"{endian}@0x{offset:x}" for endian, offset in sorted(candidate.hits, key=lambda item: item[1])
        )
        print(
            f"  tag=0x{candidate.tag:08x} pkg=0x{candidate.pkg:04x} index=0x{candidate.index:04x} "
            f"kind=0x{candidate.kind:04x} ref=0x{candidate.ref:08x} size=0x{candidate.size:x} "
            f"word=0x{candidate.word:08x} offsets={offsets} label={label} "
            f"runtime={runtime_text} selected={selected_text}"
        )
        printed += 1
        if limit is not None and printed >= limit:
            break
    if limit is not None and printed >= limit:
        print(f"  ... limited to {limit}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("csv", nargs="+", type=Path, help="package-wide scan CSV(s)")
    parser.add_argument("--ref", type=parse_int, default=0x80801B4C)
    parser.add_argument(
        "--any-ref",
        action="store_true",
        help="do not filter candidates by package row ref",
    )
    parser.add_argument("--size", type=parse_int, default=0x25A)
    parser.add_argument(
        "--any-size",
        action="store_true",
        help="do not filter candidates by package row size",
    )
    parser.add_argument("--word", type=parse_int, default=None)
    parser.add_argument(
        "--require-offset",
        action="append",
        type=parse_int,
        default=[],
        help="offset that must contain the scan word; may be repeated",
    )
    parser.add_argument(
        "--no-required-offsets",
        action="store_true",
        help="do not require the default +0x0c/+0x70 support-row offsets",
    )
    parser.add_argument("--endian", choices=("be", "le", "any"), default="be")
    parser.add_argument("jsonl", nargs="*", type=Path)
    parser.add_argument("--traffic-root", action="append", type=Path, default=[])
    parser.add_argument("--runtime-length", type=parse_int, default=155)
    parser.add_argument("--summary-only", action="store_true")
    parser.add_argument("--only-observed", action="store_true")
    parser.add_argument("--limit", type=int)
    args = parser.parse_args()

    candidates = filter_candidates(
        parse_csvs(args.csv),
        ref=None if args.any_ref else args.ref,
        size=None if args.any_size else args.size,
        word=args.word,
        required_offsets={
            offset & 0xFFFFFFFF
            for offset in (
                []
                if args.no_required_offsets
                else (args.require_offset if args.require_offset else [0x0C, 0x70])
            )
        },
        endian=None if args.endian == "any" else args.endian,
    )
    kinds = {candidate.kind for candidate in candidates}
    jsonl_paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    runtime = collect_runtime_hits(jsonl_paths, kinds, args.runtime_length) if jsonl_paths else {}
    selected = collect_selected_hits(jsonl_paths, kinds, runtime) if jsonl_paths else {}
    print_summary(candidates, runtime, selected)
    if not args.summary_only:
        print_candidates(
            candidates,
            runtime,
            selected,
            only_observed=args.only_observed,
            limit=args.limit,
        )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
