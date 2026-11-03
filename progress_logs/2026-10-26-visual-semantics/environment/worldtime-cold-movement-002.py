#!/usr/bin/env python3
"""One bounded ordinary Tower walk/return/jump, preserving native ownership."""
import argparse
import json
import math
from pathlib import Path
import subprocess
import sys
import time
sys.path.insert(0, "/run/tools")
from rpcs3ctl import PineClient
import rpcs3_memory as memory

p = argparse.ArgumentParser()
p.add_argument("--output", type=Path, required=True)
a = p.parse_args()
client = PineClient(28012)
lifetime, actor = memory.relocation_lifetime(client)
rows = []
journal = a.output.with_suffix(".jsonl").open("x")
def emit(row):
    rows.append(row)
    journal.write(json.dumps(row) + "\n")
    journal.flush()
def sample(label):
    _, current = memory.relocation_lifetime(client, expected=lifetime)
    assert current == actor
    row = {"label": label, "unix": time.time(), "pose": memory.actor_snapshot(client, actor)}
    emit(row)
    return row
def action(arguments):
    sample("before-" + arguments[1])
    started = time.time()
    emit({"kind": "planned-input", "action": arguments, "started_unix": started})
    result = subprocess.run([sys.executable, "/run/tools/rpcs3ctl.py", "pad"] + arguments,
                            check=True, capture_output=True, text=True, timeout=5)
    emit({"kind": "completed-input", "action": arguments, "started_unix": started, "finished_unix": time.time(), "stdout": result.stdout})
first = sample("initial")
action(["stick", "left", "--x", "0.6", "--y", "0", "--duration", "0.15"])
time.sleep(.25)
walked = sample("walked")
action(["stick", "left", "--x", "-0.6", "--y", "0", "--duration", "0.15"])
time.sleep(.25)
sample("returned")
action(["press", "cross", "--duration", "0.12"])
for i in range(18):
    time.sleep(.15)
    sample("jump-%02d" % i)
time.sleep(1)
last = sample("settled")
poses = [r["pose"]["position"] for r in rows if "pose" in r]
result = {"lifetime": lifetime, "actor": actor, "walk_distance": math.dist(first["pose"]["position"], walked["pose"]["position"]),
          "observed_jump_height": max(v[2] for v in poses) - last["pose"]["position"][2], "rows": rows,
          "no_guest_memory_writes": True}
with a.output.open("x") as f:
    json.dump(result, f, indent=2)
    f.write("\n")
journal.close()
print(json.dumps({k:v for k,v in result.items() if k != "rows"}))
assert result["walk_distance"] > .01 and result["observed_jump_height"] > .5

