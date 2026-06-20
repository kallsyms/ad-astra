#!/usr/bin/env python3
"""Join quest runtime kinds to package support-row evidence.

This is a synthesis view for the Black Garden/runtime bridge work. It combines:

- observed selected-character refs from selected `eb4b8439` bodies;
- observed `0x0eb6ac38` runtime row compact kinds and tail selectors;
- extracted `0x80aa....` support child rows;
- extracted support parent-table membership.
"""

from __future__ import annotations

import argparse
from collections import defaultdict
from dataclasses import dataclass
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from analyze_pkg_support_parent_tables import flat_runs, record_groups, tag_hits  # noqa: E402
from analyze_quest_state_refs import KIND_LABELS, SLOT_HINT_BY_KIND  # noqa: E402
from analyze_quest_tail_selectors import SupportRow, index_support_rows  # noqa: E402
from scan_pkg_row_refs import iter_bins, parse_row_name, ref_label  # noqa: E402
from summarize_runtime_rows import iter_runtime_rows  # noqa: E402
from summarize_selected_refs import (  # noqa: E402
    BIAS16,
    RawSelectedRefHit,
    SelectedRefEntry,
    iter_selected_bodies,
    parse_selected_refs,
    scan_raw_selected_refs,
)


DEFAULT_RUNTIME_LENGTH = 155


@dataclass(frozen=True)
class SelectedObservation:
    path: Path
    context: int
    sequence: int
    kind: int
    key: int
    slot: int | None
    meta: tuple[int | None, int | None, int | None]
    source: str


@dataclass(frozen=True)
class RuntimeObservation:
    path: Path
    context: int
    sequence: int
    frame_order: int | None
    key: int
    kind: int
    tail: int | None
    length: int


@dataclass(frozen=True)
class ParentMembership:
    parent_tag: int
    parent_ref: int
    kind: int
    shape: str
    detail: str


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


def fmt_hex(value: int | None, width: int) -> str:
    if value is None:
        return "-"
    return f"0x{value:0{width}x}"


def fmt_meta(meta: tuple[int | None, int | None, int | None]) -> str:
    return ",".join("-" if value is None else str(value) for value in meta)


def fmt_support_word(row: SupportRow | None, offset: int) -> str:
    if row is None:
        return "-"
    value = row.words.get(offset)
    return "-" if value is None else f"0x{value:08x}"


def runtime_keys(paths: list[Path], length: int | None) -> set[int]:
    keys: set[int] = set()
    for row in iter_runtime_rows(paths, contexts=None):
        if length is not None and len(row.body) != length:
            continue
        keys.add(row.key)
    return keys


def selected_from_entry(
    path: Path,
    context: int,
    sequence: int,
    entry: SelectedRefEntry,
) -> SelectedObservation | None:
    if entry.kind is None or entry.key is None:
        return None
    return SelectedObservation(
        path=path,
        context=context,
        sequence=sequence,
        kind=entry.kind,
        key=entry.key,
        slot=entry.slot,
        meta=entry.meta,
        source="sparse",
    )


def selected_from_raw(
    path: Path,
    context: int,
    sequence: int,
    hit: RawSelectedRefHit,
) -> SelectedObservation:
    return SelectedObservation(
        path=path,
        context=context,
        sequence=sequence,
        kind=hit.kind,
        key=hit.key,
        slot=SLOT_HINT_BY_KIND.get(hit.kind),
        meta=hit.meta,
        source="raw",
    )


def collect_selected_observations(
    paths: list[Path],
    keys: set[int],
    *,
    kind_min: int,
    kind_max: int,
) -> dict[int, list[SelectedObservation]]:
    by_kind: dict[int, list[SelectedObservation]] = defaultdict(list)
    seen: set[tuple[Path, int, int, int, int, int | None, str]] = set()
    for path in paths:
        for context, sequence, body in iter_selected_bodies(path, None):
            sparse_entries: list[SelectedObservation] = []
            try:
                _, entries, _ = parse_selected_refs(body)
            except (EOFError, ValueError):
                entries = []
            for entry in entries:
                obs = selected_from_entry(path, context, sequence, entry)
                if obs is not None and kind_min <= obs.kind <= kind_max:
                    sparse_entries.append(obs)

            raw_hits = scan_raw_selected_refs(
                body,
                keys,
                kind_min=kind_min,
                kind_max=kind_max,
                show_invalid=False,
            )
            raw_entries = [selected_from_raw(path, context, sequence, hit) for hit in raw_hits]

            for obs in sparse_entries + raw_entries:
                key = (obs.path, obs.context, obs.sequence, obs.kind, obs.key, obs.slot, obs.source)
                if key in seen:
                    continue
                seen.add(key)
                by_kind[obs.kind].append(obs)
    return by_kind


def collect_runtime_observations(
    paths: list[Path],
    *,
    length: int | None,
    kind_min: int,
    kind_max: int,
) -> dict[int, list[RuntimeObservation]]:
    by_kind: dict[int, list[RuntimeObservation]] = defaultdict(list)
    for row in iter_runtime_rows(paths, contexts=None):
        if length is not None and len(row.body) != length:
            continue
        kind = row.compact_kind
        if kind is None or not (kind_min <= kind <= kind_max):
            continue
        by_kind[kind].append(
            RuntimeObservation(
                path=row.path,
                context=row.context,
                sequence=row.sequence,
                frame_order=row.frame_order,
                key=row.key,
                kind=kind,
                tail=row.tail_selector,
                length=len(row.body),
            )
        )
    return by_kind


def collect_parent_memberships(paths: list[Path]) -> dict[int, list[ParentMembership]]:
    by_kind: dict[int, list[ParentMembership]] = defaultdict(list)
    seen: set[ParentMembership] = set()
    for path in iter_bins(paths):
        parsed = parse_row_name(path)
        if parsed is None:
            continue
        parent_tag, parent_ref = parsed
        data = path.read_bytes()
        hits = tag_hits(data)
        for run in flat_runs(hits):
            for index, hit in enumerate(run):
                membership = ParentMembership(
                    parent_tag=parent_tag,
                    parent_ref=parent_ref,
                    kind=hit.tag & 0xFFFF,
                    shape="flat",
                    detail=f"index={index}/{len(run)} offset=0x{hit.offset:x}",
                )
                if membership in seen:
                    continue
                seen.add(membership)
                by_kind[membership.kind].append(membership)
        for group in record_groups(data):
            for offset, words in group.records:
                tag = words[0]
                membership = ParentMembership(
                    parent_tag=parent_tag,
                    parent_ref=parent_ref,
                    kind=tag & 0xFFFF,
                    shape="record",
                    detail=(
                        f"offset=0x{offset:x} words="
                        + "/".join(f"{word:08x}" for word in words[2:7])
                    ),
                )
                if membership in seen:
                    continue
                seen.add(membership)
                by_kind[membership.kind].append(membership)
    return by_kind


def summarize_selected(observations: list[SelectedObservation]) -> str:
    if not observations:
        return "-"
    parts: list[str] = []
    for obs in observations[:4]:
        slot = "-" if obs.slot is None else str(obs.slot)
        parts.append(
            f"{obs.source}:ctx{obs.context}:slot{slot}:meta{fmt_meta(obs.meta)}"
        )
    if len(observations) > 4:
        parts.append(f"+{len(observations) - 4}")
    return ";".join(parts)


def summarize_runtime(observations: list[RuntimeObservation]) -> str:
    if not observations:
        return "-"
    tails = sorted({tail for obs in observations if (tail := obs.tail) is not None})
    tail_parts = ["-"] if any(obs.tail is None for obs in observations) else []
    tail_parts.extend(fmt_hex(tail, 4) for tail in tails)
    tail_text = ",".join(tail_parts)
    return f"rows={len(observations)} tails={tail_text}"


def summarize_parent(memberships: list[ParentMembership]) -> str:
    if not memberships:
        return "-"
    parts: list[str] = []
    for member in memberships[:4]:
        parts.append(
            f"{member.shape}:0x{member.parent_tag:08x}/0x{member.parent_ref:08x}"
            f"{ref_label(member.parent_ref)}:{member.detail}"
        )
    if len(memberships) > 4:
        parts.append(f"+{len(memberships) - 4}")
    return ";".join(parts)


def summarize_support(row: SupportRow | None) -> str:
    if row is None:
        return "-"
    candidate = row.two_part_tail_candidate
    return (
        f"0x{row.tag:08x}/ref=0x{row.ref:08x}{ref_label(row.ref)}/len=0x{row.length:x}"
        f"/w04={fmt_support_word(row, 0x04)}"
        f"/w0c={fmt_support_word(row, 0x0c)}"
        f"/w70={fmt_support_word(row, 0x70)}"
        f"/tail_candidate={fmt_hex(candidate, 4)}"
    )


def summarize_support_words(row: SupportRow | None, offsets: list[int]) -> str:
    if not offsets:
        return ""
    if row is None:
        return "-"
    return "/".join(
        f"w{offset:02x}={fmt_support_word(row, offset)}" for offset in offsets
    )


def print_table(
    kinds: list[int],
    selected: dict[int, list[SelectedObservation]],
    runtime: dict[int, list[RuntimeObservation]],
    support_rows: dict[int, SupportRow],
    parent_memberships: dict[int, list[ParentMembership]],
    support_word_offsets: list[int],
) -> None:
    columns = ["kind", "label", "selected_refs", "runtime_rows"]
    if support_word_offsets:
        columns.append("support_words")
    columns.extend(["support_row", "parent_membership"])
    print(" ".join(columns))
    for kind in kinds:
        label = KIND_LABELS.get(kind, "")
        if not label and kind in SLOT_HINT_BY_KIND:
            label = f"slot_hint_{SLOT_HINT_BY_KIND[kind]}"
        label = label.replace(" ", "_") if label else "-"
        support_row = support_rows.get(kind)
        support_words = (
            f"{summarize_support_words(support_row, support_word_offsets)} "
            if support_word_offsets
            else ""
        )
        print(
            f"0x{kind:04x}/{kind - BIAS16} "
            f"{label} "
            f"{summarize_selected(selected.get(kind, []))} "
            f"{summarize_runtime(runtime.get(kind, []))} "
            f"{support_words}"
            f"{summarize_support(support_row)} "
            f"{summarize_parent(parent_memberships.get(kind, []))}"
        )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", nargs="*", type=Path)
    parser.add_argument("--traffic-root", action="append", type=Path, default=[])
    parser.add_argument("--pkg-row-dir", action="append", type=Path, default=[])
    parser.add_argument("--parent-row-dir", action="append", type=Path, default=[])
    parser.add_argument("--candidate-kind", action="append", type=parse_int, default=[])
    parser.add_argument("--kind", action="append", type=parse_int, default=[])
    parser.add_argument("--kind-min", type=parse_int, default=0x9400)
    parser.add_argument("--kind-max", type=parse_int, default=0x98FF)
    parser.add_argument("--length", type=parse_int, default=DEFAULT_RUNTIME_LENGTH)
    parser.add_argument(
        "--include-support-range",
        action="store_true",
        help="include every loaded support row whose kind is inside --kind-min/--kind-max",
    )
    parser.add_argument(
        "--support-word-offset",
        action="append",
        type=parse_int,
        default=[],
        help="extra support-row word offset to print as a compact comparison column; may be repeated",
    )
    args = parser.parse_args()

    jsonl_paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    if not jsonl_paths:
        parser.error("provide at least one jsonl path or --traffic-root")

    keys = runtime_keys(jsonl_paths, args.length)
    selected = collect_selected_observations(
        jsonl_paths,
        keys,
        kind_min=args.kind_min,
        kind_max=args.kind_max,
    )
    runtime = collect_runtime_observations(
        jsonl_paths,
        length=args.length,
        kind_min=args.kind_min,
        kind_max=args.kind_max,
    )
    support_rows = index_support_rows(args.pkg_row_dir)
    parent_memberships = collect_parent_memberships(args.parent_row_dir)

    if args.kind:
        kind_set = set(args.kind) | set(args.candidate_kind)
    else:
        kind_set = set(args.candidate_kind) | set(selected) | set(runtime)
    if args.include_support_range:
        kind_set.update(support_rows)
    # Include package-only candidates under the requested range when they were
    # supplied via --candidate-kind, but avoid dumping the entire support corpus.
    kinds = sorted(kind for kind in kind_set if args.kind_min <= kind <= args.kind_max)
    print_table(
        kinds,
        selected,
        runtime,
        support_rows,
        parent_memberships,
        args.support_word_offset,
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
