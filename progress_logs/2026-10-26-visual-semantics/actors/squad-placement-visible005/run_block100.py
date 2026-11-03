"""Run the frozen three-leg block once, then restore assists and close owned runtime."""

import json
from pathlib import Path
import subprocess
import sys
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/squad-placement-visible005")
RAM = Path("/run/user/1000/d1-lair-visible005-254")
CLIENT = "d1-actors-lair-visible005-client"
ENV = json.loads((ROOT / "runtime-env.json").read_text())
GUEST = ["docker", "exec"]
for key, value in sorted(ENV.items()):
    GUEST += ["-e", key + "=" + value]
GUEST += [CLIENT]

START = r'''
import json,os
from pathlib import Path
fields=Path('/proc/self/stat').read_text().rsplit(')',1)[1].split()
Path('/run/evidence/vitality-process100.json').write_text(json.dumps(dict(pid=os.getpid(),start_ticks=int(fields[19])))+'\n')
os.execvp('python3',['python3','/run/tools/rpcs3_vitality_assist.py','--combined-seconds','180','--output','/run/evidence/vitality-refresh100.jsonl'])
'''
STOP = r'''
import json,os,signal
from pathlib import Path
metadata=json.loads(Path('/run/evidence/vitality-process100.json').read_text())
p=Path('/proc')/str(metadata['pid'])
if p.exists():
 fields=(p/'stat').read_text().rsplit(')',1)[1].split()
 command=(p/'cmdline').read_bytes().replace(b'\0',b' ').decode()
 if int(fields[19])!=metadata['start_ticks'] or 'rpcs3_vitality_assist.py --combined-seconds 180 --output /run/evidence/vitality-refresh100.jsonl' not in command:
  raise RuntimeError('owned refresher lifetime/command changed')
 os.kill(metadata['pid'],signal.SIGINT)
Path('/run/evidence/vitality-stop100.json').write_text(json.dumps(dict(metadata=metadata))+'\n')
'''


def main():
    marker = ROOT / "evidence/run100.json"
    with marker.open("x") as output:
        json.dump(dict(status="started", unix=time.time()), output)
    log = (ROOT / "evidence/vitality-refresh100.stdout").open("xb")
    process = subprocess.Popen(GUEST + ["python3", "-c", START], stdout=log, stderr=subprocess.STDOUT)
    record = dict(started_unix=time.time(), refresher_host_pid=process.pid, cleanup=[])
    try:
        record["block_returncode"] = subprocess.run([
            "python3", str(RAM / "observers/actors/squad-placement-visible005/call_visible073.py"),
            "--root", str(ROOT), "--proof", str(ROOT / "evidence/proof096.json"),
            "--view", str(ROOT / "evidence/view100.json"),
            "--tools", "/home/nickgregory/d1-visual-semantics-20261026/environment-tower-state009/tools",
            "--run-id", "actual100"], timeout=160).returncode
    finally:
        commands = [
            ("stop_refresher", GUEST + ["python3", "-c", STOP]),
            ("restore_vitality", GUEST + ["python3", "/run/tools/rpcs3_vitality_assist.py", "--restore",
                                          "/run/evidence/vitality-scale091.json", "--output", "/run/evidence/vitality-restore100.json"]),
            ("pad_clear", ["python3", str(ROOT / "control086.py"), "pad", "clear", "--all"]),
            ("restored_original", ["python3", str(ROOT / "control086.py"), "screenshot", "/run/observations/restored100.png", "--full-screen"]),
            ("native_stop", ["python3", str(ROOT / "control086.py"), "stop"]),
            ("native_status", ["python3", str(ROOT / "control086.py"), "status"]),
            ("container_stop", ["docker", "stop", CLIENT, "d1-actors-lair-visible005-server"]),
        ]
        for label, command in commands:
            try:
                result = subprocess.run(command, text=True, capture_output=True, timeout=30)
                record["cleanup"].append(dict(label=label, returncode=result.returncode,
                                               stdout=result.stdout, stderr=result.stderr))
            except BaseException as error:
                record["cleanup"].append(dict(label=label, error=str(error)))
        try:
            process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            record["refresher_host_wait_error"] = "owned docker-exec process did not exit"
        log.close()
        record["finished_unix"] = time.time()
        marker.write_text(json.dumps(record, indent=2) + "\n")
        print(json.dumps(record, indent=2))
    return record.get("block_returncode", 1)


if __name__ == "__main__":
    raise SystemExit(main())
