#!/usr/bin/env python3
"""Journal one bounded menu action through the standard RPCS3 YAML flow."""

import argparse
import json
import re
import subprocess
import sys
from pathlib import Path


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("label")
    parser.add_argument("action", choices=("press", "stick"))
    parser.add_argument("--button", choices=("cross", "circle", "triangle", "square", "start", "r1", "l1", "r3", "l3", "down", "up"))
    parser.add_argument("--x", type=float, default=0)
    parser.add_argument("--y", type=float, default=0)
    parser.add_argument("--duration", type=float, default=0.12)
    parser.add_argument("--settle", type=float, default=0.6)
    args = parser.parse_args()
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,100}", args.label) or not 0 < args.duration <= 2:
        parser.error("bounded menu label/duration required")
    if not 0.2 <= args.settle <= 5:
        parser.error("settle must be between 0.2 and 5 seconds")
    if abs(args.x) > 1 or abs(args.y) > 1 or (args.action == "press") != bool(args.button):
        parser.error("press needs one button; stick needs bounded axes")
    output = Path("/run/evidence/client") / args.label
    output.mkdir(parents=True, exist_ok=False)
    spec = {"duration": args.duration, "preconnect": 0.2, "neutral_ttl_ms": 30000}
    if args.action == "press":
        spec["button"] = args.button
    else:
        spec.update(stick="left", x=args.x, y=args.y)
    flow = {"name": args.label, "defaults": {"pad_clear_on_exit": False, "pad_neutral_ttl_ms": 30000},
            "steps": [{args.action: spec}, {"wait": args.settle}]}
    source = output / "input-flow.json"
    source.write_text(json.dumps(flow, indent=2) + "\n")
    # JSON is an exact YAML subset. Input, release/neutral behavior and every
    # step screenshot remain owned by the standard repository flow executor.
    command = [sys.executable, "/run/tools/rpcs3ctl.py", "flow", str(source),
               "--full-screen", "--output-dir", str(output)]
    raise SystemExit(subprocess.run(command, check=False).returncode)


if __name__ == "__main__":
    main()
