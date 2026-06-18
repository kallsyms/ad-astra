#!/usr/bin/env python3
"""Summarize quest-like selected-character refs and generated quest updates."""

from __future__ import annotations

import argparse
from dataclasses import dataclass
import hashlib
from pathlib import Path
import sys
from typing import Iterable

TOOL_DIR = Path(__file__).resolve().parent
if str(TOOL_DIR) not in sys.path:
    sys.path.insert(0, str(TOOL_DIR))

from analyze_bap7b_capture import ChildRecord
from diff_bap_capture import (
    Frame,
    frame_clock,
    generated_request_token,
    iter_generated_exchanges,
    load_frames,
)
from summarize_runtime_rows import (
    COMPACT_KIND_BIT,
    COMPACT_KIND_WIDTH,
    RUNTIME_KEY_BIT,
    RUNTIME_ROW_LEN,
    RUNTIME_TOKEN,
    TAIL_SELECTOR_OFFSET,
    iter_runtime_rows,
    read_msb_uint_at,
)
from summarize_selected_refs import (
    BIAS16,
    BIAS32,
    SELECTED_KEY,
    SELECTED_TOKEN,
    SelectedRefEntry,
    format_raw_hit,
    iter_selected_bodies,
    parse_selected_refs,
    scan_raw_selected_refs,
)


OBJECTIVE_KEY = 0x60000019D42416A9
DEFAULT_EVENT_TOKENS = (0x0388, 0x0321)
DEFAULT_COUNTER_TUPLES = ((5210, 2000, 2000), (2000, 2000, 2000))

KIND_LABELS = {
    0x94B7: "Black Garden package candidate; live-negative/Jade Rabbit",
    0x972C: "Bounty Hunter / Complete a Bounty",
    0x975B: "initial selected snapshot quest-like unknown",
    0x9773: "initial selected snapshot quest-like unknown",
    0x9775: "Patrols 101 / A Lay of the Land",
    0x97C2: "Path of the Striker / Slay Enemies",
    0x9887: "Against the Hive / The Dark Beyond",
    0x98B5: "Nothing Left but the Fall progression row",
    0x98B9: "observed transient slot-278 quest-like row before 0x98ba",
    0x98BA: "Nothing Left but the Fall / The Last Array",
    0x98C1: "Legend of the Titan / Front Lines",
    0x98F3: "observed high-slot unknown; not proven Black Garden",
}

KEY_LABELS = {
    OBJECTIVE_KEY: "objective/progression counter row",
}

SLOT_HINT_BY_KIND = {
    0x98B5: 278,
    0x98BA: 278,
    0x9775: 279,
    0x98C1: 280,
    0x97C2: 281,
    0x972C: 282,
    0x98F3: 283,
    0x98B9: 278,
    0x9887: 284,
}


@dataclass(frozen=True)
class RuntimeSummary:
    context: int
    sequence: int
    frame_order: int | None
    child_index: int
    key: int
    length: int
    kind: int | None
    tail: int | None
    sha: str


def parse_int(text: str) -> int:
    return int(text, 0)


def sha8(data: bytes) -> str:
    return hashlib.sha1(data).hexdigest()[:8]


def fmt_opt_hex(value: int | None, width: int) -> str:
    if value is None:
        return "-"
    return f"0x{value:0{width}x}"


def fmt_meta(meta: tuple[int | None, int | None, int | None]) -> str:
    return ",".join("-" if value is None else str(value) for value in meta)


def kind_label(kind: int | None) -> str:
    if kind is None:
        return ""
    label = KIND_LABELS.get(kind)
    return f" label={label!r}" if label else ""


def key_label(key: int) -> str:
    label = KEY_LABELS.get(key)
    return f" key_label={label!r}" if label else ""


def slot_hint(kind: int | None) -> str:
    if kind is None:
        return ""
    slot = SLOT_HINT_BY_KIND.get(kind)
    return f" slot_hint={slot}" if slot is not None else ""


def runtime_kind(body: bytes) -> int | None:
    if len(body) * 8 < COMPACT_KIND_BIT + COMPACT_KIND_WIDTH:
        return None
    return read_msb_uint_at(body, COMPACT_KIND_BIT, COMPACT_KIND_WIDTH)


def runtime_embedded_key(body: bytes) -> int | None:
    if len(body) * 8 < RUNTIME_KEY_BIT + 64:
        return None
    return read_msb_uint_at(body, RUNTIME_KEY_BIT, 64)


def runtime_tail(body: bytes) -> int | None:
    if len(body) < TAIL_SELECTOR_OFFSET + 2:
        return None
    return int.from_bytes(body[TAIL_SELECTOR_OFFSET : TAIL_SELECTOR_OFFSET + 2], "big")


def build_runtime_index(path: Path) -> dict[int, list[RuntimeSummary]]:
    index: dict[int, list[RuntimeSummary]] = {}
    for row in iter_runtime_rows([path], None):
        summary = RuntimeSummary(
            context=row.context,
            sequence=row.sequence,
            frame_order=row.frame_order,
            child_index=row.child_index,
            key=row.key,
            length=len(row.body),
            kind=row.compact_kind,
            tail=row.tail_selector,
            sha=sha8(row.body),
        )
        index.setdefault(row.key, []).append(summary)
    return index


def runtime_refs_for_raw_hit(runtime_index: dict[int, list[RuntimeSummary]], key: int) -> list[tuple[int, int, int]]:
    return [(row.context, row.sequence, row.length) for row in runtime_index.get(key, [])]


def first_known_runtime_kind(runtime_index: dict[int, list[RuntimeSummary]], key: int) -> int | None:
    for row in runtime_index.get(key, []):
        if row.kind is not None:
            return row.kind
    return None


def decode_objective_counter_tuple(body: bytes) -> tuple[int, int, int] | None:
    if len(body) < 14:
        return None
    bit = 0
    try:
        for _ in range(4):
            if read_msb_uint_at(body, bit, 1) != 0:
                return None
            bit += 1
        if read_msb_uint_at(body, bit, 1) != 1:
            return None
        bit += 1
        if read_msb_uint_at(body, bit, 1) != 1:
            return None
        bit += 1
        values: list[int] = []
        for _ in range(3):
            if read_msb_uint_at(body, bit, 1) != 1:
                return None
            bit += 1
            values.append(read_msb_uint_at(body, bit, 32) - BIAS32)
            bit += 32
    except IndexError:
        return None
    return tuple(values)  # type: ignore[return-value]


def find_optional_u32_tuple(body: bytes, values: tuple[int, int, int]) -> list[int]:
    width = 3 * 33
    if len(body) * 8 < width:
        return []
    encoded = tuple(value + BIAS32 for value in values)
    hits: list[int] = []
    for start_bit in range(0, len(body) * 8 - width + 1):
        bit = start_bit
        matched = True
        for raw in encoded:
            if read_msb_uint_at(body, bit, 1) != 1:
                matched = False
                break
            bit += 1
            if read_msb_uint_at(body, bit, 32) != raw:
                matched = False
                break
            bit += 32
        if matched:
            hits.append(start_bit)
    return hits


def is_relevant_runtime_child(child: ChildRecord, args: argparse.Namespace) -> bool:
    if args.show_all_runtime:
        return True
    if len(child.payload) == 0:
        return True
    if child.key in KEY_LABELS:
        return True
    kind = runtime_kind(child.payload)
    return kind is not None and args.kind_min <= kind <= args.kind_max


def describe_runtime_child(
    child: ChildRecord,
    runtime_index: dict[int, list[RuntimeSummary]],
    args: argparse.Namespace,
) -> str | None:
    if child.token != RUNTIME_TOKEN or not is_relevant_runtime_child(child, args):
        return None

    if len(child.payload) == 0:
        prior_kind = first_known_runtime_kind(runtime_index, child.key)
        return (
            f"runtime tombstone key=0x{child.key:016x}"
            f" prior_kind={fmt_opt_hex(prior_kind, 4)}"
            f"{kind_label(prior_kind)}{key_label(child.key)}"
        )

    kind = runtime_kind(child.payload)
    tail = runtime_tail(child.payload)
    embedded = runtime_embedded_key(child.payload)
    embedded_match = "-" if embedded is None else str(embedded == child.key).lower()
    objective_tuple = decode_objective_counter_tuple(child.payload) if child.key == OBJECTIVE_KEY else None
    objective_text = "" if objective_tuple is None else f" objective_tuple={objective_tuple[0]}/{objective_tuple[1]}/{objective_tuple[2]}"
    return (
        f"runtime key=0x{child.key:016x} len={len(child.payload)} "
        f"kind={fmt_opt_hex(kind, 4)} tail16={fmt_opt_hex(tail, 4)} "
        f"embedded_key_match={embedded_match} sha={sha8(child.payload)}"
        f"{slot_hint(kind)}{kind_label(kind)}{key_label(child.key)}{objective_text}"
    )


def relevant_selected_entries(entries: Iterable[SelectedRefEntry], args: argparse.Namespace) -> list[SelectedRefEntry]:
    out: list[SelectedRefEntry] = []
    for entry in entries:
        if entry.kind is None:
            continue
        if args.kind_min <= entry.kind <= args.kind_max:
            out.append(entry)
    return out


def describe_selected_child(child: ChildRecord, args: argparse.Namespace) -> list[str]:
    if child.token != SELECTED_TOKEN or child.key != SELECTED_KEY:
        return []
    lines: list[str] = []
    try:
        count, entries, end_bit = parse_selected_refs(child.payload)
    except ValueError as exc:
        return [f"selected len={len(child.payload)} parse_error={exc}"]

    shown = relevant_selected_entries(entries, args)
    tuple_parts: list[str] = []
    for values in DEFAULT_COUNTER_TUPLES:
        hits = find_optional_u32_tuple(child.payload, values)
        if hits:
            hit_text = ",".join(f"0x{hit:x}" for hit in hits[:4])
            if len(hits) > 4:
                hit_text += f",+{len(hits) - 4}"
            tuple_parts.append(f"{values[0]}/{values[1]}/{values[2]}@{hit_text}")
    tuple_text = f" counter_tuple_hits={' '.join(tuple_parts)}" if tuple_parts else ""
    lines.append(
        f"selected len={len(child.payload)} count={count if count is not None else '-'} "
        f"entries={len(entries)} relevant_entries={len(shown)} end_bit=0x{end_bit:x}{tuple_text}"
    )
    for entry in shown:
        kind_text = f"0x{entry.kind:04x}/{entry.kind - BIAS16}"
        key_text = "-" if entry.key is None else f"0x{entry.key:016x}"
        lines.append(
            f"  slot={entry.slot} kind={kind_text} key={key_text} meta={fmt_meta(entry.meta)}"
            f"{slot_hint(entry.kind)}{kind_label(entry.kind)}"
        )
    return lines


def print_snapshots(path: Path, runtime_index: dict[int, list[RuntimeSummary]], args: argparse.Namespace) -> None:
    contexts = set(args.snapshot_context)
    runtime_contexts = {
        key: runtime_refs_for_raw_hit(runtime_index, key)
        for key in runtime_index
    }
    print("-- selected snapshots --")
    any_body = False
    for context, sequence, body in iter_selected_bodies(path, contexts):
        any_body = True
        hits = scan_raw_selected_refs(
            body,
            set(runtime_contexts),
            kind_min=args.kind_min,
            kind_max=args.kind_max,
            show_invalid=False,
        )
        print(
            f"ctx={context} seq=0x{sequence:x} len={len(body)} "
            f"raw_hits={len(hits)} kind_range=0x{args.kind_min:04x}..0x{args.kind_max:04x}"
        )
        for hit in hits:
            refs = runtime_contexts.get(hit.key, [])
            print(
                f"  {format_raw_hit(hit, refs)}"
                f"{slot_hint(hit.kind)}{kind_label(hit.kind)}{key_label(hit.key)}"
            )
    if not any_body:
        print(f"no selected-character bodies found for contexts {sorted(contexts)}")


def print_events(path: Path, runtime_index: dict[int, list[RuntimeSummary]], args: argparse.Namespace) -> None:
    frames = load_frames(path)
    selected_tokens = set(args.event_token)
    selected_contexts = set(args.event_context) if args.event_context else None
    print("-- generated quest/update events --")
    printed = 0
    for request, responses in iter_generated_exchanges(frames):
        token = generated_request_token(request)
        if token not in selected_tokens:
            continue
        if selected_contexts is not None and request.context not in selected_contexts:
            continue

        event_lines: list[str] = []
        for response in responses:
            if response.id != 0x7B:
                continue
            for parent in response.parents:
                parent_lines: list[str] = []
                for child in parent.children:
                    runtime_line = describe_runtime_child(child, runtime_index, args)
                    if runtime_line is not None:
                        parent_lines.append(f"    {runtime_line}")
                    for selected_line in describe_selected_child(child, args):
                        parent_lines.append(f"    {selected_line}")
                if parent_lines:
                    event_lines.append(
                        f"  {frame_clock(response)} ctx={response.context} "
                        f"p{parent.parent_type} seq=0x{parent.sequence:x} flags=0x{parent.flags:x}"
                    )
                    event_lines.extend(parent_lines)

        if not event_lines and not args.show_empty_events:
            continue
        printed += 1
        print(
            f"{frame_clock(request)} conn={request.conn_index} ctx={request.context} "
            f"request_token=0x{token:04x} payload={request.payload.hex()}"
        )
        if event_lines:
            for line in event_lines:
                print(line)
        else:
            print("  no relevant runtime/selected quest-like mutations")
    if printed == 0:
        print("no matching generated events with relevant quest-like mutations")


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", nargs="+", type=Path, help="decrypted_bap.jsonl capture(s)")
    parser.add_argument("--snapshot-context", action="append", type=parse_int)
    parser.add_argument("--kind-min", type=parse_int, default=0x9700)
    parser.add_argument("--kind-max", type=parse_int, default=0x98FF)
    parser.add_argument("--event-token", action="append", type=parse_int)
    parser.add_argument("--event-context", action="append", type=parse_int, help="request context(s) to include")
    parser.add_argument("--no-snapshots", action="store_true")
    parser.add_argument("--no-events", action="store_true")
    parser.add_argument("--show-all-runtime", action="store_true")
    parser.add_argument("--show-empty-events", action="store_true")
    return parser.parse_args()


def main() -> int:
    args = parse_args()
    if args.snapshot_context is None:
        args.snapshot_context = [2]
    if args.event_token is None:
        args.event_token = list(DEFAULT_EVENT_TOKENS)
    if args.kind_min > args.kind_max:
        raise SystemExit("--kind-min must be <= --kind-max")
    for path_index, path in enumerate(args.jsonl):
        if path_index:
            print()
        print(f"== {path} ==")
        runtime_index = build_runtime_index(path)
        if not args.no_snapshots:
            print_snapshots(path, runtime_index, args)
        if not args.no_events:
            print_events(path, runtime_index, args)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
