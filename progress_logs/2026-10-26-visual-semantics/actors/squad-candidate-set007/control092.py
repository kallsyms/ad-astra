"""Journal standard rpcs3ctl actions for only the owned254 client."""

import json
from pathlib import Path
import subprocess
import sys
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/squad-candidate-visible009")
CLIENT = "d1-actors-crota-candidate009-client"
arguments = sys.argv[1:]
if not arguments or arguments[0] not in ("start", "stop", "status", "screenshot", "pad", "flow", "script", "discover", "memory", "network"):
    raise RuntimeError("standard owned RPCS3 action required")
prefix = ["docker", "exec"]
for name, value in json.loads((ROOT / "runtime-env.json").read_text()).items():
    prefix.extend(["-e", name + "=" + value])
prefix.extend([CLIENT, "bash", "-c", 'ulimit -s 65536 || exit; exec python3 /run/tools/rpcs3ctl.py "$@"', "rpcs3ctl"])
out = ROOT / "evidence/client"
record = dict(start_unix=time.time(), arguments=arguments)
with (out / "controller-actions.jsonl").open("a") as journal:
    journal.write(json.dumps(record) + "\n")
result = subprocess.run(prefix + arguments, text=True, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
record.update(end_unix=time.time(), exit_code=result.returncode, stdout=result.stdout, stderr=result.stderr)
path = out / ("control-" + str(time.time_ns()) + ".json")
path.write_text(json.dumps(record, indent=2) + "\n")
print(json.dumps(dict(exit_code=result.returncode, output=str(path), stdout=result.stdout[-1200:], stderr=result.stderr[-500:])))
raise SystemExit(result.returncode)
