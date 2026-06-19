#!/usr/bin/env python3
"""Compare created inventory runtime rows against a later full snapshot."""

from __future__ import annotations

import argparse
import hashlib
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from analyze_inventory_lifecycle import (  # noqa: E402
    collect_item_actions,
    collect_later_hits,
    collect_runtime_creates,
    collect_selected_entries_by_context,
    fmt_meta,
)
from diff_bap_capture import frame_clock, load_frames, parse_time_hms  # noqa: E402
from summarize_runtime_rows import RuntimeRow, iter_runtime_rows  # noqa: E402


def parse_int(text: str) -> int:
    return int(text, 0)


def sha8(data: bytes) -> str:
    return hashlib.sha1(data).hexdigest()[:8]


def diff_offsets(left: bytes, right: bytes, *, limit: int) -> str:
    offsets = [index for index, (a, b) in enumerate(zip(left, right)) if a != b]
    if len(left) != len(right):
        offsets.extend(range(min(len(left), len(right)), max(len(left), len(right))))
    if not offsets:
        return "-"
    shown = ",".join(f"0x{offset:x}" for offset in offsets[:limit])
    if len(offsets) > limit:
        shown += f",+{len(offsets) - limit}"
    return shown


def format_context(value: int | None) -> str:
    return "-" if value is None else str(value)


def collect_later_rows(path: Path, context: int | None) -> dict[int, RuntimeRow]:
    contexts = None if context is None else {context}
    rows: dict[int, RuntimeRow] = {}
    for row in iter_runtime_rows([path], contexts):
        rows[row.key] = row
    return rows


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("primary_jsonl", type=Path)
    parser.add_argument("later_jsonl", type=Path)
    parser.add_argument("--later-context", type=parse_int, default=2)
    parser.add_argument("--kind-min", type=parse_int, default=0x8000)
    parser.add_argument("--kind-max", type=parse_int, default=0x9FFF)
    parser.add_argument("--length", type=parse_int, default=155)
    parser.add_argument("--key", action="append", type=parse_int)
    parser.add_argument("--kind", action="append", type=parse_int)
    parser.add_argument("--start")
    parser.add_argument("--end")
    parser.add_argument(
        "--only-created-with-selected-entry",
        action="store_true",
        help="only include rows whose creation context also has a selected-ref entry",
    )
    parser.add_argument("--only-targeted", action="store_true")
    parser.add_argument("--only-untargeted", action="store_true")
    parser.add_argument(
        "--diff-limit",
        type=int,
        default=12,
        help="maximum differing byte offsets to print for changed bodies",
    )
    args = parser.parse_args()

    frames = load_frames(args.primary_jsonl)
    selected_by_context = collect_selected_entries_by_context(frames)
    creates = collect_runtime_creates(
        frames,
        selected_by_context,
        kind_min=args.kind_min,
        kind_max=args.kind_max,
        length=args.length,
    )
    actions = collect_item_actions(frames)
    actions_by_key: dict[int, list] = {}
    for action in actions:
        actions_by_key.setdefault(action.key, []).append(action)

    later_rows = collect_later_rows(args.later_jsonl, args.later_context)
    keys = set(creates) & set(later_rows)

    start_ts = parse_time_hms(args.start, frames) if args.start else None
    end_ts = parse_time_hms(args.end, frames) if args.end else None
    if start_ts is not None:
        keys = {
            key
            for key in keys
            if creates[key].frame.frame_ts is not None
            and creates[key].frame.frame_ts >= start_ts
        }
    if end_ts is not None:
        keys = {
            key
            for key in keys
            if creates[key].frame.frame_ts is not None
            and creates[key].frame.frame_ts <= end_ts
        }
    if args.key:
        keys &= set(args.key)
    if args.kind:
        keys = {key for key in keys if creates[key].kind in set(args.kind)}
    if args.only_created_with_selected_entry:
        keys = {key for key in keys if creates[key].selected_entry is not None}
    if args.only_targeted:
        keys = {key for key in keys if key in actions_by_key}
    if args.only_untargeted:
        keys = {key for key in keys if key not in actions_by_key}

    later_hits = collect_later_hits(args.later_jsonl, args.later_context, keys)
    ordered_keys = sorted(keys, key=lambda key: (creates[key].frame.frame_ts or 0.0, key))
    body_diff_count = sum(1 for key in ordered_keys if creates[key].body != later_rows[key].body)
    targeted_count = sum(1 for key in ordered_keys if key in actions_by_key)

    print(
        f"{args.primary_jsonl}: compared={len(ordered_keys)} "
        f"targeted={targeted_count} untargeted={len(ordered_keys) - targeted_count} "
        f"body_diffs={body_diff_count} later_context={format_context(args.later_context)}"
    )
    print(
        "time key kind slot create_meta action_count later_meta "
        "body_equal create_sha later_sha diff_offsets"
    )
    for key in ordered_keys:
        create = creates[key]
        later = later_rows[key]
        later_hit = later_hits.get(key)
        selected_entry = create.selected_entry
        slot = "-" if selected_entry is None else str(selected_entry.slot)
        print(
            f"{frame_clock(create.frame)} 0x{key:016x} "
            f"{'-' if create.kind is None else f'0x{create.kind:04x}'} "
            f"{slot} {fmt_meta(selected_entry)} {len(actions_by_key.get(key, []))} "
            f"{fmt_meta(later_hit)} {create.body == later.body} "
            f"{sha8(create.body)} {sha8(later.body)} "
            f"{diff_offsets(create.body, later.body, limit=args.diff_limit)}"
        )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
