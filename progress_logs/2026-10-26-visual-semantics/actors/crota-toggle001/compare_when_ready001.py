#!/usr/bin/env python3
"""Fresh source read and read-only readiness, then the unchanged 100s caller."""
import argparse
import json
from pathlib import Path
import subprocess
import time


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--proof", type=Path, required=True)
    parser.add_argument("--run-id", required=True)
    args = parser.parse_args()
    if not 1 <= len(args.run_id) <= 32 or not args.run_id.replace("-", "").isalnum():
        raise ValueError("simple unique run ID required")
    proof = json.loads(args.proof.read_text())
    environment = json.loads((args.root / "runtime-environment001.json").read_text())
    output = args.root / "evidence" / ("readiness-" + args.run_id)
    output.mkdir(exist_ok=False)

    def guest(argv, label, bound):
        command = ["docker", "exec"]
        for key, value in sorted(environment.items()):
            command += ["-e", key + "=" + value]
        command += [proof["client_container"], *argv]
        started = time.time()
        result = subprocess.run(command, capture_output=True, text=True, timeout=bound)
        (output / (label + ".command.json")).write_text(json.dumps(dict(
            argv=command, started=started, finished=time.time(), returncode=result.returncode,
            stdout=result.stdout, stderr=result.stderr), indent=2) + "\n")
        result.check_returncode()

    native_args = ["--pid", str(proof["pid"]), "--start-ticks", str(proof["start_ticks"]),
                   "--guardian", str(proof["guardian"])]
    guest(["python3", "/run/local-tools/read_crota_toggle002.py", *native_args, "--seconds", "0",
           "--output", "/run/evidence/" + output.name + "/native-before.jsonl"], "source-before", 8)
    native = json.loads((output / "native-before.jsonl").read_text().splitlines()[-1])
    guest(["python3", "/run/local-tools/wait_firing_readiness001.py", *native_args,
           "--target-owner", str(native["pools"]["target"]["owner"]), "--seconds", "90",
           "--output", "/run/evidence/" + output.name + "/readiness.jsonl"], "readiness", 95)
    # No writer baseline has been captured and no field request has been issued.
    # Start the 100s comparison immediately; it requalifies source/lifetime and
    # creates its own fresh baseline. Its A must independently reproduce zero.
    result = subprocess.run(["python3", str(args.root / "local-tools/run_toggle014.py"),
                             "--root", str(args.root), "--container", proof["client_container"],
                             "--proof", str(args.proof), "--stage", "compare",
                             "--qualification", str(args.root / "evidence/approved-sensitive008/qualification.json"),
                             "--run-id", args.run_id], timeout=125)
    raise SystemExit(result.returncode)


if __name__ == "__main__":
    main()
