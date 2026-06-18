#!/usr/bin/env python3
"""Extract a captured BAP frame payload as a d1-server -bap-push-hex entry."""

from __future__ import annotations

import argparse
import json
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


def parse_int(text: str) -> int:
    return int(text, 0)


def iter_bap_frames(path: Path):
    with path.open("r", encoding="utf-8") as infile:
        for line_no, line in enumerate(infile, 1):
            line = line.strip()
            if not line:
                continue
            doc = json.loads(line)
            if doc.get("kind") != "bap_frame":
                continue
            yield line_no, doc


def frame_matches(doc: dict, args: argparse.Namespace) -> bool:
    if args.frame_order is not None and doc.get("frame_order") != args.frame_order:
        return False
    if args.context is not None and int(doc.get("context", -1)) != args.context:
        return False
    if args.id is not None and int(doc.get("id", -1)) != args.id:
        return False
    if args.direction and doc.get("direction") != args.direction:
        return False
    return True


def frame_matches_extended(
    frame: Frame,
    *,
    args: argparse.Namespace,
    start_ts: float | None,
    end_ts: float | None,
) -> bool:
    if args.frame_order is not None and frame.frame_order != args.frame_order:
        return False
    if args.context is not None and frame.context != args.context:
        return False
    if args.id is not None and frame.id != args.id:
        return False
    if args.direction and frame.direction != args.direction:
        return False
    if args.conn_index is not None and frame.conn_index != args.conn_index:
        return False
    if start_ts is not None and (frame.frame_ts is None or frame.frame_ts < start_ts):
        return False
    if end_ts is not None and (frame.frame_ts is None or frame.frame_ts > end_ts):
        return False
    if args.selected_account_kind is not None:
        env = selected_account_envelope(frame)
        if env is None or env.kind != args.selected_account_kind:
            return False
    return True


def print_entries(matches: list[Frame], args: argparse.Namespace) -> int:
    entries = [f"0x{frame.id:x}:{frame.payload.hex()}" for frame in matches]
    if args.join:
        print(",".join(entries))
        return 0
    for frame, entry in zip(matches, entries):
        if args.bare:
            print(entry)
        else:
            print(
                f"# frame_order={frame.frame_order} context={frame.context} "
                f"conn={frame.conn_index} clock={frame_clock(frame)} "
                f"id=0x{frame.id:x} direction={frame.direction} "
                f"payload_len={len(frame.payload)}"
            )
            print(f"-bap-push-mode hex -bap-push-hex {entry}")
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", type=Path)
    parser.add_argument("--frame-order", type=parse_int)
    parser.add_argument("--context", type=parse_int)
    parser.add_argument("--id", type=parse_int, default=0x7B)
    parser.add_argument(
        "--direction",
        default="server_to_client",
        help="frame direction filter; pass empty string to disable",
    )
    parser.add_argument("--conn-index", type=parse_int, help="BAP connection index filter")
    parser.add_argument("--start", help="HH:MM:SS[.sss] start clock filter")
    parser.add_argument("--end", help="HH:MM:SS[.sss] end clock filter")
    parser.add_argument(
        "--selected-account-kind",
        type=parse_int,
        help="filter selected-account frames by envelope kind",
    )
    parser.add_argument("--max-count", type=parse_int, help="limit the number of matched frames")
    parser.add_argument(
        "--join",
        action="store_true",
        help="print one comma-separated push entry list suitable for -bap-push-hex",
    )
    parser.add_argument("--all", action="store_true", help="print all matches")
    parser.add_argument(
        "--bare",
        action="store_true",
        help="print only the push entry without a flag/example prefix",
    )
    args = parser.parse_args()

    extended_filters = (
        args.conn_index is not None
        or args.start is not None
        or args.end is not None
        or args.selected_account_kind is not None
        or args.max_count is not None
        or args.join
    )

    if args.frame_order is None and args.context is None and args.start is None and args.end is None:
        parser.error("provide at least --frame-order, --context, --start, or --end")

    if extended_filters:
        frames = load_frames(args.jsonl)
        start_ts = parse_time_hms(args.start, frames) if args.start else None
        end_ts = parse_time_hms(args.end, frames) if args.end else None
        matches = [
            frame
            for frame in frames
            if frame_matches_extended(frame, args=args, start_ts=start_ts, end_ts=end_ts)
        ]
        if args.max_count is not None:
            matches = matches[: args.max_count]
        if not matches:
            print("no matching BAP frame", file=sys.stderr)
            return 1
        if len(matches) > 1 and not args.all and not args.join:
            print(f"{len(matches)} matching BAP frames; use --all, --join, or narrow filters", file=sys.stderr)
            return 1
        return print_entries(matches, args)

    matches: list[tuple[int, dict]] = []
    for line_no, doc in iter_bap_frames(args.jsonl):
        if frame_matches(doc, args):
            matches.append((line_no, doc))
            if args.all:
                continue
    if not matches:
        print("no matching BAP frame", file=sys.stderr)
        return 1
    if len(matches) > 1 and not args.all:
        print(f"{len(matches)} matching BAP frames; use --all or narrow filters", file=sys.stderr)
        return 1

    for line_no, doc in matches:
        payload_hex = doc.get("payload_hex")
        if not isinstance(payload_hex, str):
            print(f"{args.jsonl}:{line_no}: matched frame has no payload_hex", file=sys.stderr)
            return 1
        msg_id = int(doc["id"])
        entry = f"0x{msg_id:x}:{payload_hex}"
        if args.bare:
            print(entry)
        else:
            print(
                f"# frame_order={doc.get('frame_order')} context={doc.get('context')} "
                f"id=0x{msg_id:x} direction={doc.get('direction')} payload_len={len(payload_hex) // 2}"
            )
            print(f"-bap-push-mode hex -bap-push-hex {entry}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
