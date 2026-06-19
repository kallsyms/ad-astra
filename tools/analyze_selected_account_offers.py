#!/usr/bin/env python3
"""Summarize selected-account 0x15 offer/query branches in a BAP capture."""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
from dataclasses import dataclass, replace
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
from analyze_selected_account_state_rows import (  # noqa: E402
    DEFAULT_KIND05_TABLE_VA,
    fmt_kind05_lookup,
    load_elf_lookup,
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
    parser.add_argument("jsonl", nargs="*", type=Path)
    parser.add_argument("--traffic-root", action="append", type=Path, default=[])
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
    parser.add_argument(
        "--table",
        action="store_true",
        help="print a compact TSV branch table instead of verbose branch blocks",
    )
    parser.add_argument(
        "--family-summary",
        action="store_true",
        help="print compact grouped branch signatures instead of verbose branch blocks",
    )
    parser.add_argument(
        "--aggregate",
        action="store_true",
        help="merge branches from all input paths before printing one report",
    )
    parser.add_argument(
        "--only-response-class",
        action="append",
        default=[],
        metavar="CLASS",
        help="limit printed branch rows to a response class, e.g. offer-tail",
    )
    parser.add_argument(
        "--elf",
        type=Path,
        help="current 1.24 ELF/EBOOT for resolving kind-0x05 predecessor descriptor table entries",
    )
    parser.add_argument(
        "--kind05-table-va",
        type=parse_int,
        default=DEFAULT_KIND05_TABLE_VA,
        help="selected-account pointer-table VA used by the kind-0x05 lookup decoder",
    )
    return parser.parse_args()


def iter_jsonl_paths(paths: list[Path], traffic_roots: list[Path]) -> list[Path]:
    seen: set[Path] = set()
    out: list[Path] = []
    for path in paths:
        children = sorted(path.rglob("decrypted_bap.jsonl")) if path.is_dir() else [path]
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


def selected_account_frames(frames: list[Frame]) -> list[Frame]:
    return [frame for frame in frames if selected_account_envelope(frame) is not None]


def capture_label(path: Path) -> str:
    if path.name == "decrypted_bap.jsonl" and path.parent.name.startswith("decrypted"):
        return path.parent.parent.name
    return path.parent.name


def load_labeled_frames(path: Path) -> list[Frame]:
    label = capture_label(path)
    return [replace(frame, run=label) for frame in load_frames(path)]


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


def branch_response_class(branch: Branch) -> str:
    response_env = selected_account_envelope(branch.response_0b) if branch.response_0b else None
    return classify_response(response_env.body if response_env else None)


def word_be(data: bytes, offset: int) -> str:
    if offset + 4 > len(data):
        return "-"
    return f"0x{int.from_bytes(data[offset : offset + 4], 'big'):08x}"


def delta_ms(later: Frame, earlier: Frame | None) -> str:
    if earlier is None or later.frame_ts is None or earlier.frame_ts is None:
        return "-"
    return f"{(later.frame_ts - earlier.frame_ts) * 1000.0:.1f}"


def frame_order(frame: Frame | None) -> str:
    if frame is None or frame.frame_order is None:
        return "-"
    return str(frame.frame_order)


def frame_location(frame: Frame | None) -> str:
    if frame is None:
        return "-"
    return f"{frame.run}:{frame_clock(frame)}/fo{frame_order(frame)}"


def compact_tail(data: bytes, length: int = 10) -> str:
    if not data:
        return "-"
    return data[-length:].hex()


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


def previous_lookup(frame: Frame | None, args: argparse.Namespace, elf: object | None) -> str:
    if frame is None:
        return "-"
    env = selected_account_envelope(frame)
    if env is None or env.kind != 0x05:
        return "-"
    return fmt_kind05_lookup(env.body, elf, args.kind05_table_va)


def branch_previous_signature(
    branch: Branch,
    args: argparse.Namespace,
    elf: object | None,
) -> str:
    if not branch.previous_server:
        return "prev=-"
    prev = branch.previous_server[-1]
    prev_env = selected_account_envelope(prev)
    if prev_env is None:
        return "prev=not-selected-account"
    return (
        f"prev=fo{frame_order(prev)}:ctx{prev.context}:kind=0x{prev_env.kind:02x}:"
        f"len={len(prev_env.body)}:sha={sha8(prev_env.body)}:"
        f"w08={word_be(prev_env.body, 0x08)}:"
        f"w0c={word_be(prev_env.body, 0x0c)}:"
        f"w24={word_be(prev_env.body, 0x24)}:"
        f"{previous_lookup(prev, args, elf)}:"
        f"tail={compact_tail(prev_env.body, 14)}"
    )


def branch_response_signature(branch: Branch) -> str:
    response = branch.response_0b
    response_env = selected_account_envelope(response) if response else None
    if response is None or response_env is None:
        return "response=-"
    return (
        f"response=fo{frame_order(response)}:ctx{response.context}:"
        f"len={len(response_env.body)}:sha={sha8(response_env.body)}:"
        f"family={word_be(response_env.body, 0x08)}/{word_be(response_env.body, 0x0c)}:"
        f"tail={compact_tail(response_env.body, 12)}"
    )


def print_family_summary(
    branches: list[Branch],
    focus_suffixes: list[bytes],
    only_classes: set[str],
    args: argparse.Namespace,
    elf: object | None,
) -> None:
    grouped: Counter[tuple[str, int, str, str, str, str, bool]] = Counter()
    examples: dict[tuple[str, int, str, str, str, str, bool], Branch] = {}
    for branch in branches:
        cls = branch_response_class(branch)
        if only_classes and cls not in only_classes:
            continue
        focused = any(branch.body.endswith(item) for item in focus_suffixes)
        key = (
            cls,
            len(branch.body),
            branch.trailer.hex() or "-",
            branch_suffix(branch).hex(),
            branch_previous_signature(branch, args, elf),
            branch_response_signature(branch),
            focused,
        )
        grouped[key] += 1
        examples.setdefault(key, branch)

    print("branch_family_summary:")
    if not grouped:
        print("  -")
        return
    for key, count in sorted(grouped.items(), key=lambda item: (-item[1], item[0])):
        cls, req_len, trailer, suffix, prev_sig, response_sig, focused = key
        marker = " focus=yes" if focused else ""
        example = examples[key]
        print(
            f"  count={count} class={cls} req_len={req_len} trailer={trailer} "
            f"suffix={suffix}{marker} example={frame_location(example.request)}"
        )
        print(f"    {prev_sig}")
        print(f"    {response_sig}")


def print_summary(branches: list[Branch], args: argparse.Namespace, elf: object | None) -> None:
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
                    f"kind=0x{prev_env.kind:02x} len={len(prev_env.body)} "
                    f"sha={sha8(prev_env.body)} w08={word_be(prev_env.body, 0x08)} "
                    f"w0c={word_be(prev_env.body, 0x0c)} "
                    f"w24={word_be(prev_env.body, 0x24)} "
                    f"{previous_lookup(prev, args, elf)} "
                    f"tail={compact_tail(prev_env.body)}"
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


def print_table(
    branches: list[Branch],
    focus_suffixes: list[bytes],
    only_classes: set[str],
    args: argparse.Namespace,
    elf: object | None,
) -> None:
    fields = [
        "focus",
        *([] if not args.aggregate else ["source"]),
        "time",
        "conn",
        "req_ctx",
        "req_order",
        "req_len",
        "req_trailer",
        "req_suffix",
        "response_class",
        "prev_order",
        "prev_delta_ms",
        "prev_ctx",
        "prev_kind",
        "prev_len",
        "prev_sha",
        "prev_w08",
        "prev_w0c",
        "prev_w10",
        "prev_w14",
        "prev_w18",
        "prev_w1c",
        "prev_w20",
        "prev_w24",
        "prev_kind05_lookup",
        "prev_w28",
        "prev_w2c",
        "prev_w30",
        "prev_w34",
        "prev_w38",
        "prev_tail14",
        "resp_order",
        "resp_ctx",
        "resp_len",
        "resp_sha",
        "resp_w00",
        "resp_w04",
        "resp_w08",
        "resp_w0c",
        "resp_tail_class",
        "resp_tail12",
    ]
    print("\t".join(fields))
    for branch in branches:
        cls = branch_response_class(branch)
        if only_classes and cls not in only_classes:
            continue
        focused = any(branch.body.endswith(item) for item in focus_suffixes)

        prev = branch.previous_server[-1] if branch.previous_server else None
        prev_env = selected_account_envelope(prev) if prev else None
        response = branch.response_0b
        response_env = selected_account_envelope(response) if response else None

        row = [
            "yes" if focused else "",
            *([] if not args.aggregate else [branch.request.run]),
            frame_clock(branch.request),
            str(branch.request.conn_index),
            str(branch.request.context),
            frame_order(branch.request),
            str(len(branch.body)),
            branch.trailer.hex() or "-",
            branch_suffix(branch).hex(),
            cls,
            frame_order(prev),
            delta_ms(branch.request, prev) if prev else "-",
            str(prev.context) if prev else "-",
            f"0x{prev_env.kind:02x}" if prev_env else "-",
            str(len(prev_env.body)) if prev_env else "-",
            sha8(prev_env.body) if prev_env else "-",
            word_be(prev_env.body, 0x08) if prev_env else "-",
            word_be(prev_env.body, 0x0C) if prev_env else "-",
            word_be(prev_env.body, 0x10) if prev_env else "-",
            word_be(prev_env.body, 0x14) if prev_env else "-",
            word_be(prev_env.body, 0x18) if prev_env else "-",
            word_be(prev_env.body, 0x1C) if prev_env else "-",
            word_be(prev_env.body, 0x20) if prev_env else "-",
            word_be(prev_env.body, 0x24) if prev_env else "-",
            previous_lookup(prev, args, elf),
            word_be(prev_env.body, 0x28) if prev_env else "-",
            word_be(prev_env.body, 0x2C) if prev_env else "-",
            word_be(prev_env.body, 0x30) if prev_env else "-",
            word_be(prev_env.body, 0x34) if prev_env else "-",
            word_be(prev_env.body, 0x38) if prev_env else "-",
            compact_tail(prev_env.body, 14) if prev_env else "-",
            frame_order(response),
            str(response.context) if response else "-",
            str(len(response_env.body)) if response_env else "-",
            sha8(response_env.body) if response_env else "-",
            word_be(response_env.body, 0x00) if response_env else "-",
            word_be(response_env.body, 0x04) if response_env else "-",
            word_be(response_env.body, 0x08) if response_env else "-",
            word_be(response_env.body, 0x0C) if response_env else "-",
            cls,
            compact_tail(response_env.body, 12) if response_env else "-",
        ]
        print("\t".join(row))


def print_branch(branch: Branch, focus_suffixes: list[bytes]) -> None:
    cls = branch_response_class(branch)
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
    paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    if not paths:
        raise SystemExit("provide at least one jsonl path or --traffic-root")
    elf = load_elf_lookup(args.elf)
    focus_suffixes = [bytes.fromhex(item) for item in args.focus_suffix]
    only_classes = set(args.only_response_class)
    if args.aggregate:
        all_branches: list[Branch] = []
        paths_with_branches = 0
        for path in paths:
            frames = load_labeled_frames(path)
            branches = iter_branches(frames, args)
            if branches:
                paths_with_branches += 1
            all_branches.extend(branches)
        print(
            f"AGGREGATE paths={len(paths)} paths_with_branches={paths_with_branches} "
            f"selected-account 0x15 branches={len(all_branches)}"
        )
        if args.summary_only:
            print_summary(all_branches, args, elf)
            return 0
        if args.family_summary:
            print_family_summary(all_branches, focus_suffixes, only_classes, args, elf)
            return 0
        if args.table:
            print_table(all_branches, focus_suffixes, only_classes, args, elf)
            return 0

        print_summary(all_branches, args, elf)
        for branch in all_branches:
            focused = any(branch.body.endswith(item) for item in focus_suffixes)
            cls = branch_response_class(branch)
            if only_classes and cls not in only_classes:
                continue
            if not args.all and not focused and cls != "offer-tail":
                continue
            print()
            print_branch(branch, focus_suffixes)
        return 0

    for path_index, path in enumerate(paths):
        if path_index:
            print()
        frames = load_labeled_frames(path)
        branches = iter_branches(frames, args)
        print(f"{path}: selected-account 0x15 branches={len(branches)}")
        if args.summary_only:
            print_summary(branches, args, elf)
            continue
        if args.family_summary:
            print_family_summary(branches, focus_suffixes, only_classes, args, elf)
            continue
        if args.table:
            print_table(branches, focus_suffixes, only_classes, args, elf)
            continue

        print_summary(branches, args, elf)

        for branch in branches:
            focused = any(branch.body.endswith(item) for item in focus_suffixes)
            cls = branch_response_class(branch)
            if only_classes and cls not in only_classes:
                continue
            if not args.all and not focused and cls != "offer-tail":
                continue
            print()
            print_branch(branch, focus_suffixes)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
