#!/usr/bin/env python3
"""Review proposed cross-sample allocation identity on the rejected002 originals."""
import copy
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
sys.path[:0] = [str(HERE), str(HERE.parents[2] / "tools")]
from run_saber_ghost_restart import held


def proposal(sample):
    value = held(sample)
    # The per-sample resolver still rechecks the actual component address.
    # Only the cross-sample tuple follows its independently stable allocation.
    for name in ("binding", "hatch_binding"):
        value[name] = {k: value[name][k] for k in ("reference", "marker_address", "resource_handle", "header")}
    return value


raw = json.loads(Path(sys.argv[1]).read_text())
before, after = raw["before"], raw["after"]
assert before["binding"]["component"] != after["binding"]["component"]
assert before["hatch"]["binding"]["component"] != after["hatch"]["binding"]["component"]
assert held(before) == held(after)
assert proposal(before) == proposal(after)
refused = []
for name, edit in [
    ("scanner marker", lambda s: s["binding"]["reference"].__setitem__(0, s["binding"]["reference"][0] ^ 1)),
    ("scanner reference handle", lambda s: s["binding"]["reference"].__setitem__(1, s["binding"]["reference"][1] ^ 1)),
    ("scanner full handle", lambda s: s["binding"].__setitem__("resource_handle", s["binding"]["resource_handle"] ^ 1)),
    ("scanner class", lambda s: s["binding"]["header"].__setitem__(0, 0)),
    ("scanner marker address", lambda s: s["binding"].__setitem__("marker_address", s["binding"]["marker_address"] + 4)),
    ("hatch full handle", lambda s: s["hatch"]["binding"].__setitem__("resource_handle", 0)),
    ("hatch owner", lambda s: s["hatch"]["physical"].__setitem__("owner", 0)),
    ("scanner owner", lambda s: s["physical"].__setitem__("owner", 0)),
    ("configured duration", lambda s: s["physical"].__setitem__("duration", 4)),
    ("logical resource", lambda s: s["entry"].__setitem__("resource_address", 0)),
    ("logical sensor", lambda s: s["entry"].__setitem__("sensor_address", 0)),
    ("process lifetime", lambda s: s.__setitem__("process", [0, 0])),
    ("player owner", lambda s: s.__setitem__("guardian", 0)),
    ("hatch motion", lambda s: s["hatch"]["physical"].__setitem__("motion_target", 1)),
    ("hatch applied revision", lambda s: s["hatch"].__setitem__("motion_applied_revision", 1)),
]:
    value = copy.deepcopy(after)
    edit(value)
    assert proposal(before) != proposal(value), name
    refused.append(name)
result = dict(status="actual updated held() passes the original002 relocation and15 negatives",
              input=str(Path(sys.argv[1])), actual002_updated_guard_accepts=True,
              actual002_proposed_tuple_equal=True, changed_identity_negatives=refused,
              relocation={name: [before[name]["component"], after[name]["component"]]
                          for name in ("binding",)},
              limits="Fresh same-sample resolver/class/handle/owner checks remain required. No allocator cause or semantic result is established.")
(HERE / "ghost-link-restart003-relocation-applied.json").write_text(json.dumps(result, indent=2) + "\n")
print(json.dumps(dict(passed=True, negatives=len(refused), serving_changes=0)))
