#!/usr/bin/env python3
"""Bounded read-only samples of one already-qualified live hatch lifetime."""
import argparse
import json
from pathlib import Path
import time

from read_saber_hatch import HatchReader


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--guardian", type=lambda s: int(s, 0), required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--ready", type=Path, required=True)
    parser.add_argument("--seconds", type=float, default=18)
    args = parser.parse_args()
    if not 0 < args.seconds <= 30:
        parser.error("bounded duration of at most30 seconds required")
    reader = HatchReader(args.pid, args.guardian)
    deadline = time.monotonic() + args.seconds
    with args.output.open("x") as stream:
        first = reader.sample()
        stream.write(json.dumps(first) + "\n")
        stream.flush()
        with args.ready.open("x") as ready:
            json.dump({"started": first["started"], "guardian": args.guardian,
                       "pid": args.pid}, ready)
        while time.monotonic() < deadline:
            try:
                sample = reader.sample()
            except RuntimeError as exc:
                # A logical update can be pending while its S05 is applied.
                # That observation is omitted. Every next read repeats all
                # owner/current/schema/physical/clip guards; other failures stop.
                if str(exc) != "hatch logical update pending":
                    raise
                sample = {"timestamp": time.time(), "suspended": str(exc)}
            stream.write(json.dumps(sample) + "\n")
            stream.flush()
            time.sleep(.05)


if __name__ == "__main__":
    main()
