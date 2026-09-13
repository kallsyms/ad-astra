#!/usr/bin/env python3
"""Normalize and compare decrypted BAP captures.

This is capture-analysis tooling, not a protocol implementation. It is meant
to make repeated PS3 runs comparable by hiding context ids, runtime sequence
numbers, and obvious per-session counters while preserving the resource-row
and generated-request identities that matter for server modeling.
"""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
from dataclasses import dataclass
from datetime import datetime
import hashlib
import json
from pathlib import Path
import sys
from typing import Iterable

from analyze_bap7b_capture import ParentRecord, parse_bap7b_payload


@dataclass(frozen=True)
class Frame:
    run: str
    conn_index: int
    direction: str
    frame_index: int
    frame_order: int | None
    frame_ts: float | None
    id: int
    context: int
    payload: bytes
    name: str
    parents: tuple[ParentRecord, ...]


def sha8(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()[:8]


def payload_preview(data: bytes, *, limit: int = 80) -> str:
    if len(data) <= limit:
        return f"payload={data.hex()}"
    head_len = limit // 2
    tail_len = limit - head_len
    return f"head={data[:head_len].hex()} tail={data[-tail_len:].hex()}"


def load_frames(path: Path) -> list[Frame]:
    frames: list[Frame] = []
    conn_index = -1
    with path.open("r", encoding="utf-8") as infile:
        for line_no, line in enumerate(infile, 1):
            line = line.strip()
            if not line:
                continue
            doc = json.loads(line)
            kind = doc.get("kind")
            if kind == "bap_connection":
                conn_index += 1
                continue
            if kind != "bap_frame":
                continue

            payload_hex = doc.get("payload_hex")
            if not isinstance(payload_hex, str):
                payload = b""
            else:
                payload = bytes.fromhex(payload_hex)
            msg_id = int(doc["id"])
            parents: tuple[ParentRecord, ...] = ()
            if msg_id == 0x7B:
                try:
                    parents = tuple(parse_bap7b_payload(doc, payload))
                except ValueError as exc:
                    raise ValueError(f"{path}:{line_no}: {exc}") from exc

            frames.append(
                Frame(
                    run=path.parent.name,
                    conn_index=int(doc.get("conn_index", max(conn_index, 0))),
                    direction=str(doc.get("direction", "")),
                    frame_index=int(doc.get("frame_index", -1)),
                    frame_order=int(doc["frame_order"]) if doc.get("frame_order") is not None else None,
                    frame_ts=float(doc["frame_ts"]) if doc.get("frame_ts") is not None else None,
                    id=msg_id,
                    context=int(doc.get("context", 0)),
                    payload=payload,
                    name=str(doc.get("name", "")),
                    parents=parents,
                )
            )
    frames.sort(key=lambda item: ((item.frame_ts is None, item.frame_ts or 0.0), item.frame_order or -1))
    return frames


def frame_clock(frame: Frame) -> str:
    if frame.frame_ts is None:
        return "--:--:--.---"
    return datetime.fromtimestamp(frame.frame_ts).strftime("%H:%M:%S.%f")[:-3]


def parse_time_hms(text: str, reference_frames: list[Frame]) -> float:
    parts = text.split(":")
    if len(parts) != 3:
        raise argparse.ArgumentTypeError(f"expected HH:MM:SS[.sss], got {text!r}")
    hour = int(parts[0])
    minute = int(parts[1])
    sec = float(parts[2])
    target_seconds = hour * 3600 + minute * 60 + sec

    dated_frames = [frame for frame in reference_frames if frame.frame_ts is not None]
    if not dated_frames:
        raise argparse.ArgumentTypeError("capture has no timestamps")
    first = datetime.fromtimestamp(dated_frames[0].frame_ts or 0)
    base = datetime(first.year, first.month, first.day)
    target = base.timestamp() + target_seconds

    # If the capture spans midnight and the target clock time is earlier than
    # the first frame, interpret it as the following day.
    first_clock = first.hour * 3600 + first.minute * 60 + first.second + first.microsecond / 1_000_000
    if target_seconds + 3600 < first_clock:
        target += 24 * 3600
    return target


def generated_request_token(frame: Frame) -> int | None:
    if frame.id != 0x0A or len(frame.payload) < 2:
        return None
    return int.from_bytes(frame.payload[:2], "big")


def describe_generated_request(frame: Frame) -> str:
    token = generated_request_token(frame)
    if token == 0x0192 and len(frame.payload) == 17:
        package_key = int.from_bytes(frame.payload[2:10], "big")
        return f" package_key=0x{package_key:016x} tail={frame.payload[10:].hex()}"
    if token == 0x0193 and len(frame.payload) == 11:
        key = int.from_bytes(frame.payload[2:10], "big")
        return f" item_key=0x{key:016x} tail=0x{frame.payload[10]:02x}"
    if token == 0x0385 and len(frame.payload) == 14:
        marker = ""
        if frame.payload.hex() == "0385918071800000003518f33e80":
            marker = " marker=rahool_0x0385_engram_to_8149"
        return f" body={frame.payload.hex()}{marker}"
    if token == 0x0388 and len(frame.payload) == 12:
        marker = ""
        if frame.payload.hex() == "038896800180008000004400":
            marker = " marker=initial_975b_to_98b4"
        return f" body={frame.payload.hex()}{marker}"
    if token == 0x01F8 and len(frame.payload) == 11:
        key = int.from_bytes(frame.payload[2:10], "big")
        return f" character_key=0x{key:016x} tail=0x{frame.payload[10]:02x}"
    if token == 0x01F9 and len(frame.payload) == 3:
        return f" tail=0x{frame.payload[2]:02x}"
    return ""


def generated_response(frame: Frame) -> tuple[int, int | None] | None:
    if frame.id != 0x0B or len(frame.payload) < 4:
        return None
    if len(frame.payload) >= 9 and frame.payload[:2] == b"\x00\xc8" and frame.payload[4] == 0x18:
        token = int.from_bytes(frame.payload[2:4], "big")
        sequence_ref = int.from_bytes(frame.payload[5:9], "big")
        return token, sequence_ref
    if frame.payload[:2] == b"\x00\xc8":
        return int.from_bytes(frame.payload[2:4], "big"), None
    return None


@dataclass(frozen=True)
class SelectedAccountEnvelope:
    token: bytes
    variant: int
    kind: int
    declared_len: int
    body: bytes
    trailer: bytes


def selected_account_envelope(frame: Frame) -> SelectedAccountEnvelope | None:
    if frame.id not in (0x08, 0x09) or len(frame.payload) < 17:
        return None
    if frame.id == 0x09 and frame.payload[0] != 0x01:
        return None
    token_start = 0 if frame.id == 0x08 else 1
    token = frame.payload[token_start : token_start + 8]
    variant = frame.payload[8] if frame.id == 0x08 else frame.payload[0]
    kind = int.from_bytes(frame.payload[9:13], "big")
    declared_len = int.from_bytes(frame.payload[13:17], "big")
    body_end = min(len(frame.payload), 17 + declared_len)
    return SelectedAccountEnvelope(
        token=token,
        variant=variant,
        kind=kind,
        declared_len=declared_len,
        body=frame.payload[17:body_end],
        trailer=frame.payload[body_end:],
    )


def selected_account_sig(frame: Frame, *, strict_payloads: bool) -> str:
    envelope = selected_account_envelope(frame)
    if envelope is None:
        return compact_payload_sig(frame, strict_payloads=strict_payloads)
    role = "req" if frame.id == 0x08 else "resp"
    parts = [
        f"{role}_kind=0x{envelope.kind:02x}",
        f"variant=0x{envelope.variant:02x}",
        f"decl={envelope.declared_len}",
        f"body_len={len(envelope.body)}",
        f"trailer_len={len(envelope.trailer)}",
    ]
    if strict_payloads:
        parts.extend(
            [
                f"body_sha={sha8(envelope.body)}",
                f"head={envelope.body[:8].hex()}",
                f"tail={envelope.body[-8:].hex() if envelope.body else ''}",
            ]
        )
        if envelope.trailer:
            parts.append(f"trailer={envelope.trailer.hex()}")
    return " ".join(parts)


def compact_payload_sig(frame: Frame, *, strict_payloads: bool = True) -> str:
    if not frame.payload:
        return "empty"
    if frame.id == 0x0A:
        token = generated_request_token(frame)
        extra = describe_generated_request(frame)
        if not strict_payloads:
            return f"tok=0x{token:04x} len={len(frame.payload)}{extra}"
        head = frame.payload[: min(len(frame.payload), 12)].hex()
        return f"tok=0x{token:04x} len={len(frame.payload)} head={head} sha={sha8(frame.payload)}{extra}"
    if frame.id == 0x0B:
        parsed = generated_response(frame)
        if parsed:
            token, seq = parsed
            seq_text = f"0x{seq:x}" if seq is not None else "-"
            return f"status=00c8 tok=0x{token:04x} seq={seq_text} len={len(frame.payload)}"
    if not strict_payloads:
        return f"len={len(frame.payload)}"
    return f"len={len(frame.payload)} sha={sha8(frame.payload)} head={frame.payload[:8].hex()}"


def frame_signature(frame: Frame, *, strict_payloads: bool = True) -> str:
    direction = "C>S" if frame.direction == "client_to_server" else "S>C"
    if frame.id in (0x08, 0x09):
        return f"{direction} id=0x{frame.id:02x} {selected_account_sig(frame, strict_payloads=strict_payloads)}"
    if frame.id == 0x7B:
        parts: list[str] = []
        for parent in frame.parents:
            child_parts = ",".join(
                f"{child.token:08x}/{child.key:016x}"
                + (f"/len{len(child.payload)}" if strict_payloads else "")
                for child in parent.children
            )
            parts.append(f"p{parent.parent_type}/{parent.parent_key:016x}/kids[{child_parts}]")
        return f"{direction} id=0x7b " + " ".join(parts)
    if frame.id in (0x0A, 0x0B):
        return f"{direction} id=0x{frame.id:02x} {compact_payload_sig(frame, strict_payloads=strict_payloads)}"
    return f"{direction} id=0x{frame.id:x} {compact_payload_sig(frame, strict_payloads=strict_payloads)}"


def print_summary(path: Path) -> None:
    frames = load_frames(path)
    print(f"{path}: frames={len(frames)}")
    print_id_counts(frames)
    print_generated_tokens(frames)
    print_resource_summary(frames)


def print_id_counts(frames: list[Frame]) -> None:
    counts: Counter[tuple[str, int]] = Counter((frame.direction, frame.id) for frame in frames)
    print("ids:")
    for (direction, msg_id), count in sorted(counts.items(), key=lambda item: (item[0][0], item[0][1])):
        arrow = "C>S" if direction == "client_to_server" else "S>C"
        print(f"  {arrow} 0x{msg_id:x}: {count}")


def print_generated_tokens(frames: list[Frame]) -> None:
    reqs: Counter[int] = Counter()
    resps: Counter[int] = Counter()
    for frame in frames:
        token = generated_request_token(frame)
        if token is not None:
            reqs[token] += 1
        parsed = generated_response(frame)
        if parsed is not None:
            resps[parsed[0]] += 1
    if reqs:
        print("0x0a request tokens:")
        print("  " + " ".join(f"0x{token:04x}:{count}" for token, count in sorted(reqs.items())))
    if resps:
        print("0x0b response tokens:")
        print("  " + " ".join(f"0x{token:04x}:{count}" for token, count in sorted(resps.items())))


def print_resource_summary(frames: list[Frame]) -> None:
    resource_frames = [frame for frame in frames if frame.id == 0x7B]
    parent_counts: Counter[tuple[int, int]] = Counter()
    child_counts: Counter[tuple[int, int]] = Counter()
    for frame in resource_frames:
        for parent in frame.parents:
            parent_counts[(parent.parent_type, parent.parent_key)] += 1
            for child in parent.children:
                child_counts[(child.token, child.key)] += 1
    print(f"0x7b frames={len(resource_frames)} parents={sum(parent_counts.values())} children={sum(child_counts.values())}")
    if parent_counts:
        print("parents:")
        for (parent_type, parent_key), count in sorted(parent_counts.items()):
            print(f"  p{parent_type}/0x{parent_key:016x}: {count}")
    if child_counts:
        print("children:")
        for (token, key), count in sorted(child_counts.items()):
            print(f"  0x{token:08x}/0x{key:016x}: {count}")


def print_timeline(frames: list[Frame], *, include_payload: bool) -> None:
    for frame in frames:
        arrow = "C>S" if frame.direction == "client_to_server" else "S>C"
        payload_sig = (
            selected_account_sig(frame, strict_payloads=True)
            if frame.id in (0x08, 0x09)
            else compact_payload_sig(frame)
        )
        print(
            f"{frame_clock(frame)} conn={frame.conn_index} order={frame.frame_order if frame.frame_order is not None else '-'} "
            f"{arrow} id=0x{frame.id:x} ctx={frame.context} {payload_sig}"
        )
        if frame.id == 0x7B:
            for parent in frame.parents:
                print(
                    f"    p{parent.parent_type} key=0x{parent.parent_key:016x} "
                    f"seq=0x{parent.sequence:x} flags=0x{parent.flags:x} children={len(parent.children)}"
                )
                for child in parent.children:
                    line = (
                        f"      child token=0x{child.token:08x} key=0x{child.key:016x} "
                        f"len={len(child.payload)} sha={sha8(child.payload)}"
                    )
                    key_hits = scan_resource_keys(child.payload)
                    if key_hits:
                        line += " keys=" + ",".join(f"0x{key:016x}@0x{offset:x}" for offset, key in key_hits[:12])
                        if len(key_hits) > 12:
                            line += f",...+{len(key_hits) - 12}"
                    if include_payload and len(child.payload) <= 160:
                        line += f" payload={child.payload.hex()}"
                    print(line)
        elif include_payload and frame.payload:
            print(f"    payload={frame.payload.hex()}")


def command_timeline(args: argparse.Namespace) -> int:
    frames = load_frames(args.jsonl)
    selected = select_window(frames, args)
    print_timeline(selected, include_payload=args.payloads)
    return 0


def select_window(frames: list[Frame], args: argparse.Namespace) -> list[Frame]:
    if args.around:
        center = parse_time_hms(args.around, frames)
        start = center - args.seconds
        end = center + args.seconds
    else:
        start = parse_time_hms(args.start, frames) if args.start else None
        end = parse_time_hms(args.end, frames) if args.end else None
    selected = []
    for frame in frames:
        if frame.frame_ts is None:
            continue
        if start is not None and frame.frame_ts < start:
            continue
        if end is not None and frame.frame_ts > end:
            continue
        selected.append(frame)
    return selected


def command_compare(args: argparse.Namespace) -> int:
    left = load_frames(args.left)
    right = load_frames(args.right)
    if not args.include_heartbeats:
        left = [frame for frame in left if frame.id not in HEARTBEAT_IDS]
        right = [frame for frame in right if frame.id not in HEARTBEAT_IDS]
    if args.exclude_selected_account:
        left = [frame for frame in left if frame.id not in SELECTED_ACCOUNT_IDS]
        right = [frame for frame in right if frame.id not in SELECTED_ACCOUNT_IDS]
    print(f"left={args.left} frames={len(left)}")
    print(f"right={args.right} frames={len(right)}")
    print()
    compare_sequences(left, right, limit=args.limit, strict_payloads=args.strict_payloads)
    print()
    compare_counters(left, right)
    return 0


HEARTBEAT_IDS = {0xFA, 0xFB}
SELECTED_ACCOUNT_IDS = {0x08, 0x09}


def compare_sequences(left: list[Frame], right: list[Frame], *, limit: int, strict_payloads: bool) -> None:
    left_sigs = [frame_signature(frame, strict_payloads=strict_payloads) for frame in left]
    right_sigs = [frame_signature(frame, strict_payloads=strict_payloads) for frame in right]
    max_len = max(len(left_sigs), len(right_sigs))
    mismatch_count = 0
    print("sequence diff:")
    for index in range(max_len):
        l_sig = left_sigs[index] if index < len(left_sigs) else "<missing>"
        r_sig = right_sigs[index] if index < len(right_sigs) else "<missing>"
        if l_sig == r_sig:
            continue
        mismatch_count += 1
        if mismatch_count <= limit:
            l_time = frame_clock(left[index]) if index < len(left) else "-"
            r_time = frame_clock(right[index]) if index < len(right) else "-"
            print(f"  #{index}:")
            print(f"    left  {l_time} {l_sig}")
            print(f"    right {r_time} {r_sig}")
    print(f"  mismatches={mismatch_count} of {max_len} normalized positions")


def compare_counters(left: list[Frame], right: list[Frame]) -> None:
    def ids(frames: list[Frame]) -> Counter[tuple[str, int]]:
        return Counter((frame.direction, frame.id) for frame in frames)

    def tokens(frames: list[Frame]) -> Counter[int]:
        counter: Counter[int] = Counter()
        for frame in frames:
            token = generated_request_token(frame)
            if token is not None:
                counter[token] += 1
        return counter

    def child_keys(frames: list[Frame]) -> Counter[tuple[int, int]]:
        counter: Counter[tuple[int, int]] = Counter()
        for frame in frames:
            for parent in frame.parents:
                for child in parent.children:
                    counter[(child.token, child.key)] += 1
        return counter

    def selected_account_kinds(frames: list[Frame]) -> Counter[tuple[str, int, int]]:
        counter: Counter[tuple[str, int, int]] = Counter()
        for frame in frames:
            envelope = selected_account_envelope(frame)
            if envelope is None:
                continue
            counter[(frame.direction, frame.id, envelope.kind)] += 1
        return counter

    print("count diff:")
    print_counter_diff("ids", ids(left), ids(right), lambda key: f"{key[0]} 0x{key[1]:x}")
    print_counter_diff(
        "selected-account kinds",
        selected_account_kinds(left),
        selected_account_kinds(right),
        lambda key: f"{'C>S' if key[0] == 'client_to_server' else 'S>C'} 0x{key[1]:02x}/0x{key[2]:02x}",
    )
    print_counter_diff("0x0a tokens", tokens(left), tokens(right), lambda key: f"0x{key:04x}")
    print_counter_diff("0x7b child keys", child_keys(left), child_keys(right), lambda key: f"0x{key[0]:08x}/0x{key[1]:016x}")


def print_counter_diff(label: str, left: Counter, right: Counter, fmt_key) -> None:
    print(f"  {label}:")
    all_keys = sorted(set(left) | set(right))
    for key in all_keys:
        l_count = left.get(key, 0)
        r_count = right.get(key, 0)
        if l_count == r_count:
            marker = "="
        else:
            marker = "!"
        print(f"    {marker} {fmt_key(key)} left={l_count} right={r_count}")


def command_exchange(args: argparse.Namespace) -> int:
    frames = load_frames(args.jsonl)
    selected_tokens = {int(token, 0) for token in args.token}
    exchanges = list(iter_generated_exchanges(frames))
    for request, responses in exchanges:
        token = generated_request_token(request)
        if selected_tokens and token not in selected_tokens:
            continue
        if args.start or args.end or args.around:
            window = select_window([request], args)
            if not window:
                continue
        print(
            f"{frame_clock(request)} conn={request.conn_index} ctx={request.context} "
            f"0x0a tok=0x{token:04x} len={len(request.payload)} {payload_preview(request.payload)} "
            f"sha={sha8(request.payload)}{describe_generated_request(request)}"
        )
        for response in responses:
            arrow = "C>S" if response.direction == "client_to_server" else "S>C"
            if response.id == 0x7B:
                print(f"  {frame_clock(response)} {arrow} id=0x7b ctx={response.context}")
                for parent in response.parents:
                    print(
                        f"    p{parent.parent_type} key=0x{parent.parent_key:016x} "
                        f"seq=0x{parent.sequence:x} flags=0x{parent.flags:x}"
                    )
                    for child in parent.children:
                        print(
                            f"      child token=0x{child.token:08x} key=0x{child.key:016x} "
                            f"len={len(child.payload)} sha={sha8(child.payload)}"
                        )
                        if args.scan_keys:
                            key_hits = scan_resource_keys(child.payload)
                            if key_hits:
                                print(
                                    "        keys="
                                    + " ".join(f"0x{key:016x}@0x{offset:x}" for offset, key in key_hits[:40])
                                )
            else:
                print(
                    f"  {frame_clock(response)} {arrow} id=0x{response.id:x} ctx={response.context} "
                    f"{compact_payload_sig(response)}"
                )
    return 0


def scan_resource_keys(data: bytes) -> list[tuple[int, int]]:
    hits: list[tuple[int, int]] = []
    for offset in range(0, max(0, len(data) - 7)):
        value = int.from_bytes(data[offset : offset + 8], "big")
        high = value >> 32
        if high in (0x20000000, 0x40000000, 0x60000019):
            hits.append((offset, value))
    return hits


def iter_generated_exchanges(frames: list[Frame]) -> Iterable[tuple[Frame, list[Frame]]]:
    for index, frame in enumerate(frames):
        if frame.id != 0x0A or frame.direction != "client_to_server":
            continue
        responses: list[Frame] = []
        for follower in frames[index + 1 :]:
            if follower.direction == "client_to_server" and follower.id == 0x0A:
                break
            responses.append(follower)
            if follower.id == 0x0B and follower.context == frame.context:
                break
        yield frame, responses


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    subparsers = parser.add_subparsers(dest="command", required=True)

    summary = subparsers.add_parser("summary", help="summarize one decrypted capture")
    summary.add_argument("jsonl", type=Path)
    summary.set_defaults(func=lambda args: (print_summary(args.jsonl), 0)[1])

    timeline = subparsers.add_parser("timeline", help="print a normalized timeline/window")
    add_window_args(timeline)
    timeline.add_argument("--payloads", action="store_true", help="include small raw payloads")
    timeline.add_argument("jsonl", type=Path)
    timeline.set_defaults(func=command_timeline)

    exchange = subparsers.add_parser("exchange", help="show generated 0x0a exchanges")
    add_window_args(exchange)
    exchange.add_argument("--token", action="append", default=[], help="0x0a request token to include")
    exchange.add_argument("--scan-keys", action="store_true", help="scan child bodies for common resource keys")
    exchange.add_argument("jsonl", type=Path)
    exchange.set_defaults(func=command_exchange)

    compare = subparsers.add_parser("compare", help="compare two decrypted captures")
    compare.add_argument("--limit", type=int, default=40, help="maximum sequence mismatches to print")
    compare.add_argument(
        "--include-heartbeats",
        action="store_true",
        help="include 0xfa/0xfb keepalive traffic in the sequence diff",
    )
    compare.add_argument(
        "--exclude-selected-account",
        action="store_true",
        help="omit selected-account 0x08/0x09 traffic; it is included by default because it controls the Tower activity branch",
    )
    compare.add_argument(
        "--strict-payloads",
        action="store_true",
        help="include payload hashes/heads and 0x7b child lengths in sequence signatures",
    )
    compare.add_argument("left", type=Path)
    compare.add_argument("right", type=Path)
    compare.set_defaults(func=command_compare)

    return parser.parse_args()


def add_window_args(parser: argparse.ArgumentParser) -> None:
    parser.add_argument("--start", help="local capture clock HH:MM:SS[.sss]")
    parser.add_argument("--end", help="local capture clock HH:MM:SS[.sss]")
    parser.add_argument("--around", help="local capture clock HH:MM:SS[.sss]")
    parser.add_argument("--seconds", type=float, default=5.0, help="seconds on each side of --around")


def main() -> int:
    args = parse_args()
    return args.func(args)


if __name__ == "__main__":
    sys.exit(main())
