#!/usr/bin/env python3
"""One explicit source-bound object publication through the existing typed probe."""
import argparse
import copy
import json
from pathlib import Path
import subprocess
import sys

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("phase", choices=("control", "opposite", "restore"))
args = parser.parse_args()
expected = {"control": (1, 1, 1), "opposite": (2, 1, 0), "restore": (3, 0, 1)}[args.phase]
common = {"scope": "activity", "domain": "object", "expected_session_id": "activity-213e1927-d708-442b-98d5-4b4db14be6e6",
          "catalog": "crotas-end", "registry": 0xF8B8A075, "family": 4,
          "sensor_name": "barriers.o_side_barrier", "baseline_id": "F4-SIDE-" + args.phase}

def request(action):
    case = "F4-SIDE-" + args.phase.upper() + "-" + action.upper() + "-001"
    item = dict(common, action=action, case_id=case)
    if action == "publish":
        item.update(field="/arguments/0/fields", value=fields)
    target = ROOT / "probe/f4-council-shield001" / (case + ".json")
    with target.open("x") as output:
        result = subprocess.run([sys.executable, str(ROOT / "tools/probe_request.py")],
            input=json.dumps(item), text=True, stdout=output, stderr=subprocess.PIPE, timeout=28)
    if result.returncode:
        raise RuntimeError("Request refused or uncertain; inspect preserved receipt before any further action: " + result.stderr)
    receipt = json.loads(target.read_text())
    if receipt["status"] not in ("observed", "written"):
        raise RuntimeError("no successful terminal receipt")
    context = receipt["result"]
    if context["current"]["Index"] != 32 or context["epoch"] != 0 or context["occurrence"] != 1:
        raise RuntimeError("wrong admission or Current")
    return context

captured = request("capture")
baseline = captured["baseline"]
fields = copy.deepcopy(baseline["arguments"][0]["fields"])
if (baseline.get("generation") != 1 or baseline.get("enabled") is not True
        or len(baseline["arguments"]) != 1 or set(fields) != {"field" + str(i) for i in range(9)}
        or [fields["field" + str(i)] for i in (0, 1, 2, 3, 4, 5, 7)] != [1, 0, 1, 0, 0, 0, 0]
        or fields["field6"] != expected[0] or fields["field8"] != expected[1]):
    raise RuntimeError("source-bound baseline differs; no publication sent")
fields["field6"] += 1
fields["field8"] = expected[2]
wanted = copy.deepcopy(baseline)
wanted["arguments"][0]["fields"] = fields
written = request("publish")
if written["before"] != baseline or written["committed"] != wanted:
    raise RuntimeError("actual committed state differs; retain wire and inspect before any next request")
print(json.dumps({"phase": args.phase, "before": baseline, "committed": wanted,
                  "sensor_sequence_after": written["sensor_sequence_after"]}))
