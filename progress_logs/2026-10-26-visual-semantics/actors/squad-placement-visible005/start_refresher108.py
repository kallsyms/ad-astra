"""Start the single existing bounded refresher at the new ready boundary."""

import json
from pathlib import Path
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/squad-placement-view006")
START = r'''
import json,os
from pathlib import Path
fields=Path('/proc/self/stat').read_text().rsplit(')',1)[1].split()
with Path('/run/evidence/vitality-process100.json').open('x') as output:
    json.dump(dict(pid=os.getpid(),start_ticks=int(fields[19])),output)
os.execvp('python3',['python3','/run/tools/rpcs3_vitality_assist.py','--combined-seconds','180','--output','/run/evidence/vitality-refresh100.jsonl'])
'''


def main():
    output = ROOT / "evidence/refresher-ready108.json"
    if output.exists():
        raise RuntimeError("do not repeat the ready-boundary refresher")
    command = ["docker", "exec"]
    for key, value in sorted(json.loads((ROOT / "runtime-env.json").read_text()).items()):
        command += ["-e", key + "=" + value]
    command += ["d1-actors-lair-view006-client", "python3", "-c", START]
    with (ROOT / "evidence/refresher108.stdout").open("xb") as log:
        process = subprocess.Popen(command, stdout=log, stderr=subprocess.STDOUT, start_new_session=True)
    output.write_text(json.dumps(dict(host_pid=process.pid, started_unix=time.time(),
                                      seconds=180, argv=command), indent=2) + "\n")
    print(output.read_text())


if __name__ == "__main__":
    main()
