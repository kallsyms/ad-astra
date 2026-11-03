"""Hold the existing per-client controller lease while using canonical tools."""
import argparse
from pathlib import Path
import shlex
import subprocess
import sys
import time

ROOT = "/home/nickgregory/d1-visual-semantics-20261026/infrastructure/boolean-interaction079"
CIDS = {
    "subject": "bb498352583e77d9c9d25fa0e3dce9421b5ee36d88d3b828bb55e33754280519",
    "observer": "c883c370683e494bf92e3761bac2e7a10a046d985de153bacd254e03af1ca4f1",
}

parser = argparse.ArgumentParser()
parser.add_argument("role", choices=CIDS)
parser.add_argument("mode", choices=("route", "drive"))
parser.add_argument("--output", type=Path, required=True)
parser.add_argument("--steering", type=Path)
parser.add_argument("--resume")
parser.add_argument("--start-hop")
parser.add_argument("--route", default="tools/input_examples/routes/dark_within_graphics_check.json")
args = parser.parse_args()
trace = args.output.with_name(args.output.name + "-control.jsonl")
if trace.exists() or args.output.exists():
    raise SystemExit("preserve old evidence")
lock_command = ["flock", "-n", ROOT + "/control-" + args.role + ".lock",
                "python3", "-c", "import sys; print('LOCKED',flush=True); sys.stdin.read()"]
lease = subprocess.Popen(["ssh", "a3950x", shlex.join(lock_command)],
                         stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
tail = None
try:
    if lease.stdout.readline().strip() != "LOCKED":
        raise RuntimeError("existing controller owner holds the lease")
    with trace.open("xb") as output:
        tail = subprocess.Popen(["ssh", "a3950x", "tail", "-c", "+1", "-F",
                                 ROOT + "/evidence/server/" + args.role + "-control079.jsonl"],
                                stdout=output)
        time.sleep(1)
        common = ["--host", "a3950x", "--container", CIDS[args.role],
                  "--control", "/run/ctl_runtime079.py", "--trace", str(trace),
                  "--output-dir", str(args.output)]
        if args.mode == "route":
            command = [sys.executable, "tools/rpcs3_mission_route.py", "replay",
                       args.route, *common]
            if args.start_hop:
                command += ["--start-hop", args.start_hop]
        else:
            if args.steering is None:
                raise RuntimeError("a specific visual task is required")
            command = [sys.executable, "tools/rpcs3_visual_drive.py",
                       "tools/input_examples/routes/dark_within_darkness_party.md", *common,
                       "--model", "gpt-5.6-luna", "--reasoning-effort", "low",
                       "--preview-width", "800", "--max-steps", "24",
                       "--max-seconds", "300", "--decision-timeout", "60",
                       "--selector-hex", "08c295f3cf0b10f4b3a6a406", "--bubble", "64",
                       "--camera-mode", "4", "--objective-survey",
                       "--steering-file", str(args.steering)]
            if args.resume:
                command += ["--resume", args.resume]
        raise SystemExit(subprocess.run(command).returncode)
finally:
    if tail is not None:
        tail.terminate()
        tail.wait(timeout=10)
    lease.stdin.close()
    lease.wait(timeout=10)
