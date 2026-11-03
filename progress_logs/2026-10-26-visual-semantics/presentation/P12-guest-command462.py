#!/usr/bin/env python3
"""Run one explicit command in this trial's owned guest and retain its output."""
import argparse
import json
from pathlib import Path
import subprocess
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/p12-shield459")
CLIENT = "d1-p12shield459-client"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--label", required=True)
    parser.add_argument("--timeout", type=float, default=30)
    parser.add_argument("arguments", nargs=argparse.REMAINDER)
    args = parser.parse_args()
    if not args.label.replace("-", "").isalnum() or not 0 < args.timeout <= 600:
        raise ValueError("one bounded command and simple output label required")
    arguments = args.arguments[1:] if args.arguments[:1] == ["--"] else args.arguments
    if not arguments:
        raise ValueError("explicit guest argv required")
    env = json.loads((ROOT / "runtime-environment460.json").read_text())
    argv = ["docker", "exec"]
    for key, value in sorted(env.items()):
        argv += ["-e", key + "=" + value]
    argv += [CLIENT, "bash", "-c", 'ulimit -s 65536; exec "$@"', "owned-p12shield459", *arguments]
    output = ROOT / "evidence/setup" / (args.label + ".command.json")
    if output.exists():
        raise FileExistsError(output)
    started = time.time()
    result = subprocess.run(argv, capture_output=True, text=True, timeout=args.timeout)
    output.write_text(json.dumps(dict(argv=argv, started_unix=started, finished_unix=time.time(),
                                     returncode=result.returncode, stdout=result.stdout, stderr=result.stderr), indent=2) + "\n")
    print(json.dumps(dict(label=args.label, returncode=result.returncode, output=str(output))))
    raise SystemExit(result.returncode)


if __name__ == "__main__":
    main()
