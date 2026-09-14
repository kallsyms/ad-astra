#!/usr/bin/env python3
"""Stage two running RPCS3 clients and launch overlapping native strike searches.

This records menu checkpoints and both views during admission. World insertion
and mutual visibility require inspecting the resulting screenshots; timing or
an accepted socket alone is not a successful multiplayer trial.
"""
import argparse
from concurrent.futures import ThreadPoolExecutor
import json
from pathlib import Path
import subprocess
import sys
import time

from rpcs3_visual_drive import Remote


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--host", default="a7950x")
    parser.add_argument("--containers", nargs=2, required=True)
    parser.add_argument("--control", default="/run/tools/rpcs3ctl.py")
    parser.add_argument("--display", default=":99")
    parser.add_argument("--from-screen", choices=["title", "character", "orbit"], default="title")
    parser.add_argument("--output-dir", type=Path, required=True)
    args = parser.parse_args()
    root = args.output_dir.resolve()
    root.mkdir(parents=True, exist_ok=False)
    scripts = Path(__file__).resolve().parent

    def stage(n):
        container = args.containers[n]
        with (root / f"client{n + 1}-menus.log").open("w") as log:
            subprocess.run([
                sys.executable, str(scripts / "rpcs3_tower_setup.py"),
                "--host", args.host, "--container", container,
                "--control", args.control, "--display", args.display,
                "--from-screen", args.from_screen, "--trace", str(root / "live.jsonl"),
                "--output-dir", str(root / f"client{n + 1}-orbit"), "--stop-at-orbit",
            ], stdout=log, stderr=subprocess.STDOUT, check=True)
            subprocess.run([
                sys.executable, str(scripts / "rpcs3_strike_setup.py"),
                "--host", args.host, "--container", container,
                "--control", args.control, "--display", args.display,
                "--output-dir", str(root / f"client{n + 1}-confirmation"),
                "--stop-before-launch",
            ], stdout=log, stderr=subprocess.STDOUT, check=True)

    with ThreadPoolExecutor(2) as pool:
        list(pool.map(stage, range(2)))
    print("Both clients staged at strike confirmation", flush=True)

    def launch(n):
        remote = Remote(args.host, args.containers[n], args.control, args.display)
        events = []
        remote.ctl("pad", "stick", "left", "--x", 1, "--y", 0.45, "--duration", 0.9)
        events.append({"time": time.time(), "input": "left stick", "x": 1, "y": 0.45, "duration": 0.9})
        remote.ctl("pad", "press", "cross", "--duration", 0.3)
        events.append({"time": time.time(), "input": "cross", "duration": 0.3})
        start = time.monotonic()
        try:
            for delay, name in [(35, "search"), (110, "handoff"), (150, "world"), (210, "stability")]:
                time.sleep(max(0, start + delay - time.monotonic()))
                filename = f"client{n + 1}-{name}.png"
                remote.shot(root / filename)
                events.append({"time": time.time(), "screenshot": filename})
                print(json.dumps({"client": n + 1, "checkpoint": name}), flush=True)
        finally:
            (root / f"client{n + 1}-events.json").write_text(json.dumps(events, indent=2) + "\n")

    with ThreadPoolExecutor(2) as pool:
        list(pool.map(launch, range(2)))


if __name__ == "__main__":
    main()
