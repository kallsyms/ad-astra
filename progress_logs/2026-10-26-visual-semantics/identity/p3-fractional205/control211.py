"""Run the standard RPCS3 tool in one exact owned cold-phase container."""
import argparse
import json
from pathlib import Path
import re
import subprocess
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity/p3-fractional205")


def owned(phase, role):
    package = json.loads((ROOT / "runtime-package210.json").read_text())
    matches = [c for c in package["containers"] if c["phase"] == phase and c["role"] == role]
    assert len(matches) == 1
    saved = matches[0]
    actual = json.loads(subprocess.check_output(["docker", "inspect", saved["id"]]))[0]
    assert actual["Id"] == saved["id"] and actual["Image"] == saved["image"]
    labels = actual["Config"]["Labels"]
    assert labels["d1.visual.owner"] == "identity-p3-fractional205"
    assert labels["d1.visual.root"] == str(ROOT) and labels["d1.visual.phase"] == phase
    return saved, actual


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("phase", choices=("A", "B", "A2"))
    parser.add_argument("label")
    parser.add_argument("--timeout", type=float, default=35)
    parser.add_argument("argv", nargs=argparse.REMAINDER)
    args = parser.parse_args()
    assert re.fullmatch(r"[a-zA-Z0-9-]{1,48}", args.label) and 0 < args.timeout <= 60
    argv = args.argv[1:] if args.argv[:1] == ["--"] else args.argv
    assert argv
    saved, actual = owned(args.phase, "client")
    assert actual["State"]["Running"]
    path = ROOT / args.phase / "evidence/setup" / (args.label + ".json")
    assert not path.exists()
    command = ["docker", "exec", "-e", "PYTHONPATH=/run/tools", saved["id"],
               "bash", "-c", 'ulimit -s 65536 && exec "$@"', "owned-p3-fractional205", *argv]
    result = {"argv": command, "started_unix": time.time()}
    try:
        process = subprocess.run(command, capture_output=True, text=True, timeout=args.timeout)
        result.update(returncode=process.returncode, stdout=process.stdout, stderr=process.stderr)
    except subprocess.TimeoutExpired as error:
        result.update(returncode=None, timed_out=True,
                      outcome="guest command may still be active; inspect state, never blindly resend")
        result["stdout"] = (error.stdout or b"").decode(errors="replace") if isinstance(error.stdout, bytes) else error.stdout
        result["stderr"] = (error.stderr or b"").decode(errors="replace") if isinstance(error.stderr, bytes) else error.stderr
    result["finished_unix"] = time.time()
    path.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"phase": args.phase, "label": args.label, "returncode": result["returncode"], "path": str(path)}))
    return 0 if result["returncode"] == 0 else 1


if __name__ == "__main__":
    raise SystemExit(main())
