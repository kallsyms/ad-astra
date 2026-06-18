#!/usr/bin/env python3
"""Summarize selected-account 0x15 offer/query branches in a BAP capture."""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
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


OFFER_TAIL = bytes.fromhex("030000000040000811c9dc50")
ORDINARY_TAIL = bytes.fromhex("0c0000000100002047277140")


@dataclass(frozen=True)
class Branch:
    request: Frame
    body: bytes
    trailer: bytes
    previous_server: tuple[Frame, ...]
    response_0b: Frame | None
    following_server: tuple[Frame, ...]


def sha8(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()[:8]


def parse_int(text: str) -> int:
    return int(text, 0)


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", type=Path)
    parser.add_argument("--start", help="HH:MM:SS[.sss] start clock")
    parser.add_argument("--end", help="HH:MM:SS[.sss] end clock")
    parser.add_argument(
        "--lookback-seconds",
        type=float,
        default=3.0,
        help="same-connection server rows to keep before each 0x15 request",
    )
    parser.add_argument(
        "--lookahead-seconds",
        type=float,
        default=1.2,
        help="same-connection server rows to keep after each 0x15 request",
    )
    parser.add_argument(
        "--focus-suffix",
        action="append",
        default=[],
        help="hex suffix to focus or annotate, e.g. 0000c802000000000000",
    )
    parser.add_argument("--all", action="store_true", help="print every branch")
    parser.add_argument(
        "--summary-only",
        action="store_true",
        help="only print aggregate counters",
    )
    return parser.parse_args()


def selected_account_frames(frames: list[Frame]) -> list[Frame]:
    return [frame for frame in frames if selected_account_envelope(frame) is not None]


def in_clock_window(frame: Frame, frames: list[Frame], args: argparse.Namespace) -> bool:
    if frame.frame_ts is None:
        return False
    start = parse_time_hms(args.start, frames) if args.start else None
    end = parse_time_hms(args.end, frames) if args.end else None
    if start is not None and frame.frame_ts < start:
        return False
    if end is not None and frame.frame_ts > end:
        return False
    return True


def classify_response(body: bytes | None) -> str:
    if body is None:
        return "no-0b"
    if body.endswith(OFFER_TAIL):
        return "offer-tail"
    if body.endswith(ORDINARY_TAIL):
        return "ordinary-tail"
    return "other-tail"


def summarize_server_frame(frame: Frame) -> str:
    env = selected_account_envelope(frame)
    if env is None:
        return "not-selected-account"
    head = env.body[:12].hex()
    tail = env.body[-12:].hex() if env.body else ""
    return (
        f"{frame_clock(frame)} ctx={frame.context} kind=0x{env.kind:02x} "
        f"len={len(env.body)} sha={sha8(env.body)} head={head} tail={tail}"
    )


def iter_branches(frames: list[Frame], args: argparse.Namespace) -> list[Branch]:
    sa_frames = selected_account_frames(frames)
    branches: list[Branch] = []
    for index, frame in enumerate(sa_frames):
        env = selected_account_envelope(frame)
        if env is None or frame.direction != "client_to_server" or frame.id != 0x08 or env.kind != 0x15:
            continue
        if not in_clock_window(frame, frames, args):
            continue

        previous: list[Frame] = []
        response_0b: Frame | None = None
        following: list[Frame] = []
        frame_ts = frame.frame_ts or 0.0

        for prior in reversed(sa_frames[:index]):
            if prior.conn_index != frame.conn_index or prior.direction != "server_to_client":
                continue
            prior_ts = prior.frame_ts or 0.0
            if frame_ts - prior_ts > args.lookback_seconds:
                break
            previous.append(prior)
        previous.reverse()

        for later in sa_frames[index + 1 :]:
            if later.conn_index != frame.conn_index:
                continue
            later_ts = later.frame_ts or 0.0
            if later_ts - frame_ts > args.lookahead_seconds:
                break
            if later.direction == "server_to_client":
                following.append(later)
                later_env = selected_account_envelope(later)
                if later_env is not None and later_env.kind == 0x0B and response_0b is None:
                    response_0b = later

        branches.append(
            Branch(
                request=frame,
                body=env.body,
                trailer=env.trailer,
                previous_server=tuple(previous),
                response_0b=response_0b,
                following_server=tuple(following),
            )
        )
    return branches


def branch_suffix(branch: Branch) -> bytes:
    return branch.body[-12:] if len(branch.body) >= 12 else branch.body


def print_summary(branches: list[Branch]) -> None:
    class_counts: Counter[str] = Counter()
    suffix_counts: Counter[tuple[str, int, str, str]] = Counter()
    previous_counts: dict[str, Counter[str]] = defaultdict(Counter)
    for branch in branches:
        response_env = selected_account_envelope(branch.response_0b) if branch.response_0b else None
        cls = classify_response(response_env.body if response_env else None)
        class_counts[cls] += 1
        suffix_counts[(cls, len(branch.body), branch.trailer.hex(), branch_suffix(branch).hex())] += 1
        if branch.previous_server:
            prev = branch.previous_server[-1]
            prev_env = selected_account_envelope(prev)
            if prev_env is not None:
                previous_counts[cls][
                    f"kind=0x{prev_env.kind:02x} len={len(prev_env.body)} sha={sha8(prev_env.body)}"
                ] += 1
        else:
            previous_counts[cls]["none"] += 1

    print("response classes:")
    for cls, count in sorted(class_counts.items()):
        print(f"  {cls}: {count}")
    print()
    print("request suffixes:")
    for (cls, body_len, trailer, suffix), count in sorted(
        suffix_counts.items(), key=lambda item: (-item[1], item[0])
    ):
        print(f"  {count:3d} {cls:13s} body_len={body_len:3d} trailer={trailer or '-'} suffix={suffix}")
    print()
    print("immediate previous server row by response class:")
    for cls in sorted(previous_counts):
        print(f"  {cls}:")
        for sig, count in previous_counts[cls].most_common():
            print(f"    {count:3d} {sig}")


def print_branch(branch: Branch, focus_suffixes: list[bytes]) -> None:
    response_env = selected_account_envelope(branch.response_0b) if branch.response_0b else None
    cls = classify_response(response_env.body if response_env else None)
    suffix = branch_suffix(branch).hex()
    focus = ""
    if any(branch.body.endswith(item) for item in focus_suffixes):
        focus = " FOCUS"
    print(
        f"{frame_clock(branch.request)} conn={branch.request.conn_index} ctx={branch.request.context} "
        f"0x15 body_len={len(branch.body)} trailer={branch.trailer.hex() or '-'} "
        f"suffix={suffix} -> {cls}{focus}"
    )
    if branch.previous_server:
        print("  previous server rows:")
        for frame in branch.previous_server:
            print(f"    {summarize_server_frame(frame)}")
    if branch.response_0b is not None:
        print(f"  response 0x0b: {summarize_server_frame(branch.response_0b)}")
    if branch.following_server:
        print("  following server rows:")
        for frame in branch.following_server:
            env = selected_account_envelope(frame)
            if env is not None and env.kind != 0x0B:
                print(f"    {summarize_server_frame(frame)}")


def main() -> int:
    args = parse_args()
    frames = load_frames(args.jsonl)
    branches = iter_branches(frames, args)
    focus_suffixes = [bytes.fromhex(item) for item in args.focus_suffix]
    print(f"{args.jsonl}: selected-account 0x15 branches={len(branches)}")
    print_summary(branches)
    if args.summary_only:
        return 0

    for branch in branches:
        focused = any(branch.body.endswith(item) for item in focus_suffixes)
        response_env = selected_account_envelope(branch.response_0b) if branch.response_0b else None
        cls = classify_response(response_env.body if response_env else None)
        if not args.all and not focused and cls != "offer-tail":
            continue
        print()
        print_branch(branch, focus_suffixes)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
