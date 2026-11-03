#!/usr/bin/env python3
"""One bounded command under the sole XP233 controller lock and full recipe."""

import argparse
import fcntl
import json
from pathlib import Path
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/combat-xp1417")
EVIDENCE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/combat-xp1417/evidence")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--leg", choices=("A", "B"), required=True)
    parser.add_argument("--label", required=True)
    parser.add_argument("--timeout", type=float, default=30)
    parser.add_argument("arguments", nargs=argparse.REMAINDER)
    args = parser.parse_args()
    argv = args.arguments[1:] if args.arguments[:1] == ["--"] else args.arguments
    if not args.label.replace("-", "").isalnum() or not argv or not 0 < args.timeout <= 240:
        parser.error("unique simple label and bounded command required")
    output = EVIDENCE / args.leg / "setup" / (args.label + ".json")
    if output.exists():
        raise FileExistsError(output)
    env = json.loads((ROOT / "runtime-environment1420.private.json").read_text())
    command = ["docker", "exec"]
    for key, value in env.items():
        command += ["-e", key + "=" + value]
    command += [f"d1-presentation-xp1417-{args.leg}-client", "bash", "-c",
                'ulimit -s 65536; exec "$@"', "owned-xp1417", *argv]
    with (ROOT / "controller.lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        started = time.time()
        result = subprocess.run(command, capture_output=True, text=True, timeout=args.timeout)
        output.write_text(json.dumps({"guest_argv": argv, "environment_keys": sorted(env),
                                      "started_unix": started, "finished_unix": time.time(),
                                      "returncode": result.returncode,
                                      "stdout": result.stdout, "stderr": result.stderr}, indent=2) + "\n")
    print(json.dumps({"leg": args.leg, "label": args.label, "returncode": result.returncode,
                      "output": str(output)}))
    return result.returncode


if __name__ == "__main__":
    raise SystemExit(main())
