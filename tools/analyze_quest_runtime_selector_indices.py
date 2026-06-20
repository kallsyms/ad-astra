#!/usr/bin/env python3
"""Correlate quest runtime selector halfwords with structured package rows.

This is intentionally a correlation helper. A u16 package hit for a runtime
selector is not, by itself, proof of an active selected-character runtime tuple.
"""

from __future__ import annotations

import argparse
from collections import defaultdict
from dataclasses import dataclass
from pathlib import Path

from analyze_quest_definition_rows import (
    INV_ITEM_REF,
    Row,
    quest_index_block,
    u16_array_blocks,
)
from scan_pkg_row_refs import iter_bins, parse_row_name, ref_label
from summarize_runtime_rows import (
    RUNTIME_ROW_LEN,
    TAIL_SELECTOR_OFFSET,
    RuntimeRow,
    iter_jsonl_paths,
    iter_runtime_rows,
)


DEFAULT_SELECTOR = 0xFFFB
SELECTOR_TERMINATOR = 0xFFFE
MAX_SELECTOR_RUN_VALUES = 7


@dataclass(frozen=True)
class SelectorUse:
    row: RuntimeRow
    index: int
    value: int


@dataclass(frozen=True)
class PackageHit:
    path: Path
    tag: int | None
    ref: int | None
    kind: str
    offset: int
    detail: str


def parse_int(text: str) -> int:
    return int(text, 0)


def format_row_id(tag: int | None, ref: int | None) -> str:
    if tag is None or ref is None:
        return "<unparsed>"
    return f"0x{tag:08x}/ref=0x{ref:08x}{ref_label(ref)}"


def selector_run(body: bytes) -> list[int]:
    out: list[int] = []
    for index in range(MAX_SELECTOR_RUN_VALUES):
        offset = TAIL_SELECTOR_OFFSET + index * 2
        if offset + 2 > len(body):
            break
        value = int.from_bytes(body[offset : offset + 2], "big")
        if value == SELECTOR_TERMINATOR:
            break
        out.append(value)
    return out


def collect_selector_uses(
    jsonl_paths: list[Path],
    *,
    contexts: set[int] | None,
    length: int,
    kinds: set[int] | None,
    include_default: bool,
) -> tuple[dict[int, list[SelectorUse]], dict[tuple[int, tuple[int, ...]], int]]:
    uses: dict[int, list[SelectorUse]] = defaultdict(list)
    runs: dict[tuple[int, tuple[int, ...]], int] = defaultdict(int)
    for row in iter_runtime_rows(jsonl_paths, contexts):
        if len(row.body) != length:
            continue
        kind = row.compact_kind
        if kind is None:
            continue
        if kinds is not None and kind not in kinds:
            continue
        run = tuple(selector_run(row.body))
        if not run:
            continue
        runs[(kind, run)] += 1
        for index, value in enumerate(run):
            if not include_default and value == DEFAULT_SELECTOR:
                continue
            uses[value].append(SelectorUse(row=row, index=index, value=value))
    return uses, runs


def collect_package_hits(paths: list[Path], targets: set[int], *, max_hits_per_target: int) -> dict[int, list[PackageHit]]:
    hits: dict[int, list[PackageHit]] = defaultdict(list)
    for path in iter_bins(paths):
        parsed = parse_row_name(path)
        tag = parsed[0] if parsed is not None else None
        ref = parsed[1] if parsed is not None else None
        data = path.read_bytes()
        row = Row(path=path, tag=tag, ref=ref, data=data)

        if ref == INV_ITEM_REF:
            block = quest_index_block(data)
            if block is not None:
                offset, _count, values, _trailer_ref = block
                for item_index, raw in enumerate(values):
                    low = raw & 0xFFFF
                    if low not in targets or len(hits[low]) >= max_hits_per_target:
                        continue
                    lane = raw >> 24
                    hits[low].append(
                        PackageHit(
                            path=path,
                            tag=tag,
                            ref=ref,
                            kind="quest_index_block",
                            offset=offset + 20 + item_index * 4,
                            detail=f"lane={lane}:raw=0x{raw:08x}",
                        )
                    )

        for block_offset, _count, values in u16_array_blocks(data):
            for value_index, value in enumerate(values):
                if value not in targets or len(hits[value]) >= max_hits_per_target:
                    continue
                hits[value].append(
                    PackageHit(
                        path=path,
                        tag=tag,
                        ref=ref,
                        kind="u16_array_block",
                        offset=block_offset + 20 + value_index * 2,
                        detail=f"array_value_index={value_index}",
                    )
                )
    return hits


def print_runtime_runs(runs: dict[tuple[int, tuple[int, ...]], int]) -> None:
    print("runtime_selector_runs:")
    for (kind, run), count in sorted(runs.items(), key=lambda item: (item[0][0], item[0][1])):
        rendered = ",".join(f"0x{value:04x}" for value in run)
        print(f"  kind=0x{kind:04x} rows={count} run={rendered}")


def print_target_summary(
    targets: list[int],
    uses: dict[int, list[SelectorUse]],
    package_hits: dict[int, list[PackageHit]],
) -> None:
    print("target_summary:")
    for target in targets:
        target_uses = uses.get(target, [])
        role_counts: dict[int, int] = defaultdict(int)
        kind_counts: dict[int, int] = defaultdict(int)
        for use in target_uses:
            role_counts[use.index] += 1
            if use.row.compact_kind is not None:
                kind_counts[use.row.compact_kind] += 1
        roles = " ".join(f"idx{index}:{count}" for index, count in sorted(role_counts.items())) or "-"
        kinds = " ".join(f"0x{kind:04x}:{count}" for kind, count in sorted(kind_counts.items())) or "-"
        hits = package_hits.get(target, [])
        print(
            f"  target=0x{target:04x} runtime_uses={len(target_uses)} "
            f"runtime_indices={roles} runtime_kinds={kinds} package_hits={len(hits)}"
        )
        for hit in hits:
            print(
                f"    {hit.kind}@0x{hit.offset:x} {format_row_id(hit.tag, hit.ref)} "
                f"{hit.detail} path={hit.path}"
            )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", nargs="*", type=Path, help="decrypted BAP JSONL capture(s)")
    parser.add_argument(
        "--traffic-root",
        action="append",
        type=Path,
        default=[],
        help="recursively scan decrypted_bap.jsonl files under this capture root",
    )
    parser.add_argument(
        "--pkg-row-dir",
        action="append",
        type=Path,
        default=[],
        help="directory of extracted package row .bin files; may be repeated",
    )
    parser.add_argument("--context", action="append", type=parse_int)
    parser.add_argument("--kind", action="append", type=parse_int)
    parser.add_argument("--target", action="append", type=parse_int, default=[])
    parser.add_argument("--length", type=parse_int, default=RUNTIME_ROW_LEN)
    parser.add_argument("--include-default", action="store_true")
    parser.add_argument("--max-hits-per-target", type=int, default=12)
    parser.add_argument(
        "--only-targets",
        action="store_true",
        help="summarize only explicit --target values instead of every observed selector value",
    )
    parser.add_argument("--hide-runs", action="store_true")
    args = parser.parse_args()

    jsonl_paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    if not jsonl_paths:
        parser.error("provide at least one jsonl path or --traffic-root")
    if not args.pkg_row_dir:
        parser.error("provide at least one --pkg-row-dir")

    contexts = set(args.context) if args.context else None
    kinds = {kind & 0xFFFF for kind in args.kind} if args.kind else None
    uses, runs = collect_selector_uses(
        jsonl_paths,
        contexts=contexts,
        length=args.length,
        kinds=kinds,
        include_default=args.include_default,
    )
    explicit_targets = {value & 0xFFFF for value in args.target}
    targets = sorted(explicit_targets if args.only_targets else explicit_targets | set(uses))
    package_hits = collect_package_hits(
        args.pkg_row_dir,
        set(targets),
        max_hits_per_target=args.max_hits_per_target,
    )

    if not args.hide_runs:
        print_runtime_runs(runs)
    print_target_summary(targets, uses, package_hits)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
