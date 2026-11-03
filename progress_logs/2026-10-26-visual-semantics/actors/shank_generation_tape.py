#!/usr/bin/env python3
"""Couple original native images to read-only eight-controller brackets."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import time

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
EXEC = ["docker", "exec", "-e", "DISPLAY=:99", "-e",
        "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", "-e", "XDG_CONFIG_HOME=/run/client",
        "d1-visual-semantics-actors-20261026-client", "python3"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True)
    parser.add_argument("--guardian", required=True)
    parser.add_argument("--output-dir", required=True, type=Path)
    parser.add_argument("--samples", type=int, default=4)
    args = parser.parse_args()
    if not 1 <= args.samples <= 4:
        parser.error("one to four coupled samples required")
    args.output_dir.mkdir(exist_ok=False)
    guest = "/run/evidence/" + str(args.output_dir.relative_to(ROOT))

    def read(name):
        subprocess.run(EXEC + ["/run/evidence/tools/read_shank_generations.py", "--pid", args.pid,
            "--guardian", args.guardian, "--output", guest + "/" + name],
            stdout=subprocess.DEVNULL, check=True, timeout=12)
        return json.loads((args.output_dir / name).read_text())

    samples = []
    try:
        for index in range(args.samples):
            before = read(f"{index:02d}-before.json")
            start = time.time()
            subprocess.run(EXEC + ["/run/tools/rpcs3ctl.py", "screenshot",
                guest + f"/{index:02d}.png", "--full-screen"], check=True, stdout=subprocess.DEVNULL, timeout=10)
            finish = time.time()
            after = read(f"{index:02d}-after.json")
            path = args.output_dir / f"{index:02d}.png"
            samples.append({"index": index, "before": before, "after": after,
                "screenshot": str(path.relative_to(ROOT)), "screenshot_started": start,
                "screenshot_finished": finish, "screenshot_sha256": hashlib.sha256(path.read_bytes()).hexdigest()})
    finally:
        with (args.output_dir / "samples.json").open("x") as stream:
            json.dump(samples, stream, indent=2)
            stream.write("\n")
    print(json.dumps({"samples": len(samples), "output": str(args.output_dir)}))


if __name__ == "__main__":
    main()
