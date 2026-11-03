#!/usr/bin/env python3
"""One bounded living restriction contrast through the reviewed private action."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
CLIENT = "d1-visual-semantics-actors-20261026-client"
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--pid", required=True)
parser.add_argument("--guardian", required=True)
parser.add_argument("--session", required=True)
args = parser.parse_args()
output = ROOT / "probe/b9-restriction-hud002"
output.mkdir(exist_ok=False)
common = {"scope": "activity", "domain": "hard_wipe", "expected_session_id": args.session,
          "catalog": "devils-lair", "registry": 0x4786C0E0, "family": 34,
          "sensor_name": "hard_wipe_globals"}


def request(action, label, baseline=None, parameters=None):
    item = dict(common, action=action, case_id="B9R2-" + label)
    if baseline:
        item["baseline_id"] = baseline
    if parameters is not None:
        item["parameters"] = parameters
    target = output / (item["case_id"] + ".json")
    with target.open("x") as stream:
        result = subprocess.run([sys.executable, str(ROOT / "tools/probe_request.py")],
            input=json.dumps(item), text=True, stdout=stream, stderr=subprocess.PIPE, timeout=28)
    if result.returncode:
        raise RuntimeError("Request uncertain/refused: inspect exact receipt and original wire before any further mutation. " + result.stderr)
    receipt = json.loads(target.read_text())
    if receipt["status"] not in ("written", "observed"):
        raise RuntimeError("request has no successful terminal receipt")
    context = receipt["result"]
    if context["session_id"] != args.session or context["current"]["Index"] != 152:
        raise RuntimeError("owned admission/Current changed")
    return context


def tape(phase, restricted, frames=4):
    command = ["docker", "exec", "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log",
        "-e", "XDG_CONFIG_HOME=/run/client", CLIENT, "python3",
        "/run/evidence/tools/tape_restriction_hud.py", "--pid", args.pid, "--guardian", args.guardian,
        "--phase", phase, "--restricted", str(int(restricted)), "--frames", str(frames)]
    with (output / (phase + ".stdout")).open("x") as stream:
        result = subprocess.run(command, stdout=stream, stderr=subprocess.STDOUT, timeout=20)
    if result.returncode:
        raise RuntimeError("Native/UI phase failed; inspect state before restoring; do not retry a mutation")


initial = request("inspect", "AUTHORITY-BEFORE-001")
states = initial["states"]
original = states["4786c0e0:34:1"]
lifetime = states["4786c0e0:16:3"]
if original["RespawnRestricted"] is not True or lifetime["Phase"] != 3 or lifetime["MapBubble"] != 19:
    raise RuntimeError("ordinary restricted Playing/map19 fixture is not qualified")
lifetime_bytes = json.dumps(lifetime, separators=(",", ":"), ensure_ascii=False).encode()
lifetime_hash = hashlib.sha256(lifetime_bytes).hexdigest()
# This first read-only phase must pass before any desired-value request.
tape("S-policy-true", True, 2)
current = copy.deepcopy(original)
for phase, desired in (("A-false", False), ("B-true", True), ("C-false", False), ("D-policy-restored", True)):
    baseline = "B9R2-" + phase
    captured = request("capture", phase + "-CAPTURE-001", baseline)
    if captured["baseline"] != current:
        raise RuntimeError("F34 changed outside the held Boolean; no request sent")
    clearing = phase == "D-policy-restored"
    parameters = {"expected_restricted": current["RespawnRestricted"], "desired_restricted": desired,
        "expected_lifetime_sha256": lifetime_hash, "hold_milliseconds": 0 if clearing else 30000}
    result = request("clear_restriction" if clearing else "set_restriction", phase + "-WRITE-001", baseline, parameters)
    wanted = copy.deepcopy(current)
    wanted["RespawnRestricted"] = desired
    if result["before"] != current or result["committed"] != wanted or result["lifetime_after"] != lifetime:
        raise RuntimeError("actual commit/lifetime differs; inspect original state before any next request")
    current = wanted
    tape(phase, desired, 2 if clearing else 4)
final = request("inspect", "AUTHORITY-AFTER-001")
if final["states"]["4786c0e0:34:1"] != original or final["states"]["4786c0e0:16:3"] != lifetime:
    raise RuntimeError("ordinary policy/lifetime was not restored")
with (output / "completed.json").open("x") as stream:
    json.dump({"session": args.session, "pid": args.pid, "guardian": args.guardian,
               "current": 152, "lifetime_sha256": lifetime_hash, "original_policy_restored": True,
               "scope": "living restriction/HUD contrast; no death extension or visual acceptance from cache alone"}, stream, indent=2)
    stream.write("\n")
print(json.dumps({"output": str(output), "ordinary_policy_restored": True}))
