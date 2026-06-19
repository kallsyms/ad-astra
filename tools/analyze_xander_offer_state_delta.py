#!/usr/bin/env python3
"""Focus the Xander offer-selector state-row delta.

This helper is intentionally narrower than the generic selected-account row
summaries. It finds the unique Xander long offer selector, the immediate
server kind-0x05 row that precedes it, and the closest earlier same-class row
for comparison. The resulting byte/word delta is the current best offline
target for NPC affordance-state work.
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass
import hashlib
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from diff_bap_capture import (  # noqa: E402
    Frame,
    frame_clock,
    load_frames,
    parse_time_hms,
    selected_account_envelope,
)


DEFAULT_SELECTOR_SUFFIX = "000000c80200000000000000"


@dataclass(frozen=True)
class Focus:
    request: Frame
    previous: Frame
    control: Frame | None
    response: Frame | None


def parse_int(text: str) -> int:
    return int(text, 0)


def sha8(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()[:8]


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


def word_at(data: bytes, offset: int) -> str:
    if offset + 4 <= len(data):
        return f"0x{int.from_bytes(data[offset:offset + 4], 'big'):08x}"
    if offset < len(data):
        return "0x" + data[offset:].hex()
    return "-"


def find_previous_server(frames: list[Frame], request: Frame, kind: int, lookback: float) -> Frame | None:
    if request.frame_ts is None:
        return None
    for frame in reversed(frames):
        if frame.frame_ts is None or frame.frame_ts >= request.frame_ts:
            continue
        if request.frame_ts - frame.frame_ts > lookback:
            return None
        if frame.conn_index != request.conn_index:
            continue
        if frame.direction != "server_to_client" or frame.id != 0x09:
            continue
        env = selected_account_envelope(frame)
        if env is not None and env.kind == kind:
            return frame
    return None


def find_following_server(frames: list[Frame], request: Frame, kind: int, lookahead: float) -> Frame | None:
    if request.frame_ts is None:
        return None
    for frame in frames:
        if frame.frame_ts is None or frame.frame_ts <= request.frame_ts:
            continue
        if frame.frame_ts - request.frame_ts > lookahead:
            return None
        if frame.conn_index != request.conn_index:
            continue
        if frame.direction != "server_to_client" or frame.id != 0x09:
            continue
        env = selected_account_envelope(frame)
        if env is not None and env.kind == kind:
            return frame
    return None


def next_client_request(
    frames: list[Frame],
    row: Frame,
    window_seconds: float,
    kind_filter: int | None,
) -> Frame | None:
    if row.frame_ts is None:
        return None
    for frame in frames:
        if frame.frame_ts is None or frame.frame_ts <= row.frame_ts:
            continue
        if frame.frame_ts - row.frame_ts > window_seconds:
            return None
        if frame.conn_index != row.conn_index:
            continue
        if frame.direction != "client_to_server" or frame.id != 0x08:
            continue
        env = selected_account_envelope(frame)
        if env is None:
            continue
        if kind_filter is not None and env.kind != kind_filter:
            continue
        return frame


def same_class(a: Frame, b: Frame, offsets: tuple[int, ...]) -> bool:
    aenv = selected_account_envelope(a)
    benv = selected_account_envelope(b)
    if aenv is None or benv is None:
        return False
    if aenv.kind != benv.kind or len(aenv.body) != len(benv.body):
        return False
    return all(word_at(aenv.body, offset) == word_at(benv.body, offset) for offset in offsets)


def same_class_rows(frames: list[Frame], focus_previous: Frame, offsets: tuple[int, ...]) -> list[Frame]:
    rows: list[Frame] = []
    focus_env = selected_account_envelope(focus_previous)
    if focus_env is None:
        return rows
    for frame in frames:
        if frame.direction != "server_to_client" or frame.id != 0x09:
            continue
        env = selected_account_envelope(frame)
        if env is None:
            continue
        if env.kind != focus_env.kind or len(env.body) != len(focus_env.body):
            continue
        if same_class(frame, focus_previous, offsets):
            rows.append(frame)
    return rows


def find_control(frames: list[Frame], focus_previous: Frame, offsets: tuple[int, ...]) -> Frame | None:
    for frame in reversed(frames):
        if frame is focus_previous:
            continue
        if frame.frame_ts is None or focus_previous.frame_ts is None:
            continue
        if frame.frame_ts >= focus_previous.frame_ts:
            continue
        if frame.conn_index != focus_previous.conn_index:
            continue
        if frame.direction != "server_to_client" or frame.id != 0x09:
            continue
        if same_class(frame, focus_previous, offsets):
            return frame
    return None


def find_focuses(frames: list[Frame], selector_suffix: bytes, args: argparse.Namespace) -> list[Focus]:
    focuses: list[Focus] = []
    for frame in frames:
        env = selected_account_envelope(frame)
        if env is None:
            continue
        if frame.direction != "client_to_server" or frame.id != 0x08 or env.kind != args.request_kind:
            continue
        if not env.body.endswith(selector_suffix):
            continue
        previous = find_previous_server(frames, frame, args.previous_kind, args.lookback_seconds)
        if previous is None:
            continue
        control = find_control(frames, previous, tuple(args.class_word_offset))
        response = find_following_server(frames, frame, args.response_kind, args.lookahead_seconds)
        focuses.append(Focus(request=frame, previous=previous, control=control, response=response))
    return focuses


def describe_frame(frame: Frame | None, label: str) -> None:
    if frame is None:
        print(f"{label}: -")
        return
    env = selected_account_envelope(frame)
    if env is None:
        print(f"{label}: {frame_clock(frame)} fo={frame.frame_order} ctx={frame.context} not-selected-account")
        return
    tail = env.body[-12:].hex() if len(env.body) >= 12 else env.body.hex()
    print(
        f"{label}: {frame_clock(frame)} conn={frame.conn_index} fo={frame.frame_order} "
        f"ctx={frame.context} id=0x{frame.id:02x} kind=0x{env.kind:02x} "
        f"body_len={len(env.body)} trailer={env.trailer.hex() or '-'} sha={sha8(env.body)} "
        f"w08={word_at(env.body, 0x08)} w0c={word_at(env.body, 0x0c)} tail12={tail}"
    )


def describe_client_branch(frame: Frame | None, row: Frame) -> str:
    if frame is None:
        return "next_client=-"
    env = selected_account_envelope(frame)
    if env is None:
        return "next_client=not-selected-account"
    delta_ms = "-"
    if frame.frame_ts is not None and row.frame_ts is not None:
        delta_ms = f"{(frame.frame_ts - row.frame_ts) * 1000:.1f}ms"
    return (
        f"next_client=+{delta_ms}:fo{frame.frame_order}:ctx{frame.context}:"
        f"kind=0x{env.kind:02x}:body_len={len(env.body)}:"
        f"trailer={env.trailer.hex() or '-'}:suffix={env.body[-12:].hex() if len(env.body) >= 12 else env.body.hex()}"
    )


def print_same_class_rows(
    frames: list[Frame],
    focus: Focus,
    offsets: tuple[int, ...],
    window_seconds: float,
    kind_filter: int | None,
) -> None:
    rows = same_class_rows(frames, focus.previous, offsets)
    print(
        "same_class_rows: "
        f"count={len(rows)} offsets={','.join(f'0x{offset:x}' for offset in offsets)}"
    )
    for row in rows:
        env = selected_account_envelope(row)
        if env is None:
            continue
        next_frame = next_client_request(frames, row, window_seconds, kind_filter)
        marker = ""
        if row is focus.previous:
            marker = " focus_previous"
        elif focus.control is not None and row is focus.control:
            marker = " same_class_control"
        print(
            f"  {frame_clock(row)} conn={row.conn_index} fo={row.frame_order} "
            f"ctx={row.context} sha={sha8(env.body)} "
            f"w04={word_at(env.body, 0x04)} w08={word_at(env.body, 0x08)} "
            f"w0c={word_at(env.body, 0x0c)} w10={word_at(env.body, 0x10)} "
            f"w14={word_at(env.body, 0x14)} w24={word_at(env.body, 0x24)} "
            f"w28={word_at(env.body, 0x28)} w2c={word_at(env.body, 0x2c)} "
            f"tail12={env.body[-12:].hex() if len(env.body) >= 12 else env.body.hex()} "
            f"{describe_client_branch(next_frame, row)}{marker}"
        )


def print_word_diff(control: Frame, focus: Frame, max_offset: int | None) -> None:
    control_env = selected_account_envelope(control)
    focus_env = selected_account_envelope(focus)
    if control_env is None or focus_env is None:
        return
    max_len = max(len(control_env.body), len(focus_env.body))
    if max_offset is not None:
        max_len = min(max_len, max_offset)
    print("word_diffs:")
    for offset in range(0, max_len, 4):
        left = word_at(control_env.body, offset)
        right = word_at(focus_env.body, offset)
        if left != right:
            print(f"  +0x{offset:02x}: control={left} focus={right}")


def print_byte_diff(control: Frame, focus: Frame, max_offset: int | None) -> None:
    control_env = selected_account_envelope(control)
    focus_env = selected_account_envelope(focus)
    if control_env is None or focus_env is None:
        return
    max_len = max(len(control_env.body), len(focus_env.body))
    if max_offset is not None:
        max_len = min(max_len, max_offset)
    print("byte_diffs:")
    for offset in range(max_len):
        left = control_env.body[offset] if offset < len(control_env.body) else None
        right = focus_env.body[offset] if offset < len(focus_env.body) else None
        if left == right:
            continue
        left_text = "-" if left is None else f"0x{left:02x}"
        right_text = "-" if right is None else f"0x{right:02x}"
        mask = 0 if left is None or right is None else left ^ right
        print(f"  +0x{offset:02x}: control={left_text} focus={right_text} xor=0x{mask:02x}")


def add_word_needles(labels: dict[str, bytes], prefix: str, data: bytes, offsets: tuple[int, ...]) -> None:
    for offset in offsets:
        if offset + 4 <= len(data):
            labels[f"{prefix}_w{offset:02x}"] = data[offset : offset + 4]


def add_tail_needles(labels: dict[str, bytes], prefix: str, data: bytes) -> None:
    if len(data) >= 12:
        labels[f"{prefix}_tail12"] = data[-12:]
    if len(data) >= 6:
        labels[f"{prefix}_tail6"] = data[-6:]


def frame_in_occurrence_window(
    frame: Frame,
    start: float | None,
    end: float | None,
) -> bool:
    if frame.frame_ts is None:
        return False
    if start is not None and frame.frame_ts < start:
        return False
    if end is not None and frame.frame_ts > end:
        return False
    return True


def print_occurrence_report(frames: list[Frame], focus: Focus, args: argparse.Namespace) -> None:
    previous_env = selected_account_envelope(focus.previous)
    request_env = selected_account_envelope(focus.request)
    response_env = selected_account_envelope(focus.response) if focus.response is not None else None
    if previous_env is None or request_env is None:
        return
    start = parse_time_hms(args.occurrence_start, frames) if args.occurrence_start else None
    end = parse_time_hms(args.occurrence_end, frames) if args.occurrence_end else None

    needles: dict[str, bytes] = {}
    add_word_needles(
        needles,
        "previous",
        previous_env.body,
        tuple(args.occurrence_word_offset),
    )
    add_tail_needles(needles, "previous", previous_env.body)
    if len(request_env.body) >= len(args.selector_suffix) // 2:
        needles["request_selector_suffix"] = bytes.fromhex(args.selector_suffix)
    if response_env is not None:
        add_word_needles(needles, "response", response_env.body, (0x08, 0x0C, 0x10, 0x14, 0x1C))
        add_tail_needles(needles, "response", response_env.body)

    print("occurrence_report:")
    for label, needle in needles.items():
        if not needle:
            continue
        hits: list[str] = []
        total = 0
        for frame in frames:
            if not frame_in_occurrence_window(frame, start, end):
                continue
            env = selected_account_envelope(frame)
            if env is None:
                continue
            haystack = env.body + env.trailer
            offset = haystack.find(needle)
            if offset < 0:
                continue
            total += 1
            if len(hits) < args.occurrence_limit:
                direction = "C>S" if frame.direction == "client_to_server" else "S>C"
                hits.append(
                    f"{frame_clock(frame)}:{direction}:fo{frame.frame_order}:ctx{frame.context}:"
                    f"kind=0x{env.kind:02x}:len={len(env.body)}:+0x{offset:x}"
                )
        examples = " ".join(hits) if hits else "-"
        print(f"  {label}={needle.hex()} count={total} examples={examples}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", nargs="*", type=Path)
    parser.add_argument("--traffic-root", action="append", type=Path, default=[])
    parser.add_argument("--selector-suffix", default=DEFAULT_SELECTOR_SUFFIX)
    parser.add_argument("--request-kind", type=parse_int, default=0x15)
    parser.add_argument("--previous-kind", type=parse_int, default=0x05)
    parser.add_argument("--response-kind", type=parse_int, default=0x0B)
    parser.add_argument("--lookback-seconds", type=float, default=0.5)
    parser.add_argument("--lookahead-seconds", type=float, default=1.2)
    parser.add_argument(
        "--class-word-offset",
        action="append",
        type=parse_int,
        default=None,
        help="word offsets that define same-class prior control rows",
    )
    parser.add_argument("--max-diff-offset", type=parse_int, default=0x80, help="0 means full body")
    parser.add_argument(
        "--same-class-report",
        action="store_true",
        help="list all same-class rows and their next client branch for each focus",
    )
    parser.add_argument(
        "--only-focuses",
        action="store_true",
        help="suppress capture paths that do not contain the target selector focus",
    )
    parser.add_argument(
        "--same-class-next-window",
        type=float,
        default=0.5,
        help="seconds after each same-class row to search for --same-class-report",
    )
    parser.add_argument(
        "--same-class-next-kind",
        type=parse_int,
        help="only report a following client request of this selected-account kind",
    )
    parser.add_argument(
        "--occurrence-report",
        action="store_true",
        help="count selected-account occurrences of focus row/materializer anchor fields",
    )
    parser.add_argument("--occurrence-start", help="HH:MM:SS[.sss] occurrence scan start")
    parser.add_argument("--occurrence-end", help="HH:MM:SS[.sss] occurrence scan end")
    parser.add_argument(
        "--occurrence-limit",
        type=int,
        default=8,
        help="max examples printed per occurrence needle",
    )
    parser.add_argument(
        "--occurrence-word-offset",
        action="append",
        type=parse_int,
        default=None,
        help="previous-state body word offsets to include in --occurrence-report",
    )
    args = parser.parse_args()
    max_diff_offset = None if args.max_diff_offset == 0 else args.max_diff_offset
    if args.class_word_offset is None:
        args.class_word_offset = [0x08, 0x0C]
    if args.occurrence_word_offset is None:
        args.occurrence_word_offset = [0x08, 0x10, 0x14, 0x18, 0x20, 0x24, 0x28, 0x2C]

    selector_suffix = bytes.fromhex(args.selector_suffix)
    jsonl_paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    if not jsonl_paths:
        parser.error("provide at least one jsonl path or --traffic-root")

    printed_any = False
    for jsonl_path in jsonl_paths:
        frames = load_frames(jsonl_path)
        focuses = find_focuses(frames, selector_suffix, args)
        if args.only_focuses and not focuses:
            continue
        if printed_any:
            print()
        printed_any = True
        print(f"{jsonl_path}: selector_suffix={selector_suffix.hex()} focuses={len(focuses)}")
        for index, focus in enumerate(focuses, 1):
            print()
            print(f"focus {index}:")
            describe_frame(focus.request, "request")
            describe_frame(focus.previous, "previous_state")
            describe_frame(focus.control, "same_class_control")
            describe_frame(focus.response, "following_materializer")
            if focus.control is not None:
                print_word_diff(focus.control, focus.previous, max_diff_offset)
                print_byte_diff(focus.control, focus.previous, max_diff_offset)
            if args.same_class_report:
                print_same_class_rows(
                    frames,
                    focus,
                    tuple(args.class_word_offset),
                    args.same_class_next_window,
                    args.same_class_next_kind,
                )
            if args.occurrence_report:
                print_occurrence_report(frames, focus, args)
    if args.only_focuses and not printed_any:
        print(f"no captures contained selector_suffix={selector_suffix.hex()}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
