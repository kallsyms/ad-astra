#!/usr/bin/env python3
"""Ordinary card launch, native readiness, known floor route and prompt image."""
import json
from pathlib import Path
import subprocess
import time

from run_patrol_available import CONTROL, DOCKER, OUT, PLAYER_READ, ROOT


def read_player():
    return json.loads(subprocess.check_output(DOCKER + ["python3", "-c", PLAYER_READ], text=True))


def main():
    process = json.loads((OUT / "process.json").read_text())
    subprocess.run(CONTROL + ["script", "/run/tools/input_examples/activity_card_launch_headless.d1script"], check=True)
    ready_code = """import json
from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity,player_snapshot
from rpcs3_transition_state import verify_peer
c=PineClient(28012)
p=process_identity();verify_peer(28012,p[0])
world=c.read('read32',0x01abc8ac)
current=c.read('read32',world+0x90) if world else None
director=c.read('read32',0x01b27fe8)
index=c.read('read32',director+0x348) if director else None
mode=c.read('read32',director+0x3d8) if director else None
result=dict(process=p,current=current,player_index=index,camera_mode=mode,ready=False)
if current==56 and index==0 and mode==4:
 result['player'],result['guardian']=player_snapshot(c);result['ready']=True
print(json.dumps(result))
"""
    deadline = time.monotonic() + 300
    with (OUT / "native-readiness.jsonl").open("x") as history:
        while time.monotonic() < deadline:
            observed = subprocess.run(DOCKER + ["python3", "-c", ready_code], capture_output=True, text=True)
            sample = dict(time=time.time(), code=observed.returncode, stdout=observed.stdout, stderr=observed.stderr)
            if observed.returncode == 0:
                sample["native"] = json.loads(observed.stdout)
            history.write(json.dumps(sample) + "\n")
            history.flush()
            if observed.returncode:
                raise RuntimeError("native readiness refused; original observation retained")
            native = sample["native"]
            if native["process"] != [process["pid"], process["start_ticks"]]:
                raise RuntimeError("owned process changed")
            if native["ready"]:
                break
            time.sleep(.5)
        else:
            raise RuntimeError("operational startup not ready within 300 seconds")
    print("Native Current56 ready; qualifying ordinary movement and known route", flush=True)
    # Bounded existing player-only refresh protects ordinary setup clearance.
    # It neither changes enemies nor grants progress. Stop it before measurement.
    assist_output = "/run/evidence/probe/patrol-available004/vitality-refresh.jsonl"
    assist_code = ("import os,sys,runpy,json;from pathlib import Path;"
                   "p=os.getpid();s=int(Path('/proc/%d/stat'%p).read_text().rsplit(')',1)[1].split()[19]);"
                   "Path('/run/evidence/probe/patrol-available004/vitality-process.json').write_text(json.dumps(dict(pid=p,start_ticks=s)));"
                   "sys.argv=['/run/tools/rpcs3_vitality_assist.py','--refresh-seconds','240','--output'," + repr(assist_output) + "];"
                   "runpy.run_path(sys.argv[0],run_name='__main__')")
    with (OUT / "vitality-stdout.log").open("x") as output:
        assist = subprocess.Popen(DOCKER + ["python3", "-c", assist_code], stdout=output, stderr=subprocess.STDOUT)
    (OUT / "vitality-launch.json").write_text(json.dumps(dict(host_docker_pid=assist.pid,
        seconds=240, command=DOCKER + ["python3", "-c", assist_code],
        scope="Current player damage-pool refresh only; no limit scaling, enemy writes or mission state."), indent=2) + "\n")
    before = read_player()
    subprocess.run(CONTROL + ["pad", "stick", "left", "--x", "0.4", "--y", "0", "--duration", "0.4"], check=True)
    time.sleep(.8)
    after = read_player()
    (OUT / "ordinary-input.json").write_text(json.dumps(dict(before=before, after=after), indent=2) + "\n")
    if before["guardian"] != after["guardian"] or before["player"]["position"] == after["player"]["position"]:
        raise RuntimeError("ordinary input did not qualify same-owner movement")
    subprocess.run(["python3", str(ROOT / "tools/route_local_docker.py"), "replay",
                    str(ROOT / "tools/cosmodrome_steppes_patrol_terminal.json"),
                    "--host", "a3950x", "--container", "d1-visual-semantics-actors-20261026-client",
                    "--trace", str(ROOT / "server/traces-patrol-available004/decrypted_bap.jsonl"),
                    "--output-dir", str(OUT / "approach001")], check=True)
    inspect = dict(case_id="PAV004-setup-inspect", action="inspect", scope="activity", domain="object", catalog="patrol")
    observed = subprocess.run(["python3", str(ROOT / "tools/probe_request.py")], input=json.dumps(inspect),
                              text=True, capture_output=True, timeout=26)
    (OUT / "primary-inspect.json").write_text(observed.stdout)
    if observed.returncode:
        raise RuntimeError("primary inspection refused: " + observed.stderr)
    admission = json.loads(observed.stdout)["result"]
    if admission["catalog"] != "patrol" or admission["current"]["Index"] != 56:
        raise RuntimeError("wrong primary admission")
    (OUT / "admission.json").write_text(json.dumps(admission, indent=2) + "\n")
    time.sleep(.7)
    before = read_player()
    subprocess.run(CONTROL + ["screenshot", "/run/evidence/probe/patrol-available004/positive-prompt-original.png", "--full-screen"], check=True)
    after = read_player()
    (OUT / "prompt-brackets.json").write_text(json.dumps(dict(before=before, after=after), indent=2) + "\n")
    print(json.dumps(dict(stage="prompt-review", session=admission["session_id"],
                          image=str(OUT / "positive-prompt-original.png"))), flush=True)


if __name__ == "__main__":
    main()
