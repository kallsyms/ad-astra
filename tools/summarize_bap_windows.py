#!/usr/bin/env python3
"""Summarize BAP packet families across named capture time windows.

This is analysis tooling for RE notes. It intentionally reports coarse packet
shape and compact examples instead of dumping full selected-account timelines.
"""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
from dataclasses import dataclass, field
from pathlib import Path
import sys
from typing import Iterable

from diff_bap_capture import (
    Frame,
    frame_clock,
    generated_request_token,
    generated_response,
    load_frames,
    parse_time_hms,
    selected_account_envelope,
    sha8,
)


SELECTED_ACCOUNT_KIND_NAMES = {
    0x00: "entity_slots_allocated",
    0x01: "global_activity_state",
    0x02: "world_globals_state",
    0x03: "join_request",
    0x04: "join_result",
    0x05: "sensor_auth_update",
    0x06: "sensor_sense_update",
    0x07: "sensor_message",
    0x08: "request_activity_host",
    0x09: "start_activity_host",
    0x0A: "start_activity_host_response",
    0x0B: "replicate_membership",
    0x0C: "request_peer_reservation",
    0x0D: "release_peer_reservation",
    0x0E: "peer_leave_request",
    0x0F: "activity_client_keepalive_request",
    0x10: "activity_client_keepalive_response",
    0x11: "activity_client_request_state_refresh",
    0x12: "incident",
    0x13: "allocate_entity_indices",
    0x14: "free_entity_indices",
    0x15: "client_authoritative_data_update",
    0x16: "client_identity_update",
    0x17: "claim_authority_over_abandoned_entity_slots",
    0x18: "purge_abandoned_entity_slots",
    0x19: "abandon_entity_slots",
    0x1A: "request_purge_entity_slots",
    0x1B: "reset_entity_slot_authority_mask",
    0x1C: "reset_entity_slot_authority_mask_acknowledgement",
    0x1D: "query_entity_slot_authority_mask",
    0x1E: "query_entity_slot_authority_mask_per_bubble_response",
    0x1F: "query_entity_slot_authority_mask_response",
    0x20: "abdicate_authority",
    0x21: "process_debug_command",
    0x22: "debug_request_migration",
    0x23: "connectivity_failure",
    0x24: "membership_acknowledgement",
    0x25: "send_client_heartbeat",
    0x26: "script_state",
    0x27: "script_event",
    0x28: "request_script_updates",
    0x29: "bug_claw",
    0x2A: "advance_replication_epoch",
    0x2B: "reservations_failed",
    0x2C: "report_lag_switch",
    0x2D: "connection_quality_report",
    0x2E: "speculative_migration",
    0x2F: "high_water",
    0x30: "refresh_inspirations",
}


@dataclass(frozen=True)
class WindowSpec:
    label: str
    start_text: str
    end_text: str
    start_ts: float
    end_ts: float


@dataclass
class Example:
    clock: str
    conn: int
    context: int
    frame_order: int | None
    detail: str


@dataclass
class Bucket:
    count: int = 0
    lens: Counter[int] = field(default_factory=Counter)
    shas: Counter[str] = field(default_factory=Counter)
    examples: list[Example] = field(default_factory=list)


def direction_label(frame: Frame) -> str:
    return "C>S" if frame.direction == "client_to_server" else "S>C"


def fmt_order(frame_order: int | None) -> str:
    return "-" if frame_order is None else str(frame_order)


def add_example(bucket: Bucket, frame: Frame, detail: str, *, limit: int) -> None:
    if len(bucket.examples) >= limit:
        return
    bucket.examples.append(
        Example(
            clock=frame_clock(frame),
            conn=frame.conn_index,
            context=frame.context,
            frame_order=frame.frame_order,
            detail=detail,
        )
    )


def summarize_window(frames: list[Frame], spec: WindowSpec, *, examples: int) -> None:
    selected = [
        frame
        for frame in frames
        if frame.frame_ts is not None and spec.start_ts <= frame.frame_ts <= spec.end_ts
    ]
    print(f"## {spec.label} {spec.start_text}..{spec.end_text}")
    print(f"frames={len(selected)}")
    if not selected:
        print()
        return

    id_counts: Counter[tuple[str, int]] = Counter((frame.direction, frame.id) for frame in selected)
    print("ids:")
    for (direction, msg_id), count in sorted(id_counts.items()):
        arrow = "C>S" if direction == "client_to_server" else "S>C"
        print(f"  {arrow} 0x{msg_id:02x}: {count}")

    summarize_generated(selected, examples=examples)
    summarize_selected_account(selected, examples=examples)
    summarize_resource_lists(selected, examples=examples)
    print()


def summarize_generated(frames: list[Frame], *, examples: int) -> None:
    requests: dict[int, Bucket] = defaultdict(Bucket)
    responses: dict[int, Bucket] = defaultdict(Bucket)
    for frame in frames:
        token = generated_request_token(frame)
        if token is not None:
            bucket = requests[token]
            bucket.count += 1
            bucket.lens[len(frame.payload)] += 1
            bucket.shas[sha8(frame.payload)] += 1
            add_example(
                bucket,
                frame,
                f"len={len(frame.payload)} payload={frame.payload[:24].hex()}",
                limit=examples,
            )

        parsed = generated_response(frame)
        if parsed is not None:
            token, sequence_ref = parsed
            bucket = responses[token]
            bucket.count += 1
            bucket.lens[len(frame.payload)] += 1
            bucket.shas[sha8(frame.payload)] += 1
            seq = "-" if sequence_ref is None else f"0x{sequence_ref:x}"
            add_example(bucket, frame, f"len={len(frame.payload)} seq={seq}", limit=examples)

    if not requests and not responses:
        return

    print("generated:")
    print_token_buckets("0x0a request", requests)
    print_token_buckets("0x0b response", responses)


def print_token_buckets(label: str, buckets: dict[int, Bucket]) -> None:
    for token, bucket in sorted(buckets.items()):
        print(
            f"  {label} tok=0x{token:04x}: count={bucket.count} "
            f"lens={fmt_counter(bucket.lens)} shas={fmt_counter(bucket.shas)}"
        )
        for example in bucket.examples:
            print(
                f"    ex {example.clock} conn={example.conn} ctx={example.context} "
                f"order={fmt_order(example.frame_order)} {example.detail}"
            )


def summarize_selected_account(frames: list[Frame], *, examples: int) -> None:
    buckets: dict[tuple[str, int, int], Bucket] = defaultdict(Bucket)
    for frame in frames:
        envelope = selected_account_envelope(frame)
        if envelope is None:
            continue
        key = (frame.direction, frame.id, envelope.kind)
        bucket = buckets[key]
        bucket.count += 1
        bucket.lens[len(envelope.body)] += 1
        bucket.shas[sha8(envelope.body)] += 1
        detail = (
            f"decl={envelope.declared_len} body_len={len(envelope.body)} "
            f"trailer={envelope.trailer.hex() or '-'} "
            f"head={envelope.body[:16].hex()}"
        )
        add_example(bucket, frame, detail, limit=examples)

    if not buckets:
        return

    print("selected-account:")
    for (direction, msg_id, kind), bucket in sorted(buckets.items()):
        arrow = "C>S" if direction == "client_to_server" else "S>C"
        name = SELECTED_ACCOUNT_KIND_NAMES.get(kind, "unknown")
        print(
            f"  {arrow} id=0x{msg_id:02x} kind=0x{kind:02x} {name}: "
            f"count={bucket.count} lens={fmt_counter(bucket.lens)} "
            f"body_shas={fmt_counter(bucket.shas)}"
        )
        for example in bucket.examples:
            print(
                f"    ex {example.clock} conn={example.conn} ctx={example.context} "
                f"order={fmt_order(example.frame_order)} {example.detail}"
            )


def summarize_resource_lists(frames: list[Frame], *, examples: int) -> None:
    parent_buckets: dict[tuple[int, int], Bucket] = defaultdict(Bucket)
    child_buckets: dict[tuple[int, int], Bucket] = defaultdict(Bucket)
    for frame in frames:
        if frame.id != 0x7B:
            continue
        for parent in frame.parents:
            parent_key = (parent.parent_type, parent.parent_key)
            parent_bucket = parent_buckets[parent_key]
            parent_bucket.count += 1
            parent_bucket.lens[parent.child_count] += 1
            add_example(
                parent_bucket,
                frame,
                f"seq=0x{parent.sequence:x} flags=0x{parent.flags:x} children={parent.child_count}",
                limit=examples,
            )
            for child in parent.children:
                child_key = (child.token, child.key)
                child_bucket = child_buckets[child_key]
                child_bucket.count += 1
                child_bucket.lens[len(child.payload)] += 1
                child_bucket.shas[sha8(child.payload)] += 1
                add_example(
                    child_bucket,
                    frame,
                    (
                        f"parent=p{parent.parent_type}/0x{parent.parent_key:016x} "
                        f"seq=0x{parent.sequence:x} len={len(child.payload)} "
                        f"sha={sha8(child.payload)}"
                    ),
                    limit=examples,
                )

    if not parent_buckets and not child_buckets:
        return

    print("0x7b resource-list:")
    if parent_buckets:
        print("  parents:")
        for (parent_type, parent_key), bucket in sorted(parent_buckets.items()):
            print(
                f"    p{parent_type}/0x{parent_key:016x}: count={bucket.count} "
                f"child_counts={fmt_counter(bucket.lens)}"
            )
            for example in bucket.examples:
                print(
                    f"      ex {example.clock} conn={example.conn} ctx={example.context} "
                    f"order={fmt_order(example.frame_order)} {example.detail}"
                )
    if child_buckets:
        print("  children:")
        for (token, key), bucket in sorted(child_buckets.items()):
            print(
                f"    0x{token:08x}/0x{key:016x}: count={bucket.count} "
                f"lens={fmt_counter(bucket.lens)} shas={fmt_counter(bucket.shas)}"
            )
            for example in bucket.examples:
                print(
                    f"      ex {example.clock} conn={example.conn} ctx={example.context} "
                    f"order={fmt_order(example.frame_order)} {example.detail}"
                )


def fmt_counter(counter: Counter[int] | Counter[str], *, limit: int = 6) -> str:
    if not counter:
        return "-"
    parts = []
    for value, count in counter.most_common(limit):
        if isinstance(value, int):
            label = str(value)
        else:
            label = value
        parts.append(f"{label}:{count}")
    if len(counter) > limit:
        parts.append(f"...+{len(counter) - limit}")
    return ",".join(parts)


def parse_window(text: str, frames: list[Frame]) -> WindowSpec:
    if "=" not in text or ".." not in text:
        raise argparse.ArgumentTypeError("expected label=HH:MM:SS..HH:MM:SS")
    label, bounds = text.split("=", 1)
    start_text, end_text = bounds.split("..", 1)
    label = label.strip()
    start_text = start_text.strip()
    end_text = end_text.strip()
    if not label or not start_text or not end_text:
        raise argparse.ArgumentTypeError("expected label=HH:MM:SS..HH:MM:SS")
    start_ts = parse_time_hms(start_text, frames)
    end_ts = parse_time_hms(end_text, frames)
    if end_ts < start_ts:
        raise argparse.ArgumentTypeError(f"window {label!r} ends before it starts")
    return WindowSpec(label, start_text, end_text, start_ts, end_ts)


def default_windows(frames: list[Frame]) -> list[WindowSpec]:
    specs = (
        "restoration_load=16:30:00..16:31:10",
        "darkness_entry=16:33:15..16:33:45",
        "engram_end_mission=16:36:40..16:37:05",
        "dark_within_super=16:53:05..16:53:40",
        "sparrow_acquire=16:54:40..16:55:05",
        "death_respawn=16:56:15..16:56:50",
        "activity_rewards=17:06:15..17:06:50",
    )
    return [parse_window(spec, frames) for spec in specs]


def parse_args(argv: Iterable[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", type=Path, help="decrypted_bap.jsonl path")
    parser.add_argument(
        "--window",
        action="append",
        default=[],
        metavar="LABEL=START..END",
        help="named local-clock window, e.g. darkness=16:33:15..16:33:45",
    )
    parser.add_argument("--examples", type=int, default=2, help="example rows per bucket")
    return parser.parse_args(list(argv))


def main(argv: Iterable[str]) -> int:
    args = parse_args(argv)
    frames = load_frames(args.jsonl)
    windows = [parse_window(item, frames) for item in args.window] if args.window else default_windows(frames)
    for window in windows:
        summarize_window(frames, window, examples=args.examples)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
