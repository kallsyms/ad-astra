#!/usr/bin/env python3
"""Extract a captured BAP frame payload as a d1-server -bap-push-hex entry."""

from __future__ import annotations

import argparse
import json
from pathlib import Path
import sys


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
    parser.add_argument("--all", action="store_true", help="print all matches")
    parser.add_argument(
        "--bare",
        action="store_true",
        help="print only the push entry without a flag/example prefix",
    )
    args = parser.parse_args()

    if args.frame_order is None and args.context is None:
        parser.error("provide at least --frame-order or --context")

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
