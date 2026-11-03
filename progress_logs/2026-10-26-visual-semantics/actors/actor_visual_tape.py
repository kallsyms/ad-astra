#!/usr/bin/env python3
"""Read-only coupled native/image samples in the owned actor trial."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import time

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
PREFIX = ["docker", "exec", "-e", "DISPLAY=:99", "-e",
          "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", "-e",
          "XDG_CONFIG_HOME=/run/client", "d1-visual-semantics-actors-20261026-client", "python3"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--guardian", required=True)
    parser.add_argument("--expected-owner")
    parser.add_argument("--output-dir", required=True, type=Path)
    parser.add_argument("--samples", type=int, default=8)
    args = parser.parse_args()
    if not 1 <= args.samples <= 8:
        parser.error("one through eight samples required")
    args.output_dir.mkdir(parents=True, exist_ok=False)
    guest = "/run/evidence/" + str(args.output_dir.relative_to(ROOT))
    samples = []

    def read(name):
        command = PREFIX + ["/run/evidence/tools/read_refinery_shank.py", "--pid", str(args.pid),
            "--guardian", args.guardian, "--output", guest + "/" + name]
        if args.expected_owner:
            command += ["--expected-owner", args.expected_owner]
        subprocess.run(command, check=True, stdout=subprocess.DEVNULL)
        return json.loads((args.output_dir / name).read_text())

    try:
        for index in range(args.samples):
            before = read(f"{index:02d}-before.json")
            start = time.time()
            subprocess.run(PREFIX + ["/run/tools/rpcs3ctl.py", "screenshot",
                guest + f"/{index:02d}.png", "--full-screen"], check=True, stdout=subprocess.DEVNULL)
            finish = time.time()
            after = read(f"{index:02d}-after.json")
            image = args.output_dir / f"{index:02d}.png"
            samples.append({"index": index, "before": before, "after": after,
                "screenshot": str(image.relative_to(ROOT)), "screenshot_started": start,
                "screenshot_finished": finish, "screenshot_sha256": hashlib.sha256(image.read_bytes()).hexdigest()})
            time.sleep(.25)
    finally:
        with (args.output_dir / "samples.json").open("x") as stream:
            json.dump(samples, stream, indent=2)
    print(json.dumps({"output": str(args.output_dir), "samples": len(samples),
        "bindings": [sample["after"]["native"].get("entity_owner") for sample in samples]}))


if __name__ == "__main__":
    main()
