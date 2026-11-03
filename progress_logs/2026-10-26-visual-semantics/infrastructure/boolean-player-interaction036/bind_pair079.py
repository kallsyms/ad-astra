"""Prearm the reviewed074 binding from this pair's current full native C03s."""
import argparse
import json
from pathlib import Path
import re
import shlex
import subprocess

from c03_identity078 import capture, decode_capture

ROOT = "/home/nickgregory/d1-visual-semantics-20261026/infrastructure/boolean-interaction079"
CID = "c883c370683e494bf92e3761bac2e7a10a046d985de153bacd254e03af1ca4f1"
TRACE = ROOT + "/evidence/server/traces-normal079/decrypted_bap.jsonl"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--expected-pid", type=int, required=True)
    parser.add_argument("--elf", type=Path, default=Path(".d1/ps3-capture/EBOOT.1.24.ca.elf"))
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    identity_path = args.output.with_suffix(".c03.json")
    refusal_path = args.output.with_suffix(".refusal.json")
    if (any(path.exists() for path in (args.output, identity_path, refusal_path))
            or not re.fullmatch(r"[A-Za-z0-9_.-]+\.json", args.output.name)):
        parser.error("new, filename-safe binding and companion paths are required")
    identities = decode_capture(capture("a3950x", Path(TRACE)), args.elf)
    identities["input_path"] = "a3950x:" + TRACE
    identity_path.write_text(json.dumps(identities, indent=2) + "\n")
    hardware = identities["hardware"]
    remote_output = "/run/evidence/" + args.output.name
    command = ["flock", "-n", ROOT + "/control-observer.lock", "docker", "exec", CID,
               "env", "XDG_RUNTIME_DIR=/tmp/runtime-root", "python3",
               "/run/reader/bind_reader074.py", "--expected-pid", str(args.expected_pid),
               "--target-hardware-sha256", hardware["2000000021f35ec8"],
               "--observer-hardware-sha256", hardware["2000000031f35ec8"],
               "--output", remote_output]
    result = subprocess.run(["ssh", "a3950x", shlex.join(command)],
                            capture_output=True, text=True, timeout=45)
    if result.returncode:
        refusal_path.write_text(json.dumps(dict(exit=result.returncode, stdout=result.stdout,
                                                stderr=result.stderr), indent=2) + "\n")
        raise SystemExit(result.returncode)
    raw = subprocess.check_output(["ssh", "a3950x", "cat",
                                   ROOT + "/evidence/observer/" + args.output.name])
    binding = json.loads(raw)
    if binding["writes"] != 0 or binding["process"][0] != args.expected_pid:
        raise RuntimeError("fresh read-only observer lifetime required")
    args.output.write_bytes(raw)
    print(json.dumps(dict(binding=str(args.output), current=binding["current_index"],
                          process=binding["process"], writes=0)))


if __name__ == "__main__":
    main()
