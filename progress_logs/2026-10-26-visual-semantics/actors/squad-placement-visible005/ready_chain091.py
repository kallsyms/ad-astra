"""Reach the earned world, then apply the existing owned assist and safe floor.

This is a once-only preparation chain. It publishes no actor authority and
retains the original limit receipt for the normal guarded restoration.
"""

import json
from pathlib import Path
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/squad-placement-visible005")
CLIENT = "d1-actors-lair-visible005-client"
ENV = json.loads((ROOT / "runtime-env.json").read_text())
GUEST = ["docker", "exec"]
for key, value in sorted(ENV.items()):
    GUEST += ["-e", key + "=" + value]
GUEST += ["-e", "PYTHONPATH=/run/tools:/run/observers/actors/squad-placement-visible005", CLIENT]

WAIT = r'''
import importlib.util,json,time
from pathlib import Path
from rpcs3ctl import PineClient
from rpcs3_assist_probe import player_snapshot,process_identity
from rpcs3_vitals import snapshot as cache_snapshot
p=Path('/run/observers/actors/ai-objective-reference003/object-timer-reader010.py')
s=importlib.util.spec_from_file_location('living091',p)
m=importlib.util.module_from_spec(s);s.loader.exec_module(m)
m.CHARACTER=0x2000000021f35ec8
c=PineClient(28012);deadline=time.monotonic()+150
last=None
while time.monotonic()<deadline:
 try:
  root=c.read('read32',0x01abc8ac)
  if not 0x10000<=root<0x70000000-0x94 or c.read('read32',root+0x90)!=152:
   time.sleep(.2);continue
  actor,owner=player_snapshot(c)
  living=m.living(c,owner,player_snapshot=player_snapshot,cache_snapshot=cache_snapshot)
  result=dict(time=time.time(),process=list(process_identity()),guardian=owner,living=living)
  Path('/run/evidence/ready091.json').write_text(json.dumps(result,indent=2)+'\n')
  print(json.dumps(dict(ready=True,process=result['process'],guardian=owner)),flush=True)
  break
 except Exception as error:
  last=str(error);time.sleep(.2)
else:raise RuntimeError('earned Current152/living readiness expired: '+str(last))
'''


def main():
    marker = ROOT / "evidence/ready-chain091.json"
    with marker.open("x") as output:
        json.dump(dict(started_unix=time.time(), status="started"), output)
    subprocess.run(GUEST + ["python3", "-c", WAIT], check=True, timeout=160)
    # No retry after this mutating CLI starts. Its exact receipt is needed for
    # teardown; an ambiguous outcome stops the chain for diagnosis.
    subprocess.run(GUEST + ["python3", "/run/tools/rpcs3_vitality_assist.py",
                           "--scale", "100", "--output", "/run/evidence/vitality-scale091.json"],
                   check=True, timeout=15)
    subprocess.run(["python3", str(ROOT / "route-tools/replay_owned032.py"), "replay",
                    str(ROOT / "route-tools/observation006.json"), "--host", "local",
                    "--container", CLIENT, "--trace", str(ROOT / "evidence/server/traces/decrypted_bap.jsonl"),
                    "--output-dir", str(ROOT / "evidence/client/observation091")], check=True, timeout=45)
    marker.write_text(json.dumps(dict(finished_unix=time.time(), status="safe_floor_reached"), indent=2) + "\n")


if __name__ == "__main__":
    main()
